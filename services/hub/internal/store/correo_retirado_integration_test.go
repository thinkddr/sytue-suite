// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build integration

package store_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	"git.sytue.eu/sytue/one/services/hub/internal/domain"
	"git.sytue.eu/sytue/one/services/hub/internal/notify"
	"git.sytue.eu/sytue/one/services/hub/internal/store"
)

// avisoDeCorreo es el que deja Mail al entrar un mensaje: remitente en el título y
// asunto en el cuerpo.
func avisoDeCorreo(subject, asunto string) domain.NewNotification {
	n := sampleNotification(subject, "Nuevo correo de Luis")
	n.Source, n.Type, n.Body = domain.SourceMail, "mail.message.received", asunto
	return n
}

// avisoDeBuzon es de Mail también, y no lleva nada de ningún mensaje.
func avisoDeBuzon(subject string) domain.NewNotification {
	n := sampleNotification(subject, "Acceso a un buzón compartido")
	n.Source, n.Type = domain.SourceMail, "mail.access.granted"
	return n
}

// Mail retira la copia antigua de ana: en ninguno de los tres sitios en los que el Hub
// guarda un aviso queda el remitente ni el asunto, y lo demás está como estaba.
func TestRetirarAvisosDeCorreo(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	st := store.New(h.Pool)
	svc := notify.NewService(st, notify.NewHub(8))
	acme, globex := tenantCtx("acme"), tenantCtx("globex")
	admin, err := pgx.Connect(acme, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(acme) }()
	count := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := admin.QueryRow(acme, q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := admin.Exec(acme, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	crear := func(ctx context.Context, n domain.NewNotification) uuid.UUID {
		t.Helper()
		out, err := svc.Create(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		return out.ID
	}
	// conCorreo cuenta, sin RLS, las filas con el asunto `s` en los tres sitios.
	conCorreo := func(tenant, subject, s string) int {
		t.Helper()
		return count(`SELECT (SELECT count(*) FROM notifications WHERE tenant=$1 AND subject=$2 AND body=$3)
		  + (SELECT count(*) FROM hub_private_notices WHERE tenant=$1 AND subject=$2 AND body=$3)
		  + (SELECT count(*) FROM hub_private_storage_snapshot WHERE tenant=$1 AND owner_sub=$2 AND position(convert_to($3,'UTF8') IN payload) > 0)`,
			tenant, subject, s)
	}
	retirar := func(subject string, hasta time.Time, quiero int64) {
		t.Helper()
		if n, err := st.RetirarAvisosDeCorreo(acme, subject, hasta); err != nil || n != quiero {
			t.Fatalf("retirar los de %s: %d (%v), quiero %d", subject, n, err, quiero)
		}
	}

	// Ana, con dos de correo (uno leído), uno de Drive y uno del buzón compartido. Bea y
	// la ana de globex, con el suyo.
	leido := crear(acme, avisoDeCorreo("ana", "secreto"))
	exec(`UPDATE notifications SET read=true, read_at=now() WHERE id=$1`, leido)
	crear(acme, avisoDeCorreo("ana", "secreto"))
	deDrive := sampleNotification("ana", "de Drive")
	drive, buzon := crear(acme, deDrive), crear(acme, avisoDeBuzon("ana"))
	crear(acme, avisoDeCorreo("bea", "secreto"))
	crear(globex, avisoDeCorreo("ana", "secreto"))
	quedanLosDemas := func() {
		t.Helper()
		if n := count(`SELECT count(*) FROM notifications WHERE id = ANY($1)`, []uuid.UUID{drive, buzon}); n != 2 {
			t.Fatalf("quedan %d de los 2 avisos que no son de un mensaje", n)
		}
		if conCorreo("acme", "bea", "secreto") != 1 || conCorreo("globex", "ana", "secreto") != 1 {
			t.Fatal("se borró lo de otra persona o lo de otra organización")
		}
	}

	epoch := uuid.New()
	if state, err := st.BeginPrivateStorageMigration(acme, "ana", epoch); err != nil || state.Rows != 4 {
		t.Fatalf("congelar: %+v %v", state, err)
	}
	crear(acme, avisoDeCorreo("ana", "secreto")) // espera en la copia
	copiaDrive := crear(acme, deDrive)
	if n := conCorreo("acme", "ana", "secreto"); n != 5 {
		t.Fatalf("la siembra deja %d filas con el asunto, quiero 5", n)
	}

	// Un evento anterior al correo no se lleva nada: el que llega tarde lleva su fecha.
	retirar("ana", time.Now().Add(-time.Hour), 0)
	if n := conCorreo("acme", "ana", "secreto"); n != 5 {
		t.Fatalf("un evento anterior al correo dejó %d filas, quiero las 5", n)
	}

	retirar("ana", time.Now().Add(time.Minute), 3)
	if n := conCorreo("acme", "ana", "secreto"); n != 0 {
		t.Fatalf("quedan %d filas con el asunto", n)
	}
	if n := count(`SELECT count(*) FROM hub_private_storage_snapshot WHERE position(convert_to('Luis','UTF8') IN payload) > 0`); n != 0 {
		t.Fatalf("la captura guarda el remitente en %d filas", n)
	}
	quedanLosDemas()
	if count(`SELECT count(*) FROM hub_private_notices WHERE id=$1`, copiaDrive) != 1 {
		t.Fatal("se borró la copia de un aviso de Drive")
	}
	retirar("ana", time.Now().Add(time.Minute), 0) // repetido

	// La captura sigue sirviendo a quien la lea: las filas declaradas al congelar y cada
	// cuerpo con su tamaño y su huella; solo las dos de correo están vacías.
	page, err := st.PrivateStorageSourcePage(acme, "ana", epoch, storage.LegacySourceCursor{}, storage.MaxLegacySourceRows)
	if err != nil || len(page.Rows) != 4 {
		t.Fatalf("la página de la captura: %d filas (%v), quiero 4", len(page.Rows), err)
	}
	vacias := 0
	for _, row := range page.Rows {
		_, body, err := st.OpenPrivateStorageSource(acme, "ana", epoch, row.Kind, row.ID)
		if err != nil {
			t.Fatalf("abrir %s: %v", row.ID, err)
		}
		b, err := io.ReadAll(body)
		_ = body.Close()
		if err != nil || int64(len(b)) != row.Size {
			t.Fatalf("leer %s: %d bytes de %d (%v)", row.ID, len(b), row.Size, err)
		}
		if string(b) == "{}" {
			vacias++
		}
	}
	if vacias != 2 {
		t.Fatalf("%d filas vacías en la captura, quiero las 2 de correo", vacias)
	}

	// Al soltar vuelve la copia de Drive, y ninguno de correo.
	scope := storage.Scope{Tenant: "acme", Subject: "ana", Product: "hub"}
	if err := st.ReleasePrivateStorage(acme, scope, pg.PrivateStorageRelease{Epoch: epoch, AuthTime: time.Now(), AMR: []string{"pwd"}}); err != nil {
		t.Fatal(err)
	}
	if conCorreo("acme", "ana", "secreto") != 0 || count(`SELECT count(*) FROM notifications WHERE id=$1`, copiaDrive) != 1 {
		t.Fatal("soltar la fuente devolvió un aviso de correo o perdió el de Drive")
	}
	quedanLosDemas()

	// Bea soltó antes de que Mail retirara lo suyo: su captura antigua también se vacía.
	deBea := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(acme, "bea", deBea); err != nil {
		t.Fatal(err)
	}
	if err := st.ReleasePrivateStorage(acme, storage.Scope{Tenant: "acme", Subject: "bea", Product: "hub"},
		pg.PrivateStorageRelease{Epoch: deBea, AuthTime: time.Now(), AMR: []string{"pwd"}}); err != nil {
		t.Fatal(err)
	}
	if n := conCorreo("acme", "bea", "secreto"); n != 2 {
		t.Fatalf("bea tiene el asunto en %d filas, quiero 2 (la viva y la captura soltada)", n)
	}
	retirar("bea", time.Now().Add(time.Minute), 1)
	if n := conCorreo("acme", "bea", "secreto"); n != 0 {
		t.Fatalf("a bea le quedan %d filas con el asunto", n)
	}
}

// La puerta que abre la 0022 es de UNA persona, de los avisos de un mensaje y de vaciar:
// con la fuente congelada, todo lo demás sigue cerrado, con la llave o sin ella.
func TestLaLlaveDeCorreoRetiradoSoloAbreLoSuyo(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	st := store.New(h.Pool)
	acme := tenantCtx("acme")
	for _, n := range []domain.NewNotification{avisoDeCorreo("ana", "secreto"), avisoDeBuzon("ana"), sampleNotification("ana", "de Drive")} {
		if _, err := st.CreateNotification(acme, n); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.BeginPrivateStorageMigration(acme, "ana", uuid.New()); err != nil {
		t.Fatal(err)
	}
	const (
		borrarCorreo = `DELETE FROM notifications WHERE type='mail.message.received'`
		vaciar       = `UPDATE hub_private_storage_snapshot SET payload='{}'::bytea WHERE convert_from(payload,'UTF8')::jsonb->>'type'='mail.message.received'`
		cerrado      = "PST01"
	)
	for _, c := range []struct {
		nombre, llave, sql, codigo string
		filas                      int64
	}{
		{"borrar sin llave", ``, borrarCorreo, cerrado, 0},
		{"borrar con la llave de bea", `["acme", "bea"]`, borrarCorreo, cerrado, 0},
		{"borrar con la llave de otra organización", `["globex", "ana"]`, borrarCorreo, cerrado, 0},
		{"borrar", `["acme", "ana"]`, borrarCorreo, "", 1},
		{"borrar el del buzón compartido", `["acme", "ana"]`, `DELETE FROM notifications WHERE type='mail.access.granted'`, cerrado, 0},
		{"borrar el de Drive", `["acme", "ana"]`, `DELETE FROM notifications WHERE source='drive'`, cerrado, 0},
		{"marcar leído", `["acme", "ana"]`, `UPDATE notifications SET read=true WHERE type='mail.message.received'`, cerrado, 0},
		{"vaciar la captura sin llave", ``, vaciar, "", 0}, // la política no la enseña
		{"vaciar la captura", `["acme", "ana"]`, vaciar, "", 1},
		{"reescribir la captura", `["acme", "ana"]`, `UPDATE hub_private_storage_snapshot SET payload='{"a":1}'::bytea`, "42501", 0},
		{"borrar la captura", `["acme", "ana"]`, `DELETE FROM hub_private_storage_snapshot`, "", 0}, // no hay política de DELETE
	} {
		t.Run(c.nombre, func(t *testing.T) {
			var filas int64
			err := h.Pool.InTx(acme, func(tx pgx.Tx) error {
				if _, err := tx.Exec(acme, `SELECT set_config('app.tenant','acme',true), set_config('app.owner_sub','ana',true), set_config('app.hub_correo_retirado',$1,true)`, c.llave); err != nil {
					return err
				}
				tag, err := tx.Exec(acme, c.sql)
				if err != nil {
					return err
				}
				filas = tag.RowsAffected()
				return errDeshacer
			})
			if errors.Is(err, errDeshacer) {
				err = nil
			}
			if codigoSQL(err) != c.codigo || (c.codigo == "" && err != nil) || filas != c.filas {
				t.Fatalf("%d filas y código %q (%v), quiero %d y %q", filas, codigoSQL(err), err, c.filas, c.codigo)
			}
		})
	}
}

// errDeshacer termina la transacción de cada caso sin guardar nada.
var errDeshacer = errors.New("deshacer")

// Un aviso de correo sin leer caduca; los sin leer de las demás apps, no. Lo congelado se
// salta sin tumbar el lote, y las copias que esperan no son parte de lo congelado.
func TestPurgarCorreoSinLeer(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	st := store.New(h.Pool)
	svc := notify.NewService(st, notify.NewHub(8))
	acme := tenantCtx("acme")
	admin, err := pgx.Connect(acme, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(acme) }()
	// De un aviso escrito no se cambia la fecha (0006) salvo en una fusión: esta
	// conexión, que solo siembra y cuenta, se hace pasar por una.
	if _, err := admin.Exec(acme, `SELECT set_config('app.merge','on',false)`); err != nil {
		t.Fatal(err)
	}
	ids := map[string]uuid.UUID{}
	crear := func(nombre string, n domain.NewNotification, dias int) {
		t.Helper()
		out, err := svc.Create(acme, n)
		if err != nil {
			t.Fatal(err)
		}
		ids[nombre] = out.ID
		for _, tabla := range []string{"notifications", "hub_private_notices"} {
			if _, err := admin.Exec(acme, `UPDATE `+tabla+` SET created_at = now() - make_interval(days => $2) WHERE id = $1`, out.ID, dias); err != nil {
				t.Fatal(err)
			}
		}
	}
	crear("correo viejo", avisoDeCorreo("bea", "a"), 91)
	crear("correo reciente", avisoDeCorreo("bea", "b"), 89)
	crear("drive viejo", sampleNotification("bea", "c"), 91)
	crear("correo viejo leído", avisoDeCorreo("bea", "d"), 91)
	if _, err := admin.Exec(acme, `UPDATE notifications SET read=true, read_at=now() WHERE id=$1`, ids["correo viejo leído"]); err != nil {
		t.Fatal(err)
	}
	crear("congelado viejo", avisoDeCorreo("ana", "e"), 91)
	if _, err := st.BeginPrivateStorageMigration(acme, "ana", uuid.New()); err != nil {
		t.Fatal(err)
	}
	crear("copia vieja", avisoDeCorreo("ana", "f"), 91)
	crear("copia reciente", avisoDeCorreo("ana", "g"), 89)
	crear("copia vieja de drive", sampleNotification("ana", "h"), 91)

	n, err := st.PurgarCorreoSinLeer(context.Background(), time.Now().Add(-90*24*time.Hour))
	if err != nil || n != 2 {
		t.Fatalf("purgó %d (%v), quiero 2", n, err)
	}
	for nombre, id := range ids {
		var quedan int
		if err := admin.QueryRow(acme, `SELECT (SELECT count(*) FROM notifications WHERE id=$1) + (SELECT count(*) FROM hub_private_notices WHERE id=$1)`, id).Scan(&quedan); err != nil {
			t.Fatal(err)
		}
		if purgado := nombre == "correo viejo" || nombre == "copia vieja"; purgado != (quedan == 0) {
			t.Errorf("%s: quedan %d", nombre, quedan)
		}
	}
}
