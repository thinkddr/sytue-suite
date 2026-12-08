// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package social

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/apps/nucleo/cast/model"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
)

// Lo que pasa en Cast cuando una persona tiene su fuente retenida (ha empezado la
// bóveda en alguna organización) y alguien denuncia, bloquea o modera (D8, ADR
// 0091). Los estados se escriben como superusuario, igual que en las pruebas de la
// fuente retenida del store: así se montan también casos que el comienzo de la
// bóveda no deja crear, como un vídeo público de alguien congelado.

// moderableConValla es moderable, devolviendo además la base para escribir como
// superusuario.
func moderableConValla(t *testing.T) (*Servicio, *accesoDePrueba, *pgtest.Harness) {
	t.Helper()
	h := montar(t)
	acc := nuevoAcceso()
	svc := New(h.Pool, acc.resolver).ConModeracion(Moderacion{Secreto: []byte("clave-de-prueba")})
	svc.ritmoDenuncias = httpx.NewTokenBucket(1000, 1000)
	return svc, acc, h
}

// filaRetenida es una fila de la instantánea: lo que el comienzo de la bóveda se
// llevó de esa persona.
type filaRetenida struct {
	kind    string
	payload []byte
}

// retener deja a `sub` congelada en `tenant` con esas filas en su instantánea. Va
// en UNA transacción porque el estado nace en 'building' (la instantánea solo
// admite filas así) y el disparador diferido no deja confirmar un 'building'.
func retener(ctx context.Context, t *testing.T, h *pgtest.Harness, tenant, sub string, filas ...filaRetenida) {
	t.Helper()
	conn, err := pgx.Connect(ctx, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	epoch := uuid.New()
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO cast_private_storage_states (tenant, owner_sub, mode, epoch, started_at)
			VALUES ($1, $2, 'building', $3, now())
			ON CONFLICT (tenant, owner_sub) DO UPDATE SET mode = 'building', epoch = $3, started_at = now()`,
			tenant, sub, epoch); err != nil {
			return err
		}
		for _, f := range filas {
			fila, err := model.RetainedRow(f.kind, f.payload)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cast_private_storage_snapshot (tenant, owner_sub, epoch, kind, id, payload, size_bytes, sha256)
				VALUES ($1, $2, $3, $4, $5, $6::bytea, octet_length($6::bytea), encode(digest($6::bytea, 'sha256'), 'hex'))`,
				tenant, sub, epoch, fila.Kind, fila.ID, f.payload); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `
			UPDATE cast_private_storage_states SET mode = 'frozen', source_rows = $3
			 WHERE tenant = $1 AND owner_sub = $2`, tenant, sub, len(filas))
		return err
	})
	if err != nil {
		t.Fatalf("retener a %s en %s: %v", sub, tenant, err)
	}
}

func bloqueoRetenido(blocker, blocked string) filaRetenida {
	b, _ := json.Marshal(map[string]string{"blocker_sub": blocker, "blocked_sub": blocked})
	return filaRetenida{kind: "person_block", payload: b}
}

func comoSuperusuario(ctx context.Context, t *testing.T, h *pgtest.Harness, sql string, args ...any) {
	t.Helper()
	conn, err := pgx.Connect(ctx, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func vallado(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "PST01"
}

// Alicia, congelada en acme, denuncia un vídeo de Bob en globex. Su denuncia es
// nueva: no está en nada de lo que se llevó la bóveda, así que entra.
//
// VISTO EN ROJO (2026-12-07): con la guarda de 0013, que vallaba a quien denuncia
// en todas sus organizaciones, Denunciar devolvía PST01 (409 en la API).
func TestValla_DenunciarEstandoCongeladaEntra(t *testing.T) {
	svc, acc, h := moderableConValla(t)
	ctx := ctxCorto(t)
	v := acc.conoce(videoEn(t, h.Pool, "globex", "bob", "public", "ready"), true)
	retener(ctx, t, h, "acme", "alicia")

	if err := svc.Denunciar(ctx, persona("alicia", "acme"), v.ID, NuevaDenuncia{Kind: DenunciaVideo, Reason: "spam"}); err != nil {
		t.Fatalf("denunciar estando congelada: %v", err)
	}
	traza, err := svc.Auditoria(ctx, administra("jefa", "globex"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(traza) != 1 || traza[0].Action != "report.created" {
		t.Fatalf("la traza de globex: %+v", traza)
	}
}

// Lo que Alicia denuncia estando congelada no está retenido, así que la purga por
// antigüedad se lo lleva como cualquier otra denuncia resuelta: guarda el extracto,
// el nombre y el texto de quien denuncia, y RetencionDenuncias es su plazo. La que
// se llevó la bóveda sigue hasta soltar, y no para el lote.
//
// VISTO EN ROJO (2026-12-07): con el filtro de antes, que se saltaba a toda persona
// con un estado fuera de legacy, no se purgaba ninguna de las dos.
func TestValla_LaPurgaDeDenunciasAlcanzaLasNuevas(t *testing.T) {
	svc, acc, h := moderableConValla(t)
	ctx := ctxCorto(t)
	alicia := persona("alicia", "acme")
	antes := acc.conoce(videoEn(t, h.Pool, "globex", "bob", "public", "ready"), true)
	despues := acc.conoce(videoEn(t, h.Pool, "globex", "bob", "public", "ready"), true)
	if err := svc.Denunciar(ctx, alicia, antes.ID, NuevaDenuncia{Kind: DenunciaVideo, Reason: "spam"}); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	denuncia := func(v Video) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := conn.QueryRow(ctx, `SELECT id FROM reports WHERE reporter_sub = 'alicia' AND video_id = $1`, v.ID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	retenida := denuncia(antes)
	payload, _ := json.Marshal(map[string]string{"id": retenida.String(), "tenant": "globex", "video_id": antes.ID.String(), "reporter_sub": "alicia"})
	retener(ctx, t, h, "acme", "alicia", filaRetenida{kind: "external_report", payload: payload})
	if err := svc.Denunciar(ctx, alicia, despues.ID, NuevaDenuncia{Kind: DenunciaVideo, Reason: "spam"}); err != nil {
		t.Fatal("denunciar estando congelada:", err)
	}
	nueva := denuncia(despues)
	// Las dos, resueltas hace más de un año. Por la exención de moderación: la
	// retenida no se deja tocar de otra forma.
	if _, err := conn.Exec(ctx, `SELECT set_config('app.cast_moderacion', 'on', false);
		UPDATE reports SET status = 'dismissed', resolved_by = 'jefa', resolved_at = now() - interval '13 months'
		 WHERE reporter_sub = 'alicia'`); err != nil {
		t.Fatal("resolverlas:", err)
	}

	n, err := svc.PurgarDenuncias(ctx)
	if err != nil {
		t.Fatal("la purga:", err)
	}
	filas, err := conn.Query(ctx, `SELECT id FROM reports WHERE reporter_sub = 'alicia'`)
	if err != nil {
		t.Fatal(err)
	}
	quedan, err := pgx.CollectRows(filas, pgx.RowTo[uuid.UUID])
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 || len(quedan) != 1 || quedan[0] != retenida {
		t.Fatalf("purgadas %d, quedan %v: quiero purgada la nueva (%s) y solo la retenida (%s)", n, quedan, nueva, retenida)
	}
}

// Bloquear con o contra alguien congelado entra si el bloqueo es nuevo, y quitarlo
// también. Lo que la bóveda se llevó sigue vallado hasta soltar: desbloquear un
// bloqueo retenido da PST01, y repetirlo no escribe nada.
//
// VISTO EN ROJO (2026-12-07): con la guarda de 0013, Alicia congelada no podía
// bloquear a Xavi (PST01); y sin la comprobación previa de bloquear, repetir el
// bloqueo retenido de Zoe, que es un ON CONFLICT DO NOTHING, daba PST01 porque el
// disparador BEFORE INSERT corre antes de ver el conflicto; con la guarda sin mirar
// la instantánea, desbloquear lo retenido pasaba.
func TestValla_BloquearConUnaPersonaCongelada(t *testing.T) {
	svc, acc, h := moderableConValla(t)
	ctx := ctxCorto(t)
	alicia, xavi := persona("alicia", "acme"), persona("xavi", "globex")
	deXavi := acc.conoce(videoEn(t, h.Pool, "globex", "xavi", "public", "ready"), true)
	deZoe := acc.conoce(videoEn(t, h.Pool, "globex", "zoe", "public", "ready"), true)
	// Un vídeo de Alicia en otra organización, donde sigue en legacy.
	deAlicia := acc.conoce(videoEn(t, h.Pool, "globex", "alicia", "public", "ready"), true)
	comoSuperusuario(ctx, t, h, `INSERT INTO person_blocks (blocker_sub, blocked_sub) VALUES ('alicia', 'zoe')`)
	retener(ctx, t, h, "acme", "alicia", bloqueoRetenido("alicia", "zoe"))

	if err := svc.Bloquear(ctx, alicia, deXavi.ID, "xavi", false); err != nil {
		t.Fatalf("alicia congelada bloquea a xavi: %v", err)
	}
	if err := svc.Bloquear(ctx, xavi, deAlicia.ID, "alicia", false); err != nil {
		t.Fatalf("xavi bloquea a alicia congelada: %v", err)
	}
	if err := svc.Desbloquear(ctx, alicia, "xavi"); err != nil {
		t.Fatalf("alicia quita el bloqueo que puso congelada: %v", err)
	}
	if err := svc.Bloquear(ctx, alicia, deZoe.ID, "zoe", false); err != nil {
		t.Fatalf("repetir un bloqueo retenido: %v", err)
	}
	// El retenido sigue: quitarlo cambiaría algo que la bóveda tiene copiado. Este
	// PST01 ya existía (la API lo traduce a 409 private_storage_frozen).
	if err := svc.Desbloquear(ctx, alicia, "zoe"); !vallado(err) {
		t.Fatalf("desbloquear lo retenido: %v", err)
	}
	if l, err := svc.Bloqueados(ctx, alicia); err != nil || len(l) != 1 || l[0].Sub != "zoe" {
		t.Fatalf("lista de alicia: %+v, %v", l, err)
	}
}

// La moderación cruza la valla: retirar un vídeo público de alguien congelado
// —que el comienzo no deja tener; aquí se fuerza— pasa, desde la organización y
// desde la plataforma, y la traza lo dice con `fuente_retenida`. Lo de alguien en
// legacy se audita igual que siempre, sin la marca.
//
// VISTO EN ROJO (2026-12-07): sin la exención (0017), retirar el vídeo de Alicia
// desde la organización daba PST01; con la marca puesta siempre, la retirada del
// vídeo de Carla salía con fuente_retenida.
func TestValla_LaModeracionCruzaLaValla(t *testing.T) {
	svc, acc, h := moderableConValla(t)
	ctx := ctxCorto(t)
	bob, jefa := persona("bob", "acme"), administra("jefa", "acme")
	operadora := Quien{Sub: "operadora", Tenant: "acme", Operador: true}
	uno := acc.conoce(videoEn(t, h.Pool, "acme", "alicia", "public", "ready"), true)
	otro := acc.conoce(videoEn(t, h.Pool, "acme", "alicia", "public", "ready"), true)
	deCarla := acc.conoce(videoEn(t, h.Pool, "acme", "carla", "public", "ready"), true)
	for _, v := range []Video{uno, otro, deCarla} {
		if err := svc.Denunciar(ctx, bob, v.ID, NuevaDenuncia{Kind: DenunciaVideo, Reason: "violence"}); err != nil {
			t.Fatal(err)
		}
	}
	retener(ctx, t, h, "acme", "alicia")
	denunciaDe := func(v Video) uuid.UUID {
		t.Helper()
		for _, d := range cola(ctx, t, svc, jefa, false) {
			if d.TargetID == v.ID.String() {
				return d.ID
			}
		}
		t.Fatalf("no hay denuncia abierta del vídeo %s", v.ID)
		return uuid.Nil
	}

	if err := svc.ResolverDenuncia(ctx, jefa, denunciaDe(uno), AccionRetirar); err != nil {
		t.Fatalf("la organización retira el vídeo de alguien congelado: %v", err)
	}
	if err := svc.ResolverDenunciaOperador(ctx, operadora, denunciaDe(otro), AccionDespublicar); err != nil {
		t.Fatalf("la operadora despublica el vídeo de alguien congelado: %v", err)
	}
	if err := svc.ResolverDenuncia(ctx, jefa, denunciaDe(deCarla), AccionRetirar); err != nil {
		t.Fatal(err)
	}

	visibilidades := map[uuid.UUID]string{}
	marcas := map[string]map[string]any{}
	err := svc.store.enOrg(ctx, "acme", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, visibility FROM videos`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id uuid.UUID
			var vis string
			if err := rows.Scan(&id, &vis); err != nil {
				return err
			}
			visibilidades[id] = vis
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `SELECT target, detail FROM moderation_audit WHERE action = 'report.actioned'`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var objetivo string
			var detalle map[string]any
			if err := rows.Scan(&objetivo, &detalle); err != nil {
				return err
			}
			marcas[objetivo] = detalle
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	if visibilidades[uno.ID] != "unlisted" || visibilidades[otro.ID] != "org" || visibilidades[deCarla.ID] != "unlisted" {
		t.Fatalf("visibilidades: %v", visibilidades)
	}
	if d := marcas["video:"+uno.ID.String()]; d["fuente_retenida"] != true || d["from"] != "org" {
		t.Fatalf("la traza de la organización: %v", d)
	}
	if d := marcas["video:"+otro.ID.String()]; d["fuente_retenida"] != true || d["from"] != "platform" {
		t.Fatalf("la traza de la operadora: %v", d)
	}
	if d := marcas["video:"+deCarla.ID.String()]; d == nil || d["fuente_retenida"] != nil {
		t.Fatalf("lo de alguien en legacy no lleva la marca: %v", d)
	}
	if ds := cola(ctx, t, svc, jefa, false); len(ds) != 0 {
		t.Fatalf("quedan abiertas: %+v", ds)
	}
}

// La exención es solo para el cambio exacto de moderación y solo con la variable:
// cualquier otro cambio de alguien congelado sigue vallado aunque la variable esté
// puesta. Y la marca que la guarda deja dentro de su función —que lleva su propio
// SET— sigue viva al volver, que es lo que lee la auditoría.
//
// VISTO EN ROJO (2026-12-07): con la exención aceptando cualquier escritura en
// cuanto `app.cast_moderacion` estaba puesta, todos los casos vallados pasaban; y
// sin exención (0017), los cambios exactos daban PST01.
func TestValla_LaModeracionSoloCruzaConSuCambioExacto(t *testing.T) {
	svc, acc, h := moderableConValla(t)
	ctx := ctxCorto(t)
	alicia := persona("alicia", "acme")
	publico := acc.conoce(videoEn(t, h.Pool, "acme", "alicia", "public", "ready"), true)
	deOrg := acc.conoce(videoEn(t, h.Pool, "acme", "alicia", "org", "ready"), false)
	deBob := acc.conoce(videoEn(t, h.Pool, "acme", "bob", "public", "ready"), true)
	c := comentar(ctx, t, svc, alicia, publico, "de alicia")
	otro := comentar(ctx, t, svc, alicia, publico, "otro de alicia")
	var conversion uuid.UUID
	if err := svc.store.enOrg(ctx, "acme", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			INSERT INTO video_conversions (tenant, owner_sub, video_id, format) VALUES ('acme', 'alicia', $1, 'mp4')
			RETURNING id`, publico.ID).Scan(&conversion)
	}); err != nil {
		t.Fatal(err)
	}
	retener(ctx, t, h, "acme", "alicia")

	escribir := func(moderacion bool, sql string, args ...any) (marca, mantenimiento string, err error) {
		err = svc.store.enOrg(ctx, "acme", func(tx pgx.Tx) error {
			if moderacion {
				if _, err := tx.Exec(ctx, `SELECT set_config('app.cast_moderacion', 'on', true)`); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, sql, args...); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `
				SELECT coalesce(current_setting('app.cast_moderacion_valla', true), ''),
				       coalesce(current_setting('app.maintenance', true), '')`).Scan(&marca, &mantenimiento)
		})
		return marca, mantenimiento, err
	}

	for _, caso := range []struct {
		nombre     string
		moderacion bool
		sql        string
		args       []any
	}{
		{"cambiar el título", true, `UPDATE videos SET title = 'otro' WHERE id = $1`, []any{publico.ID}},
		{"subir la visibilidad de org a public", true, `UPDATE videos SET visibility = 'public', updated_at = now() WHERE id = $1`, []any{deOrg.ID}},
		{"retirar y cambiar algo más", true, `UPDATE videos SET visibility = 'unlisted', title = 'otro' WHERE id = $1`, []any{publico.ID}},
		{"borrar el vídeo", true, `DELETE FROM videos WHERE id = $1`, []any{publico.ID}},
		{"un comentario nuevo de la congelada", true, `INSERT INTO comments (tenant, video_id, author_sub, body) VALUES ('acme', $1, 'alicia', 'nuevo')`, []any{deBob.ID}},
		{"borrar un comentario cambiándolo", true, `UPDATE comments SET deleted_at = now(), body = 'cambiado' WHERE id = $1`, []any{c.ID}},
		{"una conversión, que no es moderación", true, `UPDATE video_conversions SET status = 'failed', updated_at = now() WHERE id = $1`, []any{conversion}},
		{"retirar sin la variable", false, `UPDATE videos SET visibility = 'unlisted', updated_at = now() WHERE id = $1`, []any{publico.ID}},
	} {
		if _, _, err := escribir(caso.moderacion, caso.sql, caso.args...); !vallado(err) {
			t.Errorf("%s: %v", caso.nombre, err)
		}
	}

	for _, caso := range []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"retirar", `UPDATE videos SET visibility = 'unlisted', updated_at = now() WHERE id = $1`, []any{publico.ID}},
		{"borrar un comentario", `UPDATE comments SET deleted_at = now() WHERE id = $1`, []any{otro.ID}},
	} {
		marca, mantenimiento, err := escribir(true, caso.sql, caso.args...)
		if err != nil || marca != "on" || mantenimiento == "on" {
			t.Errorf("%s: marca %q, mantenimiento %q, %v", caso.nombre, marca, mantenimiento, err)
		}
	}
}
