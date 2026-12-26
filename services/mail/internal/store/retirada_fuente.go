// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// LA RETIRADA DE LA COPIA ANTIGUA DEL CORREO (ADR 0097, mail 0054).
//
// Con el correo de una cuenta ya importado en su bóveda, la fuente sin cifrar —la
// instantánea, las filas vivas y sus .eml— se borra entera. Es código que destruye
// correo que no tiene otra copia si la importación falló, así que ante la duda no se
// borra nada. Va en dos fases, en rondas distintas:
//
//  1. Cumplidas las condiciones durante el margen, la cuenta se MARCA. No se borra nada:
//     el estado ya avisa de que la fuente se retira y una importación en marcha acaba.
//  2. Al menos entreFases después, si todo se sigue cumpliendo, la retirada EMPIEZA.
//     Desde ese commit, una bóveda distinta de la que importó la fuente entera ve ya la
//     reducida (EstadoDeRetirada). Solo después, y tras volver a preguntar a Drive en
//     cada lote, se borra.
//
// Si entre medias alguien vacía la bóveda, la condición de la importación deja de
// cumplirse: se quita la marca y el plazo empieza de cero.

// entreFases es lo mínimo entre marcar y borrar. La 0054 lo exige también con un CHECK.
const entreFases = 15 * time.Minute

// LoteDeRetirada son las filas que borra como mucho una transacción.
const LoteDeRetirada = 200

// tiposRetirados son los de la instantánea que se van enteros. De 'outbound' y
// 'mime_outbound' se van los terminados. Lo demás —la cuenta, sus carpetas, etiquetas,
// filtros…— se queda: es con lo que empieza quien vacía su bóveda. Un tipo nuevo que
// no esté aquí no se borra.
var tiposRetirados = []string{"message", "mime_message", "thread", "vacation_log"}

// enviosTerminados son los estados de `outbound` que da por terminados
// model.EnvioTerminado (lo comprueba un test). Cualquier otro se conserva.
var enviosTerminados = []string{"sent", "bounced", "cancelled"}

// CuentaPorRetirar es una cuenta congelada que le toca mirar al barrido.
type CuentaPorRetirar struct {
	Tenant string
	Cuenta uuid.UUID
	Sujeto string
}

// Scope es el ámbito de la persona en Mail.
func (c CuentaPorRetirar) Scope() storage.Scope {
	return storage.Scope{Tenant: c.Tenant, Subject: c.Sujeto, Product: "mail"}
}

// BovedaDeDrive es lo que Drive contesta de la bóveda de Mail de una persona, preguntado
// justo antes de cada paso.
type BovedaDeDrive struct {
	VaultID string
	// Copiando: hay una marca de copia activa.
	Copiando bool
	// Retenida: una retención legal puesta en Drive alcanza a la persona.
	Retenida bool
}

// PasoDeRetirada es lo que hizo una llamada a RetirarFuente.
type PasoDeRetirada string

const (
	// RetiradaEspera: no se cumple algo, o aún no ha pasado el plazo. No cambió nada.
	RetiradaEspera PasoDeRetirada = "espera"
	// RetiradaConfirmada: este servidor ve por primera vez la importación. Corre el margen.
	RetiradaConfirmada PasoDeRetirada = "confirmada"
	// RetiradaOlvidada: algo dejó de cumplirse antes de borrar nada. El plazo, de cero.
	RetiradaOlvidada PasoDeRetirada = "olvidada"
	// RetiradaMarcada: fase 1. No se ha borrado nada.
	RetiradaMarcada PasoDeRetirada = "marcada"
	// RetiradaEmpezada: fase 2 confirmada. Todavía no se ha borrado nada.
	RetiradaEmpezada PasoDeRetirada = "empezada"
	// RetiradaBorrada: un lote borrado; puede quedar más.
	RetiradaBorrada PasoDeRetirada = "borrada"
	// RetiradaVacia: ya no queda nada en la base (falta TerminarRetirada).
	RetiradaVacia PasoDeRetirada = "vacia"
	// RetiradaTerminada: no hay nada que hacer.
	RetiradaTerminada PasoDeRetirada = "terminada"
)

// filaDeRetirada es la fila de la cuenta en mail_source_retirements.
type filaDeRetirada struct {
	boveda                                               string
	confirmada, marcada, empezada, borrandose, terminada *time.Time
}

// condiciones son las de la decisión del dueño, miradas ahora.
type condiciones struct {
	// boveda es la que Drive tiene ahora; importada, que esa bóveda tiene confirmada
	// la importación y no hay nada a medias (condición 1).
	boveda    string
	importada bool
	// retenida: una retención legal alcanza a la persona, en Mail o en Drive (3).
	retenida bool
}

// siguiente decide qué toca. Es la única puerta al borrado y no toca la base.
func (f filaDeRetirada) siguiente(c condiciones, ahora time.Time, gracia time.Duration) PasoDeRetirada {
	switch {
	case f.terminada != nil:
		return RetiradaTerminada
	case gracia <= 0: // apagada
		return RetiradaEspera
	case f.borrandose != nil:
		// Ya no hay vuelta atrás, pero cada lote espera a que todo se cumpla con la
		// bóveda de ahora, sea la que sea.
		if !c.importada || c.retenida {
			return RetiradaEspera
		}
		return RetiradaBorrada
	case f.confirmada == nil:
		if !c.importada {
			return RetiradaEspera
		}
		return RetiradaConfirmada
	case !c.importada || c.boveda != f.boveda:
		return RetiradaOlvidada
	case f.marcada == nil:
		// La retención no reinicia el plazo: impide pasar de aquí.
		if c.retenida || ahora.Before(f.confirmada.Add(gracia)) {
			return RetiradaEspera
		}
		return RetiradaMarcada
	case c.retenida:
		return RetiradaOlvidada
	case f.empezada != nil:
		return RetiradaBorrada
	case ahora.Before(f.marcada.Add(entreFases)):
		return RetiradaEspera
	default:
		return RetiradaEmpezada
	}
}

// ReclamarRetiradas da fila a las cuentas congeladas que no la tienen y reparte hasta
// `limite` entre las réplicas: cada una se mira como mucho cada entreFases, y las ya
// retiradas una vez al día, por la entrada sellada.
func (s *Store) ReclamarRetiradas(ctx context.Context, limite int) ([]CuentaPorRetirar, error) {
	var out []CuentaPorRetirar
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO mail_source_retirements (tenant, account_id)
			SELECT tenant, account_id FROM mail_private_storage_states WHERE mode = 'frozen'
			ON CONFLICT DO NOTHING`); err != nil {
			return fmt.Errorf("store: apuntar las cuentas por retirar: %w", err)
		}
		rows, err := tx.Query(ctx, `
			UPDATE mail_source_retirements r SET checked_at = now()
			FROM accounts a
			WHERE a.tenant = r.tenant AND a.id = r.account_id AND (r.tenant, r.account_id) IN (
			    SELECT tenant, account_id FROM mail_source_retirements
			    WHERE checked_at IS NULL
			       OR checked_at < now() - CASE WHEN finished_at IS NULL THEN interval '15 minutes' ELSE interval '1 day' END
			    ORDER BY checked_at NULLS FIRST LIMIT $1 FOR UPDATE SKIP LOCKED)
			RETURNING r.tenant, r.account_id, a.subject`, limite)
		if err != nil {
			return fmt.Errorf("store: repartir las retiradas: %w", err)
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (CuentaPorRetirar, error) {
			var c CuentaPorRetirar
			return c, row.Scan(&c.Tenant, &c.Cuenta, &c.Sujeto)
		})
		return err
	})
	return out, err
}

// retiradaEnCurso es lo que comparten los pasos de una cuenta, dentro de su transacción.
type retiradaEnCurso struct {
	cuenta CuentaPorRetirar
	epoca  uuid.UUID
	fila   filaDeRetirada
	condiciones
	ahora time.Time
}

// enRetirada abre la transacción de la persona, bloquea su fila de estado (primero, como
// la purga, que la borra y arrastra la nuestra) y la de la retirada, y mira las
// condiciones con lo que Drive acaba de contestar. Si la cuenta ya no está congelada, no
// llama a fn.
func (s *Store) enRetirada(ctx context.Context, c CuentaPorRetirar, drive BovedaDeDrive, fn func(context.Context, pgx.Tx, retiradaEnCurso) error) error {
	tn, err := tenancy.New(c.Tenant)
	if err != nil {
		return err
	}
	ctx = tenancy.Into(ctx, tn)
	return s.privateTx(ctx, c.Sujeto, func(tx pgx.Tx) error {
		r := retiradaEnCurso{cuenta: c, condiciones: condiciones{boveda: drive.VaultID, retenida: drive.Retenida}}
		err := tx.QueryRow(ctx, `SELECT epoch FROM mail_private_storage_states
			WHERE tenant = $1 AND account_id = $2 AND owner_sub = $3 AND mode = 'frozen' FOR SHARE`,
			c.Tenant, c.Cuenta, c.Sujeto).Scan(&r.epoca)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("store: estado de la cuenta por retirar: %w", err)
		}
		var boveda *string
		err = tx.QueryRow(ctx, `SELECT vault_id, confirmed_at, marked_at, started_at, deleting_at, finished_at, clock_timestamp()
			FROM mail_source_retirements WHERE tenant = $1 AND account_id = $2 FOR UPDATE`, c.Tenant, c.Cuenta).
			Scan(&boveda, &r.fila.confirmada, &r.fila.marcada, &r.fila.empezada, &r.fila.borrandose, &r.fila.terminada, &r.ahora)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("store: fila de la retirada: %w", err)
		}
		if boveda != nil {
			r.fila.boveda = *boveda
		}
		if err := r.mirar(ctx, tx, drive); err != nil {
			return err
		}
		return fn(ctx, tx, r)
	})
}

// mirar completa las condiciones con lo que sabe esta base.
func (r *retiradaEnCurso) mirar(ctx context.Context, tx pgx.Tx, drive BovedaDeDrive) error {
	// Una fusión en curso, o un nombre ya retirado por una: algo a medias.
	nombres, enFusion, err := pg.SucesoresDelAmbito(ctx, tx, r.cuenta.Tenant)
	if err != nil {
		return fmt.Errorf("store: admisión de la organización: %w", err)
	}
	quieta := !enFusion && len(nombres) == 1 && !drive.Copiando
	// La importación confirmada de la bóveda de AHORA: un correo entregado después de
	// congelar cuyo recibo está en ella. El dispositivo no confirma ninguno hasta haber
	// importado, Rooms comprueba cada recibo contra la bóveda, y vaciarla le cambia el
	// identificador. Quien no haya recibido nada desde entonces, espera.
	if quieta && drive.VaultID != "" {
		if err := pg.BindPrivateIngressScope(ctx, tx, pg.PrivateIngressConfig{Scope: r.cuenta.Scope(), Epoch: r.epoca}); err != nil {
			return fmt.Errorf("store: entrada privada de la cuenta: %w", err)
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM private_ingress_tasks
			WHERE tenant = $1 AND owner_sub = $2 AND product = 'mail' AND epoch = $3
			  AND acknowledged_at IS NOT NULL AND receipt_room = $4)`,
			r.cuenta.Tenant, r.cuenta.Sujeto, r.epoca, drive.VaultID).Scan(&r.importada); err != nil {
			return fmt.Errorf("store: recibos de la bóveda: %w", err)
		}
	}
	holds, err := pg.ActiveLegalHolds(ctx, tx, r.cuenta.Tenant)
	if err != nil {
		return err
	}
	// Con una fusión a medias no se sabe dónde acabarán las retenciones.
	r.retenida = r.retenida || enFusion || holds.Covers(r.cuenta.Sujeto)
	return nil
}

// RetirarFuente da UN paso con la fuente de la cuenta, en una transacción: `drive` es lo
// que Drive acaba de contestar de su bóveda. Hay que volver a preguntarle antes de cada
// llamada.
func (s *Store) RetirarFuente(ctx context.Context, c CuentaPorRetirar, drive BovedaDeDrive, gracia time.Duration) (PasoDeRetirada, error) {
	paso := RetiradaEspera
	err := s.enRetirada(ctx, c, drive, func(ctx context.Context, tx pgx.Tx, r retiradaEnCurso) error {
		paso = r.fila.siguiente(r.condiciones, r.ahora, gracia)
		var err error
		switch paso {
		case RetiradaConfirmada:
			_, err = tx.Exec(ctx, `UPDATE mail_source_retirements SET vault_id = $3, confirmed_at = $4
				WHERE tenant = $1 AND account_id = $2`, c.Tenant, c.Cuenta, r.boveda, r.ahora)
		case RetiradaOlvidada:
			_, err = tx.Exec(ctx, `UPDATE mail_source_retirements SET vault_id = NULL, confirmed_at = NULL, marked_at = NULL,
				started_at = NULL, kept_rows = NULL, kept_blobs = NULL, outbound_total = NULL
				WHERE tenant = $1 AND account_id = $2 AND deleting_at IS NULL`, c.Tenant, c.Cuenta)
		case RetiradaMarcada:
			_, err = tx.Exec(ctx, `UPDATE mail_source_retirements SET marked_at = $3
				WHERE tenant = $1 AND account_id = $2`, c.Tenant, c.Cuenta, r.ahora)
		case RetiradaEmpezada:
			err = r.empezar(ctx, tx)
		case RetiradaBorrada:
			paso, err = r.borrarLote(ctx, tx)
		case RetiradaEspera, RetiradaVacia, RetiradaTerminada:
		}
		if err != nil {
			return fmt.Errorf("store: retirar la fuente (%s): %w", paso, err)
		}
		return nil
	})
	if err != nil {
		return RetiradaEspera, err
	}
	return paso, nil
}

// empezar apunta, antes de borrar nada, qué quedará: lo que verá una bóveda estrenada
// después y los envíos que tenía la instantánea entera. Las filas van sin los cuerpos, como
// source_rows: el núcleo los cuenta aparte (checkSourcePlan) y, si no cuadra, no importa.
func (r retiradaEnCurso) empezar(ctx context.Context, tx pgx.Tx) error {
	total, conservados, err := enviosDeLaCaptura(ctx, tx, r.cuenta.Tenant, r.cuenta.Sujeto, r.epoca)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE mail_source_retirements u SET started_at = $6, outbound_total = $7, kept_rows = k.filas, kept_blobs = k.cuerpos
		FROM (SELECT count(*) FILTER (WHERE storage_key IS NULL) AS filas, count(*) FILTER (WHERE storage_key IS NOT NULL) AS cuerpos
		      FROM mail_private_storage_source
		      WHERE tenant = $1 AND account_id = $2 AND epoch = $3 AND kind <> ALL($4)
		        AND (kind NOT IN ('outbound', 'mime_outbound') OR id = ANY($5))) k
		WHERE u.tenant = $1 AND u.account_id = $2`,
		r.cuenta.Tenant, r.cuenta.Cuenta, r.epoca, tiposRetirados, conservados, r.ahora, total)
	return err
}

// borrarLote borra hasta LoteDeRetirada filas de un tipo: primero la instantánea, que es
// lo que retiene los .eml, y después las filas vivas. Todo lo que borra lo comprueban
// además los guardianes de la base (mail_source_retirement_open).
func (r retiradaEnCurso) borrarLote(ctx context.Context, tx pgx.Tx) (PasoDeRetirada, error) {
	t, cuenta := r.cuenta.Tenant, r.cuenta.Cuenta
	if _, err := tx.Exec(ctx, `SELECT set_config('app.mail_source_retirement', $1, true)`, t+"/"+cuenta.String()); err != nil {
		return "", err
	}
	_, conservados, err := enviosDeLaCaptura(ctx, tx, t, r.cuenta.Sujeto, r.epoca)
	if err != nil {
		return "", err
	}
	var huerfanas []string
	borradas := int64(0)
	for _, borrar := range []func() (int64, error){
		func() (int64, error) {
			tag, err := tx.Exec(ctx, `DELETE FROM mail_private_storage_source o
				WHERE o.tenant = $1 AND o.account_id = $2 AND o.epoch = $3 AND (o.kind, o.id) IN (
				    SELECT kind, id FROM mail_private_storage_source
				    WHERE tenant = $1 AND account_id = $2 AND epoch = $3
				      AND (kind = ANY($4) OR (kind IN ('outbound', 'mime_outbound') AND id <> ALL($5)))
				    LIMIT $6)`, t, cuenta, r.epoca, tiposRetirados, conservados, LoteDeRetirada)
			return tag.RowsAffected(), err
		},
		func() (n int64, err error) {
			n, huerfanas, err = r.borrarEnvios(ctx, tx)
			return n, err
		},
		func() (n int64, err error) {
			n, huerfanas, err = r.borrarMensajes(ctx, tx)
			return n, err
		},
		func() (int64, error) {
			tag, err := tx.Exec(ctx, `DELETE FROM mail_vacation_log WHERE tenant = $1 AND account_id = $2 AND sender IN (
				SELECT sender FROM mail_vacation_log WHERE tenant = $1 AND account_id = $2 LIMIT $3)`, t, cuenta, LoteDeRetirada)
			return tag.RowsAffected(), err
		},
		func() (int64, error) { // con lo pospuesto, que cuelga del hilo
			tag, err := tx.Exec(ctx, `DELETE FROM threads WHERE tenant = $1 AND id IN (
				SELECT id FROM threads WHERE tenant = $1 AND account_id = $2 LIMIT $3)`, t, cuenta, LoteDeRetirada)
			return tag.RowsAffected(), err
		},
	} {
		if borradas, err = borrar(); err != nil {
			return "", err
		}
		if borradas > 0 {
			break
		}
	}
	if borradas == 0 {
		return RetiradaVacia, nil
	}
	if r.fila.borrandose == nil {
		if _, err := tx.Exec(ctx, `UPDATE mail_source_retirements SET deleting_at = $3
			WHERE tenant = $1 AND account_id = $2`, t, cuenta, r.ahora); err != nil {
			return "", err
		}
	}
	return RetiradaBorrada, encolarObjetos(ctx, tx, t, huerfanas)
}

// borrarEnvios borra un lote de envíos terminados. Los demás se quedan, con su .eml.
func (r retiradaEnCurso) borrarEnvios(ctx context.Context, tx pgx.Tx) (int64, []string, error) {
	rows, err := tx.Query(ctx, `DELETE FROM outbound WHERE tenant = $1 AND id IN (
		SELECT id FROM outbound WHERE tenant = $1 AND account_id = $2 AND state = ANY($3) LIMIT $4)
		RETURNING blob_key`, r.cuenta.Tenant, r.cuenta.Cuenta, enviosTerminados, LoteDeRetirada)
	if err != nil {
		return 0, nil, err
	}
	claves, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, nil, err
	}
	n := int64(len(claves))
	// Un envío no suma referencia a un .eml compartido, así que tampoco la resta.
	huerfanas, err := soltarBlobs(ctx, tx, slices.DeleteFunc(claves, BlobCompartido))
	return n, huerfanas, err
}

// borrarMensajes borra un lote de mensajes, suelta sus .eml como la purga y descuenta de
// la cuota los que no estaban ya en la papelera del servidor.
func (r retiradaEnCurso) borrarMensajes(ctx context.Context, tx pgx.Tx) (int64, []string, error) {
	rows, err := tx.Query(ctx, `DELETE FROM messages WHERE tenant = $1 AND id IN (
		SELECT id FROM messages WHERE tenant = $1 AND account_id = $2 LIMIT $3)
		RETURNING blob_key, CASE WHEN deleted_at IS NULL THEN size_bytes ELSE 0 END`, r.cuenta.Tenant, r.cuenta.Cuenta, LoteDeRetirada)
	if err != nil {
		return 0, nil, err
	}
	var claves []string
	var clave string
	var ocupaba, libre int64
	if _, err := pgx.ForEachRow(rows, []any{&clave, &ocupaba}, func() error {
		claves = append(claves, clave)
		libre += ocupaba
		return nil
	}); err != nil {
		return 0, nil, err
	}
	if libre > 0 {
		if _, err := tx.Exec(ctx, `UPDATE accounts SET used_bytes = GREATEST(used_bytes - $3, 0), updated_at = now()
			WHERE tenant = $1 AND id = $2`, r.cuenta.Tenant, r.cuenta.Cuenta, libre); err != nil {
			return 0, nil, err
		}
	}
	huerfanas, err := soltarBlobs(ctx, tx, claves)
	return int64(len(claves)), huerfanas, err
}

// encolarObjetos deja las claves propias que ya no usa nadie en la cola del almacén
// (BorradoDeObjetosPrivados), que vuelve a mirar usos y retenciones antes de borrar. La
// cola solo se escribe en mantenimiento: tiene que ser lo último de la transacción.
func encolarObjetos(ctx context.Context, tx pgx.Tx, tenant string, claves []string) error {
	// Una clave que la cola no conoce se queda en el almacén, como en la purga (0050).
	claves = slices.DeleteFunc(claves, func(k string) bool {
		return !claveDeMensajePropio.MatchString(k) && !claveDeEntradaPrivada.MatchString(k)
	})
	if len(claves) == 0 {
		return nil
	}
	if err := pg.SetMaintenance(ctx, tx); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO mail_private_purge_objects (slug, key) SELECT $1, k FROM unnest($2::text[]) k
		ON CONFLICT (slug, key) DO NOTHING`, tenant, claves)
	return err
}

// TerminarRetirada cierra la retirada de una cuenta sin nada ya en la base: borra sus
// eventos de correo recibido, que llevan asunto y remitente, y publica para el Hub que
// el correo de esa persona se retiró, con la organización y la persona y nada más.
func (s *Store) TerminarRetirada(ctx context.Context, c CuentaPorRetirar, drive BovedaDeDrive, gracia time.Duration) (bool, error) {
	terminada := false
	err := s.enRetirada(ctx, c, drive, func(ctx context.Context, tx pgx.Tx, r retiradaEnCurso) error {
		if r.fila.siguiente(r.condiciones, r.ahora, gracia) != RetiradaBorrada {
			return nil
		}
		if _, err := tx.Exec(ctx, `DELETE FROM events_outbox
			WHERE tenant = $1 AND type = 'mail.message.received' AND payload->>'account_id' = $2`, c.Tenant, c.Cuenta.String()); err != nil {
			return fmt.Errorf("store: eventos del correo retirado: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE mail_source_retirements SET finished_at = $3
			WHERE tenant = $1 AND account_id = $2`, c.Tenant, c.Cuenta, r.ahora); err != nil {
			return fmt.Errorf("store: cerrar la retirada: %w", err)
		}
		ev, err := events.NewEvent("mail", hubnotify.EventoCorreoRetirado, c.Tenant, map[string]string{"subject": c.Sujeto})
		if err != nil {
			return err
		}
		terminada = true
		return events.Publish(ctx, tx, ev)
	})
	return terminada && err == nil, err
}

// RetirarEntradaConfirmada encola los cuerpos sellados cuyo recibo se confirmó hace más
// que el margen; la fila se queda, como recibo. No depende de la importación: el recibo
// ya dice que ese correo está guardado. Devuelve cuántos.
func (s *Store) RetirarEntradaConfirmada(ctx context.Context, c CuentaPorRetirar, drive BovedaDeDrive, gracia time.Duration) (int, error) {
	n := 0
	err := s.enRetirada(ctx, c, drive, func(ctx context.Context, tx pgx.Tx, r retiradaEnCurso) error {
		if gracia <= 0 || r.retenida || drive.Copiando {
			return nil
		}
		if err := pg.BindPrivateIngressScope(ctx, tx, pg.PrivateIngressConfig{Scope: c.Scope(), Epoch: r.epoca}); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT t.id, t.acknowledged_at, t.blob_id FROM private_ingress_tasks t
			JOIN mail_source_retirements r ON r.tenant = t.tenant AND r.account_id = $4
			WHERE t.tenant = $1 AND t.owner_sub = $2 AND t.product = 'mail' AND t.epoch = $3
			  AND t.acknowledged_at <= $5 AND t.blob_id IS NOT NULL
			  AND (t.acknowledged_at, t.id) > (coalesce(r.ingress_at, '-infinity'), coalesce(r.ingress_id, ''))
			ORDER BY t.acknowledged_at, t.id LIMIT $6`,
			c.Tenant, c.Sujeto, r.epoca, c.Cuenta, r.ahora.Add(-gracia), LoteDeRetirada)
		if err != nil {
			return fmt.Errorf("store: entrada confirmada: %w", err)
		}
		var id, blob string
		var confirmada time.Time
		var claves []string
		if _, err := pgx.ForEachRow(rows, []any{&id, &confirmada, &blob}, func() error {
			claves = append(claves, "private-ingress/mail/"+blob+".age")
			return nil
		}); err != nil {
			return fmt.Errorf("store: entrada confirmada: %w", err)
		}
		if len(claves) == 0 {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE mail_source_retirements SET ingress_at = $3, ingress_id = $4
			WHERE tenant = $1 AND account_id = $2`, c.Tenant, c.Cuenta, confirmada, id); err != nil {
			return fmt.Errorf("store: avanzar la entrada retirada: %w", err)
		}
		n = len(claves)
		return encolarObjetos(ctx, tx, c.Tenant, claves)
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}

// EstadoDeRetirada es lo que hay que decirle a la app de la fuente de su cuenta.
type EstadoDeRetirada struct {
	// Boveda es la que importó la fuente entera: para ella nada cambia de recuento.
	Boveda                        string
	Confirmada, Marcada, Empezada *time.Time
	// Lo que ve cualquier otra bóveda desde que empezó la retirada, y los envíos que
	// tenía la instantánea entera.
	Filas, Cuerpos, Envios int64
}

// EstadoDeRetirada lee por dónde va la retirada de la fuente de `owner`; el valor cero si
// no se ha mirado nunca.
func (s *Store) EstadoDeRetirada(ctx context.Context, owner string) (EstadoDeRetirada, error) {
	var e EstadoDeRetirada
	err := s.privateTx(ctx, owner, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT coalesce(r.vault_id, ''), r.confirmed_at, r.marked_at, r.started_at,
			    coalesce(r.kept_rows, 0), coalesce(r.kept_blobs, 0), coalesce(r.outbound_total, 0)
			FROM mail_source_retirements r JOIN mail_private_storage_states st ON st.tenant = r.tenant AND st.account_id = r.account_id
			WHERE r.tenant = $1 AND st.owner_sub = $2`, tenantOf(ctx), owner).
			Scan(&e.Boveda, &e.Confirmada, &e.Marcada, &e.Empezada, &e.Filas, &e.Cuerpos, &e.Envios)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	return e, err
}

// fuenteReducida dice si la retirada de la fuente ya empezó: entonces solo se listan las
// filas que se quedan, aunque queden otras por borrar, para que el recuento no cambie a
// mitad de una importación. Con ella, los envíos que se conservan.
func fuenteReducida(ctx context.Context, tx pgx.Tx, tenant, owner string, epoch uuid.UUID) (bool, []string, error) {
	var empezada bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM mail_source_retirements r
		JOIN mail_private_storage_states st ON st.tenant = r.tenant AND st.account_id = r.account_id
		WHERE r.tenant = $1 AND st.owner_sub = $2 AND r.started_at IS NOT NULL)`, tenant, owner).Scan(&empezada); err != nil || !empezada {
		return false, []string{}, err
	}
	_, conservados, err := enviosDeLaCaptura(ctx, tx, tenant, owner, epoch)
	return true, conservados, err
}
