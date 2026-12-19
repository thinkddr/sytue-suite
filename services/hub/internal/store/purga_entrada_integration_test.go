// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
)

// sembrarEntrada deja a `owner` con una época de entrada en `tenant`: plan de clave
// (y su ámbito, que crea el guardián de época), aparato, tarea, cuerpo cifrado y
// una acción firmada. Va con el rol privilegiado pero con los GUC del dueño, que es
// lo que exige el guardián del ámbito para escribir.
func sembrarEntrada(t *testing.T, admin *pg.Pool, tenant, owner string) {
	t.Helper()
	ctx := t.Context()
	epoca := uuid.New()
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant',$1,true),set_config('app.private_ingress_owner',$2,true),
		    set_config('app.private_ingress_product','hub',true),set_config('app.private_ingress_epoch',$3::text,true)`, tenant, owner, epoca.String()); err != nil {
			return err
		}
		for _, q := range []string{
			`INSERT INTO private_ingress_key_plans(tenant,owner_sub,product,epoch,key_generation,key_id,profile,public_recipient)
			 VALUES($1,$2,'hub',$3,1,encode(sha256(convert_to('age1'||$2::text,'UTF8')),'hex'),'age-X25519-v1','age1'||$2::text)`,
			`INSERT INTO private_ingress_devices(tenant,owner_sub,product,epoch,device_id,room_id,signing_key)
			 VALUES($1,$2,'hub',$3,'movil','!sala:hub','firma')`,
			`INSERT INTO private_ingress_tasks(tenant,owner_sub,product,epoch,id,kind,key_generation)
			 VALUES($1,$2,'hub',$3,'aviso-1','hub.receive',1)`,
			`INSERT INTO private_ingress_bodies(tenant,owner_sub,product,epoch,id,task_id,ciphertext,cipher_sha256)
			 VALUES($1,$2,'hub',$3,'cuerpo-1','aviso-1','\x01'::bytea,encode(sha256('\x01'::bytea),'hex'))`,
			`INSERT INTO private_ingress_actions(tenant,owner_sub,product,epoch,nonce,action,expires_at)
			 VALUES($1,$2,'hub',$3,gen_random_uuid(),'{}'::jsonb,now()+interval '5 minutes')`,
		} {
			if _, err := tx.Exec(ctx, q, tenant, owner, epoca); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// filasDeEntrada cuenta, sin RLS, las filas de cada tabla de la entrada privada de
// avisos (0014) en `tenant`. Las tablas son las de la pieza común
// (pg.TablasDeEntradaPrivada), no una copia.
func filasDeEntrada(t *testing.T, admin *pg.Pool, tenant string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, tabla := range pg.TablasDeEntradaPrivada() {
		var n int
		if err := admin.QueryRow(t.Context(), `SELECT count(*) FROM `+pgx.Identifier{tabla}.Sanitize()+` WHERE tenant=$1`, tenant).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			out[tabla] = n
		}
	}
	return out
}

func codigoSQL(err error) string {
	if pge, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pge.Code
	}
	return ""
}

// llaveDe es el set_config de la llave de la purga de la entrada para (producto,
// tenant, persona), con lo vacío en null, como la arma pg.ArmarPurgaDeEntradaPrivada.
func llaveDe(t *testing.T, producto, tenant, persona string) string {
	t.Helper()
	llave, err := pg.LlaveDePurgaDeEntradaPrivada(producto, tenant, persona)
	if err != nil {
		t.Fatal(err)
	}
	return `set_config('` + pg.PurgaDeEntradaPrivadaSettingKey + `','` + llave + `',true)`
}

// La puerta, por sí sola: sytue_private_ingress_purging se abre con la llave y el
// contexto de la purga, y cada condición la cierra por separado. Se pregunta a la
// función directamente para que ninguna otra política —la restrictiva de la fusión,
// por ejemplo— pueda dar el «no» por ella.
func TestLaPuertaDeLaEntradaSeAbreSoloConSuLlave(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	ctx := t.Context()
	base := `set_config('app.tenant','acme',true),` + llaveDe(t, "", "acme", "")
	for _, c := range []struct {
		nombre, gucs, producto, persona string
		abre                            bool
	}{
		{"la purga del tenant", base, "hub", "ana", true},
		{"sin llave", `set_config('app.tenant','acme',true)`, "hub", "ana", false},
		{"llave de otro tenant", `set_config('app.tenant','acme',true),` + llaveDe(t, "", "globex", ""), "hub", "ana", false},
		{"app.tenant de otro", `set_config('app.tenant','globex',true),` + llaveDe(t, "", "acme", ""), "hub", "ana", false},
		{"con la fusión", base + `,set_config('app.merge','on',true)`, "hub", "ana", false},
		{"en mantenimiento", base + `,set_config('app.maintenance','on',true)`, "hub", "ana", false},
		{"con una fusión a medias", base + `,set_config('app.merge_source','acme',true)`, "hub", "ana", false},
		{"con una sesión de dueño", base + `,set_config('app.private_ingress_owner','ana',true)`, "hub", "ana", false},
		{"llave de otro producto", `set_config('app.tenant','acme',true),` + llaveDe(t, "mail", "acme", ""), "hub", "ana", false},
		{"llave de su producto", `set_config('app.tenant','acme',true),` + llaveDe(t, "hub", "acme", ""), "hub", "ana", true},
		{"llave de otra persona", `set_config('app.tenant','acme',true),` + llaveDe(t, "hub", "acme", "bea"), "hub", "ana", false},
		{"llave de esa persona", `set_config('app.tenant','acme',true),` + llaveDe(t, "hub", "acme", "ana"), "hub", "ana", true},
	} {
		var abre bool
		if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT `+c.gucs); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `SELECT sytue_private_ingress_purging($1,'acme',$2)`, c.producto, c.persona).Scan(&abre)
		}); err != nil || abre != c.abre {
			t.Errorf("%s: abre=%v, quiere %v (%v)", c.nombre, abre, c.abre, err)
		}
	}
	err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant','acme',true),set_config('`+pg.PurgaDeEntradaPrivadaSettingKey+`','["otra-v9",null,"acme",null]',true)`); err != nil {
			return err
		}
		var abre bool
		return tx.QueryRow(ctx, `SELECT sytue_private_ingress_purging('hub','acme','ana')`).Scan(&abre)
	})
	if codigoSQL(err) != "22023" {
		t.Fatalf("una llave mal formada no hizo fallar la sentencia: %v", err)
	}
}

// La purga de una organización borra su entrada privada de avisos —antes la contaba
// como cero y la dejaba entera— y solo la suya. Fuera de esa purga la historia se
// sigue conservando: ni la dueña, ni una purga armada para otro tenant o con la
// fusión encendida la borran, y sin la llave no se ve.
func TestLaPurgaDelTenantBorraLaEntradaDelHub(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	sembrarEntrada(t, admin, "acme", "ana")
	sembrarEntrada(t, admin, "globex", "bea")
	if got := filasDeEntrada(t, admin, "acme"); len(got) != 6 {
		t.Fatalf("la siembra no dejó las seis tablas con filas: %v", got)
	}

	t.Run("fuera de la purga no se borra", func(t *testing.T) {
		for nombre, gucs := range map[string]string{
			"la dueña":                     `set_config('app.tenant','acme',true),set_config('app.private_ingress_owner','ana',true),set_config('app.private_ingress_product','hub',true)`,
			"una purga armada para globex": `set_config('app.tenant','acme',true),` + llaveDe(t, "", "globex", ""),
			"una purga con la fusión":      `set_config('app.tenant','acme',true),` + llaveDe(t, "", "acme", "") + `,set_config('app.merge','on',true)`,
			"la purga de otra persona":     `set_config('app.tenant','acme',true),` + llaveDe(t, "hub", "acme", "bea"),
		} {
			// Con el rol privilegiado la RLS no cuenta: lo que se prueba es el guardián.
			err := admin.InTx(ctx, func(tx pgx.Tx) error {
				if _, err := tx.Exec(ctx, `SELECT `+gucs); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, `DELETE FROM private_ingress_actions WHERE tenant='acme'`)
				return err
			})
			if codigoSQL(err) != "55000" {
				t.Errorf("%s: el DELETE no lo paró el guardián: %v", nombre, err)
			}
		}
	})

	// Con la fusión apagada en todos los casos, para que la política restrictiva de
	// la fusión no pueda ser la que esconde las filas: lo único que cambia respecto
	// a la purga es la llave. Y la purga misma, como control, sí las ve.
	t.Run("sin su llave no la ve", func(t *testing.T) {
		for _, c := range []struct {
			nombre, gucs string
			ve           bool
		}{
			{"la purga", `set_config('app.tenant','acme',true),` + llaveDe(t, "", "acme", ""), true},
			{"la organización", `set_config('app.tenant','acme',true)`, false},
			{"una purga armada para globex", `set_config('app.tenant','acme',true),` + llaveDe(t, "", "globex", ""), false},
			{"la purga de otra persona", `set_config('app.tenant','acme',true),` + llaveDe(t, "hub", "acme", "bea"), false},
		} {
			var n int
			if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
				if _, err := tx.Exec(ctx, `SELECT set_config('app.merge','off',true),`+c.gucs); err != nil {
					return err
				}
				return tx.QueryRow(ctx, `SELECT count(*) FROM private_ingress_key_plans`).Scan(&n)
			}); err != nil || (n > 0) != c.ve {
				t.Errorf("%s: ve %d planes de clave (%v)", c.nombre, n, err)
			}
		}
	})

	res, err := pg.PurgarTenant(ctx, h.Pool, "acme")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Completa() {
		t.Fatalf("la purga dejó tablas retenidas: %+v", res.Retenidas)
	}
	for _, tabla := range []string{
		"private_ingress_actions", "private_ingress_bodies", "private_ingress_devices",
		"private_ingress_key_plans", "private_ingress_scopes", "private_ingress_tasks",
	} {
		if res.Filas[tabla] != 1 {
			t.Errorf("%s: la purga dice %d filas, no 1", tabla, res.Filas[tabla])
		}
	}
	if got := filasDeEntrada(t, admin, "acme"); len(got) != 0 {
		t.Fatalf("la entrada de acme sobrevivió a la purga: %v", got)
	}
	if got := filasDeEntrada(t, admin, "globex"); len(got) != 6 {
		t.Fatalf("la purga de acme tocó la entrada de globex: %v", got)
	}
	// La puerta se cierra con la transacción: la siguiente ya no la tiene.
	err = admin.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant','globex',true)`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM private_ingress_actions WHERE tenant='globex'`)
		return err
	})
	if codigoSQL(err) != "55000" {
		t.Fatalf("tras la purga, el guardián de globex no paró un DELETE: %v", err)
	}
}

// La llave de una persona en un producto —la que arma la supresión de Mail con esta
// misma pieza— borra lo suyo y nada de nadie más del mismo tenant.
func TestLaPurgaDeUnaPersonaBorraSoloSuEntrada(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	sembrarEntrada(t, admin, "acme", "ana")
	sembrarEntrada(t, admin, "acme", "carla")
	// Las seis tablas que siembra sembrarEntrada, las hijas antes que las madres (FK).
	sembradas := []string{
		"private_ingress_bodies", "private_ingress_actions", "private_ingress_tasks",
		"private_ingress_devices", "private_ingress_key_plans", "private_ingress_scopes",
	}
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		if err := pg.ArmarPurgaDeEntradaPrivada(ctx, tx, "hub", "acme", "ana"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant','acme',true),set_config('app.merge','off',true)`); err != nil {
			return err
		}
		for _, tabla := range sembradas {
			if _, err := tx.Exec(ctx, `DELETE FROM `+pgx.Identifier{tabla}.Sanitize()+` WHERE tenant='acme'`); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, tabla := range pg.TablasDeEntradaPrivada() {
		var ana, carla int
		if err := admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE owner_sub='ana'), count(*) FILTER (WHERE owner_sub='carla') FROM `+
			pgx.Identifier{tabla}.Sanitize()+` WHERE tenant='acme'`).Scan(&ana, &carla); err != nil {
			t.Fatal(err)
		}
		if ana != 0 {
			t.Errorf("%s: quedan %d filas de ana", tabla, ana)
		}
		if quiere := map[bool]int{true: 1, false: 0}[slices.Contains(sembradas, tabla)]; carla != quiere {
			t.Errorf("%s: carla tiene %d filas, quiere %d", tabla, carla, quiere)
		}
	}
}

// Lo que queda bajo el nombre retirado del origen de una fusión es decisión del
// dueño: la purga de ese nombre no lo borra, lo deja entero y dice por qué, con un
// motivo propio y no con el genérico del guardián. Igual con una fusión en curso
// (la admisión cerrada), que se reintenta hasta que la fusión termina.
func TestLaPurgaNoBorraLaEntradaDeUnNombreRetiradoNiCerrado(t *testing.T) {
	for fase, estado := range map[string]string{"complete": "retired", "close": "closed"} {
		t.Run(fase, func(t *testing.T) {
			h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
			ctx := t.Context()
			admin := h.PoolSinRLS(t)
			sembrarEntrada(t, admin, "origen", "ana")
			job := uuid.New()
			fases := []string{"close"}
			if fase == "complete" {
				fases = append(fases, "complete")
			}
			for _, f := range fases {
				if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
					return pg.TransitionScopeAdmission(ctx, tx, job, "origen", "destino", f)
				}); err != nil {
					t.Fatal(err)
				}
			}
			res, err := pg.PurgarTenant(ctx, h.Pool, "origen")
			if err != nil {
				t.Fatal(err)
			}
			retenidas := map[string]string{}
			for _, r := range res.Retenidas {
				retenidas[r.Tabla] = r.Motivo
			}
			quiere := "55000: private_ingress_purge_scope_not_open (origen: " + estado + ")"
			for tabla := range filasDeEntrada(t, admin, "origen") {
				if retenidas[tabla] != quiere {
					t.Errorf("%s: retenida con %q, quiere %q", tabla, retenidas[tabla], quiere)
				}
			}
			if got := filasDeEntrada(t, admin, "origen"); len(got) != 6 {
				t.Fatalf("la purga borró entrada de un nombre %s: %v", fase, got)
			}
		})
	}
}

// La supresión de una persona por la vía de Sytue ID
// (pg.PurgarEntradaPrivadaDeUnaPersona): borra lo suyo en el Hub y lo cuenta por
// tabla; lo de otra persona no, ni con la llave de otro producto; repetida, nada.
func TestLaSupresionBorraLaEntradaDelHubDeLaPersona(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	sembrarEntrada(t, admin, "acme", "ana")
	sembrarEntrada(t, admin, "acme", "carla")
	purgar := func(producto string) (map[string]int, error) {
		var filas map[string]int
		err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			var err error
			filas, err = pg.PurgarEntradaPrivadaDeUnaPersona(ctx, tx, producto, "acme", "ana")
			return err
		})
		return filas, err
	}
	// Las seis tablas que siembra sembrarEntrada, una fila de cada persona.
	sembradas := map[string]int{
		"private_ingress_actions": 1, "private_ingress_bodies": 1, "private_ingress_devices": 1,
		"private_ingress_key_plans": 1, "private_ingress_scopes": 1, "private_ingress_tasks": 1,
	}

	if filas, err := purgar("calendar"); err != nil || len(filas) != 0 {
		t.Fatalf("con la llave de Calendar se borró la entrada del Hub: %v (%v)", filas, err)
	}
	filas, err := purgar("hub")
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(filas, sembradas) {
		t.Fatalf("la supresión cuenta %v; quiere %v", filas, sembradas)
	}
	// Lo que queda en acme es lo de carla, entero.
	if got := filasDeEntrada(t, admin, "acme"); !maps.Equal(got, sembradas) {
		t.Fatalf("tras la supresión de ana, acme tiene %v; quiere lo de carla, %v", got, sembradas)
	}
	if filas, err := purgar("hub"); err != nil || len(filas) != 0 {
		t.Fatalf("repetida, la supresión borró %v (%v)", filas, err)
	}
}
