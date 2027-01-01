// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"bytes"
	"context"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// filaDe devuelve el sobre `kind` de la persona (o falla si no está).
func filaDe(ctx context.Context, t *testing.T, st *store.Store, userID, kind string) store.UnlockEnvelopeRow {
	t.Helper()
	rows, err := st.UnlockEnvelopes(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Kind == kind {
			return r
		}
	}
	t.Fatalf("la persona no tiene sobre %s: %+v", kind, rows)
	return store.UnlockEnvelopeRow{}
}

// Cambiar el hash marca caducado el sobre de contraseña de la clave de desbloqueo
// (mig 0135) en la misma sentencia, SIN borrarlo: sigue con su contenido y su huella
// (en la duda no se borra). El de la passkey no se toca. Volver a cerrarlo con la
// contraseña nueva quita la marca, y la contraseña temporal de la plataforma marca
// igual que las demás.
func TestCambiarElHashCaducaElSobreDeContrasenaSinBorrarlo(t *testing.T) {
	t.Parallel()
	st, ctx := newStore(t)
	ana := seedUser(ctx, t, st, "ana@caducado.example")
	sobre := []byte(`{"v":1,"kind":"password","contenido":"el-de-antes"}`)
	// Sin contraseña todavía (seedUser): el hash vigente es "".
	if err := st.PutUnlockEnvelope(ctx, ana.ID, "password", "", "huella", sobre, false, &store.VigenciaDeContrasena{}); err != nil {
		t.Fatal(err)
	}
	if err := st.PutUnlockEnvelope(ctx, ana.ID, "passkey", "Y3JlZA", "huella", []byte(`{"v":1,"kind":"passkey"}`), false, nil); err != nil {
		t.Fatal(err)
	}
	if filaDe(ctx, t, st, ana.ID, "password").Caducado {
		t.Fatal("un sobre recién guardado nace caducado")
	}

	if err := st.SetPassword(ctx, nil, ana.ID, hashOf("nueva")); err != nil {
		t.Fatal(err)
	}
	pw := filaDe(ctx, t, st, ana.ID, "password")
	if !pw.Caducado {
		t.Fatal("restablecer la contraseña no marcó caducado su sobre")
	}
	if pw.Hint != "huella" || !bytes.Contains(pw.Envelope, []byte("el-de-antes")) {
		t.Fatalf("el sobre caducado perdió su contenido o su huella: %+v", pw)
	}
	if filaDe(ctx, t, st, ana.ID, "passkey").Caducado {
		t.Fatal("restablecer la contraseña marcó el sobre de una passkey")
	}

	if err := st.PutUnlockEnvelope(ctx, ana.ID, "password", "", "huella", []byte(`{"v":1,"kind":"password","contenido":"el-nuevo"}`), false,
		&store.VigenciaDeContrasena{Hash: hashOf("nueva")}); err != nil {
		t.Fatal(err)
	}
	if filaDe(ctx, t, st, ana.ID, "password").Caducado {
		t.Fatal("volver a cerrarlo con la contraseña nueva no quitó la marca")
	}

	if err := st.SetTemporaryPassword(ctx, nil, ana.ID, hashOf("temporal")); err != nil {
		t.Fatal(err)
	}
	if !filaDe(ctx, t, st, ana.ID, "password").Caducado {
		t.Fatal("la contraseña temporal de la plataforma no marcó caducado el sobre")
	}

	// Una cuenta sin sobres: cambiar el hash no falla ni crea nada.
	bea := seedUser(ctx, t, st, "bea@caducado.example")
	if err := st.SetPassword(ctx, nil, bea.ID, hashOf("suya")); err != nil {
		t.Fatal(err)
	}
	if rows, err := st.UnlockEnvelopes(ctx, bea.ID); err != nil || len(rows) != 0 {
		t.Fatalf("sin sobres quedan %d filas (%v)", len(rows), err)
	}
	if u, err := st.GetUserByID(ctx, bea.ID); err != nil || u.PasswordHash != hashOf("suya") {
		t.Fatalf("el hash no cambió: %v", err)
	}
}

// Bajar la 0135 con sobres marcados los volvería a dar por buenos: quitar la última
// passkey con sobre dejaría los datos cifrados sin abrir donde no lo estén ya, sin
// aviso. La bajada se niega mientras quede alguno, y sin ninguno quita la columna.
func TestBajarLa0135SeNiegaConSobresCaducados(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st, ctx := store.New(h.Pool), context.Background()
	ana := seedUser(ctx, t, st, "ana@bajada.example")
	if err := st.PutUnlockEnvelope(ctx, ana.ID, "password", "", "huella", []byte(`{"v":1}`), false, &store.VigenciaDeContrasena{}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPassword(ctx, nil, ana.ID, hashOf("nueva")); err != nil {
		t.Fatal(err)
	}
	bajada, err := fs.ReadFile(db.Migrations, "migrations/0135_sobre_de_contrasena_caducado.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	if _, err := conn.Exec(ctx, string(bajada)); err == nil {
		t.Fatal("la bajada de la 0135 se hizo con un sobre marcado como caducado")
	}
	if _, err := conn.Exec(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	if !filaDe(ctx, t, st, ana.ID, "password").Caducado {
		t.Fatal("la bajada negada se llevó la marca")
	}

	// Vuelto a cerrar, ya no queda ninguno marcado y la bajada sale.
	if err := st.PutUnlockEnvelope(ctx, ana.ID, "password", "", "huella", []byte(`{"v":1,"nuevo":true}`), false,
		&store.VigenciaDeContrasena{Hash: hashOf("nueva")}); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, string(bajada)); err != nil {
		t.Fatalf("bajada sin sobres marcados: %v", err)
	}
	var columnas int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
		WHERE table_name = 'e2e_unlock_envelopes' AND column_name = 'stale_at'`).Scan(&columnas); err != nil {
		t.Fatal(err)
	}
	if columnas != 0 {
		t.Fatal("la bajada no quitó stale_at")
	}
}

// Un sobre de contraseña solo se guarda sin marca si la contraseña de la cuenta sigue
// siendo la de cuando llegó la petición y la sesión que lo manda sigue viva. Si no, se
// guarda marcado: lo cerró alguien con una contraseña que ya no es la de la cuenta.
//
// Y la carrera que esto cierra: un PUT que pasó la comprobación de sesión antes de
// «olvidé mi contraseña» y escribía después, con la marca quitada, el sobre cerrado
// con la de antes. Aquí el restablecimiento se queda a medias en su transacción (con
// la fila de la persona tomada) mientras el PUT llega; el PUT espera a que confirme y,
// al seguir, ya ve el hash nuevo y la sesión cerrada.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay.
func TestUnSobreDeContrasenaConLaContrasenaDeAntesQuedaMarcado(t *testing.T) {
	t.Parallel()
	st, ctx := newStore(t)
	ana := seedUser(ctx, t, st, "ana@carrera.example")
	if err := st.SetPassword(ctx, nil, ana.ID, hashOf("primera")); err != nil {
		t.Fatal(err)
	}
	sesion, err := st.InsertSession(ctx, nil, domain.Session{
		TokenHash: hashOf("cookie-de-ana"), UserID: ana.ID, AuthTime: time.Now(), AMR: []string{"pwd"},
		ExpiresAt: time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	guardar := func(contenido, hash, sesionID string) error {
		return st.PutUnlockEnvelope(ctx, ana.ID, "password", "", "huella",
			[]byte(`{"v":1,"kind":"password","contenido":"`+contenido+`"}`), false,
			&store.VigenciaDeContrasena{Hash: hash, SesionID: sesionID})
	}

	// Con la contraseña y la sesión de ahora, sin marca.
	if err := guardar("bueno", hashOf("primera"), sesion); err != nil {
		t.Fatal(err)
	}
	if filaDe(ctx, t, st, ana.ID, "password").Caducado {
		t.Fatal("un sobre con la contraseña y la sesión de ahora salió marcado")
	}
	// Con un hash que ya no es el de la cuenta, se guarda marcado.
	if err := guardar("de-otra", hashOf("otra"), sesion); err != nil {
		t.Fatal(err)
	}
	if pw := filaDe(ctx, t, st, ana.ID, "password"); !pw.Caducado || !bytes.Contains(pw.Envelope, []byte("de-otra")) {
		t.Fatalf("un sobre con otra contraseña tenía que guardarse marcado: %+v", pw)
	}
	// Una sesión que no existe tampoco lo deja como bueno.
	if err := guardar("sin-sesion", hashOf("primera"), "6f0e5c1a-1d2b-4f61-8a3e-0b7f2c9d4e15"); err != nil {
		t.Fatal(err)
	}
	if !filaDe(ctx, t, st, ana.ID, "password").Caducado {
		t.Fatal("un sobre de una sesión que no existe quitó la marca")
	}
	if err := guardar("bueno-otra-vez", hashOf("primera"), sesion); err != nil {
		t.Fatal(err)
	}

	// La carrera: el restablecimiento toma la fila y se queda a medias.
	tomado, seguir, hecho := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		hecho <- st.InTx(ctx, func(q pg.Querier) error {
			if err := st.SetPassword(ctx, q, ana.ID, hashOf("segunda")); err != nil {
				return err
			}
			if _, err := st.RevokeAllUserSessions(ctx, q, ana.ID); err != nil {
				return err
			}
			close(tomado)
			<-seguir
			return nil
		})
	}()
	<-tomado
	put := make(chan error, 1)
	go func() { put <- guardar("cerrado-con-la-primera", hashOf("primera"), sesion) }()
	select {
	case err := <-put:
		close(seguir)
		<-hecho
		t.Fatalf("el PUT no esperó al restablecimiento en curso (%v)", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(seguir)
	if err := <-hecho; err != nil {
		t.Fatal(err)
	}
	if err := <-put; err != nil {
		t.Fatal(err)
	}
	pw := filaDe(ctx, t, st, ana.ID, "password")
	if !pw.Caducado || !bytes.Contains(pw.Envelope, []byte("cerrado-con-la-primera")) {
		t.Fatalf("el sobre cerrado con la contraseña de antes quedó como bueno tras el restablecimiento: %+v", pw)
	}
}

// La 0135 marca, desde la auditoría, los sobres de contraseña que ya habían caducado
// antes de que existiera la marca, y solo los que no dejan duda: un cambio de
// contraseña de la MISMA persona estrictamente posterior al sobre. Lo vuelto a cerrar
// después, la contraseña temporal de la plataforma (su auditoría nombra a la persona
// por el correo, en texto libre), lo que no tiene auditoría y la misma hora se quedan
// sin marca, con el aviso de siempre. El sobre de una passkey nunca se marca.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay.
func TestLa0135MarcaLosSobresQueCaducaronAntes(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st, ctx := store.New(h.Pool), context.Background()
	leer := func(nombre string) string {
		t.Helper()
		b, err := fs.ReadFile(db.Migrations, "migrations/0135_sobre_de_contrasena_caducado."+nombre+".sql")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	conn, err := pgx.Connect(ctx, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	// Antes de la 0135: sin sobres todavía, la bajada sale.
	if _, err := conn.Exec(ctx, leer("down")); err != nil {
		t.Fatalf("bajada de la 0135: %v", err)
	}

	sobre := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	despues, antes := sobre.Add(time.Hour), sobre.Add(-time.Hour)
	guardar := func(userID, kind, cred string, cuando time.Time) {
		t.Helper()
		if _, err := conn.Exec(ctx, `INSERT INTO e2e_unlock_envelopes (user_id, kind, credential_id, hint, envelope, updated_at)
			VALUES ($1, $2, $3, 'huella', '{"v":1}', $4)`, userID, kind, cred, cuando); err != nil {
			t.Fatal(err)
		}
	}
	auditar := func(actor *string, action, target string, cuando time.Time) {
		t.Helper()
		if _, err := conn.Exec(ctx, `INSERT INTO audit_log (occurred_at, actor_id, action, target)
			VALUES ($1, $2::uuid, $3, nullif($4, ''))`, cuando, actor, action, target); err != nil {
			t.Fatal(err)
		}
	}
	persona := func(nombre string) string {
		return seedUser(ctx, t, st, nombre+"@antes-de-la-0135.example").ID
	}
	admin := persona("admin")

	olvido := persona("olvido")
	guardar(olvido, "password", "", sobre)
	guardar(olvido, "passkey", "Y3JlZA", sobre)
	auditar(&olvido, "auth.password.reset_completed", "", despues)

	porAdmin := persona("por-admin")
	guardar(porAdmin, "password", "", sobre)
	auditar(&admin, "user.password.reset", strings.ToUpper(porAdmin), despues)

	sinSobreNuevo := persona("cambio-sin-sobre")
	guardar(sinSobreNuevo, "password", "", sobre)
	auditar(&sinSobreNuevo, "user.password.changed", "", despues)

	recerrado := persona("recerrado")
	guardar(recerrado, "password", "", despues)
	auditar(&recerrado, "auth.password.reset_completed", "", sobre)

	temporal := persona("temporal")
	guardar(temporal, "password", "", sobre)
	auditar(&admin, "platform.user.password_temporary", "temporal@antes-de-la-0135.example: soporte", despues)

	sinAuditoria := persona("sin-auditoria")
	guardar(sinAuditoria, "password", "", sobre)
	auditar(&admin, "user.password.reset", olvido, despues) // de otra persona

	mismaHora := persona("misma-hora")
	guardar(mismaHora, "password", "", sobre)
	auditar(&mismaHora, "user.password.changed", "", sobre)

	viejo := persona("viejo")
	guardar(viejo, "password", "", sobre)
	auditar(&viejo, "auth.password.reset_completed", "", antes)

	if _, err := conn.Exec(ctx, leer("up")); err != nil {
		t.Fatalf("subida de la 0135: %v", err)
	}
	marca := func(userID, kind string) *time.Time {
		t.Helper()
		var desde *time.Time
		if err := conn.QueryRow(ctx, `SELECT stale_at FROM e2e_unlock_envelopes WHERE user_id = $1 AND kind = $2`,
			userID, kind).Scan(&desde); err != nil {
			t.Fatal(err)
		}
		return desde
	}
	for nombre, id := range map[string]string{"olvido": olvido, "por-admin": porAdmin, "cambio-sin-sobre": sinSobreNuevo} {
		if desde := marca(id, "password"); desde == nil || !desde.Equal(despues) {
			t.Errorf("%s: el sobre cerrado antes del cambio tenía que quedar marcado desde %v: %v", nombre, despues, desde)
		}
	}
	sinCerteza := map[string]string{
		"recerrado": recerrado, "temporal": temporal, "sin-auditoria": sinAuditoria,
		"misma-hora": mismaHora, "viejo": viejo,
	}
	for nombre, id := range sinCerteza {
		if desde := marca(id, "password"); desde != nil {
			t.Errorf("%s: sin certeza de que caducó, y quedó marcado desde %v", nombre, desde)
		}
	}
	if desde := marca(olvido, "passkey"); desde != nil {
		t.Errorf("el sobre de una passkey quedó marcado desde %v", desde)
	}
}
