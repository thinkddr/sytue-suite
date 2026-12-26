// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/hub/internal/domain"
)

// Avisos con la fuente de One congelada (ADR 0086, migración 0014; ADR 0091).
//
// Con la fuente de una persona en `legacy`, un aviso va a `notifications` como
// siempre. Con la fuente congelada o ya privada, notify.Create lo manda aquí, y
// se guarda su copia en `hub_private_notices`, en la misma transacción y bajo el
// mismo cerrojo de persona que los topes. Desde ese momento el aviso existe y no
// se pierde. Hasta que la persona suelta la fuente:
//
//   - la campana web lo enseña (la lista y el contador juntan `notifications` con
//     las copias) y lo puede marcar leído en la copia;
//   - al soltar, la copia vuelve a `notifications` con su id, su fecha y su
//     lectura (ReleasePrivateStorage). Los de seguridad (security.*) siguen este
//     mismo camino, sin excepción ni atajo.
//
// Hasta el 2026-12-06 la copia, además, se sellaba para los aparatos de la persona
// en la entrada privada, y uno de ellos la reclamaba y la confirmaba. Confirmar
// borraba la copia, así que al soltar la fuente ese aviso ya no volvía: solo
// existía en el Matrix de ese aparato, y las apps ya no usan Matrix (ADR 0091).
// Las rutas de aparato contestan ahora 410 (hubhttp.mountHubPrivateIngress) y
// aquí ya no se sella nada: no hay quien lo reclame. Lo que se selló antes y nadie
// confirmó conserva su copia, y vuelve igual al soltar.

// puedeSerDuena es lo mismo que la guarda de la 0015: un buzón por correo, un
// subject vacío o demasiado largo no tienen fuente privada.
func puedeSerDuena(subject string) bool {
	return subject != "" && len(subject) <= 1024 && !strings.HasPrefix(subject, "email:")
}

// AdmitirAvisoPrivado decide, dentro de la transacción de notify.Create y después de
// los topes, si el aviso se queda en la copia. Devuelve false si la fuente de su
// destinatario es `legacy` (o no puede tener fuente): entonces el llamador lo inserta
// en `notifications` como siempre, en la misma transacción.
//
// La fila de estado se crea (legacy) y se lee FOR SHARE: la congelación la toma FOR
// UPDATE, así que no hay carrera entre decidir y escribir.
func AdmitirAvisoPrivado(ctx context.Context, tx pgx.Tx, tenant string, rec domain.NewNotification) (domain.Notification, bool, error) {
	if !puedeSerDuena(rec.Subject) {
		return domain.Notification{}, false, nil
	}
	scope := storage.Scope{Tenant: tenant, Subject: rec.Subject, Product: "hub"}
	if !scope.Valid() {
		return domain.Notification{}, false, nil
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.owner_sub',$1,true)`, rec.Subject); err != nil {
		return domain.Notification{}, false, err
	}
	if err := pg.EnsurePrivateStorageState(ctx, tx, privateHubStateTable, tenant, rec.Subject, nil); err != nil {
		return domain.Notification{}, false, err
	}
	var mode string
	var epoch *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT mode, epoch FROM hub_private_storage_states WHERE tenant=$1 AND owner_sub=$2 FOR SHARE`,
		tenant, rec.Subject).Scan(&mode, &epoch); err != nil {
		return domain.Notification{}, false, err
	}
	if mode == "legacy" {
		return domain.Notification{}, false, nil
	}
	if epoch == nil || *epoch == uuid.Nil {
		return domain.Notification{}, false, ErrPrivateStorageEpoch
	}
	params := rec.Params
	if params == nil {
		params = map[string]string{}
	}
	n := domain.Notification{
		ID: uuid.New(), Tenant: tenant, Subject: rec.Subject, Source: rec.Source, Type: rec.Type,
		Level: rec.Level, Title: rec.Title, Body: rec.Body, URL: rec.URL, Params: params,
	}
	if err := tx.QueryRow(ctx,
		`INSERT INTO hub_private_notices (id, tenant, subject, epoch, source, type, level, title, body, url, params)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING created_at`,
		n.ID, tenant, rec.Subject, *epoch, string(rec.Source), rec.Type, string(rec.Level),
		rec.Title, rec.Body, rec.URL, params).Scan(&n.CreatedAt); err != nil {
		return domain.Notification{}, false, err
	}
	// Antes la señal salía al sellar, y sin clave de entrada no salía: la campana web
	// solo se enteraba al reconectar. Ahora sale con cada copia.
	if err := senalAvisoRetenidoTx(ctx, tx, tenant, rec.Subject); err != nil {
		return domain.Notification{}, false, err
	}
	return n, true, nil
}

// devolverAvisosTx es la otra mitad de «soltar la fuente»: con la fuente ya en
// legacy (misma transacción), las copias vuelven a `notifications` con su id, su
// fecha y su lectura. Son todas las que llegaron con la fuente congelada salvo las
// que un aparato confirmó antes del 2026-12-06, que solo están en su Matrix.
func devolverAvisosTx(ctx context.Context, tx pgx.Tx, tenant, subject string) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO notifications (id, tenant, subject, source, type, level, title, body, url, params, created_at, read, read_at)
		 SELECT id, tenant, subject, source, type, level, title, body, url, params, created_at, read_at IS NOT NULL, read_at
		   FROM hub_private_notices WHERE tenant = $1 AND subject = $2
		 ON CONFLICT (id) DO NOTHING`, tenant, subject); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM hub_private_notices WHERE tenant = $1 AND subject = $2`, tenant, subject)
	return err
}

// senalAvisoRetenidoTx avisa a las pantallas abiertas de la persona de que tiene un
// aviso nuevo en la copia, o de que se le han retirado los de correo
// (RetirarAvisosDeCorreo), SIN contenido: viaja por el mismo NOTIFY que los avisos
// (el sobre de notify.wireEnvelope, como evento de estado `private_ingress`, que es
// el nombre que escucha la campana web en packages/shell/src/avisos.ts).
func senalAvisoRetenidoTx(ctx context.Context, tx pgx.Tx, tenant, subject string) error {
	payload, err := json.Marshal(struct {
		Tenant  string          `json:"tenant"`
		Subject string          `json:"subject"`
		Event   string          `json:"event"`
		Data    json.RawMessage `json:"data"`
	}{tenant, subject, "private_ingress", json.RawMessage(`{}`)})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `SELECT pg_notify('sytue_hub_notifications', $1)`, string(payload))
	return err
}
