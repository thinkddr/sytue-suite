// SPDX-License-Identifier: Apache-2.0

//go:build integration

// H1: lo privado de Mail en la purga del tenant y en la supresión RGPD
// (correo_privado_de_bajas.go, mail 0047).
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.
package http

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	castdb "git.sytue.eu/sytue/one/services/cast/db"
	docsdb "git.sytue.eu/sytue/one/services/docs/db"
	drivedb "git.sytue.eu/sytue/one/services/drive/db"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
	maildb "git.sytue.eu/sytue/one/services/mail/db"
	roomsdb "git.sytue.eu/sytue/one/services/rooms/db"
)

// correoCongelado deja a `owner` con su cuenta de Mail en `tenant` congelada en la
// bóveda, con una entrega en cola de antes de congelarla y su captura. Por SQL,
// como lo dejaría BeginPrivateStorageMigration: el store de Mail es interno a su
// servicio. Devuelve el id de la entrega.
func correoCongelado(t *testing.T, admin *pg.Pool, tenant, owner string) string {
	t.Helper()
	ctx := context.Background()
	var cuenta, cola string
	if err := admin.QueryRow(ctx, `INSERT INTO accounts (tenant, subject, address) VALUES ($1, $2, $2 || '@' || $1 || '.test') RETURNING id::text`,
		tenant, owner).Scan(&cuenta); err != nil {
		t.Fatal(err)
	}
	// Antes de congelar: el guardián de `outbound` le crea su fila de estado en legacy.
	if err := admin.QueryRow(ctx, `INSERT INTO outbound (tenant, account_id, mail_from, recipients, blob_key, subject)
	    VALUES ($1, $2::uuid, 'quien@' || $1 || '.test', ARRAY['bob@example.test'], 'cola.eml', 'ASUNTO') RETURNING id::text`,
		tenant, cuenta).Scan(&cola); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO mail_private_storage_states (tenant, account_id, owner_sub, mode, epoch, started_at)
	    VALUES ($1, $2::uuid, $3, 'frozen', gen_random_uuid(), now())
	    ON CONFLICT (tenant, account_id) DO UPDATE SET mode = 'frozen', epoch = EXCLUDED.epoch, started_at = EXCLUDED.started_at`,
		tenant, cuenta, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO mail_private_storage_source (tenant, account_id, owner_sub, epoch, kind, id, payload, size_bytes, sha256)
	    SELECT tenant, account_id, owner_sub, epoch, 'account', account_id::text, '\x7b7d'::bytea, 2, encode(sha256('\x7b7d'::bytea), 'hex')
	    FROM mail_private_storage_states WHERE tenant = $1 AND account_id = $2::uuid`, tenant, cuenta); err != nil {
		t.Fatal(err)
	}
	return cola
}

// entradaDeMail inscribe a `owner` en la entrada privada de Mail de `tenant`: plan
// de clave (y su ámbito, que crea el guardián de época) y aparato
// (entradaPrivadaDe, la misma inscripción que en el Hub y en Calendar).
func entradaDeMail(t *testing.T, admin *pg.Pool, tenant, owner string) {
	t.Helper()
	entradaPrivadaDe(t, admin, "mail", tenant, owner, false)
}

// filasDeEntradaDeMail cuenta, sin RLS, lo que `tenant` tiene en la entrada privada.
func filasDeEntradaDeMail(t *testing.T, admin *pg.Pool, tenant string) int {
	t.Helper()
	return contarEnMail(t, admin, `SELECT (SELECT count(*) FROM private_ingress_key_plans WHERE tenant=$1)
	  + (SELECT count(*) FROM private_ingress_devices WHERE tenant=$1)
	  + (SELECT count(*) FROM private_ingress_scopes WHERE tenant=$1)`, tenant)
}

func contarEnMail(t *testing.T, admin *pg.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := admin.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// La purga del tenant ya no se queda retenida en Mail por una cuenta congelada:
// el contrato del correo privado la borra antes, cancela su cola y lo cuenta en el
// progreso. Su entrada privada también, por el camino de producción
// (purgarEnServicio): los contratos de la base, el del correo con la llave común de
// Mail, y luego la llave del tenant entero y las pasadas de PurgarTenant. En otra
// base que no es Mail, el contrato no existe.
func TestLaPurgaDelTenantBorraElCorreoPrivado(t *testing.T) {
	ctx := context.Background()
	h := pgtest.New(t, maildb.Migrations, maildb.MigrationsDir)
	admin := h.PoolSinRLS(t)
	correoCongelado(t, admin, sePurga, "ana")
	correoCongelado(t, admin, seQueda, "ana")
	entradaDeMail(t, admin, sePurga, "ana")
	entradaDeMail(t, admin, seQueda, "ana")
	if n := filasDeEntradaDeMail(t, admin, sePurga); n != 3 {
		t.Fatalf("la siembra dejó %d filas de entrada, no 3", n)
	}

	e := purgarEnServicio(ctx, sePurga, "mail", store.ProgresoServicio{}, abrirUna(h.Pool), true)
	if e.Retenido != "" || e.Error != "" || !e.BaseVacia {
		t.Fatalf("la purga de Mail con una cuenta congelada: %+v", e)
	}
	if e.CorreoPrivado == 0 || e.EnviosCancelados != 1 || e.CorreoPrivadoSinBorrar != "" {
		t.Fatalf("progreso del correo privado: %+v", e)
	}
	for _, tabla := range []string{"mail_private_storage_states", "mail_private_storage_source", "accounts", "outbound"} {
		if n := contarEnMail(t, admin, `SELECT count(*) FROM `+tabla+` WHERE tenant=$1`, sePurga); n != 0 {
			t.Errorf("%s: quedan %d filas del tenant purgado", tabla, n)
		}
		if n := contarEnMail(t, admin, `SELECT count(*) FROM `+tabla+` WHERE tenant=$1`, seQueda); n == 0 {
			t.Errorf("%s: la purga tocó la otra organización", tabla)
		}
	}
	if n := filasDeEntradaDeMail(t, admin, sePurga); n != 0 {
		t.Errorf("la entrada privada de Mail sobrevivió a la purga: %d filas", n)
	}
	if n := filasDeEntradaDeMail(t, admin, seQueda); n != 3 {
		t.Errorf("la purga tocó la entrada de la otra organización: %d filas", n)
	}
}

// Con la organización en una fusión (admisión cerrada) o con su nombre retirado, la
// puerta común no deja borrar la entrada privada y Mail no borra nada de lo privado:
// la fila congelada, su captura y su entrada se conservan enteras, la base no se da
// por vacía y el progreso dice por qué no se borró el correo privado, con la entrada
// retenida por la admisión y no por el guardián genérico. Lo demás del tenant lo
// sigue borrando la purga como siempre.
func TestLaPurgaDelTenantNoBorraElCorreoPrivadoConLaAdmisionCerrada(t *testing.T) {
	for fase, estado := range map[string]string{"close": "closed", "complete": "retired"} {
		t.Run(fase, func(t *testing.T) {
			ctx := context.Background()
			h := pgtest.New(t, maildb.Migrations, maildb.MigrationsDir)
			admin := h.PoolSinRLS(t)
			correoCongelado(t, admin, sePurga, "ana")
			entradaDeMail(t, admin, sePurga, "ana")
			job := uuid.New()
			fases := []string{"close"}
			if fase == "complete" {
				fases = append(fases, "complete")
			}
			for _, f := range fases {
				if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
					return pg.TransitionScopeAdmission(ctx, tx, job, sePurga, seQueda, f)
				}); err != nil {
					t.Fatal(err)
				}
			}
			e := purgarEnServicio(ctx, sePurga, "mail", store.ProgresoServicio{}, abrirUna(h.Pool), true)
			if e.BaseVacia || !strings.Contains(e.Retenido, "private_ingress_purge_scope_not_open ("+sePurga+": "+estado+")") {
				t.Fatalf("con la admisión %s, la base de Mail no se quedó retenida por la entrada: %+v", estado, e)
			}
			if e.CorreoPrivado != 0 || e.EnviosCancelados != 0 || !strings.Contains(e.CorreoPrivadoSinBorrar, "fusión") {
				t.Fatalf("progreso del correo privado con la admisión %s: %+v", estado, e)
			}
			for _, tabla := range []string{"mail_private_storage_states", "mail_private_storage_source"} {
				if n := contarEnMail(t, admin, `SELECT count(*) FROM `+tabla+` WHERE tenant=$1`, sePurga); n != 1 {
					t.Errorf("%s: %d filas, quiero la que había", tabla, n)
				}
			}
			if n := filasDeEntradaDeMail(t, admin, sePurga); n != 3 {
				t.Errorf("la entrada privada no se conservó entera: %d filas", n)
			}
		})
	}
}

// Una supresión RGPD borra lo privado de Mail de la persona en su organización y lo
// deja en la auditoría solo con números. Con una retención legal activa sobre ella
// no se borra nada y la supresión no se da por terminada: el barrido no marca sus
// datos como borrados y lo vuelve a intentar en la pasada siguiente. Al levantarse
// la retención, termina.
func TestLaSupresionBorraElCorreoPrivadoSalvoConRetencion(t *testing.T) {
	l := newLiveServer(t)
	ctx := l.ctx
	// Las bases de merge.DatosDeLaPersona tienen que existir para que el barrido
	// llegue a dar los datos por borrados; las demás no están en este despliegue.
	mail := pgtest.New(t, maildb.Migrations, maildb.MigrationsDir)
	otras := map[string]*pgtest.Harness{
		"mail":  mail,
		"hub":   mail.Sibling(t, "hub", hubdb.Migrations, hubdb.MigrationsDir),
		"rooms": mail.Sibling(t, "rooms", roomsdb.Migrations, roomsdb.MigrationsDir),
		"cast":  mail.Sibling(t, "cast", castdb.Migrations, castdb.MigrationsDir),
		"drive": mail.Sibling(t, "drive", drivedb.Migrations, drivedb.MigrationsDir),
		"docs":  mail.Sibling(t, "docs", docsdb.Migrations, docsdb.MigrationsDir),
	}
	l.srv.basesDeServicio = func(_ context.Context, svc string) (pg.Database, func(), error) {
		if h, ok := otras[svc]; ok {
			return h.Pool, func() {}, nil
		}
		return nil, nil, &pgconn.PgError{Code: "3D000", Message: "database does not exist"}
	}
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	quien := l.mkUser(t, "admin@acme.test", "")
	persona := l.mkUser(t, "se-suprime@acme.test", "")
	if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: persona.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	sol, err := l.st.CrearSolicitudRGPD(ctx, store.SolicitudRGPD{
		OrgID: org.ID, SubjectUserID: persona.ID, SubjectEmail: persona.Email,
		Kind: store.SolicitudSupresion, Channel: "email", ReceivedAt: time.Now(),
	}, quien.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.st.IniciarSupresionRGPD(ctx, org.ID, sol.ID, quien.ID); err != nil {
		t.Fatal(err)
	}
	// Ya pasó la vida de un access token.
	if _, err := l.st.DB().Exec(ctx, `UPDATE users SET closed_at = now() - interval '1 day' WHERE id = $1`, persona.ID); err != nil {
		t.Fatal(err)
	}
	admin := mail.PoolSinRLS(t)
	cola := correoCongelado(t, admin, "acme", persona.ID)
	if _, err := admin.Exec(ctx, `INSERT INTO legal_holds (tenant, subject, created_by) VALUES ('acme', $1, 'quien-retiene')`, persona.ID); err != nil {
		t.Fatal(err)
	}
	datosBorrados := func() bool {
		t.Helper()
		var borrados bool
		if err := l.st.DB().QueryRow(ctx, `SELECT personal_data_erased_at IS NOT NULL FROM users WHERE id = $1`, persona.ID).Scan(&borrados); err != nil {
			t.Fatal(err)
		}
		return borrados
	}
	auditadas := func() int {
		t.Helper()
		var n int
		if err := l.st.DB().QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'org.private_mail.purged' AND org_id = $1 AND target = $2`,
			org.ID, persona.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Con la retención: nada borrado, nada cancelado, y la supresión sin terminar.
	if err := l.srv.BarrerCuentasBorradas(ctx); err != nil {
		t.Fatal(err)
	}
	if datosBorrados() {
		t.Fatal("con una retención legal sobre el correo privado, la supresión se dio por terminada")
	}
	if n := contarEnMail(t, admin, `SELECT count(*) FROM mail_private_storage_states WHERE tenant='acme' AND owner_sub=$1 AND mode='frozen'`, persona.ID); n != 1 {
		t.Fatalf("la retención no conservó la fila congelada: %d", n)
	}
	if n := contarEnMail(t, admin, `SELECT count(*) FROM outbound WHERE id=$1::uuid AND state='queued'`, cola); n != 1 {
		t.Fatal("la retención no conservó la cola congelada")
	}
	if n := auditadas(); n != 0 {
		t.Fatalf("con la retención se auditó una purga: %d", n)
	}

	// Levantada la retención, la pasada siguiente termina.
	if _, err := admin.Exec(ctx, `UPDATE legal_holds SET released_at = now(), released_by = 'quien-retiene' WHERE tenant = 'acme'`); err != nil {
		t.Fatal(err)
	}
	if err := l.srv.BarrerCuentasBorradas(ctx); err != nil {
		t.Fatal(err)
	}
	if !datosBorrados() {
		t.Fatal("sin retención, la supresión no dio sus datos por borrados")
	}
	for _, tabla := range []string{"mail_private_storage_states", "mail_private_storage_source"} {
		if n := contarEnMail(t, admin, `SELECT count(*) FROM `+tabla+` WHERE tenant='acme' AND owner_sub=$1`, persona.ID); n != 0 {
			t.Errorf("%s: quedan %d filas de la persona suprimida", tabla, n)
		}
	}
	if n := contarEnMail(t, admin, `SELECT count(*) FROM outbound WHERE id=$1::uuid AND state='cancelled'`, cola); n != 1 {
		t.Fatal("la cola congelada no se canceló antes de borrar su fila de estado")
	}
	if n := auditadas(); n != 1 {
		t.Fatalf("auditoría de la purga del correo privado: %d; quiero 1", n)
	}
	// La cuenta congelada queda cerrada: si no, al no tener ya fila de estado
	// volvería a legacy y el correo entrante se guardaría en claro a nombre de
	// alguien suprimido. La auditoría lo cuenta, sin decir qué cuenta era.
	if n := contarEnMail(t, admin, `SELECT count(*) FROM accounts WHERE tenant='acme' AND subject=$1 AND erased_at IS NOT NULL`, persona.ID); n != 1 {
		t.Fatalf("cuentas de la persona suprimida cerradas a la entrada: %d; quiero 1", n)
	}
	var cerradas int
	if err := l.st.DB().QueryRow(ctx, `SELECT (detail->>'closed_accounts')::int FROM audit_log WHERE action = 'org.private_mail.purged' AND org_id = $1 AND target = $2`,
		org.ID, persona.ID).Scan(&cerradas); err != nil {
		t.Fatal(err)
	}
	if cerradas != 1 {
		t.Fatalf("closed_accounts en la auditoría: %d; quiero 1", cerradas)
	}
}
