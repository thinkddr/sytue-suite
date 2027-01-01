// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package merge

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	calendardb "git.sytue.eu/sytue/one/services/calendar/db"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	contactsdb "git.sytue.eu/sytue/one/services/contacts/db"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	roomsdb "git.sytue.eu/sytue/one/services/rooms/db"
	syerpdb "git.sytue.eu/sytue/one/services/syerp/db"
)

// Segunda revisión de D2, hallazgos 2 y 6: lo que los servicios crean solos, una
// fila por organización o por persona, chocaba con el UPDATE de `tenant` en casi
// cualquier fusión real, y el informe lo decía como «clave repetida» sin nada que
// el operador pudiese hacer. Con el esquema real de cada servicio y una
// organización típica en las dos partes (alguien que está en las dos, la
// facturación por defecto, el mismo perfil fiscal), el ensayo no ve choques y la
// fusión sale entera. Drive va en drive_fusion_integration_test.go.
//
// Cloud, además de la cuenta de facturación, crea sola la ficha de la organización
// (`organizations`, en cuanto alguien abre cloud-dashboard) y las marcas de los
// avisos de gasto: tercera revisión de D2.
//
// Lo que todavía choca y ningún gancho junta: Mail (la cuenta vacía de quien está
// en las dos) y Photos (org_settings). Esos siguen saliendo como «choque», con el
// índice, antes de pedir la firma de nadie. Las facturas de Cloud de un mismo
// periodo y las series del ERP numeradas el mismo año no se pueden juntar y salen
// como «rechazo» con su motivo (TestLoQueNoSeJuntaSinPerderAlgoEsUnRechazoConMotivo).
// Rooms y las preferencias y los aparatos del Hub van en
// TestLoQueRoomsYElHubCreanSolosNoImpideFusionarNiReanudar.
//
// VISTO EN ROJO (2026-12-07): sin las migraciones de los ganchos, el Hub chocaba
// en presence_pkey, Cloud en billing_accounts_pkey y el ERP en organizacion_pkey.
func TestUnaOrganizacionTipicaSeFusionaSinChoques(t *testing.T) {
	t.Parallel()
	casos := []struct {
		servicio string
		fsys     fs.FS
		dir      string
		filas    []string
		tablas   []string
	}{
		{"hub", hubdb.Migrations, hubdb.MigrationsDir, []string{
			`INSERT INTO presence(tenant,subject) VALUES($1,'alicia'),($2,'alicia'),($1,'bruno')`,
		}, []string{"presence"}},
		{"cloud", clouddb.Migrations, clouddb.MigrationsDir, []string{
			`INSERT INTO billing_accounts(tenant) VALUES($1),($2)`,
			`INSERT INTO organizations(tenant,name) VALUES($1,$1),($2,$2)`,
			`INSERT INTO billing_spend_alerts(tenant,period_start,threshold_pct,spend_eur,limit_eur)
			     VALUES($1,'2026-12-01',80,8,10),($2,'2026-12-01',80,9,10),($1,'2026-11-01',80,8,10)`,
		}, []string{"billing_accounts", "organizations", "billing_spend_alerts"}},
		// Un plan de pago en el origen solo se pierde si el del destino es menor:
		// con un destino team, la ficha pro del origen se descarta sin rechazo.
		{"cloud, el destino con un plan mejor", clouddb.Migrations, clouddb.MigrationsDir, []string{
			`INSERT INTO organizations(tenant,name,plan) VALUES($1,$1,'pro'),($2,$2,'team')`,
		}, []string{"organizations"}},
		{"syerp", syerpdb.Migrations, syerpdb.MigrationsDir, []string{
			`INSERT INTO organizacion(tenant,nombre,nif,pais,forma) VALUES($1,'Acme','b12345678','ES','sl'),($2,'Acme','B12345678','ES','sl')`,
		}, []string{"organizacion"}},
		// El mismo NIF escrito de otra forma (con guiones y puntos, o con el prefijo
		// de su país) sigue siendo la misma empresa (migración 0109 de syerp).
		{"syerp, el mismo NIF escrito de otra forma", syerpdb.Migrations, syerpdb.MigrationsDir, []string{
			`INSERT INTO organizacion(tenant,nombre,nif,pais,forma) VALUES($1,'Acme','b-12.345.678','ES','sl'),($2,'Acme','ESB12345678','ES','sl')`,
		}, []string{"organizacion"}},
	}
	for _, c := range casos {
		t.Run(c.servicio, func(t *testing.T) {
			h := pgtest.New(t, c.fsys, c.dir)
			ctx := t.Context()
			admin := h.PoolSinRLS(t)
			for _, sql := range c.filas {
				if _, err := admin.Exec(ctx, sql, origen, destino); err != nil {
					t.Fatalf("%s: %v", sql, err)
				}
			}
			if choques := choquesDe(t, h.Pool); len(choques) != 0 {
				t.Fatalf("lo que el servicio crea solo sigue chocando: %+v", choques)
			}
			if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
				t.Fatalf("la fusión falló: %v", err)
			}
			for _, tabla := range c.tablas {
				if n := cuenta(ctx, t, admin, tabla, origen); n != 0 {
					t.Fatalf("quedan %d filas de %s en el origen", n, tabla)
				}
			}
		})
	}
}

// rechazoDelEnsayo ensaya las claves y devuelve el motivo del gancho si se niega.
func rechazoDelEnsayo(t *testing.T, pool *pg.Pool) string {
	t.Helper()
	ctx := t.Context()
	var rechazo *rechazoDelGancho
	err := pool.InTx(ctx, func(tx pgx.Tx) error {
		inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
		if err != nil {
			return err
		}
		_, _, err = clavesQueChocarian(ctx, tx, inventory, origen, destino)
		return err
	})
	if !errors.As(err, &rechazo) || transitorio(err) {
		t.Fatalf("el gancho debía negarse con un motivo: %v", err)
	}
	return rechazo.motivo()
}

// Lo que no se puede juntar sin perder algo no se descarta: el gancho se niega y
// el informe lo enseña como «rechazo», con el motivo y qué hacer. Una facturación
// propia en el origen (Cloud) y dos empresas distintas (el ERP).
//
// Tercera revisión de D2: también una ficha de Cloud con un plan mejor que la del
// destino, facturas de Cloud de un mismo periodo y una serie del ERP numerada el
// mismo año en las dos. Y los motivos de un mismo servicio salen todos a la vez.
//
// Sin línea de rojo: es de integración y no se ha podido ejecutar aquí (sin
// PostgreSQL); queda escrita y compilada.
func TestLoQueNoSeJuntaSinPerderAlgoEsUnRechazoConMotivo(t *testing.T) {
	t.Parallel()
	t.Run("cloud", func(t *testing.T) {
		h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
		if _, err := h.PoolSinRLS(t).Exec(t.Context(), `INSERT INTO billing_accounts(tenant,plan) VALUES($1,'pro'),($2,'free')`, origen, destino); err != nil {
			t.Fatal(err)
		}
		if m := rechazoDelEnsayo(t, h.Pool); !strings.Contains(m, "facturación propia") || !strings.Contains(m, "plan gratuito") {
			t.Fatalf("motivo: %q", m)
		}
	})
	t.Run("cloud, todos los motivos a la vez", func(t *testing.T) {
		h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		for _, sql := range []string{
			`INSERT INTO billing_accounts(tenant,plan) VALUES($1,'pro'),($2,'free')`,
			`INSERT INTO organizations(tenant,name,plan) VALUES($1,$1,'team'),($2,$2,'free')`,
			`INSERT INTO invoices(tenant,period_from,period_to,subtotal_eur,total_eur)
			     VALUES($1,'2026-11-01T00:00:00Z','2026-12-01T00:00:00Z',10,12.1),($2,'2026-11-01T00:00:00Z','2026-12-01T00:00:00Z',5,6.05)`,
		} {
			if _, err := admin.Exec(t.Context(), sql, origen, destino); err != nil {
				t.Fatalf("%s: %v", sql, err)
			}
		}
		m := rechazoDelEnsayo(t, h.Pool)
		for _, quiero := range []string{"facturación propia", "el plan team y el destino el free", "mismo periodo (2026-11-01 a 2026-12-01)"} {
			if !strings.Contains(m, quiero) {
				t.Fatalf("motivo sin %q: %q", quiero, m)
			}
		}
	})
	t.Run("syerp", func(t *testing.T) {
		h := pgtest.New(t, syerpdb.Migrations, syerpdb.MigrationsDir)
		if _, err := h.PoolSinRLS(t).Exec(t.Context(), `INSERT INTO organizacion(tenant,nombre,nif,pais,forma) VALUES($1,'Acme','B12345678','ES','sl'),($2,'Otra','A87654321','ES','sa')`, origen, destino); err != nil {
			t.Fatal(err)
		}
		if m := rechazoDelEnsayo(t, h.Pool); !strings.Contains(m, "B12345678") || !strings.Contains(m, "dos empresas") {
			t.Fatalf("motivo: %q", m)
		}
	})
	// El prefijo de OTRO país no se quita: «FRB12345678» no es la española
	// «B12345678», y descartar su perfil sería borrar el de otra empresa.
	t.Run("syerp, el mismo número en otro país", func(t *testing.T) {
		h := pgtest.New(t, syerpdb.Migrations, syerpdb.MigrationsDir)
		if _, err := h.PoolSinRLS(t).Exec(t.Context(), `INSERT INTO organizacion(tenant,nombre,nif,pais,forma) VALUES($1,'Acme','B12345678','ES','sl'),($2,'Acme FR','FRB12345678','FR','sas')`, origen, destino); err != nil {
			t.Fatal(err)
		}
		if m := rechazoDelEnsayo(t, h.Pool); !strings.Contains(m, "FRB12345678") || !strings.Contains(m, "dos empresas") {
			t.Fatalf("motivo: %q", m)
		}
	})
	t.Run("syerp, la misma serie el mismo año", func(t *testing.T) {
		h := pgtest.New(t, syerpdb.Migrations, syerpdb.MigrationsDir)
		if _, err := h.PoolSinRLS(t).Exec(t.Context(), `INSERT INTO sequences(tenant,clave,periodo,ultimo)
		    VALUES($1,'doc:factura_venta','2026',57),($2,'doc:factura_venta','2026',3),($1,'doc:factura_venta','2025',90)`, origen, destino); err != nil {
			t.Fatal(err)
		}
		if m := rechazoDelEnsayo(t, h.Pool); !strings.Contains(m, "doc:factura_venta 2026") || strings.Contains(m, "2025") || !strings.Contains(m, "no se puede rehacer") {
			t.Fatalf("motivo: %q", m)
		}
	})
}

// La ficha de Cloud que alguien vuelve a crear en el origen (EnsureOrg, al abrir
// cloud-dashboard) después de que Cloud se haya movido no impide reanudar: el ensayo
// no la ve como choque y MoveService la descarta con su gancho, dentro de su propia
// transacción. Es el caso de un renombrado, o de una fusión con el origen en uso.
// Lo mismo con la cuenta de facturación por defecto.
//
// Sin línea de rojo: es de integración y no se ha podido ejecutar aquí (sin
// PostgreSQL); queda escrita y compilada.
func TestLaFichaDeCloudRenacidaEnElOrigenNoImpideReanudar(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	abrirCloud := func() {
		for _, sql := range []string{
			`INSERT INTO organizations(tenant,name) VALUES($1,$1)`,
			`INSERT INTO billing_accounts(tenant) VALUES($1)`,
		} {
			if _, err := admin.Exec(ctx, sql, origen); err != nil {
				t.Fatalf("%s: %v", sql, err)
			}
		}
	}
	abrirCloud()
	if _, err := admin.Exec(ctx, `UPDATE organizations SET plan='pro', notify_webhook_url='https://avisos.example/x' WHERE tenant=$1`, origen); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("la primera pasada de Cloud falló: %v", err)
	}
	abrirCloud()
	if choques := choquesDe(t, h.Pool); len(choques) != 0 {
		t.Fatalf("lo renacido sale como choque y la reanudación no pasaría nunca: %+v", choques)
	}
	res, err := MoveService(ctx, h.Pool, origen, destino)
	if err != nil {
		t.Fatalf("volver a mover Cloud falló: %v", err)
	}
	if res.Prepared == "" {
		t.Fatal("el gancho no corrió dentro de MoveService (o no dijo lo que juntó)")
	}
	if restos, err := LeftoversIn(ctx, h.Pool, "cloud", origen); err != nil || len(restos) != 0 {
		t.Fatalf("tras reanudar quedan restos: %v %v", restos, err)
	}
	var plan, url string
	if err := admin.QueryRow(ctx, `SELECT plan, notify_webhook_url FROM organizations WHERE tenant=$1`, destino).Scan(&plan, &url); err != nil {
		t.Fatal(err)
	}
	if plan != "pro" || url != "https://avisos.example/x" {
		t.Fatalf("la ficha movida en la primera pasada se ha perdido: plan %q, url %q", plan, url)
	}
}

// El calendario por defecto de quien está en las dos organizaciones (Calendar lo
// crea solo) se renombra con el origen y deja de ser el de por defecto: ni choca
// ni se pierde. Necesita PostgreSQL 17 (las migraciones de Calendar usan SET
// EXPRESSION).
func TestCalendarioPorDefectoEnLasDosSeRenombraConElOrigen(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, calendardb.Migrations, calendardb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	if _, err := admin.Exec(ctx, `INSERT INTO calendars(tenant,owner_sub,name,display_name,is_default)
	    VALUES($1,'alicia','personal','Personal',true),($2,'alicia','personal','Personal',true),($1,'bruno','personal','Personal',true)`,
		origen, destino); err != nil {
		t.Fatal(err)
	}
	if choques := choquesDe(t, h.Pool); len(choques) != 0 {
		t.Fatalf("el calendario por defecto sigue chocando: %+v", choques)
	}
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("la fusión de Calendar falló: %v", err)
	}
	var defecto int
	var renombrado string
	if err := admin.QueryRow(ctx, `SELECT
	    (SELECT count(*) FROM calendars WHERE tenant=$1 AND owner_sub='alicia' AND is_default AND deleted_at IS NULL),
	    (SELECT display_name FROM calendars WHERE tenant=$1 AND owner_sub='alicia' AND name=$2)`,
		destino, "personal-"+origen).Scan(&defecto, &renombrado); err != nil {
		t.Fatal(err)
	}
	if defecto != 1 || renombrado != "Personal ("+origen+")" {
		t.Fatalf("alicia: %d por defecto, el del origen se llama %q", defecto, renombrado)
	}
}

// El calendario por defecto que Calendar vuelve a crear en el origen
// (EnsureDefaultCalendar, en cuanto un cliente CalDAV pregunta) después de que
// Calendar se haya movido no impide reanudar: el ensayo no lo ve como choque y
// MoveService lo junta con su gancho, dentro de su propia transacción. Es el caso de
// un renombrado con alguien sincronizando el calendario.
//
// Sin línea de rojo: es de integración y no se ha podido ejecutar aquí (sin
// PostgreSQL 17); queda escrita y compilada.
func TestCalendarioRenacidoEnElOrigenNoImpideReanudar(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, calendardb.Migrations, calendardb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	nuevoPorDefecto := `INSERT INTO calendars(tenant,owner_sub,name,display_name,is_default) VALUES($1,'alicia','personal','Personal',true)`
	if _, err := admin.Exec(ctx, nuevoPorDefecto, origen); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("la primera pasada de Calendar falló: %v", err)
	}
	if _, err := admin.Exec(ctx, nuevoPorDefecto, origen); err != nil {
		t.Fatal(err)
	}
	if choques := choquesDe(t, h.Pool); len(choques) != 0 {
		t.Fatalf("lo renacido sale como choque y la reanudación no pasaría nunca: %+v", choques)
	}
	res, err := MoveService(ctx, h.Pool, origen, destino)
	if err != nil {
		t.Fatalf("volver a mover Calendar falló: %v", err)
	}
	if res.Prepared == "" {
		t.Fatal("el gancho no corrió dentro de MoveService (o no dijo lo que juntó)")
	}
	if restos, err := LeftoversIn(ctx, h.Pool, "calendar", origen); err != nil || len(restos) != 0 {
		t.Fatalf("tras reanudar quedan restos: %v %v", restos, err)
	}
	var defecto, total int
	if err := admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE is_default), count(*) FROM calendars
	    WHERE tenant=$1 AND owner_sub='alicia' AND deleted_at IS NULL`, destino).Scan(&defecto, &total); err != nil {
		t.Fatal(err)
	}
	if defecto != 1 || total != 2 {
		t.Fatalf("alicia en el destino: %d por defecto de %d calendarios (quiero 1 de 2)", defecto, total)
	}
}

// La libreta por defecto de Contacts es como el calendario por defecto: la crea
// EnsureDefaultAddressBook en cuanto un cliente CardDAV pregunta (un teléfono, cada
// pocos minutos). La de quien está en las dos organizaciones, y la que el teléfono
// vuelve a crear en el origen después de que Contacts se haya movido, se renombran
// con el origen y dejan de ser la de por defecto: el ensayo no las ve como choque y
// MoveService las junta con el gancho (0014 de contacts) sin dejar restos.
//
// Sin línea de rojo: es de integración y no se ha podido ejecutar aquí (sin
// PostgreSQL); queda escrita y compilada.
func TestLibretaPorDefectoDeContactsNoImpideFusionarNiReanudar(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, contactsdb.Migrations, contactsdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	porDefecto := `INSERT INTO address_books(tenant,owner_sub,name,display_name,is_default) VALUES($1,$2,'contacts','Contactos',true)`
	for _, f := range []struct{ tenant, quien string }{{origen, "alicia"}, {destino, "alicia"}, {origen, "bruno"}} {
		if _, err := admin.Exec(ctx, porDefecto, f.tenant, f.quien); err != nil {
			t.Fatal(err)
		}
	}
	if choques := choquesDe(t, h.Pool); len(choques) != 0 {
		t.Fatalf("la libreta por defecto de quien está en las dos sigue chocando: %+v", choques)
	}
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("la fusión de Contacts falló: %v", err)
	}

	// El teléfono de Bruno vuelve a crear su libreta en el origen.
	if _, err := admin.Exec(ctx, porDefecto, origen, "bruno"); err != nil {
		t.Fatal(err)
	}
	if choques := choquesDe(t, h.Pool); len(choques) != 0 {
		t.Fatalf("la libreta renacida sale como choque y la reanudación no pasaría nunca: %+v", choques)
	}
	res, err := MoveService(ctx, h.Pool, origen, destino)
	if err != nil {
		t.Fatalf("volver a mover Contacts falló: %v", err)
	}
	if res.Prepared == "" {
		t.Fatal("el gancho no corrió dentro de MoveService (o no dijo lo que juntó)")
	}
	if restos, err := LeftoversIn(ctx, h.Pool, "contacts", origen); err != nil || len(restos) != 0 {
		t.Fatalf("quedan restos: %v %v", restos, err)
	}
	for _, quien := range []string{"alicia", "bruno"} {
		var defecto, total int
		var renombrada string
		if err := admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE is_default), count(*),
		    coalesce(max(display_name) FILTER (WHERE name = $3), '')
		    FROM address_books WHERE tenant=$1 AND owner_sub=$2 AND deleted_at IS NULL`,
			destino, quien, "contacts-"+origen).Scan(&defecto, &total, &renombrada); err != nil {
			t.Fatal(err)
		}
		if defecto != 1 || total != 2 || renombrada != "Contactos ("+origen+")" {
			t.Fatalf("%s en el destino: %d por defecto de %d libretas; la del origen se llama %q", quien, defecto, total, renombrada)
		}
	}
}

// Lo que Rooms y el Hub crean solos con una clave única por organización ya no
// choca: el equipo «general» (Rooms lo crea en cuanto alguien lo abre), la
// suscripción de push del navegador, la tarjeta de un enlace, las preferencias de
// aviso y el token de un iPhone. Los ganchos (0088 de rooms, 0018 del hub) lo
// juntan en una fusión con las dos organizaciones en uso (primera pasada) y cuando
// renace en el origen de un renombrado después de haberse movido (segunda pasada,
// la del barrido o la reanudación). El «general» del origen no se junta con el del
// destino: se renombra con el origen, y el renacido con «-2».
//
// Sin línea de rojo: es de integración y no se ha podido ejecutar aquí (sin
// PostgreSQL); queda escrita y compilada.
func TestLoQueRoomsYElHubCreanSolosNoImpideFusionarNiReanudar(t *testing.T) {
	t.Parallel()
	casos := []struct {
		servicio string
		fsys     fs.FS
		dir      string
		filas    []string // $1 es la organización
		tablas   []string
		despues  string // $1 es el destino
		quiero   string
	}{
		{
			servicio: "rooms", fsys: roomsdb.Migrations, dir: roomsdb.MigrationsDir,
			filas: []string{
				`INSERT INTO teams(tenant,slug,name) VALUES($1,'general','General')`,
				`INSERT INTO push_subscriptions(tenant,subject,endpoint,p256dh,auth_key) VALUES($1,'alicia','https://push.example/n1','k','a')`,
				`INSERT INTO link_unfurls(tenant,url_hash,url) VALUES($1,'h1','https://sytue.eu')`,
				`INSERT INTO user_notify_prefs(tenant,subject) VALUES($1,'alicia')`,
			},
			tablas:  []string{"teams", "push_subscriptions", "link_unfurls", "user_notify_prefs"},
			despues: `SELECT string_agg(slug, ',' ORDER BY slug) FROM teams WHERE tenant=$1 AND deleted_at IS NULL`,
			quiero:  "general,general-" + origen + ",general-" + origen + "-2",
		},
		{
			servicio: "hub", fsys: hubdb.Migrations, dir: hubdb.MigrationsDir,
			filas: []string{
				`INSERT INTO presence(tenant,subject) VALUES($1,'alicia')`,
				`INSERT INTO aparatos_apns(tenant,subject,bundle,token) VALUES($1,'alicia','eu.sytue.mail',repeat('ab',32))`,
				`INSERT INTO notification_prefs(tenant,subject,source,kind) VALUES($1,'alicia','drive','')`,
			},
			tablas:  []string{"presence", "aparatos_apns", "notification_prefs"},
			despues: `SELECT (SELECT count(*) FROM aparatos_apns WHERE tenant=$1) || ',' || (SELECT count(*) FROM notification_prefs WHERE tenant=$1)`,
			quiero:  "1,1",
		},
	}
	for _, c := range casos {
		t.Run(c.servicio, func(t *testing.T) {
			h := pgtest.New(t, c.fsys, c.dir)
			ctx := t.Context()
			admin := h.PoolSinRLS(t)
			crear := func(tenant string) {
				for _, sql := range c.filas {
					if _, err := admin.Exec(ctx, sql, tenant); err != nil {
						t.Fatalf("%s: %v", sql, err)
					}
				}
			}
			crear(origen)
			crear(destino)
			for pasada := 1; pasada <= 2; pasada++ {
				if choques := choquesDe(t, h.Pool); len(choques) != 0 {
					t.Fatalf("pasada %d: lo que %s crea solo sigue chocando: %+v", pasada, c.servicio, choques)
				}
				res, err := MoveService(ctx, h.Pool, origen, destino)
				if err != nil {
					t.Fatalf("pasada %d: mover %s falló: %v", pasada, c.servicio, err)
				}
				if res.Prepared == "" {
					t.Fatalf("pasada %d: el gancho no corrió dentro de MoveService (o no dijo lo que juntó)", pasada)
				}
				for _, tabla := range c.tablas {
					if n := cuenta(ctx, t, admin, tabla, origen); n != 0 {
						t.Fatalf("pasada %d: quedan %d filas de %s en el origen", pasada, n, tabla)
					}
				}
				if pasada == 1 {
					crear(origen) // renace en el origen, que sigue en uso
				}
			}
			if restos, err := LeftoversIn(ctx, h.Pool, c.servicio, origen); err != nil || len(restos) != 0 {
				t.Fatalf("quedan restos: %v %v", restos, err)
			}
			var got string
			if err := admin.QueryRow(ctx, c.despues, destino).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != c.quiero {
				t.Fatalf("en el destino: %q, quiero %q", got, c.quiero)
			}
		})
	}
}
