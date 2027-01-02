// SPDX-License-Identifier: Apache-2.0

//go:build integration

package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/soltarfuente"
	calendardb "git.sytue.eu/sytue/one/services/calendar/db"
	drivedb "git.sytue.eu/sytue/one/services/drive/db"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// basesDeFuentes monta Calendar, Drive y el Hub reales detrás de basesDeServicio;
// las demás bases no existen en este despliegue.
type basesDeFuentes struct {
	calendar, drive, hub *pgtest.Harness
}

func (l *liveServer) conBasesDeFuentes(t *testing.T) basesDeFuentes {
	t.Helper()
	b := basesDeFuentes{
		calendar: pgtest.New(t, calendardb.Migrations, calendardb.MigrationsDir),
		drive:    pgtest.New(t, drivedb.Migrations, drivedb.MigrationsDir),
		hub:      pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir),
	}
	l.srv.basesDeServicio = func(_ context.Context, svc string) (pg.Database, func(), error) {
		switch svc {
		case "calendar":
			return b.calendar.Pool, func() {}, nil
		case "drive":
			return b.drive.Pool, func() {}, nil
		case "hub":
			return b.hub.Pool, func() {}, nil
		}
		return nil, nil, &pgconn.PgError{Code: "3D000", Message: "database does not exist"}
	}
	return b
}

func congelarFuente(t *testing.T, h *pgtest.Harness, tabla, tenant, owner string) string {
	t.Helper()
	var epoca string
	if err := h.PoolSinRLS(t).QueryRow(context.Background(), `INSERT INTO `+tabla+`(tenant,owner_sub,mode,epoch,started_at)
		VALUES($1,$2,'frozen',gen_random_uuid(),now()) RETURNING epoch::text`, tenant, owner).Scan(&epoca); err != nil {
		t.Fatalf("congelar %s de %s: %v", tabla, owner, err)
	}
	return epoca
}

// congelarConCapturaEnCalendar congela la fuente de Calendar de `owner` con una
// captura de su época, como lo hace congelar: Calendar solo admite capturas
// mientras la fuente está en `building` y con esa misma época
// (calendar_private_capture_insert_guard), y no deja cerrar una transacción con la
// fuente aún en `building`. Por eso las tres cosas van en una transacción.
func congelarConCapturaEnCalendar(t *testing.T, h *pgtest.Harness, tenant, owner string) string {
	t.Helper()
	ctx := context.Background()
	tx, err := h.PoolSinRLS(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var epoca string
	if err := tx.QueryRow(ctx, `INSERT INTO calendar_private_storage_states(tenant,owner_sub,mode,epoch,started_at)
		VALUES($1,$2,'building',gen_random_uuid(),now()) RETURNING epoch::text`, tenant, owner).Scan(&epoca); err != nil {
		t.Fatalf("empezar a congelar Calendar de %s: %v", owner, err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO calendar_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload)
		VALUES($1,$2,$3::uuid,'event','e1','\x7b7d'::bytea)`, tenant, owner, epoca); err != nil {
		t.Fatalf("capturar en Calendar de %s: %v", owner, err)
	}
	if _, err := tx.Exec(ctx, `UPDATE calendar_private_storage_states SET mode='frozen' WHERE tenant=$1 AND owner_sub=$2`, tenant, owner); err != nil {
		t.Fatalf("congelar Calendar de %s: %v", owner, err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("congelar Calendar de %s: %v", owner, err)
	}
	return epoca
}

func capturasEnCalendar(t *testing.T, h *pgtest.Harness, tenant, owner string) int {
	t.Helper()
	var n int
	if err := h.PoolSinRLS(t).QueryRow(context.Background(), `SELECT count(*) FROM calendar_private_storage_snapshot WHERE tenant=$1 AND owner_sub=$2`,
		tenant, owner).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func modoDeFuente(t *testing.T, h *pgtest.Harness, tabla, tenant, owner string) string {
	t.Helper()
	var modo string
	if err := h.PoolSinRLS(t).QueryRow(context.Background(), `SELECT mode FROM `+tabla+` WHERE tenant=$1 AND owner_sub=$2`,
		tenant, owner).Scan(&modo); err != nil {
		t.Fatalf("modo de %s de %s: %v", tabla, owner, err)
	}
	return modo
}

// salioHace anota que a `userID` se le quitó de `orgID` hace `d` (D6, gracia).
func (l *liveServer) salioHace(t *testing.T, orgID, userID string, d time.Duration) {
	t.Helper()
	if _, err := l.st.DB().Exec(l.ctx, `INSERT INTO membership_departures (org_id, user_id, removed_at)
		VALUES ($1, $2, now() - make_interval(secs => $3))
		ON CONFLICT (org_id, user_id) DO UPDATE SET removed_at = EXCLUDED.removed_at`, orgID, userID, d.Seconds()); err != nil {
		t.Fatalf("salida de %s: %v", userID, err)
	}
}

// El reconciliador caso por caso, con bases reales: primero cuenta sin soltar
// nada, y con SYTUE_ID_RELEASE_DEPARTED_SOURCES suelta exactamente lo que dice
// merge.DecidirSuelta. Una segunda pasada no vuelve a soltar ni a auditar. Del
// caso (b), solo lo de quien salió hace más de la gracia: quitada hace un momento
// (RemoveMembership) espera; quitada hace 40 días, o sin salida anotada con las
// salidas anotándose desde hace 40 días, se suelta.
func TestBarrerFuentesDeBajas(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	bases := l.conBasesDeFuentes(t)
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	miembro := func(email string) domain.User {
		u := l.mkUser(t, email, "")
		if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
			t.Fatal(err)
		}
		return u
	}
	activa := miembro("activa@acme.test")               // (a)
	exMiembro := l.mkUser(t, "ex@acme.test", "")        // (b) quitada hace 40 días
	exReciente := miembro("exreciente@acme.test")       // (b) quitada ahora: espera
	exAntigua := l.mkUser(t, "exantigua@acme.test", "") // (b) sin salida anotada
	borrada := l.mkUser(t, "borrada@acme.test", "")     // (c)
	cerrada := miembro("cerrada@acme.test")             // (d)
	reciente := miembro("reciente@acme.test")           // (e) dentro de la ventana
	scim := miembro("scim@acme.test")                   // (e) SCIM
	desconocida := uuid.NewString()                     // (f)
	if _, err := l.st.BorrarCuentaPropia(ctx, l.st.DB(), borrada.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.st.MarcarDatosPersonalesBorrados(ctx, borrada.ID); err != nil {
		t.Fatal(err)
	}
	for _, u := range []domain.User{cerrada, reciente} {
		if _, err := l.st.CloseUser(ctx, nil, u.ID, activa.ID, "baja"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.st.DB().Exec(ctx, `UPDATE users SET closed_at=now()-interval '40 days' WHERE id=$1`, cerrada.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.st.DeleteUser(ctx, nil, scim.ID); err != nil {
		t.Fatal(err)
	}
	l.salioHace(t, org.ID, exMiembro.ID, 40*24*time.Hour)
	if err := l.st.RemoveMembership(ctx, nil, org.ID, exReciente.ID); err != nil {
		t.Fatal(err)
	}
	// Sin fila, la gracia de exAntigua se cuenta desde que se anotan las salidas.
	if _, err := l.st.DB().Exec(ctx, `UPDATE membership_departures_since SET since = now() - interval '40 days'`); err != nil {
		t.Fatal(err)
	}
	const cal, drv, hub = "calendar_private_storage_states", "drive_private_storage_states", "hub_private_storage_states"
	for _, owner := range []string{activa.ID, exMiembro.ID, exReciente.ID, exAntigua.ID, borrada.ID, cerrada.ID, reciente.ID, scim.ID, desconocida} {
		if owner == borrada.ID || owner == cerrada.ID {
			congelarConCapturaEnCalendar(t, bases.calendar, "acme", owner)
			continue
		}
		congelarFuente(t, bases.calendar, cal, "acme", owner)
	}
	for _, owner := range []string{exMiembro.ID, borrada.ID, cerrada.ID} {
		congelarFuente(t, bases.drive, drv, "acme", owner)
	}
	for _, owner := range []string{borrada.ID, cerrada.ID} {
		congelarFuente(t, bases.hub, hub, "acme", owner)
	}
	// Una organización que Sytue ID no conoce: (f).
	congelarFuente(t, bases.calendar, cal, "fantasma", borrada.ID)

	// Solo contar.
	l.srv.cfg.ReleaseDepartedSources = false
	if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
		t.Fatal(err)
	}
	for _, owner := range []string{exMiembro.ID, borrada.ID, cerrada.ID} {
		if m := modoDeFuente(t, bases.calendar, cal, "acme", owner); m != "frozen" {
			t.Fatalf("en modo contar se soltó la fuente de %s: %s", owner, m)
		}
	}

	l.srv.cfg.ReleaseDepartedSources = true
	if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
		t.Fatal(err)
	}
	esperado := []struct {
		h            *pgtest.Harness
		tabla, owner string
		modo         string
	}{
		{bases.calendar, cal, activa.ID, "frozen"},
		{bases.calendar, cal, exMiembro.ID, "legacy"},
		{bases.calendar, cal, exReciente.ID, "frozen"},
		{bases.calendar, cal, exAntigua.ID, "legacy"},
		{bases.calendar, cal, borrada.ID, "legacy"},
		{bases.calendar, cal, cerrada.ID, "legacy"},
		{bases.calendar, cal, reciente.ID, "frozen"},
		{bases.calendar, cal, scim.ID, "frozen"},
		{bases.calendar, cal, desconocida, "frozen"},
		{bases.drive, drv, exMiembro.ID, "frozen"},
		{bases.drive, drv, borrada.ID, "legacy"},
		{bases.drive, drv, cerrada.ID, "legacy"},
		{bases.hub, hub, borrada.ID, "legacy"},
		{bases.hub, hub, cerrada.ID, "frozen"},
	}
	for _, e := range esperado {
		if m := modoDeFuente(t, e.h, e.tabla, "acme", e.owner); m != e.modo {
			t.Errorf("%s de %s: %s; quiero %s", e.tabla, e.owner, m, e.modo)
		}
	}
	if m := modoDeFuente(t, bases.calendar, cal, "fantasma", borrada.ID); m != "frozen" {
		t.Errorf("se soltó la fuente de una organización desconocida: %s", m)
	}
	// Tras soltar, lo muerto de la baja propia se borra en el acto; el de una baja
	// por administración se queda, porque esa cuenta aún tiene vuelta.
	if n := capturasEnCalendar(t, bases.calendar, "acme", borrada.ID); n != 0 {
		t.Errorf("lo muerto de la baja propia sigue tras soltar: %d capturas", n)
	}
	if n := capturasEnCalendar(t, bases.calendar, "acme", cerrada.ID); n != 1 {
		t.Errorf("lo muerto de la baja por administración: %d capturas; quiero 1", n)
	}
	var auditadoLoMuerto int
	if err := l.st.DB().QueryRow(ctx, `SELECT count(*) FROM audit_log
		WHERE action='org.retained_source.dead_purged' AND org_id=$1 AND target=$2`, org.ID, borrada.ID).Scan(&auditadoLoMuerto); err != nil || auditadoLoMuerto != 1 {
		t.Errorf("auditoría de lo muerto borrado: %d (%v); quiero 1", auditadoLoMuerto, err)
	}
	const auditadas = `SELECT count(*) FROM audit_log WHERE action='org.retained_source.released' AND org_id=$1`
	if n := l.cuenta(t, auditadas, org.ID); n != 7 {
		t.Fatalf("auditoría: %d sueltas; quiero 7", n)
	}
	if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
		t.Fatal(err)
	}
	if n := l.cuenta(t, auditadas, org.ID); n != 7 {
		t.Fatalf("la segunda pasada volvió a auditar: %d", n)
	}
}

// Dos réplicas: mientras una tiene el cerrojo del barrido, la otra no hace nada.
func TestBarrerFuentesDeBajasUnaSolaReplica(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	bases := l.conBasesDeFuentes(t)
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	ex := l.mkUser(t, "ex@acme.test", "")
	l.salioHace(t, org.ID, ex.ID, 40*24*time.Hour)
	congelarFuente(t, bases.calendar, "calendar_private_storage_states", "acme", ex.ID)
	l.srv.cfg.ReleaseDepartedSources = true
	otra, err := pg.TrySessionLock(ctx, l.pool, cerrojoFuentesDeBajas)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
		t.Fatal(err)
	}
	if m := modoDeFuente(t, bases.calendar, "calendar_private_storage_states", "acme", ex.ID); m != "frozen" {
		t.Fatalf("barrió con el cerrojo en otra réplica: %s", m)
	}
	if err := otra.Close(ctx); err != nil {
		t.Fatal(err)
	}
	// Cerrar la conexión no suelta el cerrojo en el acto: PostgreSQL lo suelta cuando
	// termina el proceso de esa sesión, y eso llega un poco después. Una pasada justo
	// detrás aún puede verlo cogido (en el CI pasó una vez), así que se reintenta un
	// rato; lo que se prueba es que acaba soltando, no en qué milisegundo.
	limite := time.Now().Add(5 * time.Second)
	for {
		if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
			t.Fatal(err)
		}
		m := modoDeFuente(t, bases.calendar, "calendar_private_storage_states", "acme", ex.ID)
		if m == "legacy" {
			break
		}
		if time.Now().After(limite) {
			t.Fatalf("sin la otra réplica no soltó: %s", m)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// La suelta automática de un ex miembro con la cuenta viva se le avisa en la
// campana de una organización suya, con el aviso neutro (no la hizo nadie desde
// la consola).
func TestLaSueltaAutomaticaAvisaAlExMiembro(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	bases := l.conBasesDeFuentes(t)
	llegan := make(chan hubnotify.Notification, 4)
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var n hubnotify.Notification
		_ = json.NewDecoder(r.Body).Decode(&n)
		llegan <- n
		w.WriteHeader(http.StatusCreated)
	}))
	defer hub.Close()
	l.srv.hub = clienteHub(Config{HubBaseURL: hub.URL, HubInternalSecret: "s"})
	acme, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	beta, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "beta", Name: "Beta"})
	if err != nil {
		t.Fatal(err)
	}
	ex := l.mkUser(t, "ex@acme.test", "")
	if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: beta.ID, UserID: ex.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	l.salioHace(t, acme.ID, ex.ID, 40*24*time.Hour)
	congelarFuente(t, bases.calendar, "calendar_private_storage_states", "acme", ex.ID)
	l.srv.cfg.ReleaseDepartedSources = true
	if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case n := <-llegan:
		if n.Tenant != "beta" || n.Subject != ex.ID || n.Type != soltarfuente.TipoAviso || n.Source != "calendar" {
			t.Fatalf("aviso %+v; quiero security.storage.released de calendar en beta", n)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("el ex miembro no recibió el aviso de la suelta")
	}
}

// Una reinvitación o un «Restaurar» que llegan mientras se suelta una fuente de
// esa cuenta esperan a que la suelta termine: lo decidido sigue siendo verdad
// cuando se suelta. Un alta de la misma persona en OTRA organización no espera.
func TestLaSueltaBloqueaReinvitacionYRestauracion(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	admin := l.mkUser(t, "admin@acme.test", "")
	ex := l.mkUser(t, "ex@acme.test", "")
	cerrada := l.mkUser(t, "cerrada@acme.test", "")
	if _, err := l.st.CloseUser(ctx, nil, cerrada.ID, admin.ID, "baja"); err != nil {
		t.Fatal(err)
	}
	for _, caso := range []struct {
		nombre  string
		subject string
		choca   func(context.Context) error
	}{
		{"reinvitación", ex.ID, func(ctx context.Context) error {
			return l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: ex.ID, Role: domain.RoleMember})
		}},
		{"restauración", cerrada.ID, func(ctx context.Context) error {
			return l.st.RestoreUser(ctx, nil, cerrada.ID, time.Now().Add(-retencionBaja))
		}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			suelta, err := l.pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = suelta.Rollback(ctx) }()
			if _, err := l.st.SituacionDeDuena(ctx, suelta, "acme", caso.subject, true); err != nil {
				t.Fatal(err)
			}
			hecho := make(chan error, 1)
			go func() { hecho <- caso.choca(ctx) }()
			espera, cancelar := context.WithTimeout(ctx, 30*time.Second)
			defer cancelar()
			if visto, err := pgtest.EsperarUnBloqueo(espera, l.pool, nil); err != nil || !visto {
				t.Fatalf("no se vio esperar a nadie: %v", err)
			}
			select {
			case err := <-hecho:
				t.Fatalf("no esperó a la suelta: %v", err)
			default:
			}
			if err := suelta.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			if err := <-hecho; err != nil {
				t.Fatal(err)
			}
		})
	}
	t.Run("en otra organización no espera", func(t *testing.T) {
		beta, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "beta", Name: "Beta"})
		if err != nil {
			t.Fatal(err)
		}
		otra := l.mkUser(t, "otra@acme.test", "")
		suelta, err := l.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = suelta.Rollback(ctx) }()
		if _, err := l.st.SituacionDeDuena(ctx, suelta, "acme", otra.ID, true); err != nil {
			t.Fatal(err)
		}
		corto, cancelar := context.WithTimeout(ctx, 5*time.Second)
		defer cancelar()
		if err := l.st.UpsertMembership(corto, nil, domain.Membership{OrgID: beta.ID, UserID: otra.ID, Role: domain.RoleMember}); err != nil {
			t.Fatalf("el alta en beta esperó a la suelta de acme: %v", err)
		}
	})
}
