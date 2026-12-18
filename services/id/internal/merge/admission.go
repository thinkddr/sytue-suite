// SPDX-License-Identifier: Apache-2.0
package merge

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// Admission retains the original merge intent, not an open lock/transaction.
// Each closure commits before the cross-database data preflight starts.
type Admission struct {
	dsn            string
	owner          *Ownership
	job            uuid.UUID
	source, target string
	services       []string
	// movida: esta fusión ya ha podido mover datos, en este intento o en uno anterior
	// (la admisión estaba cerrada por el mismo trabajo al empezar). Desde entonces un
	// fallo NO la reabre: ver Detener.
	movida bool
	// incierta: no se ha podido averiguar si un intento anterior ya movió datos (no
	// se pudo leer qué bases participan o si la admisión seguía cerrada por este
	// trabajo). En la duda no se toca: ni se reabre ni se cierra. Ver
	// ErrAdmisionIncierta.
	incierta bool
}

// ErrFusionDetenida acompaña al error de una fusión o un renombrado que ya había
// movido datos: la admisión no se reabre y la operación queda esperando a que se
// reanude.
//
// POR QUÉ NO SE REABRE (decisión D2, 2026-12-07). Reabrirla tras un fallo a mitad
// dejaba un hueco, hasta la reanudación, en el que cualquiera de las dos
// organizaciones podía congelar una fuente, estrenar la bóveda o Matrix o recibir
// entrada privada en un servicio todavía sin mover. Todo eso bloquea la fusión para
// siempre (las copias no se retiran y el cifrado incluye la organización), así que la
// reanudación ya no podía terminar nunca: los datos de los servicios movidos en el
// destino y la identidad en el origen, sin salida. Mantenerla cerrada cuesta lo mismo
// que durante la fusión —nadie de las dos puede congelar ni estrenar nada ligado al
// ámbito— mientras dure la pausa, y quita esa vía de bloqueo.
//
// NO LA HACE SIEMPRE TERMINABLE (tercera revisión de D2, 2026-12-13). Lo que el
// propio servicio crea solo lo juntan los ganchos platform_merge_prepare, pero una
// clave única que nace durante la fusión y que ningún gancho sabe juntar —una
// factura del ERP con un número que el origen ya usó, una fila escrita a mano en un
// servicio sin gancho— vuelve a chocar en cada reanudación. Eso no lo arregla
// reanudar: hay que resolverlo en la base de ese servicio, y el mensaje lo dice.
var ErrFusionDetenida = errors.New("la fusión ya ha movido datos y queda detenida con la admisión cerrada: " +
	"hay que reanudarla; hasta entonces ninguna de las dos organizaciones puede congelar fuentes " +
	"ni estrenar la bóveda, Matrix o la entrada privada. Si al reanudar vuelve a pararse en la misma " +
	"clave repetida, reanudar no lo arregla: hay que resolverlo en la base de ese servicio")

// ErrAdmisionIncierta acompaña al error de una fusión o un renombrado que no ha
// podido averiguar, al prepararse, si un intento anterior ya había movido datos: no
// se pudo leer qué bases participan o si la admisión seguía cerrada por este mismo
// trabajo (una base caída, un corte, el pod que se apaga en mitad de la reanudación).
//
// POR QUÉ NO SE REABRE EN LA DUDA (tercera revisión de D2, 2026-12-13). Antes, sin
// esa respuesta, `movida` se quedaba en falso y Detener reabría la admisión de una
// fusión que podía llevar seis servicios movidos: justo el hueco que
// ErrFusionDetenida cierra. Ahora se deja como estaba. Si ya estaba cerrada por este
// trabajo, sigue cerrada; si no lo estaba (primer intento), no se ha cerrado nada y
// no hay nada que reabrir.
var ErrAdmisionIncierta = errors.New("no se ha podido averiguar si esta fusión ya había movido datos: " +
	"la admisión se deja como estaba (cerrada, si un intento anterior la cerró) y hay que reanudarla " +
	"cuando respondan todas las bases")

// Anotar registra el resultado de un MoveService. Cuenta como movido todo lo que no
// sea un rechazo claro del servidor: con un PgError la transacción se deshizo, pero
// un corte de conexión durante el COMMIT no dice si se confirmó, y en la duda la
// admisión se queda cerrada.
func (a *Admission) Anotar(err error) {
	if a == nil {
		return
	}
	var rechazo *pgconn.PgError
	if err == nil || !errors.As(err, &rechazo) {
		a.movida = true
	}
}

// Movida dice si esta fusión ya ha podido mover datos.
func (a *Admission) Movida() bool { return a != nil && a.movida }

// Detener es lo que se hace con la admisión cuando la operación falla sin que la
// identidad se haya confirmado: si se sabe que no se ha movido nada, se reabre como
// siempre; si ya se ha movido algo, se queda cerrada y el error lo dice
// (ErrFusionDetenida); y si no se sabe, no se toca (ErrAdmisionIncierta).
func (a *Admission) Detener(ctx context.Context, cause error) error {
	switch {
	case a.Movida():
		return errors.Join(cause, ErrFusionDetenida)
	case a != nil && a.incierta:
		return errors.Join(cause, ErrAdmisionIncierta)
	}
	return errors.Join(cause, a.Abort(ctx))
}

func PrepareAdmission(ctx context.Context, idDSN, jobID, source, target string) (*Admission, error) {
	return prepareAdmission(ctx, idDSN, nil, jobID, source, target)
}

func PrepareOwnedAdmission(ctx context.Context, owner *Ownership, source, target string) (*Admission, error) {
	if owner == nil {
		return nil, fmt.Errorf("merge: missing ownership")
	}
	return prepareAdmission(ctx, "", owner, owner.JobID(), source, target)
}

func prepareAdmission(ctx context.Context, idDSN string, owner *Ownership, jobID, source, target string) (*Admission, error) {
	job, err := uuid.Parse(jobID)
	if err != nil || job == uuid.Nil || !tenancy.ValidSlug(source) || !tenancy.ValidSlug(target) || source == target {
		return nil, fmt.Errorf("merge: invalid admission intent")
	}
	admission := &Admission{dsn: idDSN, owner: owner, job: job, source: source, target: target}
	admission.services, err = admissionServices(ctx, idDSN, owner)
	if err == nil {
		// Cerrada ya por este mismo trabajo: un intento anterior la dejó así porque
		// había movido datos (Detener) o porque se cortó antes de decidir. En los dos
		// casos puede haber datos movidos, y un fallo ahora tampoco la reabre.
		admission.movida, err = admission.yaCerrada(ctx)
	}
	// Sin respuesta a lo anterior no se sabe si hay datos movidos: en la duda, el
	// fallo no reabre nada (ErrAdmisionIncierta).
	admission.incierta = err != nil
	if err == nil {
		err = admission.transition(ctx, "close")
	}
	if err == nil {
		err = preflight(ctx, idDSN, owner, source, target)
	}
	if err != nil {
		// Reopen only this job's still-closed pairs after a failed preparation.
		// Cancellation must not strand unrelated valid scopes behind our closure.
		// Salvo que este trabajo ya hubiera movido datos, o que no se sepa (Detener).
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		return nil, admission.Detener(cleanup, err)
	}
	return admission, nil
}

// yaCerrada: alguna base tiene el par cerrado por este mismo trabajo.
func (a *Admission) yaCerrada(ctx context.Context) (bool, error) {
	for _, service := range a.services {
		pool, closeDatabase, err := serviceDatabase(ctx, a.dsn, a.owner, service)
		if err != nil {
			return false, err
		}
		var cerrada bool
		err = pool.InTx(ctx, func(tx pgx.Tx) error {
			var e error
			cerrada, e = pg.ScopeAdmissionHeldBy(ctx, tx, a.job, a.source, a.target)
			return e
		})
		closeDatabase()
		if err != nil {
			return false, fmt.Errorf("merge admission %s: %w", service, err)
		}
		if cerrada {
			return true, nil
		}
	}
	return false, nil
}

func admissionServices(ctx context.Context, idDSN string, owner *Ownership) ([]string, error) {
	services := []string{}
	var failures []error
	for _, service := range Services {
		pool, closeDatabase, err := serviceDatabase(ctx, idDSN, owner, service)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", service, err))
			continue
		}
		inventory, err := pg.ConsultaInventarioDeFusion(ctx, pool)
		if err == nil && len(inventory.ScopeBound)+len(inventory.PrivateStates) > 0 {
			services = append(services, service)
			err = pg.RequireScopeAdmissionCoverage(ctx, pool, inventory)
		}
		closeDatabase()
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", service, err))
		}
	}
	return services, errors.Join(failures...)
}

func (a *Admission) transition(ctx context.Context, phase string) error {
	var failures []error
	for _, service := range a.services {
		err := a.serviceTransition(ctx, service, phase)
		if err != nil {
			failures = append(failures, fmt.Errorf("merge admission %s %s: %w", service, phase, err))
			if phase == "close" {
				break
			}
		}
	}
	return errors.Join(failures...)
}

func (a *Admission) serviceTransition(ctx context.Context, service, phase string) error {
	pool, closeDatabase, err := serviceDatabase(ctx, a.dsn, a.owner, service)
	if err != nil {
		return err
	}
	defer closeDatabase()
	return pool.InTx(ctx, func(tx pgx.Tx) error { return pg.TransitionScopeAdmission(ctx, tx, a.job, a.source, a.target, phase) })
}

func (a *Admission) Abort(ctx context.Context) error {
	if a == nil {
		return nil
	}
	return a.transition(ctx, "abort")
}

func (a *Admission) Complete(ctx context.Context) error {
	if a == nil {
		return fmt.Errorf("merge: admission completion missing")
	}
	return a.transition(ctx, "complete")
}

// CompleteAdmission reconciles only the retained job after ID has committed
// the merge. It does not move domains or reject new, valid target ciphertext.
func CompleteAdmission(ctx context.Context, idDSN, jobID, source, target string) error {
	return completeAdmission(ctx, idDSN, nil, jobID, source, target)
}

func CompleteOwnedAdmission(ctx context.Context, owner *Ownership, source, target string) error {
	if owner == nil {
		return fmt.Errorf("merge: missing ownership")
	}
	return completeAdmission(ctx, "", owner, owner.JobID(), source, target)
}

func completeAdmission(ctx context.Context, idDSN string, owner *Ownership, jobID, source, target string) error {
	job, err := uuid.Parse(jobID)
	if err != nil || job == uuid.Nil {
		return fmt.Errorf("merge: invalid completion intent")
	}
	services, err := admissionServices(ctx, idDSN, owner)
	if err != nil {
		return err
	}
	return (&Admission{dsn: idDSN, owner: owner, job: job, source: source, target: target, services: services}).Complete(ctx)
}
