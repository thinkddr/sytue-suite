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

// MatrixAccessRevoked es una revocación que espera en el outbox a que Rooms la
// confirme. De la cuenta entera la usan solo las bajas que pide la persona
// (revocarCuentaSinEsperar) y, al anonimizar, la que borra en Rooms lo que
// custodia de ella (encolarBorradoMatrix). De una organización, solo eliminar
// desde la plataforma una que ya no estaba activa y cuya retirada se confirmó
// al dejar de estarlo (encolarRetiradaDeOrganizacion). Suspender, cerrar por
// administración o quitar de una organización no la usan nunca: siguen
// esperando a Rooms.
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
	// Sincrona dice que Sytue ID espera la respuesta para decidir: si Rooms no la
	// confirma, aquí no cambia nada y se compensa (compensarRevocaciones). Con
	// eso Rooms puede deshacer la revocación que marcó si Synapse falla, en vez
	// de dejar la cuenta sin Rooms hasta que llegue la compensación. La ponen
	// quienes llaman a applyExternalRevocation, y la de la cuenta entera solo si
	// está activa (suspendExternalAccount).
	//
	// No va en el cuerpo (json:"-"), sino en la cabecera httpx.CabeceraOrdenSincrona:
	// un Rooms anterior rechaza los campos que no conoce, y así el outbox no la
	// guarda nunca y ninguna orden que sale de él, ya decidida, la lleva.
	Sincrona bool `json:"-"`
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
//
// Qué se manda y cómo lo decide revocacionDeCuenta con el estado que tenía la
// cuenta, leído con la fila bloqueada: nada para una cuenta ya borrada, y la
// orden síncrona (MatrixAccessChange.Sincrona) solo para una activa.
func (s *Store) suspendExternalAccount(ctx context.Context, q pg.Querier, subject string, status domain.Status) error {
	return s.revocarCuenta(ctx, q, subject, status, false)
}

// revocarCuentaSiDejaDeEstarActiva es suspendExternalAccount para UpdateUser:
// solo llama a Rooms si la cuenta deja de estar activa con este cambio.
//
// UpdateUser reescribe la ficha entera y SCIM le manda siempre el estado, cambie
// o no: un PATCH de atributos de una cuenta suspendida (el puesto, el
// departamento) llega con `suspended`. Con el estado que queda como única
// pregunta, volvía a revocar la cuenta en Rooms y, con Rooms caído, el PATCH
// fallaba con 503 por un cambio de puesto. Esa revocación ya se mandó al
// suspenderla, y mientras siga suspendida no sale ninguna activación para ella
// (queueExternalActivation solo se llama al quedar activa). Es la misma
// decisión que los ajustes de la organización (revocaAlCambiarDeEstado); Rooms
// no recibe de Sytue ID nada más de la ficha que el estado
// (MatrixAccessChange), así que es lo único que hay que mirar.
func (s *Store) revocarCuentaSiDejaDeEstarActiva(ctx context.Context, q pg.Querier, subject string, status domain.Status) error {
	return s.revocarCuenta(ctx, q, subject, status, true)
}

// revocarCuenta toma la fila de users, lee el estado que tenía la cuenta y manda
// a Rooms lo que decida revocacionDeCuenta. Sin guardián, o hacia `active`, no
// hay nada que revocar ni que bloquear.
func (s *Store) revocarCuenta(ctx context.Context, q pg.Querier, subject string, status domain.Status, soloAlCambiar bool) error {
	if status == domain.StatusActive || s.externalAccess.Apply == nil {
		return nil
	}
	var antes domain.Status
	err := q.QueryRow(ctx, `SELECT status FROM users WHERE id=$1 FOR UPDATE`, subject).Scan(&antes)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return errf("suspendExternalAccount.lock", err)
	}
	manda, sincrona := revocacionDeCuenta(antes, status, soloAlCambiar)
	if !manda {
		return nil
	}
	return s.applyExternalRevocation(ctx, q, revocacionMandada{
		MatrixAccessChange: MatrixAccessChange{Subject: subject, Status: "suspended", Sincrona: sincrona},
	})
}

// revocacionDeCuenta decide si la revocación de la cuenta entera sale hacia
// Rooms al pasar de `antes` a `nuevo`, y si va como orden síncrona.
//
// Una cuenta ya borrada no manda nada. Lo que decide Rooms sobre ella ya está
// pedido: la revocación de su baja, confirmada al cerrarla o esperando en el
// outbox (revocarCuentaSinEsperar), y el «deleted» que encola la purga
// (encolarBorradoMatrix), el único con el que Rooms borra las claves custodiadas.
// Mandar otra encima solo estorbaba: una suspensión desde la plataforma sobre
// una cuenta purgada, con versión mayor que su «deleted» aún en el outbox, lo
// dejaba viejo, Rooms lo descartaba y las claves no se borraban nunca; y la
// revocación de una baja propia, aún sin entregar, se daba por absorbida por la
// nueva, que si después fallaba dejaba Synapse sin bloquear hasta la purga. Una
// cuenta que todavía no está borrada (DeleteUser o CloseUser sobre una activa o
// suspendida) sí la manda: lo que se mira es el estado de ANTES.
//
// Con soloAlCambiar (revocarCuentaSiDejaDeEstarActiva), solo al dejar de estar
// activa (revocaAlCambiarDeEstado).
//
// Síncrona solo si estaba activa, que es lo mismo que mira compensarRevocacion
// para compensarla. Si ya no lo estaba, Sytue ID no compensará un fallo, y si
// Rooms deshiciera la marca de esta al fallar perdería con ella la de cualquier
// revocación anterior que diera por entregada mientras tanto. Sin la marca de
// síncrona, un fallo deja la revocación puesta, como antes.
func revocacionDeCuenta(antes, nuevo domain.Status, soloAlCambiar bool) (manda, sincrona bool) {
	switch {
	case nuevo == domain.StatusActive, antes == domain.StatusDeleted:
		return false, false
	case soloAlCambiar && !revocaAlCambiarDeEstado(antes, nuevo):
		return false, false
	}
	return true, antes == domain.StatusActive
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
	// Síncrona siempre: si Synapse no la aplica, Rooms deshace su marca (desde
	// Rooms 0089) y aquí se compensa. La única que va por el outbox es la de
	// eliminar una organización cuya retirada ya se confirmó
	// (encolarRetiradaDeOrganizacion), que no pasa por aquí.
	return s.applyExternalRevocation(ctx, q, revocacionMandada{
		MatrixAccessChange: MatrixAccessChange{Subject: subject, Tenant: slug, Status: "removed", Sincrona: true}, orgID: orgID,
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
	slug, subjects, err := miembrosParaRetirar(ctx, q, orgID, "suspendExternalOrg")
	if err != nil {
		return err
	}
	for _, subject := range subjects {
		if err := s.applyExternalRevocation(ctx, q, revocacionMandada{
			MatrixAccessChange: MatrixAccessChange{Subject: subject, Tenant: slug, Status: "removed", Sincrona: true}, orgID: orgID,
		}); err != nil {
			return err
		}
	}
	return nil
}

// encolarRetiradaDeOrganizacion deja en el outbox la retirada de Rooms de cada
// miembro de la organización, con versión nueva, en vez de esperarla: la usa
// eliminar desde la plataforma una organización cuya retirada ya se confirmó al
// dejar de estar activa (retiradaDeOrganizacion). El repartidor la entrega por
// tenant-access y la reintenta sin límite; Rooms ordena por versión, así que
// repetir lo ya aplicado no cambia nada.
//
// Quien llama tiene el cerrojo consultivo de la organización (lockExternalOrgs):
// las versiones se piden con él, como toda orden de Matrix de una organización, y
// una reactivación posterior sale con versión mayor y gana. No se anota para la
// compensación: no sale nada antes de confirmar, y si la transacción se deshace
// las filas del outbox se van con ella.
func (s *Store) encolarRetiradaDeOrganizacion(ctx context.Context, q pg.Querier, orgID string) error {
	slug, subjects, err := miembrosParaRetirar(ctx, q, orgID, "encolarRetiradaDeOrganizacion")
	if err != nil {
		return err
	}
	for _, subject := range subjects {
		if err := encolarRevocacionNueva(ctx, q, MatrixAccessChange{Subject: subject, Tenant: slug, Status: "removed"}); err != nil {
			return errf("encolarRetiradaDeOrganizacion", err)
		}
	}
	return nil
}

// miembrosParaRetirar toma la fila de la organización y lee su slug y quiénes son
// sus miembros: a quién hay que retirar de Rooms. Ninguno si no existe.
func miembrosParaRetirar(ctx context.Context, q pg.Querier, orgID, op string) (string, []string, error) {
	var slug string
	err := q.QueryRow(ctx, `SELECT slug FROM organizations WHERE id=$1 FOR UPDATE`, orgID).Scan(&slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, errf(op+".lock", err)
	}
	rows, err := q.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE org_id=$1`, orgID)
	if err != nil {
		return "", nil, errf(op+".members", err)
	}
	subjects, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", nil, errf(op+".members", err)
	}
	return slug, subjects, nil
}

// applyExternalRevocation pide versión y manda la revocación a Rooms. Quien
// llama ya tiene el cerrojo que la serializa: la fila de users para la cuenta
// entera, o el consultivo de la organización para una de sus membresías.
//
// Los tres que la usan (suspendExternalAccount, removeExternalOrgAccess y
// suspendExternalOrg) devuelven el error de Rooms, su transacción se deshace y
// compensarRevocaciones encola la activación si lo revocado sigue vigente. Cada
// uno dice si la orden va como síncrona (MatrixAccessChange.Sincrona). No la usa
// revocarCuentaSinEsperar, que ante un fallo deja la misma revocación en el
// outbox y sigue con la baja: esa ya está decidida.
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
// pidió quien la manda, con el cerrojo de la fila, y no se vuelve a pedir. La de
// una organización lleva su slug como tenant del evento, como las activaciones.
func encolarRevocacion(ctx context.Context, q pg.Querier, change MatrixAccessChange) error {
	ev, err := events.NewEvent(MatrixAccessChannel, MatrixAccessRevoked, change.Tenant, change)
	if err != nil {
		return err
	}
	return events.Publish(ctx, q, ev)
}

// encolarBorradoMatrix pide a Rooms, al anonimizar la ficha, que borre lo que
// custodia de la persona: su clave de recuperación de Matrix y sus envoltorios
// (matrix_recovery_keys y matrix_recovery_wrappers). Rooms solo los borra con el
// estado «deleted», y solo cuando Synapse confirma la retirada (store.confirmarCuentaTx
// de services/rooms, desde R2): hasta ahora Sytue ID solo mandaba «suspended» y las de
// quien se iba se quedaban para siempre.
//
// Va por el outbox y con versión nueva, pedida con el cerrojo de la fila (el
// UPDATE de PurgarCuentaPropia), porque llega después de la revocación que la
// purga esperó: con versión mayor, Rooms la aplica encima. Synapse no cambia:
// «deleted» bloquea la cuenta igual que «suspended», sin desactivarla. Quien la
// llama ya ha visto que hay outbox (hayOutboxMatrix).
func (s *Store) encolarBorradoMatrix(ctx context.Context, q pg.Querier, subject string) error {
	return encolarRevocacionNueva(ctx, q, MatrixAccessChange{Subject: subject, Status: "deleted"})
}

// encolarRevocacionNueva pide la siguiente versión y deja la revocación en el
// outbox. Quien llama tiene el cerrojo que la serializa: la fila de users para
// la cuenta entera, el consultivo de la organización para sus miembros.
func encolarRevocacionNueva(ctx context.Context, q pg.Querier, change MatrixAccessChange) error {
	if err := q.QueryRow(ctx, `SELECT nextval('matrix_access_version_seq')`).Scan(&change.Version); err != nil {
		return err
	}
	return encolarRevocacion(ctx, q, change)
}

// ErrSinOutboxMatrix dice que esta instalación no entrega a Rooms por el outbox:
// no existe events_outbox, que cmd/id/main.go crea en cuanto Rooms se configura.
// Rooms nunca ha custodiado nada de sus cuentas y no hay nada que pedirle.
var ErrSinOutboxMatrix = errors.New("esta instalación no entrega a Rooms: no existe events_outbox")

// borradoMatrixEncoladoSQL es la condición «la cuenta de esta fila de users ya
// tiene en el outbox la petición de borrado en Rooms» (encolarBorradoMatrix),
// entregada o no. Como revocacionesSinConfirmarSQL, solo se puede usar si hay
// outbox.
const borradoMatrixEncoladoSQL = `EXISTS (SELECT 1 FROM events_outbox e
	WHERE e.type = '` + MatrixAccessRevoked + `' AND e.payload->>'status' = 'deleted'
	  AND e.payload->>'subject' = users.id::text)`

// EncolarBorradoMatrixDePurgadas pide a Rooms que borre lo que custodia de las
// cuentas que se anonimizaron antes de que la purga lo pidiera (encolarBorradoMatrix,
// D1 del 2026-12-07): su clave de recuperación de Matrix y sus envoltorios
// (matrix_recovery_keys y matrix_recovery_wrappers). Hasta entonces la purga solo
// mandaba «suspended», y Rooms solo los borra con «deleted»: los de quien se fue
// antes seguían allí para siempre.
//
// Es un trabajo de una vez (`id matrix-delete-purged`), idempotente y seguro de
// repetir: encola, para cada cuenta borrada y purgada que no tenga ya su borrado
// en el outbox, un id.matrix.access.revoked con estado «deleted» y versión nueva,
// pedida con el cerrojo de la fila como en la purga. Cada cuenta va en su propia
// transacción, y la comprobación se repite con el cerrojo tomado: dos ejecuciones
// a la vez no encolan dos veces la misma. Si el outbox ya entregó y podó la de
// alguien (CleanupExpired borra lo entregado a la semana), repetirlo la vuelve a
// mandar; Rooms la aplica encima con versión mayor y no borra nada nuevo.
//
// Sin outbox (hayOutboxMatrix) devuelve ErrSinOutboxMatrix y no hace nada. Con el
// outbox y sin guardián —Rooms quitado un rato—, encola igual: sale cuando vuelva,
// como lo que encola la purga en ese hueco. Devuelve cuántas encoló, también si
// falla a mitad.
func (s *Store) EncolarBorradoMatrixDePurgadas(ctx context.Context, lote int) (int, error) {
	hay, err := s.hayOutboxMatrix(ctx, s.DB())
	if err != nil {
		return 0, errf("EncolarBorradoMatrixDePurgadas.outbox", err)
	}
	if !hay {
		return 0, ErrSinOutboxMatrix
	}
	if lote <= 0 {
		lote = 500
	}
	// Por orden de id y con cursor: una cuenta que no se pudo encolar no hace que
	// la siguiente vuelta la vuelva a leer sin fin.
	const candidatas = `SELECT id::text FROM users
		WHERE status = 'deleted' AND purged_at IS NOT NULL AND id > $1::uuid
		  AND NOT ` + borradoMatrixEncoladoSQL + `
		ORDER BY id LIMIT $2`
	encoladas, desde := 0, "00000000-0000-0000-0000-000000000000"
	for {
		rows, err := s.DB().Query(ctx, candidatas, desde, lote)
		if err != nil {
			return encoladas, errf("EncolarBorradoMatrixDePurgadas", err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return encoladas, errf("EncolarBorradoMatrixDePurgadas.scan", err)
		}
		for _, id := range ids {
			encolada, err := s.encolarBorradoMatrixSiFalta(ctx, id)
			if err != nil {
				return encoladas, err
			}
			if encolada {
				encoladas++
			}
		}
		if len(ids) < lote {
			return encoladas, nil
		}
		desde = ids[len(ids)-1]
	}
}

// encolarBorradoMatrixSiFalta encola el borrado en Rooms de una cuenta purgada si
// no lo tiene ya, con el cerrojo de su fila tomado antes de mirarlo.
func (s *Store) encolarBorradoMatrixSiFalta(ctx context.Context, userID string) (bool, error) {
	var encolada bool
	err := s.InTx(ctx, func(q pg.Querier) error {
		var id string
		err := q.QueryRow(ctx, `SELECT id FROM users
			WHERE id = $1 AND status = 'deleted' AND purged_at IS NOT NULL
			FOR UPDATE`, userID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// En otra sentencia, después del cerrojo: la de arriba se evalúa con la
		// foto de antes de esperarlo, y no vería lo que encoló quien lo tenía.
		var falta bool
		if err := q.QueryRow(ctx, `SELECT NOT `+borradoMatrixEncoladoSQL+` FROM users WHERE id = $1`, userID).Scan(&falta); err != nil || !falta {
			return err
		}
		encolada = true
		return s.encolarBorradoMatrix(ctx, q, userID)
	})
	if err != nil {
		return false, errf("EncolarBorradoMatrixDePurgadas.encolar", err)
	}
	return encolada, nil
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
// sale con la purga y no corta ningún acceso. Tampoco la retirada de una
// organización (con tenant, encolarRetiradaDeOrganizacion): la baja espera la de
// su cuenta, que la corta en todas. Esas dos no las espera nadie, y las vigila
// RetiradasSinConfirmar. El índice parcial del outbox
// (events_outbox_unprocessed_idx) la deja en las filas sin procesar.
//
// Solo se puede usar si hay outbox (hayOutboxMatrix): una consulta que nombre
// events_outbox no se llega a planificar sin la tabla. Por eso va en una
// constante y no en la consulta de siempre.
const revocacionesSinConfirmarSQL = `events_outbox e
	WHERE e.processed_at IS NULL AND e.type = '` + MatrixAccessRevoked + `'
	  AND e.payload->>'status' <> 'deleted' AND e.payload->>'tenant' IS NULL`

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

// RetiradaSinConfirmar es un grupo de retiradas de Rooms que siguen en el outbox
// sin que ninguna purga las espere: las de una organización (un evento por
// persona), o el borrado de lo que Rooms custodia de las cuentas purgadas (un
// evento por cuenta), todas juntas.
type RetiradaSinConfirmar struct {
	// Organizacion es el slug con el que se encoló (el tenant de cada evento).
	// Vacío es el borrado de las cuentas purgadas: no va por organización.
	Organizacion string
	// EstadoOrganizacion es el estado que tiene HOY la organización de ese slug
	// (organizations.status). Eliminar se deshace reactivándola, y entonces la
	// retirada ya no es de una organización eliminada. Vacío si ninguna se llama
	// así o si es el borrado de las cuentas purgadas.
	EstadoOrganizacion string
	// Personas es cuántas personas distintas tienen alguna sin confirmar: no
	// cuántas filas, que son más si la organización se eliminó dos veces.
	Personas int
	// Desde es cuándo se encoló la más antigua.
	Desde time.Time
	// Intentos es el mayor número de entregas intentadas de cualquiera de ellas.
	Intentos int
	// UltimoError es el last_error de la más antigua que tiene uno: lo que
	// contestó Rooms, o por qué no se le pudo preguntar.
	UltimoError string
	// LaMasAntigua es la persona (subject) de la más antigua: por dónde empezar a
	// buscar en el outbox.
	LaMasAntigua string
}

// RetiradasSinConfirmar devuelve las retiradas de Rooms encoladas antes de
// `encoladasAntes` que siguen sin confirmar y que ninguna purga espera: la
// retirada de una organización eliminada (con tenant,
// encolarRetiradaDeOrganizacion) y el «deleted» de la cuenta entera que encolan
// la purga e `id matrix-delete-purged` (encolarBorradoMatrix), las dos que
// revocacionesSinConfirmarSQL deja fuera. Una por organización y una más, con
// Organizacion vacía, para el borrado de todas las cuentas purgadas. Ninguna si
// no hay outbox (hayOutboxMatrix): sin la tabla, la consulta no se llega a
// planificar.
//
// Existe porque la revocación de la cuenta entera la vigila la purga que la
// espera (RevocacionMatrixPendiente), pero estas, si Rooms las rechazara siempre,
// solo se veían consultando el outbox. Van agrupadas porque eliminar una
// organización encola una fila por persona y `id matrix-delete-purged` una por
// cuenta purgada: lo que hay que mirar es una organización o un borrado que no
// avanza, no cientos de filas iguales. El índice parcial del outbox
// (events_outbox_unprocessed_idx) la deja en las filas sin procesar. La
// organización se busca por su slug, que es UNIQUE y no se libera al eliminarla;
// si después se renombró, ninguna se llama así y su estado queda vacío.
func (s *Store) RetiradasSinConfirmar(ctx context.Context, encoladasAntes time.Time) ([]RetiradaSinConfirmar, error) {
	hay, err := s.hayOutboxMatrix(ctx, s.DB())
	if err != nil || !hay {
		return nil, errf("RetiradasSinConfirmar.outbox", err)
	}
	rows, err := s.DB().Query(ctx, `SELECT coalesce(e.payload->>'tenant', ''), coalesce(o.status, ''),
			count(DISTINCT e.payload->>'subject'), min(e.created_at), max(e.attempts),
			coalesce((array_agg(e.last_error ORDER BY e.created_at) FILTER (WHERE e.last_error IS NOT NULL))[1], ''),
			(array_agg(e.payload->>'subject' ORDER BY e.created_at))[1]
		FROM events_outbox e LEFT JOIN organizations o ON o.slug = e.payload->>'tenant'
		WHERE e.processed_at IS NULL AND e.type = '`+MatrixAccessRevoked+`'
		  AND (e.payload->>'tenant' IS NOT NULL OR e.payload->>'status' = 'deleted')
		  AND e.created_at < $1
		GROUP BY 1, 2 ORDER BY 4, 1`, encoladasAntes)
	if err != nil {
		return nil, errf("RetiradasSinConfirmar", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (RetiradaSinConfirmar, error) {
		var r RetiradaSinConfirmar
		err := row.Scan(&r.Organizacion, &r.EstadoOrganizacion, &r.Personas, &r.Desde, &r.Intentos, &r.UltimoError, &r.LaMasAntigua)
		return r, err
	})
	return out, errf("RetiradasSinConfirmar.scan", err)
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
