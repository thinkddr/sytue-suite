// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// LAS FUENTES DE QUIEN SE VA (D6, enmienda de la ADR 0091).
//
// Una fuente frozen o private es de solo lectura en el servidor hasta que su
// dueña la suelta. Quien sale de una organización o borra su cuenta ya no puede:
// no tiene token para ese tenant. Esta es la lista cerrada de lo que Sytue ID
// suelta por ella, cada fuente con su clase, que dice CUÁNDO se puede soltar sin
// quitarle a nadie algo a lo que todavía podría volver.
//
// Mail no está y no puede estar: su salida es «Vaciar» (ADR 0087), y su base no
// tiene la función. El guardián de cobertura (fuentes_integration_test.go)
// falla si aparece una tabla de estado soltable que no esté aquí, o si una de
// aquí deja de existir.

// ClaseDeFuente agrupa las fuentes por lo que pierde quien vuelve.
type ClaseDeFuente string

const (
	// ClaseOrganizacion: datos de trabajo dentro de la organización. Quien ya no
	// es miembro no los ve; soltarlos solo devuelve a la organización lo suyo.
	ClaseOrganizacion ClaseDeFuente = "organization"
	// ClaseBoveda: Drive. En frozen es la bóveda viva de la persona y, si
	// vuelve, solo podría abrirla con «Vaciar». Únicamente de cuentas sin vuelta.
	ClaseBoveda ClaseDeFuente = "vault"
	// ClasePersona: el Hub. La suelta de Sytue ID no devuelve los avisos privados
	// a `notifications` (eso lo hace la del dueño), así que solo es inocua cuando
	// los datos personales ya se borraron en los servicios.
	ClasePersona ClaseDeFuente = "personal"
)

// FuenteRetenida es una tabla de estado que Sytue ID sabe soltar.
type FuenteRetenida struct {
	// Producto es el nombre que ven la consola y la auditoría.
	Producto string
	// Base es la de merge.Services donde vive.
	Base  string
	Tabla string
	Clase ClaseDeFuente
}

// FuentesRetenidas es la lista cerrada, en el orden de merge.Services.
var FuentesRetenidas = []FuenteRetenida{
	{"drive", "drive", "drive_private_storage_states", ClaseBoveda},
	{"docs", "docs", "docs_private_storage_states", ClaseOrganizacion},
	{"sheets", "docs", "sheets_private_storage_states", ClaseOrganizacion},
	{"slides", "docs", "slides_private_storage_states", ClaseOrganizacion},
	{"calendar", "calendar", "calendar_private_storage_states", ClaseOrganizacion},
	{"contacts", "contacts", "contacts_private_storage_states", ClaseOrganizacion},
	{"hub", "hub", "hub_private_storage_states", ClasePersona},
	{"notes", "notes", "notes_private_storage_states", ClaseOrganizacion},
	{"photos", "syphotos", "photos_private_storage_states", ClaseOrganizacion},
	{"erp", "syerp", "erp_private_storage_states", ClaseOrganizacion},
	{"cast", "cast", "cast_private_storage_states", ClaseOrganizacion},
	{"bases", "bases", "bases_private_storage_states", ClaseOrganizacion},
}

// FuentePorProducto busca una fuente por el nombre de la consola. «mail» no
// está: no se suelta por ninguna vía.
func FuentePorProducto(producto string) (FuenteRetenida, bool) {
	for _, f := range FuentesRetenidas {
		if f.Producto == producto {
			return f, true
		}
	}
	return FuenteRetenida{}, false
}

// QuienSeFue es lo que Sytue ID sabe AHORA de la dueña de una fuente en un
// tenant. Se lee justo antes de soltar, con la cuenta bloqueada.
type QuienSeFue struct {
	// OrgExiste: hay una organización con ese slug.
	OrgExiste bool
	// CuentaExiste: owner_sub es una cuenta de Sytue ID.
	CuentaExiste bool
	// Miembro: tiene membresía en esa organización (una baja por administración
	// la conserva; quitar de la organización la borra).
	Miembro bool
	// Estado de la cuenta.
	Estado domain.Status
	// BajaPropia: la cerró la propia persona («Borrar mi cuenta»).
	BajaPropia bool
	// Supresion: la cerró una solicitud RGPD de supresión física.
	Supresion bool
	// CerradaEn: cuándo se cerró; nil en el desaprovisionamiento SCIM, que se
	// puede deshacer siempre.
	CerradaEn *time.Time
	// DatosBorrados: los datos personales ya se borraron en los servicios.
	DatosBorrados bool
	// Purgada: la ficha ya está anonimizada (purged_at). Eso ya no lo deshace
	// nadie, ni el equipo de privacidad.
	Purgada bool
	// SalidaEn: cuándo se le quitó de la organización, si no es miembro y Sytue ID
	// lo anotó (desde la migración 0133 de Sytue ID).
	SalidaEn *time.Time
	// SalidasDesde: desde cuándo Sytue ID anota las salidas. Sin SalidaEn, se fue
	// antes de esto y no se sabe cuándo.
	SalidasDesde *time.Time
}

// GraciaExMiembro es lo que espera la suelta automática de lo de un ex miembro con
// la cuenta viva (caso b) desde que se le quitó de la organización: si quitarle fue
// un error y se le vuelve a invitar antes, no ha perdido nada. La eligió el dueño
// (D6). El «soltar» de administración no espera: es una decisión, no un descuido.
const GraciaExMiembro = 30 * 24 * time.Hour

// GraciaHasta es hasta cuándo espera la gracia de un ex miembro: GraciaExMiembro
// desde que se le quitó o, si se fue antes de que Sytue ID lo anotara, desde que
// empezó a anotarlo (en la duda, se espera). nil si Sytue ID no sabe ni eso, y
// entonces no se suelta.
func (q QuienSeFue) GraciaHasta() *time.Time {
	desde := q.SalidaEn
	if desde == nil {
		desde = q.SalidasDesde
	}
	if desde == nil {
		return nil
	}
	hasta := desde.Add(GraciaExMiembro)
	return &hasta
}

// Suelta es lo que se puede soltar de esa persona en ese tenant y por qué.
type Suelta struct {
	// Caso, para el recuento del log.
	Caso   string
	Motivo string
	Clases []ClaseDeFuente
	// TrasLaGracia es lo que se soltaría si no estuviera esperando la gracia de un
	// ex miembro (QuienSeFue.GraciaHasta): lo que el barrido cuenta como «grace».
	TrasLaGracia []ClaseDeFuente
}

// Casos de DecidirSuelta, tal como salen en el log del barrido.
const (
	CasoMiembro     = "member"        // (a) miembro activo o suspendido
	CasoExMiembro   = "former_member" // (b) cuenta viva sin membresía
	CasoBorrada     = "deleted"       // (c) baja propia o supresión, datos borrados
	CasoBorrandose  = "erasing"       // (c) pero los datos aún no se han borrado
	CasoCerrada     = "closed"        // (d) baja por administración con la ventana vencida
	CasoRestaurable = "restorable"    // (e) SCIM o dentro de la ventana
	CasoDesconocida = "unknown"       // (f) cuenta u organización que Sytue ID no conoce
)

// Permite dice si la suelta alcanza a esa clase.
func (s Suelta) Permite(c ClaseDeFuente) bool {
	return slices.Contains(s.Clases, c)
}

// Espera dice si esa clase se soltaría y está esperando la gracia.
func (s Suelta) Espera(c ClaseDeFuente) bool {
	return slices.Contains(s.TrasLaGracia, c)
}

// DecidirSuelta es la regla del barrido, mirando solo el presente: nada de lo
// que pueda volver a usar quien todavía puede volver.
//
//   - (a) Miembro con la cuenta activa o suspendida: nada.
//   - (b) Cuenta viva que ya no es miembro: la clase de la organización, pero solo
//     pasada la gracia (QuienSeFue.GraciaHasta); justo en el límite todavía espera.
//     Mientras, nada, y TrasLaGracia dice qué espera.
//   - (c) Baja propia o supresión, con los datos personales ya borrados: todo
//     (Mail no está en la lista).
//   - (d) Baja por administración o plataforma con `ventana` vencida: la
//     organización y Drive; el Hub solo si los datos personales se borraron.
//   - (e) SCIM (sin fecha de baja) o dentro de la ventana: nada. Para eso está
//     el «soltar» de la consola, y aun así solo la clase de la organización.
//   - (f) Organización o cuenta desconocidas: nada, y se cuenta.
func DecidirSuelta(q QuienSeFue, ahora time.Time, ventana time.Duration) Suelta {
	switch {
	case !q.OrgExiste || !q.CuentaExiste:
		return Suelta{Caso: CasoDesconocida}
	case q.Estado == domain.StatusActive || q.Estado == domain.StatusSuspended:
		if q.Miembro {
			return Suelta{Caso: CasoMiembro}
		}
		clases := []ClaseDeFuente{ClaseOrganizacion}
		if hasta := q.GraciaHasta(); hasta == nil || !ahora.After(*hasta) {
			return Suelta{Caso: CasoExMiembro, TrasLaGracia: clases}
		}
		return Suelta{Caso: CasoExMiembro, Motivo: pg.DepartedMembershipRemoved, Clases: clases}
	case q.Estado != domain.StatusDeleted:
		return Suelta{Caso: CasoDesconocida}
	case q.BajaPropia || q.Supresion:
		if !q.DatosBorrados {
			return Suelta{Caso: CasoBorrandose}
		}
		motivo := pg.DepartedAccountDeleted
		if q.Supresion {
			motivo = pg.DepartedErasure
		}
		return Suelta{Caso: CasoBorrada, Motivo: motivo, Clases: []ClaseDeFuente{ClaseOrganizacion, ClaseBoveda, ClasePersona}}
	case q.CerradaEn != nil && !q.CerradaEn.After(ahora.Add(-ventana)):
		clases := []ClaseDeFuente{ClaseOrganizacion, ClaseBoveda}
		if q.DatosBorrados {
			clases = append(clases, ClasePersona)
		}
		return Suelta{Caso: CasoCerrada, Motivo: pg.DepartedAccountClosed, Clases: clases}
	default:
		return Suelta{Caso: CasoRestaurable}
	}
}

// DecidirSueltaDeAdministracion es la regla del «soltar» de la consola: nunca a
// un miembro con la cuenta activa o suspendida (eso lo descartó la ADR 0091), la
// clase de la organización a cualquier otro, y Drive y el Hub solo cuando el
// barrido también los soltaría (cuentas sin vuelta). Devuelve false si no se
// puede soltar nada.
//
// No espera la gracia de un ex miembro: administración decide, y la consola le
// dice cuándo se fue y hasta cuándo recuperaría lo suyo si vuelve
// (QuienSeFue.GraciaHasta).
func DecidirSueltaDeAdministracion(q QuienSeFue, ahora time.Time, ventana time.Duration) (Suelta, bool) {
	auto := DecidirSuelta(q, ahora, ventana)
	if auto.Caso == CasoMiembro {
		return Suelta{Caso: CasoMiembro}, false
	}
	clases := []ClaseDeFuente{ClaseOrganizacion}
	for _, c := range auto.Clases {
		if c != ClaseOrganizacion {
			clases = append(clases, c)
		}
	}
	return Suelta{Caso: auto.Caso, Motivo: pg.DepartedAdmin, Clases: clases}, true
}

// Espera máxima de la suelta en la base del servicio. La transacción de Sytue ID
// que la envuelve tiene la cuenta bloqueada (FOR SHARE): una reinvitación o un
// «Restaurar» esperan a que termine, y no deben esperar mucho. EsperaCerrojoSuelta
// es lo que puede esperar a un cerrojo (lock_timeout); quien pone varias en fila
// dentro de una petición la usa para no empezar una que ya no le daría tiempo.
const (
	EsperaCerrojoSuelta = 5 * time.Second
	tiempoMaxSuelta     = 30 * time.Second
)

// SoltarFuente suelta en la base del servicio la fuente de r.Owner en r.Tenant,
// en su propia transacción. r.Table lo pone la fuente.
//
// La suelta por supresión (SueltaRespetaRetencion) mira antes, en la misma
// transacción, las retenciones legales de esa base: con una activa sobre la persona
// o sobre la organización no suelta nada y devuelve ErrSueltaRetenida.
func SoltarFuente(ctx context.Context, db pg.Database, f FuenteRetenida, r pg.DepartedRelease) (uuid.UUID, error) {
	if _, ok := FuentePorProducto(f.Producto); !ok {
		return uuid.Nil, fmt.Errorf("merge: fuente desconocida %q", f.Producto)
	}
	r.Table = f.Tabla
	var epoca uuid.UUID
	err := enTxDeFuente(ctx, db, func(tx pgx.Tx) error {
		if SueltaRespetaRetencion(r.Reason) {
			holds, err := pg.ActiveLegalHolds(ctx, tx, r.Tenant)
			if err != nil {
				return err
			}
			if holds.Covers(r.Owner) {
				return ErrSueltaRetenida
			}
		}
		var err error
		epoca, err = pg.ReleaseDepartedPrivateStorage(ctx, tx, r)
		return err
	})
	return epoca, err
}

// ErrSueltaRetenida: una retención legal activa (legal_holds de esa base) conserva
// la fuente de una persona suprimida. No se ha soltado nada. Es un
// pg.ErrPrivateStorageLegalHold, como el de la purga de lo muerto.
var ErrSueltaRetenida = fmt.Errorf("merge: una retención legal conserva la fuente: %w", pg.ErrPrivateStorageLegalHold)

// SueltaRespetaRetencion dice si la suelta con ese motivo se detiene ante una
// retención legal. Solo la de la supresión RGPD (erasure), que es la única que no
// espera al interruptor de D6 (SueltaSinInterruptor) y va seguida del borrado de lo
// muerto: lo que una retención conserva no se suelta ni se borra, se anota. Las
// demás siguen como estaban: con el interruptor encendido sueltan, y lo muerto que
// dejan lo conserva la purga, que sí mira las retenciones.
func SueltaRespetaRetencion(motivo string) bool { return motivo == pg.DepartedErasure }

// SueltaSinInterruptor dice si una suelta del barrido de D6 se hace aunque
// SYTUE_ID_RELEASE_DEPARTED_SOURCES esté apagado: solo la de una supresión RGPD ya
// ejecutada (motivo erasure). Es una petición legal explícita de la persona, que no
// vuelve, y no puede quedarse esperando a que alguien encienda el interruptor; el
// interruptor existe para contar antes de encender las sueltas automáticas de los
// demás casos (el ex miembro y la cuenta cerrada por administración), y esas siguen
// dependiendo de él. Lo muerto que deja se borra a continuación, como en cualquier
// otra suelta de una cuenta que no vuelve.
func SueltaSinInterruptor(s Suelta) bool { return s.Motivo == pg.DepartedErasure }

// SueltaEnPurga es lo que pasó con una fuente dentro de la purga de un tenant.
type SueltaEnPurga struct {
	Producto string
	Owner    string
	Epoca    uuid.UUID
	Err      error
}

// ContratoSoltarDelTenant es el contrato que pg.PurgarTenant corre al empezar en
// la base `base`: suelta, con el motivo tenant_purge, todas las fuentes retenidas
// del tenant que se purga (nadie va a volver a él).
//
// NUNCA aborta la purga. Recorre a todas las personas por páginas, cada página en
// su SAVEPOINT y, si alguien falla, persona a persona (recorridoEnPurga); cualquier
// error —un servicio que aún no tiene la función (42883) o la tabla (42P01), la
// valla de admisión (PST03)— se anota y se traga: una purga que hoy funciona no
// puede dejar de hacerlo por esto. Lo soltado solo cuenta si la purga confirma; si
// no, el ROLLBACK lo deshace con ella.
//
// Las capturas de la época soltada tienen clave foránea a la fila de estado: las
// borra el contrato siguiente, ContratoPurgarLoMuertoDelTenant, y sin él la fila
// seguiría retenida (23503).
func ContratoSoltarDelTenant(base, slug string, anotar func(SueltaEnPurga)) func(context.Context, pgx.Tx) error {
	if anotar == nil {
		anotar = func(SueltaEnPurga) {}
	}
	return func(ctx context.Context, tx pgx.Tx) error {
		for _, f := range FuentesRetenidas {
			if f.Base == base {
				soltarEnPurga(ctx, tx, f, slug, anotar)
			}
		}
		return nil
	}
}

func soltarEnPurga(ctx context.Context, tx pgx.Tx, f FuenteRetenida, slug string, anotar func(SueltaEnPurga)) {
	recorridoEnPurga[uuid.UUID]{
		listar: func(ctx context.Context, tx pgx.Tx, despues string, pagina int) ([]string, error) {
			rep, err := pg.RetainedPrivateStorageIn(ctx, tx, f.Tabla, pg.RetainedFilter{Tenant: slug, AfterOwner: despues, Limit: pagina})
			switch {
			case err != nil:
				return nil, err
			case rep.Missing || len(rep.Rows) == 0:
				return nil, nil
			case !rep.Releasable:
				return nil, errSinFuncion
			}
			return duenas(rep.Rows), nil
		},
		una: func(ctx context.Context, tx pgx.Tx, owner string) (uuid.UUID, error) {
			return pg.ReleaseDepartedPrivateStorage(ctx, tx, pg.DepartedRelease{
				Table: f.Tabla, Tenant: slug, Owner: owner, Reason: pg.DepartedTenantPurge,
			})
		},
		anotar: func(owner string, epoca uuid.UUID, err error) {
			anotar(SueltaEnPurga{Producto: f.Producto, Owner: owner, Epoca: epoca, Err: err})
		},
		fallo: func(err error) { anotar(SueltaEnPurga{Producto: f.Producto, Err: err}) },
	}.recorrer(ctx, tx)
}

// duenas son las personas de un listado, en su orden.
func duenas(rows []pg.RetainedPrivateStorage) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Owner
	}
	return out
}

// errSinFuncion: la base tiene la tabla pero aún no la función (el servicio no
// ha migrado). Se lista igual para que se vea.
var errSinFuncion = errors.New("merge: la base todavía no sabe soltar la fuente de quien se va")
