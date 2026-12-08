// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// ExternalAccessGuard revokes access held by an independent encrypted transport.
// It never receives message keys. Configure it once, before serving requests.
type ExternalAccessGuard struct {
	Apply func(context.Context, MatrixAccessChange) error
}

const MatrixAccessChannel events.Channel = "id_matrix_access"

const MatrixAccessActive = "id.matrix.access.active"

// MatrixAccessRevoked es una revocación de la cuenta entera que espera en el
// outbox a que Rooms la confirme. Solo la usan las bajas que pide la persona
// (revocarCuentaSinEsperar) y, al anonimizar, la que borra en Rooms lo que
// custodia de ella (encolarBorradoMatrix). Suspender, cerrar por administración
// o quitar de una organización no la usan nunca: siguen esperando a Rooms.
const MatrixAccessRevoked = "id.matrix.access.revoked"

// TiposDeAccesoMatrix son los tipos de evento que el repartidor del outbox de
// Sytue ID entrega a Rooms (http.RepartidorMatrix). Un tipo que no esté aquí se
// queda en la tabla para siempre sin que nadie lo mande.
func TiposDeAccesoMatrix() []string {
	return []string{MatrixAccessActive, MatrixAccessRevoked}
}

// ErrRoomsNoContesta es una revocación de Matrix que Rooms no confirmó: no
// respondió, se cortó o respondió algo distinto de 204. El guardián HTTP
// (http.RoomsAccessGuard) envuelve con él sus fallos para que quien responde
// pueda decir la causa (503 matrix_revocation_unconfirmed) y no un 500 mudo.
var ErrRoomsNoContesta = errors.New("rooms no confirmó la revocación de Matrix")

// esperaRevocacionDeBaja es lo que una baja pedida por la persona espera a Rooms
// antes de dejar la revocación en el outbox. Mientras espera tiene bloqueadas la
// fila de users, las organizaciones que administra y platform_admins
// (OrgsSinOtroAdministradorBloqueando): con los diez segundos del cliente HTTP,
// un Rooms colgado frenaba las bajas y altas de administración de toda la
// plataforma.
const esperaRevocacionDeBaja = 3 * time.Second

type MatrixAccessChange struct {
	Subject string `json:"subject"`
	Tenant  string `json:"tenant,omitempty"`
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (s *Store) SetExternalAccessGuard(g ExternalAccessGuard) { s.externalAccess = g }

func (s *Store) needsExternalAccessTransaction(q pg.Querier) bool {
	if q == nil {
		return true
	}
	if s.externalAccess.Apply == nil && s.callIdentity == nil {
		return false
	}
	_, transactional := q.(pgx.Tx)
	return !transactional
}

// The row lock serializes account status changes until the caller's commit.
// Revocation precedes the local mutation; a transport failure leaves ID
// unchanged and returns an error. Rooms may still have applied the revocation
// (it commits before withdrawing rooms and calls), so Store.InTx compensates it
// after the rollback with a newer activation (compensarRevocaciones).
// Re-enabling is done by the transport only after a fresh check against ID,
// never before a local activation commits.
func (s *Store) suspendExternalAccount(ctx context.Context, q pg.Querier, subject string, status domain.Status) error {
	if status == domain.StatusActive || s.externalAccess.Apply == nil {
		return nil
	}
	var found string
	err := q.QueryRow(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, subject).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return errf("suspendExternalAccount.lock", err)
	}
	return s.applyExternalRevocation(ctx, q, revocacionMandada{
		MatrixAccessChange: MatrixAccessChange{Subject: subject, Status: "suspended"},
	})
}

func (s *Store) removeExternalOrgAccess(ctx context.Context, q pg.Querier, orgID, subject string) error {
	if s.externalAccess.Apply == nil {
		return nil
	}
	if err := s.lockExternalOrgs(ctx, q, orgID); err != nil {
		return err
	}
	var slug string
	err := q.QueryRow(ctx, `SELECT o.slug FROM organizations o
		JOIN memberships m ON m.org_id=o.id WHERE o.id=$1 AND m.user_id=$2
		FOR UPDATE OF m`, orgID, subject).Scan(&slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return errf("removeExternalOrgAccess.lock", err)
	}
	return s.applyExternalRevocation(ctx, q, revocacionMandada{
		MatrixAccessChange: MatrixAccessChange{Subject: subject, Tenant: slug, Status: "removed"}, orgID: orgID,
	})
}

func (s *Store) suspendExternalOrg(ctx context.Context, q pg.Querier, orgID string, status domain.Status) error {
	if s.externalAccess.Apply == nil {
		return nil
	}
	if err := s.lockExternalOrgs(ctx, q, orgID); err != nil {
		return err
	}
	if status == domain.StatusActive {
		return nil
	}
	var slug string
	err := q.QueryRow(ctx, `SELECT slug FROM organizations WHERE id=$1 FOR UPDATE`, orgID).Scan(&slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return errf("suspendExternalOrg.lock", err)
	}
	rows, err := q.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE org_id=$1`, orgID)
	if err != nil {
		return errf("suspendExternalOrg.members", err)
	}
	var subjects []string
	for rows.Next() {
		var subject string
		if err := rows.Scan(&subject); err != nil {
			rows.Close()
			return err
		}
		subjects = append(subjects, subject)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, subject := range subjects {
		if err := s.applyExternalRevocation(ctx, q, revocacionMandada{
			MatrixAccessChange: MatrixAccessChange{Subject: subject, Tenant: slug, Status: "removed"}, orgID: orgID,
		}); err != nil {
			return err
		}
	}
	return nil
}

// applyExternalRevocation pide versión y manda la revocación a Rooms. Quien
// llama ya tiene el cerrojo que la serializa: la fila de users para la cuenta
// entera, o el consultivo de la organización para una de sus membresías.
func (s *Store) applyExternalRevocation(ctx context.Context, q pg.Querier, r revocacionMandada) error {
	if err := s.pedirVersionRevocacion(ctx, q, &r); err != nil {
		return err
	}
	return s.externalAccess.Apply(ctx, r.MatrixAccessChange)
}

// pedirVersionRevocacion da a la revocación la siguiente versión y la anota para
// la compensación. Se anota ANTES de llamar a Rooms: aunque la respuesta no
// llegue, Rooms puede haberla aplicado ya.
func (s *Store) pedirVersionRevocacion(ctx context.Context, q pg.Querier, r *revocacionMandada) error {
	if err := q.QueryRow(ctx, `SELECT nextval('matrix_access_version_seq')`).Scan(&r.Version); err != nil {
		return err
	}
	s.revocaciones.anotar(q, *r)
	return nil
}

// revocarCuentaSinEsperar es la revocación de la cuenta entera para una baja que
// pide la propia persona («Borrar mi cuenta» o la supresión RGPD): no falla
// cerrada si Rooms o Synapse no contestan (ADR 0091, enmienda del 2026-12-07).
//
// Primero lo intenta en el momento, con el mismo cerrojo y la misma versión que
// suspendExternalAccount, durante esperaRevocacionDeBaja. Con Rooms en pie sigue
// valiendo «dada de baja en Sytue ID ⇒ revocada en Matrix» antes de confirmar. Si
// falla, deja la revocación en el outbox con ESA versión y la baja sigue: Rooms
// ordena por versión, así que si la aplicó aunque la respuesta no llegara, la
// segunda entrega no hace nada, y ninguna activación puede adelantarla porque
// después de una baja así no sale ninguna (restaurarComo las excluye y
// SetUserStatus no toca una cuenta borrada).
//
// La revocación queda anotada igual que una síncrona: si la transacción no
// confirma, la fila del outbox se va con ella y compensarRevocaciones encola la
// activación de versión mayor, como siempre.
//
// Mientras la revocación espera, la purga no anonimiza la ficha
// (PurgarCuentaPropia): es lo único que no se puede hacer sin ella.
func (s *Store) revocarCuentaSinEsperar(ctx context.Context, q pg.Querier, subject string) error {
	if s.externalAccess.Apply == nil {
		return nil
	}
	var found string
	err := q.QueryRow(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, subject).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return errf("revocarCuentaSinEsperar.lock", err)
	}
	r := revocacionMandada{MatrixAccessChange: MatrixAccessChange{Subject: subject, Status: "suspended"}}
	if err := s.pedirVersionRevocacion(ctx, q, &r); err != nil {
		return err
	}
	intento, cancelar := context.WithTimeout(ctx, esperaRevocacionDeBaja)
	err = s.externalAccess.Apply(intento, r.MatrixAccessChange)
	cancelar()
	if err == nil {
		return nil
	}
	log.From(ctx).WarnContext(ctx, "matrix: Rooms no confirmó la revocación de una baja; queda en el outbox y la baja sigue",
		"user_id", subject, "version", r.Version, "error", err)
	return encolarRevocacion(ctx, q, r.MatrixAccessChange)
}

// encolarRevocacion deja en el outbox una revocación que ya tiene versión: la
// pidió quien la manda, con el cerrojo de la fila, y no se vuelve a pedir.
func encolarRevocacion(ctx context.Context, q pg.Querier, change MatrixAccessChange) error {
	ev, err := events.NewEvent(MatrixAccessChannel, MatrixAccessRevoked, "", change)
	if err != nil {
		return err
	}
	return events.Publish(ctx, q, ev)
}

// encolarBorradoMatrix pide a Rooms, al anonimizar la ficha, que borre lo que
// custodia de la persona: su clave de recuperación de Matrix y sus envoltorios
// (matrix_recovery_keys y matrix_recovery_wrappers). Rooms solo los borra con el
// estado «deleted» (store.applyMatrixAccountAccessTx), y hasta ahora Sytue ID
// solo mandaba «suspended»: las de quien se iba se quedaban para siempre.
//
// Va por el outbox y con versión nueva, pedida con el cerrojo de la fila (el
// UPDATE de PurgarCuentaPropia), porque llega después de la revocación que la
// purga esperó: con versión mayor, Rooms la aplica encima. Synapse no cambia:
// «deleted» bloquea la cuenta igual que «suspended», sin desactivarla. Quien la
// llama ya ha visto que hay outbox (hayOutboxMatrix).
func (s *Store) encolarBorradoMatrix(ctx context.Context, q pg.Querier, subject string) error {
	change := MatrixAccessChange{Subject: subject, Status: "deleted"}
	if err := q.QueryRow(ctx, `SELECT nextval('matrix_access_version_seq')`).Scan(&change.Version); err != nil {
		return err
	}
	return encolarRevocacion(ctx, q, change)
}

// hayOutboxMatrix dice si esta instalación de Sytue ID entrega a Rooms por el
// outbox: con el guardián configurado o, sin él, si existe events_outbox, que
// cmd/id/main.go crea al configurarlo y que no se borra al quitarlo.
//
// Quitar el guardián un rato es la salida de operations para una caída larga de
// Rooms. Con «hay guardián» como única señal, las purgas que vencían en ese hueco
// anonimizaban sin esperar la revocación pendiente y sin encolar el «deleted», y
// las claves de recuperación de esas personas se quedaban en Rooms para siempre.
// Con esta, esperan, y lo que encolan sale cuando el guardián vuelve. Una
// instalación que nunca tuvo Rooms no tiene la tabla: ni espera ni encola.
func (s *Store) hayOutboxMatrix(ctx context.Context, q pg.Querier) (bool, error) {
	if s.externalAccess.Apply != nil {
		return true, nil
	}
	var hay bool
	err := q.QueryRow(ctx, `SELECT to_regclass('events_outbox') IS NOT NULL`).Scan(&hay)
	return hay, err
}

// revocacionesSinConfirmarSQL son las filas del outbox con una revocación de la
// cuenta entera que Rooms aún no ha confirmado. No cuenta la de «deleted»: esa
// sale con la purga y no corta ningún acceso. El índice parcial del outbox
// (events_outbox_unprocessed_idx) la deja en las filas sin procesar.
//
// Solo se puede usar si hay outbox (hayOutboxMatrix): una consulta que nombre
// events_outbox no se llega a planificar sin la tabla. Por eso va en una
// constante y no en la consulta de siempre.
const revocacionesSinConfirmarSQL = `events_outbox e
	WHERE e.processed_at IS NULL AND e.type = '` + MatrixAccessRevoked + `'
	  AND e.payload->>'status' <> 'deleted'`

// revocacionPendienteSQL es la condición «la cuenta de esta fila de users tiene
// en el outbox una revocación que Rooms aún no ha confirmado».
const revocacionPendienteSQL = `EXISTS (SELECT 1 FROM ` + revocacionesSinConfirmarSQL + `
	  AND e.payload->>'subject' = users.id::text)`

// RevocacionMatrixPendiente dice desde cuándo espera la baja de esta cuenta a que
// Rooms confirme la revocación de Matrix: la hora a la que se encoló la más
// antigua que sigue sin confirmar. Cero si no espera ninguna, o si no hay outbox
// (hayOutboxMatrix): entonces no hay nada que esperar.
//
// Se mide desde el outbox y no desde la baja (closed_at): una supresión RGPD
// sobre una cuenta que ya estaba cerrada encola una revocación nueva sin tocar
// closed_at, y medida desde ahí una caída de Rooms de diez minutos parecía una
// espera de meses.
func (s *Store) RevocacionMatrixPendiente(ctx context.Context, userID string) (time.Time, error) {
	hay, err := s.hayOutboxMatrix(ctx, s.DB())
	if err != nil || !hay {
		return time.Time{}, errf("RevocacionMatrixPendiente.outbox", err)
	}
	var desde *time.Time
	err = s.DB().QueryRow(ctx, `SELECT min(e.created_at) FROM `+revocacionesSinConfirmarSQL+`
		  AND e.payload->>'subject' = $1`, userID).Scan(&desde)
	if err != nil || desde == nil {
		return time.Time{}, errf("RevocacionMatrixPendiente", err)
	}
	return *desde, nil
}

// revocacionMandada es una revocación que salió hacia Rooms, con la
// organización cuyo cerrojo consultivo la serializó (vacía si es de la cuenta
// entera). La compensación tiene que tomar ese mismo cerrojo.
type revocacionMandada struct {
	MatrixAccessChange
	orgID string
}

// revocacionesEnCurso guarda, por transacción de Store.InTx, las revocaciones de
// Matrix que se mandaron a Rooms. Solo anota en transacciones que InTx abrió:
// una que no cierra él no deja nada colgando aquí.
type revocacionesEnCurso struct {
	mu  sync.Mutex
	por map[pgx.Tx][]revocacionMandada
}

func (r *revocacionesEnCurso) abrir(tx pgx.Tx) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.por == nil {
		r.por = map[pgx.Tx][]revocacionMandada{}
	}
	r.por[tx] = nil
}

func (r *revocacionesEnCurso) anotar(q pg.Querier, c revocacionMandada) {
	tx, ok := q.(pgx.Tx)
	if r == nil || !ok {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if mandadas, abierta := r.por[tx]; abierta {
		r.por[tx] = append(mandadas, c)
	}
}

func (r *revocacionesEnCurso) cerrar(tx pgx.Tx) []revocacionMandada {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	mandadas := r.por[tx]
	delete(r.por, tx)
	return mandadas
}

// compensarRevocaciones encola una activación con versión nueva por cada
// revocación que se mandó a Rooms en una transacción que no confirmó.
//
// Rooms confirma la revocación en su base antes de retirar salas, llamadas y
// salas privadas. Si una de esas falla, o la respuesta se corta o pasa de diez
// segundos, aquí se ve un error y se deshace: la cuenta seguía activa en Sytue
// ID y con la identidad de Matrix denegada en Rooms (WithMatrixIdentity), sin
// Rooms ni el correo que aún va por Matrix, hasta que alguien de administración
// la tocara. Lo mismo si Rooms revocó y luego falló otro paso de aquí, o si una
// organización se suspendía y fallaba a mitad de sus miembros.
//
// No abre ningún acceso por sí misma: Rooms aplica una activación solo si Sytue
// ID dice en vivo que la cuenta sigue activa y en esa organización (su prueba
// con /internal/people/orgs), y una revocación posterior lleva versión mayor y
// gana. Solo se encola si aquí sigue vigente lo que se revocó, para no dejar en
// el outbox activaciones que Rooms rechazaría siempre. Cada una va en su propia
// transacción, después de soltar la que falló: dentro, con el pool al límite,
// pedir otra conexión sería un bloqueo; y por separado, una que no se puede
// compensar no impide las demás. Si alguna no se puede encolar, queda el
// registro y el camino de siempre (que administración reactive la cuenta).
func (s *Store) compensarRevocaciones(ctx context.Context, mandadas []revocacionMandada) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	var fallidas int
	var ultimo error
	for _, r := range mandadas {
		if err := s.InTx(ctx, func(q pg.Querier) error { return s.compensarRevocacion(ctx, q, r) }); err != nil {
			fallidas++
			ultimo = err
		}
	}
	if ultimo != nil {
		log.From(ctx).ErrorContext(ctx, "matrix: no se pudo compensar una revocación sin confirmar; la cuenta necesita que administración la reactive",
			"sin_compensar", fallidas, "revocaciones", len(mandadas), "error", ultimo)
	}
}

// compensarRevocacion toma el cerrojo que tomó la revocación ANTES de mirar si
// lo revocado sigue vigente y de pedir versión.
//
// Sin él, otra revocación que esperaba ese cerrojo (un segundo clic, un
// reintento de SCIM) lo coge en cuanto la fallida deshace, pide su versión y
// llama a Rooms. Esta lectura no la espera y ve la cuenta activa, porque la
// otra aún no ha confirmado; pide una versión mayor y encola. Rooms comprueba en
// vivo, ve lo mismo, aplica la activación y deja sin efecto la revocación, que
// confirma después: suspendida aquí y activa en Matrix, sin ningún evento
// posterior que lo corrija. Con el cerrojo, o la compensación va antes y la
// revocación gana con su versión mayor, o espera a que confirme y ya no encola.
// Es la regla de toda activación de aquí: pedir versión con el cerrojo tomado
// (lockExternalOrgs).
func (s *Store) compensarRevocacion(ctx context.Context, q pg.Querier, r revocacionMandada) error {
	var vigente bool
	var err error
	if r.orgID == "" {
		// El de suspendExternalAccount.
		err = q.QueryRow(ctx, `SELECT status='active' FROM users WHERE id=$1 FOR UPDATE`, r.Subject).Scan(&vigente)
	} else {
		// Los de removeExternalOrgAccess y suspendExternalOrg, en su orden.
		if err := s.lockExternalOrgs(ctx, q, r.orgID); err != nil {
			return err
		}
		err = q.QueryRow(ctx, `SELECT o.status='active' AND u.status='active' FROM memberships m
			JOIN organizations o ON o.id=m.org_id JOIN users u ON u.id=m.user_id
			WHERE m.org_id=$1 AND m.user_id=$2 AND o.slug=$3
			FOR UPDATE OF m`, r.orgID, r.Subject, r.Tenant).Scan(&vigente)
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil
	case err != nil:
		return err
	case !vigente:
		return nil
	}
	return encolarActivacion(ctx, q, MatrixAccessChange{Subject: r.Subject, Tenant: r.Tenant, Status: "active"})
}

// encolarActivacion publica en el outbox una activación con la siguiente versión.
func encolarActivacion(ctx context.Context, q pg.Querier, change MatrixAccessChange) error {
	if err := q.QueryRow(ctx, `SELECT nextval('matrix_access_version_seq')`).Scan(&change.Version); err != nil {
		return err
	}
	ev, err := events.NewEvent(MatrixAccessChannel, MatrixAccessActive, change.Tenant, change)
	if err != nil {
		return err
	}
	return events.Publish(ctx, q, ev)
}

// Activations are delivered by the shared outbox only after commit. Matrix
// also checks ID live and rejects a stale version after a later revocation.
func (s *Store) queueExternalActivation(ctx context.Context, q pg.Querier, subject, orgID string) error {
	if s.externalAccess.Apply == nil {
		return nil
	}
	change := MatrixAccessChange{Subject: subject, Status: "active"}
	if orgID != "" {
		err := q.QueryRow(ctx, `SELECT o.slug FROM memberships m
			JOIN organizations o ON o.id=m.org_id JOIN users u ON u.id=m.user_id
			WHERE m.user_id=$1 AND m.org_id=$2 AND o.status='active' AND u.status='active'`,
			subject, orgID).Scan(&change.Tenant)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return encolarActivacion(ctx, q, change)
}

// lockExternalOrgs toma el cerrojo consultivo de varias organizaciones, en orden
// estable para que dos transacciones con las mismas no se esperen en cruz.
//
// Serializa lo que cambia el acceso a Matrix dentro de una organización: sus
// revocaciones (removeExternalOrgAccess, suspendExternalOrg), la compensación de
// estas y quien encola activaciones de sus miembros sin otro cerrojo que las
// ordene, como la fusión con el destino. Toda activación pide versión con el
// cerrojo de lo que activa: sin él, una revocación que ya está en Rooms y no ha
// confirmado queda por debajo. La activación lee la membresía que la revocación
// aún no ha borrado, Rooms ve lo mismo al comprobar en vivo y la aplica, y la
// revocación confirma después: fuera en Sytue ID y dentro en Matrix. Con el
// cerrojo, espera a que confirme.
func (s *Store) lockExternalOrgs(ctx context.Context, q pg.Querier, orgIDs ...string) error {
	if s.externalAccess.Apply == nil {
		return nil
	}
	ids := slices.Clone(orgIDs)
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) queueExternalOrgActivation(ctx context.Context, q pg.Querier, orgID string) error {
	if s.externalAccess.Apply == nil {
		return nil
	}
	rows, err := q.Query(ctx, `SELECT user_id FROM memberships WHERE org_id=$1`, orgID)
	if err != nil {
		return err
	}
	var subjects []string
	for rows.Next() {
		var subject string
		if err := rows.Scan(&subject); err != nil {
			rows.Close()
			return err
		}
		subjects = append(subjects, subject)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, subject := range subjects {
		if err := s.queueExternalActivation(ctx, q, subject, orgID); err != nil {
			return err
		}
	}
	return nil
}
