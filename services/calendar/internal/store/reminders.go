// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/calendar/internal/alarm"
	"git.sytue.eu/sytue/one/services/calendar/internal/domain"
)

// # Las series
//
// Un evento suelto arma de una vez todos sus avisos futuros. Una serie arma solo el
// SIGUIENTE —el primer instante en que vuelve a avisar, sea de la repetición que sea— y,
// al dispararse, el que le sigue (rearmarSeries): materializar «todos» no tiene fin. Lo
// que se quede sin siguiente (una serie de antes de esto, un proceso que muere a medias)
// lo recoge RepasarSeries.

// # Los calendarios compartidos
//
// Un recordatorio es UNA fila, la del dueño, y avisa a todos los que ven el calendario
// (ADR 0039). Lo que cada persona hace con el suyo no toca el de las demás: descartarlo o
// posponerlo se apunta en su COPIA (copia_de), que cuelga del permiso por el que lo ve
// (share_id) y se va con él al dejar de compartir. Un evento marcado como privado o
// confidencial solo avisa a su dueño.

// margenAtrasado es cuánto se da por bueno un aviso que llega tarde: al volver de una
// caída se recupera lo de la última hora; un «empieza en 15 minutos» de ayer no.
const margenAtrasado = time.Hour

// recordatorioNuevo es una fila por insertar en calendar_reminders.
type recordatorioNuevo struct {
	tenant, ownerSub              string
	calendarID, objectID, eventID uuid.UUID
	uid, summary, action          string
	dtstart, triggerAt            time.Time
}

// replaceReminders reemplaza los recordatorios del objeto del evento por los que
// derivan de sus VALARM cuyo disparo aún es futuro. Se ejecuta DENTRO de la tx de
// escritura del evento (create/update), tras insertar la fila maestra. Best-effort:
// un VALARM ilegible se ignora (no debe impedir guardar el evento).
func replaceReminders(ctx context.Context, tx pgx.Tx, tenant, ownerSub string, ev domain.Event, icalData string, now time.Time) error {
	if err := deleteRemindersForObject(ctx, tx, tenant, ev.ObjectID); err != nil {
		return err
	}
	if ev.Status == domain.StatusCancelled {
		return nil // evento cancelado: sin avisos
	}
	fila := recordatorioNuevo{
		tenant: tenant, ownerSub: ownerSub, calendarID: ev.CalendarID, objectID: ev.ObjectID, eventID: ev.ID, uid: ev.UID,
	}
	var filas []recordatorioNuevo
	if ev.IsRecurring() {
		filas = siguientesDe(fila, icalData, now)
	} else {
		triggers, err := alarm.Triggers(icalData, ev.DTStart, ev.DTEnd)
		if err != nil {
			return nil //nolint:nilerr // iCal ilegible para VALARM no bloquea la escritura del evento
		}
		for _, tr := range triggers {
			if tr.At.After(now) { // lo que ya pasó no se vuelve a avisar
				fila.summary, fila.dtstart, fila.triggerAt, fila.action = ev.Summary, ev.DTStart, tr.At, tr.Action
				filas = append(filas, fila)
			}
		}
	}
	return insertarRecordatorios(ctx, tx, filas)
}

// siguientesDe son las filas del próximo instante en que avisa una serie, a partir de
// `despues`. Un recurso ilegible no arma ninguna.
func siguientesDe(fila recordatorioNuevo, icalData string, despues time.Time) []recordatorioNuevo {
	avisos, err := alarm.Proximos(icalData, despues)
	if err != nil {
		return nil
	}
	var filas []recordatorioNuevo
	for _, a := range avisos {
		fila.summary, fila.dtstart, fila.triggerAt, fila.action = a.Ocurrencia.Summary, a.Ocurrencia.DTStart, a.Cuando, a.Accion
		filas = append(filas, fila)
	}
	return filas
}

// insertarRecordatorios encola las filas de una vez y sin repetir ninguna: el mismo
// disparo de la misma ocurrencia, haya sonado ya o no, no se arma dos veces.
func insertarRecordatorios(ctx context.Context, tx pgx.Tx, filas []recordatorioNuevo) error {
	if len(filas) == 0 {
		return nil
	}
	n := len(filas)
	tenants, owners, uids := make([]string, n), make([]string, n), make([]string, n)
	summaries, actions := make([]string, n), make([]string, n)
	calendars, objects, events := make([]uuid.UUID, n), make([]uuid.UUID, n), make([]uuid.UUID, n)
	starts, triggers := make([]time.Time, n), make([]time.Time, n)
	for i, f := range filas {
		tenants[i], owners[i], uids[i], summaries[i] = f.tenant, f.ownerSub, f.uid, f.summary
		actions[i] = cmp.Or(f.action, "DISPLAY")
		calendars[i], objects[i], events[i] = f.calendarID, f.objectID, f.eventID
		starts[i], triggers[i] = f.dtstart.UTC(), f.triggerAt.UTC()
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO calendar_reminders
		   (tenant, owner_sub, calendar_id, object_id, event_id, uid, summary, dtstart, trigger_at, action)
		 SELECT DISTINCT ON (x.object_id, x.dtstart, x.trigger_at) x.*
		   FROM unnest($1::text[],$2::text[],$3::uuid[],$4::uuid[],$5::uuid[],$6::text[],$7::text[],
		               $8::timestamptz[],$9::timestamptz[],$10::text[])
		     AS x(tenant, owner_sub, calendar_id, object_id, event_id, uid, summary, dtstart, trigger_at, action)
		  WHERE NOT EXISTS (SELECT 1 FROM calendar_reminders r
		                     WHERE r.tenant=x.tenant AND r.object_id=x.object_id AND r.copia_de IS NULL
		                       AND r.dtstart=x.dtstart AND r.trigger_at=x.trigger_at)
		  ORDER BY x.object_id, x.dtstart, x.trigger_at, x.action`,
		tenants, owners, calendars, objects, events, uids, summaries, starts, triggers, actions); err != nil {
		return fmt.Errorf("store: insertar recordatorios: %w", err)
	}
	return nil
}

// cerrojoDeRecordatorios es la clave del cerrojo de los avisos de un objeto, tomado
// mientras dure la transacción. Guardar el evento lo espera; rearmar la serie no: si está
// cogido, quien lo tiene está recalculando los avisos y los suyos son los buenos. Sin él,
// el siguiente de una serie calculado con el evento VIEJO sobreviviría a la edición.
const cerrojoDeRecordatorios = `hashtextextended('calendar:recordatorios:'||%s::text, 0)`

// deleteRemindersForObject borra los recordatorios de un objeto. El borrado de
// eventos es SOFT (deleted_at), que no dispara el ON DELETE CASCADE de la FK, así
// que hay que retirar sus avisos pendientes explícitamente.
func deleteRemindersForObject(ctx context.Context, tx pgx.Tx, tenant string, objectID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(`+fmt.Sprintf(cerrojoDeRecordatorios, "$1")+`)`, objectID.String()); err != nil {
		return fmt.Errorf("store: cerrojo de recordatorios: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM calendar_reminders WHERE tenant=$1 AND object_id=$2`, tenant, objectID); err != nil {
		return fmt.Errorf("store: borrar recordatorios: %w", err)
	}
	return nil
}

// rearmarSeries arma el siguiente aviso de cada serie de `desde` (objeto → instante a
// partir del que buscarlo). Lo que no es una serie, está borrado o cancelado, o se está
// editando en este momento, no hace nada. En modo mantenimiento: las políticas de
// lectura de calendars, events y calendar_objects son las de la migración 0016.
func rearmarSeries(ctx context.Context, tx pgx.Tx, desde map[uuid.UUID]time.Time) error {
	ids := make([]uuid.UUID, 0, len(desde))
	for id := range desde {
		ids = append(ids, id)
	}
	rows, err := tx.Query(ctx,
		`SELECT id FROM unnest($1::uuid[]) AS id WHERE pg_try_advisory_xact_lock(`+fmt.Sprintf(cerrojoDeRecordatorios, "id")+`)`, ids)
	if err != nil {
		return fmt.Errorf("store: cerrojo de recordatorios: %w", err)
	}
	if ids, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
		return err
	}
	// En otra sentencia, con el cerrojo ya cogido: ve lo último confirmado.
	rows, err = tx.Query(ctx,
		`SELECT o.id, o.tenant, o.calendar_id, c.owner_sub, e.id, o.uid, o.data
		   FROM calendar_objects o
		   JOIN calendars c ON c.tenant=o.tenant AND c.id=o.calendar_id AND c.deleted_at IS NULL
		   JOIN events e ON e.tenant=o.tenant AND e.object_id=o.id AND e.recurrence_id IS NULL AND e.deleted_at IS NULL
		  WHERE o.id=ANY($1) AND o.deleted_at IS NULL AND e.status<>'CANCELLED'
		    AND (e.rrule<>'' OR cardinality(e.rdate)>0)`, ids)
	if err != nil {
		return fmt.Errorf("store: leer series por rearmar: %w", err)
	}
	defer rows.Close()
	var filas []recordatorioNuevo
	for rows.Next() {
		var f recordatorioNuevo
		var data string
		if err := rows.Scan(&f.objectID, &f.tenant, &f.calendarID, &f.ownerSub, &f.eventID, &f.uid, &data); err != nil {
			return err
		}
		filas = append(filas, siguientesDe(f, data, desde[f.objectID])...)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return insertarRecordatorios(ctx, tx, filas)
}

// paginaDeRepaso es cuántas series repasa cada transacción de RepasarSeries.
const paginaDeRepaso = 200

// guardaDisparados es cuánto se conserva un recordatorio que ya sonó: la campana enseña
// los de un día (dueLookback). Una serie diaria deja uno al día, y sin purga la tabla
// crecería para siempre.
const guardaDisparados = 30 * 24 * time.Hour

// RepasarSeries arma el siguiente aviso de las series que tendrían que avisar y no tienen
// ninguno pendiente —las que existían antes de que se rearmaran solas, o las que dejó a
// medias un proceso que murió— y purga lo que sonó hace más de guardaDisparados. Devuelve
// cuántas series ha mirado. Con varias réplicas la hace una: quien no coge el cerrojo se
// va. Las cuentas con el almacén congelado o privado no se tocan, ni lo suscrito ni las
// salas, que tampoco avisan al guardarse.
func (s *Store) RepasarSeries(ctx context.Context, now time.Time) (int, error) {
	total := 0
	for ultimo, seguir := uuid.Nil, true; seguir; {
		err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			seguir = false
			var mio bool
			if err := tx.QueryRow(ctx,
				`SELECT pg_try_advisory_xact_lock(hashtextextended('calendar:repaso-de-recordatorios', 0))`).Scan(&mio); err != nil || !mio {
				return err
			}
			if ultimo == uuid.Nil {
				if err := purgarDisparados(ctx, tx, now); err != nil {
					return err
				}
			}
			rows, err := tx.Query(ctx,
				`SELECT o.id
				   FROM events e
				   JOIN calendar_objects o ON o.tenant=e.tenant AND o.id=e.object_id AND o.deleted_at IS NULL
				   JOIN calendars c ON c.tenant=e.tenant AND c.id=e.calendar_id AND c.deleted_at IS NULL
				  WHERE o.id>$1 AND e.recurrence_id IS NULL AND e.deleted_at IS NULL AND e.status<>'CANCELLED'
				    AND (e.rrule<>'' OR cardinality(e.rdate)>0)
				    AND (e.recurrence_end IS NULL OR e.recurrence_end>$2)
				    AND o.data LIKE '%BEGIN:VALARM%'
				    AND NOT c.read_only
				    AND NOT EXISTS (SELECT 1 FROM calendar_resources x WHERE x.tenant=c.tenant AND x.calendar_id=c.id)
				    AND NOT EXISTS (SELECT 1 FROM calendar_reminders r
				                     WHERE r.tenant=o.tenant AND r.object_id=o.id AND r.fired_at IS NULL AND r.copia_de IS NULL)
				    AND NOT sytue_private_storage_frozen('calendar_private_storage_states'::regclass,c.tenant,c.owner_sub)
				  ORDER BY o.id
				  LIMIT $3`, ultimo, now.UTC(), paginaDeRepaso)
			if err != nil {
				return fmt.Errorf("store: leer series sin aviso: %w", err)
			}
			ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil || len(ids) == 0 {
				return err
			}
			desde := make(map[uuid.UUID]time.Time, len(ids))
			for _, id := range ids {
				desde[id] = now
			}
			if err := rearmarSeries(ctx, tx, desde); err != nil {
				return err
			}
			total += len(ids)
			ultimo, seguir = ids[len(ids)-1], len(ids) == paginaDeRepaso
			return nil
		})
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func purgarDisparados(ctx context.Context, tx pgx.Tx, now time.Time) error {
	if _, err := tx.Exec(ctx,
		`DELETE FROM calendar_reminders WHERE id IN (
		   SELECT id FROM calendar_reminders
		    WHERE fired_at<$1 AND NOT sytue_private_storage_frozen('calendar_private_storage_states'::regclass,tenant,owner_sub)
		    LIMIT 10000)`, now.UTC().Add(-guardaDisparados)); err != nil {
		return fmt.Errorf("store: purgar recordatorios disparados: %w", err)
	}
	return nil
}

// calendarOwnerSub resuelve el dueño (owner_sub, destinatario del aviso) de un
// calendario dentro de la tx.
func calendarOwnerSub(ctx context.Context, tx pgx.Tx, tenant string, calendarID uuid.UUID) (string, error) {
	var sub string
	err := tx.QueryRow(ctx,
		`SELECT owner_sub FROM calendars WHERE tenant=$1 AND id=$2`, tenant, calendarID).Scan(&sub)
	return sub, err
}

// DueReminder es un recordatorio pendiente listo para avisar.
type DueReminder struct {
	ID       uuid.UUID
	Tenant   string
	OwnerSub string
	ObjectID uuid.UUID
	EventID  uuid.UUID
	UID      string
	Summary  string
	// Location y AllDay son los del evento: con ellos el aviso dice dónde es, y un día
	// completo se pinta con su fecha y no con las 00:00 UTC pasadas a la hora local.
	Location string
	AllDay   bool
	// DTStart es el inicio de la repetición que avisa, no el de la serie.
	DTStart   time.Time
	TriggerAt time.Time
	Action    string
	// Descartado: su dueño lo quitó en la app antes de que saliera; a él no se le avisa.
	Descartado bool
	// Copia es lo que una persona apuntó de un aviso que ven varias: es solo suya.
	Copia bool
	// Para son a quiénes se entrega, por su sujeto o por hubnotify.PorCorreo. Solo lo
	// llena ClaimDueReminders.
	Para []string
}

// Persona es quien pregunta por sus recordatorios: su sujeto y el correo verificado de su
// sesión, que es por lo que se comparte un calendario (CalendarAccess).
type Persona struct{ Sub, Email string }

// dueReminderCols son las columnas de scanDueReminder, con calendar_reminders como `r` y
// su evento maestro como `e` (LEFT JOIN: si faltara, el aviso sale igual sin lugar).
const dueReminderCols = `r.id, r.tenant, r.owner_sub, r.object_id, r.event_id, r.uid, r.summary,
	coalesce(e.location,'') AS location, coalesce(e.all_day,false) AS all_day, r.dtstart, r.trigger_at, r.action,
	r.dismissed_at IS NOT NULL AS descartado, r.copia_de IS NOT NULL AS copia`

// compartidosConmigo son los calendarios que tiene compartidos la persona $2 (su sujeto) /
// $3 (su correo) en la organización $1: la misma regla que CalendarAccess.
const compartidosConmigo = `SELECT sh.calendar_id FROM calendar_shares sh
	WHERE sh.tenant=$1 AND ` + shareConmigo

const shareConmigo = `((sh.grantee_sub<>'' AND sh.grantee_sub=$2) OR (sh.grantee_email<>'' AND sh.grantee_email=$3))`

// Los recordatorios de esa persona van en dos mitades, cada una por su índice: los suyos
// —los de sus calendarios y sus copias— y los de los calendarios que tiene compartidos,
// menos los que ya tienen copia suya.
const (
	recordatoriosPropios = `SELECT ` + dueReminderCols + `
	  FROM calendar_reminders r
	  LEFT JOIN events e ON e.tenant=r.tenant AND e.id=r.event_id
	 WHERE r.tenant=$1 AND r.owner_sub=$2 AND r.dismissed_at IS NULL`
	recordatoriosCompartidos = `SELECT ` + dueReminderCols + `
	  FROM calendar_reminders r
	  JOIN events e ON e.tenant=r.tenant AND e.id=r.event_id AND e.classification='PUBLIC'
	 WHERE r.tenant=$1 AND r.copia_de IS NULL AND r.owner_sub<>$2
	   AND r.calendar_id IN (` + compartidosConmigo + `)
	   AND NOT EXISTS (SELECT 1 FROM calendar_reminders m WHERE m.tenant=r.tenant AND m.copia_de=r.id AND m.owner_sub=$2)`
)

func scanDueReminder(row pgx.CollectableRow) (DueReminder, error) {
	var r DueReminder
	err := row.Scan(&r.ID, &r.Tenant, &r.OwnerSub, &r.ObjectID, &r.EventID, &r.UID, &r.Summary,
		&r.Location, &r.AllDay, &r.DTStart, &r.TriggerAt, &r.Action, &r.Descartado, &r.Copia)
	return r, err
}

// dueLookback acota hacia atrás la ventana de recordatorios in-app: una ausencia
// larga no debe volcar un backlog ilimitado (el canal durable es el bus/email;
// el in-app muestra lo reciente). El keyset+limit ya acota cada respuesta.
const dueLookback = 24 * time.Hour

// ReminderCursor es el punto de continuación keyset de la cola in-app: la última
// (trigger_at, id) devuelta. Nil = primera página.
type ReminderCursor struct {
	TriggerAt time.Time
	ID        uuid.UUID
}

// vencidosEnPagina es la ventana, la página y el orden de cada mitad de ListDueReminders.
const vencidosEnPagina = `
	   AND r.trigger_at <= $4 AND r.trigger_at > $5
	   AND ($6::timestamptz IS NULL OR (r.trigger_at, r.id) < ($6::timestamptz, $7::uuid))
	 ORDER BY r.trigger_at DESC, r.id DESC
	 LIMIT $8`

// ListDueReminders devuelve los recordatorios VENCIDOS (trigger_at<=now) y no
// descartados de una persona —los suyos y los de los calendarios que tiene
// compartidos—, del más reciente al más antiguo, paginados por keyset (trigger_at, id)
// DESC. Aislado por tenant (RLS, InTenantTx). Una sola consulta indexada (sin N+1).
func (s *Store) ListDueReminders(ctx context.Context, quien Persona, now time.Time, before *ReminderCursor, limit int) ([]DueReminder, error) {
	t := tenancy.MustFrom(ctx)
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var beforeTS, beforeID any // NULL en la primera página
	if before != nil {
		beforeTS = before.TriggerAt.UTC()
		beforeID = before.ID
	}
	var out []DueReminder
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT * FROM ((`+recordatoriosPropios+vencidosEnPagina+`)
			   UNION ALL (`+recordatoriosCompartidos+vencidosEnPagina+`)) x
			  ORDER BY x.trigger_at DESC, x.id DESC
			  LIMIT $8`,
			t.Slug, quien.Sub, domain.NormalizeEmail(quien.Email), now.UTC(), now.UTC().Add(-dueLookback), beforeTS, beforeID, limit)
		if err != nil {
			return fmt.Errorf("store: leer recordatorios in-app: %w", err)
		}
		out, err = pgx.CollectRows(rows, scanDueReminder)
		return err
	})
	return out, err
}

// maxSeriesProximas acota cuántas series se expanden por petición de lo próximo.
const maxSeriesProximas = 500

// proximosEnOrden es la ventana y el orden de cada mitad de ListUpcomingReminders.
const proximosEnOrden = `
	   AND r.fired_at IS NULL AND r.trigger_at > $4 AND r.trigger_at <= $5
	 ORDER BY r.trigger_at, r.id
	 LIMIT $6`

// ListUpcomingReminders son los recordatorios de una persona —los suyos y los de los
// calendarios que tiene compartidos— que sonarán en (now, hasta], del más cercano al más
// lejano: lo que el dispositivo deja programado en el sistema para
// avisar aunque la app esté cerrada o sin red. Los ya armados llevan su id —se pueden
// posponer, y salen a la hora a la que se pospusieron—; las demás repeticiones de una
// serie se calculan aquí y van sin él.
func (s *Store) ListUpcomingReminders(ctx context.Context, quien Persona, now, hasta time.Time, limit int) ([]DueReminder, error) {
	t := tenancy.MustFrom(ctx)
	email := domain.NormalizeEmail(quien.Email)
	var out []DueReminder
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT * FROM ((`+recordatoriosPropios+proximosEnOrden+`)
			   UNION ALL (`+recordatoriosCompartidos+proximosEnOrden+`)) x
			  ORDER BY x.trigger_at, x.id
			  LIMIT $6`, t.Slug, quien.Sub, email, now.UTC(), hasta.UTC(), limit)
		if err != nil {
			return fmt.Errorf("store: leer próximos recordatorios: %w", err)
		}
		if out, err = pgx.CollectRows(rows, scanDueReminder); err != nil {
			return err
		}
		type clave struct {
			objeto         uuid.UUID
			inicio, cuando int64
		}
		claveDe := func(r DueReminder) clave {
			return clave{r.ObjectID, r.DTStart.Unix(), r.TriggerAt.Unix()}
		}
		vistos := make(map[clave]bool, len(out))
		for _, r := range out {
			vistos[claveDe(r)] = true
		}
		rows, err = tx.Query(ctx,
			`SELECT o.id, e.id, c.owner_sub, o.uid, o.data
			   FROM calendars c
			   JOIN events e ON e.tenant=c.tenant AND e.calendar_id=c.id AND e.recurrence_id IS NULL AND e.deleted_at IS NULL
			   JOIN calendar_objects o ON o.tenant=e.tenant AND o.id=e.object_id AND o.deleted_at IS NULL
			  WHERE c.tenant=$1 AND c.deleted_at IS NULL AND NOT c.read_only
			    AND c.id = ANY(ARRAY(SELECT p.id FROM calendars p WHERE p.tenant=$1 AND p.owner_sub=$2
			                         UNION ALL `+compartidosConmigo+`))
			    AND (c.owner_sub=$2 OR e.classification='PUBLIC')
			    AND NOT EXISTS (SELECT 1 FROM calendar_resources x WHERE x.tenant=c.tenant AND x.calendar_id=c.id)
			    AND e.status<>'CANCELLED' AND (e.rrule<>'' OR cardinality(e.rdate)>0)
			    AND (e.recurrence_end IS NULL OR e.recurrence_end>$4)
			    AND o.data LIKE '%BEGIN:VALARM%'
			  ORDER BY e.updated_at DESC, e.id
			  LIMIT $5`, t.Slug, quien.Sub, email, now.UTC(), maxSeriesProximas)
		if err != nil {
			return fmt.Errorf("store: leer series con recordatorio: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			base := DueReminder{Tenant: t.Slug}
			var data string
			if err := rows.Scan(&base.ObjectID, &base.EventID, &base.OwnerSub, &base.UID, &data); err != nil {
				return err
			}
			avisos, err := alarm.Entre(data, now, hasta)
			if err != nil {
				continue // un recurso ilegible no deja a los demás sin avisar
			}
			for _, a := range avisos {
				r := base
				r.Summary, r.Location, r.AllDay = a.Ocurrencia.Summary, a.Ocurrencia.Location, a.Ocurrencia.AllDay
				r.DTStart, r.TriggerAt, r.Action = a.Ocurrencia.DTStart, a.Cuando, cmp.Or(a.Accion, "DISPLAY")
				if k := claveDe(r); !vistos[k] {
					vistos[k] = true
					out = append(out, r)
				}
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(out, func(a, b DueReminder) int { return a.TriggerAt.Compare(b.TriggerAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// apunteDe es la fila en la que `quien` apunta lo que hace con un recordatorio: la del
// dueño si es él y nadie más depende de ella, o su copia, que se crea la primera vez.
// Quien no ve el recordatorio recibe ErrNotFound, exista o no.
func apunteDe(ctx context.Context, tx pgx.Tx, tenant string, quien Persona, id uuid.UUID, posponer bool) (uuid.UUID, error) {
	// El cerrojo, en su propia sentencia: la siguiente ya ve la copia que acabe de crear
	// otra pulsación.
	var dueno string
	err := tx.QueryRow(ctx,
		`SELECT owner_sub FROM calendar_reminders WHERE tenant=$1 AND id=$2 FOR UPDATE`, tenant, id).Scan(&dueno)
	if isNoRows(err) {
		return uuid.Nil, domain.ErrNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("store: leer recordatorio: %w", err)
	}
	var copia, share *uuid.UUID
	var soloSuyo bool
	if err := tx.QueryRow(ctx,
		`SELECT (SELECT m.id FROM calendar_reminders m
		          WHERE m.tenant=r.tenant AND m.copia_de=r.id AND m.owner_sub=$2 LIMIT 1),
		        (SELECT sh.id FROM calendar_shares sh
		           JOIN events e ON e.tenant=sh.tenant AND e.id=r.event_id AND e.classification='PUBLIC'
		          WHERE sh.tenant=r.tenant AND sh.calendar_id=r.calendar_id AND r.copia_de IS NULL
		            AND `+shareConmigo+`
		          ORDER BY sh.id LIMIT 1),
		        r.copia_de IS NOT NULL OR NOT EXISTS (
		          SELECT 1 FROM calendar_shares sh WHERE sh.tenant=r.tenant AND sh.calendar_id=r.calendar_id)
		   FROM calendar_reminders r
		  WHERE r.tenant=$1 AND r.id=$4`,
		tenant, quien.Sub, domain.NormalizeEmail(quien.Email), id).Scan(&copia, &share, &soloSuyo); err != nil {
		return uuid.Nil, fmt.Errorf("store: leer de quién es el recordatorio: %w", err)
	}
	esDueno := dueno == quien.Sub
	switch {
	case copia != nil:
		return *copia, nil
	case esDueno && (soloSuyo || !posponer):
		return id, nil // descartarlo solo le quita el suyo: ClaimDueReminders avisa a los demás
	case esDueno:
		share = nil
	case share == nil:
		return uuid.Nil, domain.ErrNotFound
	}
	// Nace ya disparada: no está pendiente de nada hasta que se posponga.
	var nueva uuid.UUID
	err = tx.QueryRow(ctx,
		`INSERT INTO calendar_reminders
		   (tenant, owner_sub, calendar_id, object_id, event_id, uid, summary, dtstart, trigger_at, action, fired_at, copia_de, share_id)
		 SELECT r.tenant, $2::text, r.calendar_id, r.object_id, r.event_id, r.uid, r.summary, r.dtstart, r.trigger_at, r.action, now(), r.id, $4::uuid
		   FROM calendar_reminders r
		  WHERE r.tenant=$1 AND r.id=$3 AND (r.owner_sub<>$2::text OR r.dismissed_at IS NULL)
		 RETURNING id`, tenant, quien.Sub, id, share).Scan(&nueva)
	if isNoRows(err) {
		return uuid.Nil, domain.ErrNotFound // su dueño ya lo había descartado
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("store: copiar recordatorio: %w", err)
	}
	if esDueno { // el suyo pasa a ser la copia; el original sigue para los demás
		if _, err := tx.Exec(ctx,
			`UPDATE calendar_reminders SET dismissed_at=now() WHERE tenant=$1 AND id=$2`, tenant, id); err != nil {
			return uuid.Nil, fmt.Errorf("store: apartar recordatorio: %w", err)
		}
	}
	return nueva, nil
}

// DismissReminder marca como descartado un recordatorio in-app de una persona, y solo el
// suyo. Es idempotente (re-descartar conserva la primera marca) y devuelve ErrNotFound si
// el recordatorio no existe o no lo ve.
func (s *Store) DismissReminder(ctx context.Context, quien Persona, id uuid.UUID) error {
	t := tenancy.MustFrom(ctx)
	return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		fila, err := apunteDe(ctx, tx, t.Slug, quien, id, false)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE calendar_reminders SET dismissed_at = COALESCE(dismissed_at, now())
			  WHERE tenant=$1 AND owner_sub=$2 AND id=$3`,
			t.Slug, quien.Sub, fila); err != nil {
			return fmt.Errorf("store: descartar recordatorio: %w", err)
		}
		return nil
	})
}

// SnoozeReminder pospone un recordatorio in-app de una persona, y solo el suyo: vuelve a
// vencer en `until` y se olvida de que ya se avisó (fired_at a NULL), así que el worker lo
// vuelve a entregar a su hora como cualquier otro. Uno ya descartado no se pospone
// (el «Descartar» manda) y uno ajeno o inexistente da ErrNotFound, como al descartar.
//
// ponytail: guardar el evento vuelve a calcular sus recordatorios desde el VALARM
// (replaceReminders) y con ello se pierde lo pospuesto. Es lo esperable —quien
// cambia la hora del evento cambia también cuándo avisa— y no compensa una columna
// aparte para conservarlo.
func (s *Store) SnoozeReminder(ctx context.Context, quien Persona, id uuid.UUID, until time.Time) error {
	t := tenancy.MustFrom(ctx)
	return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		fila, err := apunteDe(ctx, tx, t.Slug, quien, id, true)
		if err != nil {
			return err
		}
		ct, err := tx.Exec(ctx,
			`UPDATE calendar_reminders SET trigger_at = $4, fired_at = NULL, faltan = NULL
			  WHERE tenant=$1 AND owner_sub=$2 AND id=$3 AND dismissed_at IS NULL`,
			t.Slug, quien.Sub, fila, until.UTC())
		if err != nil {
			return fmt.Errorf("store: posponer recordatorio: %w", err)
		}
		if ct.RowsAffected() == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
}

// ClaimDueReminders reclama hasta `limit` recordatorios cuyo disparo ya venció y
// aún no se avisaron, publica cada uno con `publish` y los marca como disparados,
// todo en UNA transacción (at-least-once vía outbox: si el commit falla, ni se
// publican ni se marcan). Cross-tenant: usa `app.maintenance` (política PERMISSIVE),
// sin BYPASSRLS. FOR UPDATE SKIP LOCKED permite varias réplicas del worker sin
// doble entrega. Devuelve cuántos reclamó.
func (s *Store) ClaimDueReminders(ctx context.Context, now time.Time, limit int, publish func(context.Context, pg.Querier, DueReminder) error) (int, error) {
	var n int
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT `+dueReminderCols+`
			   FROM calendar_reminders r
			   LEFT JOIN events e ON e.tenant=r.tenant AND e.id=r.event_id
			  WHERE r.fired_at IS NULL AND r.trigger_at <= $1
			    AND NOT sytue_private_storage_frozen('calendar_private_storage_states'::regclass,r.tenant,r.owner_sub)
			  ORDER BY r.trigger_at
			  FOR UPDATE OF r SKIP LOCKED
			  LIMIT $2`, now.UTC(), limit)
		if err != nil {
			return fmt.Errorf("store: leer recordatorios vencidos: %w", err)
		}
		due, err := pgx.CollectRows(rows, scanDueReminder)
		if err != nil {
			return err
		}
		if err := ponerDestinatarios(ctx, tx, due); err != nil {
			return err
		}
		// La publicación va uno a uno —cada recordatorio es un evento distinto—, pero
		// el marcado NO: un UPDATE por fila son `limit` viajes de ida y vuelta dentro
		// de la transacción, y este worker despierta justo en las horas en punto, que
		// es cuando vence de golpe todo lo que la gente programó a las 9:00. Se
		// acumulan los ids y se marcan de una vez.
		ids := make([]uuid.UUID, 0, len(due))
		desde := make(map[uuid.UUID]time.Time, len(due))
		for _, r := range due {
			if len(r.Para) > 0 {
				if err := publish(ctx, tx, r); err != nil {
					return err
				}
			}
			ids = append(ids, r.ID)
			// La copia de alguien no es el aviso de la serie: no la hace avanzar.
			if at := r.TriggerAt; !r.Copia && at.After(desde[r.ObjectID]) {
				desde[r.ObjectID] = at
			}
		}
		if len(ids) == 0 {
			return nil
		}
		if _, err := tx.Exec(ctx,
			`UPDATE calendar_reminders SET fired_at=$1 WHERE id = ANY($2)`,
			now.UTC(), ids); err != nil {
			return err
		}
		n = len(ids)
		// El siguiente de cada serie, desde el que acaba de sonar; si suena muy tarde (el
		// servicio estuvo caído), desde hace margenAtrasado, para no soltar de golpe el
		// atraso de una semana. En su propio punto de guarda: si falla, lo disparado se
		// entrega igual y la serie la recoge RepasarSeries.
		for id, at := range desde {
			if limite := now.Add(-margenAtrasado); at.Before(limite) {
				desde[id] = limite
			}
		}
		if err := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error { return rearmarSeries(ctx, sp, desde) }); err != nil {
			log.From(ctx).Warn("store: rearmar las series disparadas", "error", err)
		}
		return nil
	})
	return n, err
}

// ponerDestinatarios llena Para en un lote recién reclamado, con una sola consulta: el
// dueño y quienes tienen compartido el calendario. En modo mantenimiento, como el
// reclamo; quien ya apuntó algo en su copia no lo recibe otra vez.
func ponerDestinatarios(ctx context.Context, tx pgx.Tx, due []DueReminder) error {
	tenants, ids := make([]string, len(due)), make([]uuid.UUID, len(due))
	for i, r := range due {
		tenants[i], ids[i] = r.Tenant, r.ID
	}
	rows, err := tx.Query(ctx,
		`SELECT r.id, r.faltan, coalesce(sh.grantee_sub,''), coalesce(sh.grantee_email,'')
		   FROM unnest($1::text[],$2::uuid[]) AS v(tenant,id)
		   JOIN calendar_reminders r ON r.tenant=v.tenant AND r.id=v.id
		   LEFT JOIN events e ON e.tenant=r.tenant AND e.id=r.event_id
		   LEFT JOIN calendar_shares sh ON sh.tenant=r.tenant AND sh.calendar_id=r.calendar_id
		        AND r.copia_de IS NULL AND e.classification='PUBLIC' AND sh.grantee_sub<>r.owner_sub
		        AND NOT EXISTS (SELECT 1 FROM calendar_reminders m
		                         WHERE m.tenant=r.tenant AND m.copia_de=r.id AND m.share_id=sh.id)
		  ORDER BY r.id, sh.id`, tenants, ids)
	if err != nil {
		return fmt.Errorf("store: leer a quién avisa cada recordatorio: %w", err)
	}
	defer rows.Close()
	otros, faltan := map[uuid.UUID][]string{}, map[uuid.UUID][]string{}
	for rows.Next() {
		var id uuid.UUID
		var quedan []string
		var sub, email string
		if err := rows.Scan(&id, &quedan, &sub, &email); err != nil {
			return err
		}
		faltan[id] = quedan
		if d := destinatario(sub, email); d != "" {
			otros[id] = append(otros[id], d)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range due {
		due[i].Para = destinatarios(due[i], otros[due[i].ID], faltan[due[i].ID])
	}
	return nil
}

// destinatarios son a quiénes se entrega un recordatorio: su dueño, salvo que ya lo
// descartara, y los demás que ven el calendario. Con `faltan` —a quiénes no les llegó la
// vez anterior—, solo esos, y solo si lo siguen viendo.
func destinatarios(r DueReminder, otros, faltan []string) []string {
	var para []string
	if !r.Descartado && r.OwnerSub != "" {
		para = append(para, r.OwnerSub)
	}
	for _, o := range otros {
		if !slices.Contains(para, o) {
			para = append(para, o)
		}
	}
	if faltan == nil {
		return para
	}
	return slices.DeleteFunc(para, func(p string) bool { return !slices.Contains(faltan, p) })
}

// DevolverRecordatorios vuelve a dejar pendientes los que se dieron por disparados y no
// han llegado a todos (el Hub no contestó): el siguiente ciclo los reintenta, y solo con
// quienes traiga Para, que son los que faltan. Lo pospuesto entretanto no se toca, y a
// quien lo haya descartado no se le insiste (destinatarios).
func (s *Store) DevolverRecordatorios(ctx context.Context, l []DueReminder) error {
	tenants, ids, para := make([]string, len(l)), make([]uuid.UUID, len(l)), make([]string, len(l))
	for i, r := range l {
		tenants[i], ids[i], para[i] = r.Tenant, r.ID, strings.Join(r.Para, "\n")
	}
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE calendar_reminders r SET fired_at=NULL, faltan=string_to_array(v.para, E'\n')
			   FROM unnest($1::text[],$2::uuid[],$3::text[]) AS v(tenant,id,para)
			  WHERE r.tenant=v.tenant AND r.id=v.id AND r.fired_at IS NOT NULL
			    AND NOT (r.copia_de IS NOT NULL AND r.dismissed_at IS NOT NULL)
			    AND NOT sytue_private_storage_frozen('calendar_private_storage_states'::regclass,r.tenant,r.owner_sub)`,
			tenants, ids, para); err != nil {
			return fmt.Errorf("store: devolver recordatorios a la cola: %w", err)
		}
		return nil
	})
}
