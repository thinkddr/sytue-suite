// SPDX-License-Identifier: Apache-2.0

//go:build integration

// La entrada privada del Hub y de Calendar en la supresión RGPD
// (entrada_privada_de_bajas.go, pg.PurgarEntradaPrivadaDeUnaPersona).
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.
package http

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	calendardb "git.sytue.eu/sytue/one/services/calendar/db"
	castdb "git.sytue.eu/sytue/one/services/cast/db"
	docsdb "git.sytue.eu/sytue/one/services/docs/db"
	drivedb "git.sytue.eu/sytue/one/services/drive/db"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
	roomsdb "git.sytue.eu/sytue/one/services/rooms/db"
)

// entradaPrivadaDe inscribe a `owner` en la entrada privada de `producto` en
// `tenant`: plan de clave (y su ámbito, que crea el guardián de época) y aparato; y,
// con `tarea`, una tarea de recepción del producto. Con el rol privilegiado pero con
// los GUC del dueño, que es lo que exige el guardián del ámbito para escribir.
func entradaPrivadaDe(t *testing.T, admin *pg.Pool, producto, tenant, owner string, tarea bool) {
	t.Helper()
	ctx := context.Background()
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant',$1,true),set_config('app.private_ingress_owner',$2,true),
		    set_config('app.private_ingress_product',$3,true),set_config('app.private_ingress_epoch',$4::text,true)`, tenant, owner, producto, uuid.New().String()); err != nil {
			return err
		}
		sentencias := []string{
			// key_id es único en toda la tabla, no por tenant: la misma persona en dos
			// tenants lleva un destinatario distinto en cada uno.
			`INSERT INTO private_ingress_key_plans(tenant,owner_sub,product,epoch,key_generation,key_id,profile,public_recipient)
			 VALUES($1,$2,$3,current_setting('app.private_ingress_epoch')::uuid,1,encode(sha256(convert_to('age1'||$2::text||'-'||$1,'UTF8')),'hex'),'age-X25519-v1','age1'||$2::text||'-'||$1)`,
			`INSERT INTO private_ingress_devices(tenant,owner_sub,product,epoch,device_id,room_id,signing_key)
			 VALUES($1,$2,$3,current_setting('app.private_ingress_epoch')::uuid,'movil','!sala:'||$3,'firma')`,
		}
		if tarea {
			sentencias = append(sentencias, `INSERT INTO private_ingress_tasks(tenant,owner_sub,product,epoch,id,kind,key_generation)
			 VALUES($1,$2,$3,current_setting('app.private_ingress_epoch')::uuid,'tarea-1',$3||'.receive',1)`)
		}
		for _, q := range sentencias {
			if _, err := tx.Exec(ctx, q, tenant, owner, producto); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("inscribir la entrada de %s de %s en %s: %v", producto, owner, tenant, err)
	}
}

// filasDeEntradaPrivadaDe cuenta, sin RLS, lo que `owner` tiene en la entrada
// privada de `tenant`.
func filasDeEntradaPrivadaDe(t *testing.T, admin *pg.Pool, tenant, owner string) int {
	t.Helper()
	total := 0
	for _, tabla := range pg.TablasDeEntradaPrivada() {
		var n int
		if err := admin.QueryRow(context.Background(), `SELECT count(*) FROM `+pgx.Identifier{tabla}.Sanitize()+
			` WHERE tenant=$1 AND owner_sub=$2`, tenant, owner).Scan(&n); err != nil {
			t.Fatal(err)
		}
		total += n
	}
	return total
}

// filaDeEstado le da a `owner` su fila de estado en `tabla`, como hace toda
// escritura de la entrada privada antes de escribir (EnsurePrivateStorageState): es
// por donde Sytue ID sabe en qué organizaciones buscarla.
func filaDeEstado(t *testing.T, admin *pg.Pool, tabla, tenant, owner string) {
	t.Helper()
	if _, err := admin.Exec(context.Background(), `INSERT INTO `+pgx.Identifier{tabla}.Sanitize()+`(tenant,owner_sub) VALUES($1,$2) ON CONFLICT DO NOTHING`,
		tenant, owner); err != nil {
		t.Fatal(err)
	}
}

// La supresión borra la entrada privada de la persona en el Hub (en las dos
// organizaciones donde la tiene) y en Calendar, la de nadie más, y lo audita en cada
// organización solo con el recuento. Con la admisión de Calendar cerrada por una
// fusión en curso no la borra allí ni se da por terminada; con la fusión abortada,
// la pasada siguiente termina.
func TestLaSupresionBorraLaEntradaPrivadaDelHubYDeCalendar(t *testing.T) {
	l := newLiveServer(t)
	ctx := l.ctx
	// Las bases de merge.DatosDeLaPersona tienen que existir para que el barrido
	// llegue a dar los datos por borrados; Mail no está en este despliegue.
	hub := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	calendar := hub.Sibling(t, "calendar", calendardb.Migrations, calendardb.MigrationsDir)
	otras := map[string]*pgtest.Harness{
		"hub":      hub,
		"calendar": calendar,
		"rooms":    hub.Sibling(t, "rooms", roomsdb.Migrations, roomsdb.MigrationsDir),
		"cast":     hub.Sibling(t, "cast", castdb.Migrations, castdb.MigrationsDir),
		"drive":    hub.Sibling(t, "drive", drivedb.Migrations, drivedb.MigrationsDir),
		"docs":     hub.Sibling(t, "docs", docsdb.Migrations, docsdb.MigrationsDir),
	}
	l.srv.basesDeServicio = func(_ context.Context, svc string) (pg.Database, func(), error) {
		if h, ok := otras[svc]; ok {
			return h.Pool, func() {}, nil
		}
		return nil, nil, &pgconn.PgError{Code: "3D000", Message: "database does not exist"}
	}
	acme, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	globex, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "globex", Name: "Globex"})
	if err != nil {
		t.Fatal(err)
	}
	quien := l.mkUser(t, "admin@acme.test", "")
	persona := l.mkUser(t, "se-suprime@acme.test", "")
	carla := l.mkUser(t, "se-queda@acme.test", "")
	// En globex ya no está: siéndolo, acme no podría suprimir la cuenta
	// (ErrCuentaDeFuera). Pero lo fue, y su entrada privada sigue allí: la supresión
	// la encuentra por la fila de estado, no por la membresía.
	for _, m := range []domain.Membership{
		{OrgID: acme.ID, UserID: persona.ID, Role: domain.RoleMember},
		{OrgID: acme.ID, UserID: carla.ID, Role: domain.RoleMember},
	} {
		if err := l.st.UpsertMembership(ctx, nil, m); err != nil {
			t.Fatal(err)
		}
	}
	sol, err := l.st.CrearSolicitudRGPD(ctx, store.SolicitudRGPD{
		OrgID: acme.ID, SubjectUserID: persona.ID, SubjectEmail: persona.Email,
		Kind: store.SolicitudSupresion, Channel: "email", ReceivedAt: time.Now(),
	}, quien.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.st.IniciarSupresionRGPD(ctx, acme.ID, sol.ID, quien.ID); err != nil {
		t.Fatal(err)
	}
	// Ya pasó la vida de un access token.
	if _, err := l.st.DB().Exec(ctx, `UPDATE users SET closed_at = now() - interval '1 day' WHERE id = $1`, persona.ID); err != nil {
		t.Fatal(err)
	}

	adminHub, adminCalendar := hub.PoolSinRLS(t), calendar.PoolSinRLS(t)
	for _, tenant := range []string{"acme", "globex"} {
		filaDeEstado(t, adminHub, "hub_private_storage_states", tenant, persona.ID)
		entradaPrivadaDe(t, adminHub, "hub", tenant, persona.ID, true)
	}
	filaDeEstado(t, adminHub, "hub_private_storage_states", "acme", carla.ID)
	entradaPrivadaDe(t, adminHub, "hub", "acme", carla.ID, true)
	filaDeEstado(t, adminCalendar, "calendar_private_storage_states", "acme", persona.ID)
	entradaPrivadaDe(t, adminCalendar, "calendar", "acme", persona.ID, true)

	datosBorrados := func() bool {
		t.Helper()
		var borrados bool
		if err := l.st.DB().QueryRow(ctx, `SELECT personal_data_erased_at IS NOT NULL FROM users WHERE id = $1`, persona.ID).Scan(&borrados); err != nil {
			t.Fatal(err)
		}
		return borrados
	}
	auditadas := func(org, producto string) (n, filas int) {
		t.Helper()
		if err := l.st.DB().QueryRow(ctx, `SELECT count(*), coalesce(sum((detail->>'rows')::int),0)::int FROM audit_log
			WHERE action = 'org.private_ingress.purged' AND org_id = $1 AND target = $2 AND detail->>'product' = $3`,
			org, persona.ID, producto).Scan(&n, &filas); err != nil {
			t.Fatal(err)
		}
		return n, filas
	}

	// Una fusión en curso cierra la admisión de acme en Calendar.
	job := uuid.New()
	admision := func(fase string) {
		t.Helper()
		if err := calendar.Pool.InTx(ctx, func(tx pgx.Tx) error {
			return pg.TransitionScopeAdmission(ctx, tx, job, "acme", "destino", fase)
		}); err != nil {
			t.Fatal(err)
		}
	}
	admision("close")
	if err := l.srv.BarrerCuentasBorradas(ctx); err != nil {
		t.Fatal(err)
	}
	if datosBorrados() {
		t.Fatal("con la admisión de Calendar cerrada, la supresión se dio por terminada con su entrada privada ahí")
	}
	if n := filasDeEntradaPrivadaDe(t, adminCalendar, "acme", persona.ID); n != 4 {
		t.Fatalf("con la admisión cerrada, la entrada de Calendar tiene %d filas; quiero las 4 sembradas", n)
	}
	if n, _ := auditadas(acme.ID, "calendar"); n != 0 {
		t.Fatalf("con la admisión cerrada se auditó una purga de Calendar: %d", n)
	}

	admision("abort")
	if err := l.srv.BarrerCuentasBorradas(ctx); err != nil {
		t.Fatal(err)
	}
	if !datosBorrados() {
		t.Fatal("con la fusión abortada, la supresión no dio sus datos por borrados")
	}
	for _, c := range []struct {
		admin  *pg.Pool
		tenant string
	}{{adminHub, "acme"}, {adminHub, "globex"}, {adminCalendar, "acme"}} {
		if n := filasDeEntradaPrivadaDe(t, c.admin, c.tenant, persona.ID); n != 0 {
			t.Errorf("%s: quedan %d filas de la entrada privada de la persona suprimida", c.tenant, n)
		}
	}
	if n := filasDeEntradaPrivadaDe(t, adminHub, "acme", carla.ID); n != 4 {
		t.Fatalf("la supresión tocó la entrada de quien se queda: %d filas; quiero 4", n)
	}
	// Plan de clave, ámbito, aparato y tarea: cuatro filas en cada sitio, y una sola
	// auditoría por organización y producto.
	for _, c := range []struct{ org, producto string }{{acme.ID, "hub"}, {globex.ID, "hub"}, {acme.ID, "calendar"}} {
		if n, filas := auditadas(c.org, c.producto); n != 1 || filas != 4 {
			t.Errorf("auditoría de %s en %s: %d entradas con %d filas; quiero 1 con 4", c.producto, c.org, n, filas)
		}
	}
}
