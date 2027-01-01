// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// DÓNDE ESTÁ EL CORREO PROPIO QUE LLEGÓ POR UNA FUSIÓN (mail 0052). El gancho de la
// fusión anota bajo qué organización está el objeto de cada clave propia del
// origen, y la purga de un mensaje lo usa: la clave que vino por una fusión va a la
// cola del trabajador con su organización, en vez de devolverse para borrarla bajo
// la de quien purga, donde no está.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron.

// clavePropiaNueva es una clave propia con la forma real: la de la cuenta y un id.
func clavePropiaNueva(cuenta uuid.UUID) string {
	return "messages/" + cuenta.String() + "/" + uuid.NewString() + ".eml"
}

// anotarPrefijo deja anotado, como lo haría una fusión anterior, bajo qué
// organización está el objeto de la clave (vacía: no se sabe).
func anotarPrefijo(ctx context.Context, t *testing.T, admin *pg.Pool, key, organizacion string) {
	t.Helper()
	if _, err := admin.Exec(ctx, `INSERT INTO mail_prefijo_real (key, organizacion) VALUES ($1, NULLIF($2, ''))`, key, organizacion); err != nil {
		t.Fatal(err)
	}
}

// prefijosAnotados lee sin RLS lo anotado, como «clave → organización» («?» si no
// se sabe).
func prefijosAnotados(ctx context.Context, t *testing.T, admin *pg.Pool) map[string]string {
	t.Helper()
	filas, err := admin.Query(ctx, `SELECT key, coalesce(organizacion, '?') FROM mail_prefijo_real`)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	out := map[string]string{}
	for filas.Next() {
		var k, o string
		if err := filas.Scan(&k, &o); err != nil {
			t.Fatal(err)
		}
		out[k] = o
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// purgarBorrado borra el mensaje de `acc` y purga la papelera de la organización
// del contexto; devuelve lo que se devuelve para borrar.
func purgarBorrado(ctx context.Context, t *testing.T, st *store.Store, cuenta, mensaje uuid.UUID) []string {
	t.Helper()
	if err := st.DeleteMessage(ctx, cuenta, mensaje); err != nil {
		t.Fatal(err)
	}
	n, huerfanas, err := st.PurgeDeleted(ctx, time.Now().Add(time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("purga: n=%d err=%v", n, err)
	}
	return huerfanas
}

// El gancho anota las claves propias del origen con su nombre, deja como estaba
// la que ya venía anotada de una fusión anterior, no toca las del destino ni las
// compartidas, y repetirlo no cambia nada. Fuera de una fusión nadie escribe ahí.
func TestLaFusionAnotaDondeEstaLaClavePropiaDelOrigen(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	acme, globex := tenantCtx("acme"), tenantCtx("globex")
	ana := seedAccount(acme, t, st, "ana@acme.eu")
	cris := seedAccount(globex, t, st, "cris@globex.eu")
	propia, heredada, delDestino := clavePropiaNueva(ana.ID), clavePropiaNueva(ana.ID), clavePropiaNueva(cris.ID)
	conMensaje(acme, t, st, ana, propia)
	conMensaje(acme, t, st, ana, heredada)
	conMensaje(acme, t, st, ana, emlCompartido(acme, t, st, "acme", hashCompartido))
	conMensaje(globex, t, st, cris, delDestino)
	anotarPrefijo(acme, t, admin, heredada, "vieja")

	for pasada := 1; pasada <= 2; pasada++ {
		if err := h.Pool.InMergeTx(acme, func(tx pgx.Tx) error {
			_, err := tx.Exec(acme, `SELECT platform_merge_prepare('acme', 'globex')`)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if got, quiere := prefijosAnotados(acme, t, admin), map[string]string{propia: "acme", heredada: "vieja"}; !maps.Equal(got, quiere) {
			t.Fatalf("pasada %d: anotado %v, quiero %v", pasada, got, quiere)
		}
	}

	err := h.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
		_, err := tx.Exec(acme, `INSERT INTO mail_prefijo_real (key, organizacion) VALUES ($1, 'acme')`, clavePropiaNueva(ana.ID))
		return err
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("una transacción normal anotó un prefijo: %v", err)
	}
}

// La clave que vino por una fusión no se devuelve para borrarla bajo quien purga:
// va a la cola con la organización donde está su objeto, y el trabajador la borra
// ahí. La que no está anotada se sigue devolviendo, como antes (control).
func TestLaPurgaMandaLaClaveQueVinoPorFusionASuOrganizacion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("globex")
	cris := seedAccount(ctx, t, st, "cris@globex.eu")
	vino, nativa := clavePropiaNueva(cris.ID), clavePropiaNueva(cris.ID)
	anotarPrefijo(ctx, t, admin, vino, "acme")

	if huerfanas := purgarBorrado(ctx, t, st, cris.ID, conMensaje(ctx, t, st, cris, vino).ID); len(huerfanas) != 0 {
		t.Fatalf("se devolvió %v para borrarla bajo globex, donde no está", huerfanas)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE slug='acme' AND key=$1`, vino); n != 1 {
		t.Fatalf("la clave no está en la cola con su organización (%d)", n)
	}
	if borradas := pasarTrabajador(ctx, t, st); !slices.Equal(borradas, []string{"acme|" + vino}) {
		t.Fatalf("el trabajador borró %v; quiero acme|%s", borradas, vino)
	}
	if o, sigue := prefijosAnotados(ctx, t, admin)[vino]; sigue {
		t.Fatalf("borrado el objeto, su clave sigue anotada con %q", o)
	}

	if huerfanas := purgarBorrado(ctx, t, st, cris.ID, conMensaje(ctx, t, st, cris, nativa).ID); !slices.Equal(huerfanas, []string{nativa}) {
		t.Fatalf("la clave sin anotar debía devolverse para borrarla: %v", huerfanas)
	}
}

// LA RAMA DUDOSA DEL GANCHO, que es la que impide borrar bajo el prefijo equivocado.
// Una clave que usan a la vez el origen y el destino de la fusión no se sabe dónde
// está: queda sin organización, venga sin anotar o anotada con una tercera. La que
// ya estaba anotada con el origen es la segunda pasada de esta misma fusión (lo que
// renació en el origen, con su gemela ya movida al destino) y se queda con él; la
// anotada con una tercera que el destino no usa, también se queda como estaba.
func TestLaFusionDejaSinOrganizacionLaClaveQueTambienUsaElDestino(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	acme, globex := tenantCtx("acme"), tenantCtx("globex")
	ana := seedAccount(acme, t, st, "ana@acme.eu")
	cris := seedAccount(globex, t, st, "cris@globex.eu")
	enLasDos, deUnaTercera, segundaPasada, soloEnElOrigen := clavePropiaNueva(ana.ID), clavePropiaNueva(ana.ID),
		clavePropiaNueva(ana.ID), clavePropiaNueva(ana.ID)
	for _, k := range []string{enLasDos, deUnaTercera, segundaPasada} {
		conMensaje(acme, t, st, ana, k)
		conMensaje(globex, t, st, cris, k)
	}
	conMensaje(acme, t, st, ana, soloEnElOrigen)
	anotarPrefijo(acme, t, admin, deUnaTercera, "vieja")
	anotarPrefijo(acme, t, admin, segundaPasada, "acme")
	anotarPrefijo(acme, t, admin, soloEnElOrigen, "vieja")

	if err := h.Pool.InMergeTx(acme, func(tx pgx.Tx) error {
		_, err := tx.Exec(acme, `SELECT platform_merge_prepare('acme', 'globex')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	quiere := map[string]string{enLasDos: "?", deUnaTercera: "?", segundaPasada: "acme", soloEnElOrigen: "vieja"}
	if got := prefijosAnotados(acme, t, admin); !maps.Equal(got, quiere) {
		t.Fatalf("anotado %v, quiero %v", got, quiere)
	}
}

// El trabajador olvida dónde estaba un objeto cuando lo borra bajo la organización
// anotada, y solo entonces: la anotación que nombra otra organización dice que el
// objeto está en otro sitio, y se queda aunque haya borrado esa clave bajo la de la
// fila de la cola. Sin esto la tabla solo crecería y la bajada de la 0052 se
// negaría para siempre.
func TestElTrabajadorOlvidaSoloElPrefijoDeLoQueBorra(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("globex")
	cris := seedAccount(ctx, t, st, "cris@globex.eu")
	aqui, enOtra := clavePropiaNueva(cris.ID), clavePropiaNueva(cris.ID)
	anotarPrefijo(ctx, t, admin, aqui, "acme")
	anotarPrefijo(ctx, t, admin, enOtra, "otra")
	for _, q := range [][2]string{{"acme", aqui}, {"globex", enOtra}} {
		if _, err := admin.Exec(ctx, `INSERT INTO mail_private_purge_objects (slug, key) VALUES ($1, $2)`, q[0], q[1]); err != nil {
			t.Fatal(err)
		}
	}

	borradas := pasarTrabajador(ctx, t, st)
	slices.Sort(borradas)
	if quiero := []string{"acme|" + aqui, "globex|" + enOtra}; !slices.Equal(borradas, quiero) {
		t.Fatalf("el trabajador borró %v; quiero %v", borradas, quiero)
	}
	if got, quiere := prefijosAnotados(ctx, t, admin), map[string]string{enOtra: "otra"}; !maps.Equal(got, quiere) {
		t.Fatalf("anotado %v, quiero %v", got, quiere)
	}
}

// La purga de una organización olvida dónde estaban las claves propias de sus
// mensajes (su orden barre el prefijo de la organización y el de cada nombre que
// absorbió, que es donde están), dudosas incluidas, y no toca las de otra
// organización. Sin esto las filas sobrevivían a la purga con el identificador de la
// cuenta y el nombre de la organización absorbida.
func TestLaPurgaDelTenantOlvidaDondeEstabanSusClaves(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	acme, globex := tenantCtx("acme"), tenantCtx("globex")
	ana, cris := seedAccount(acme, t, st, "ana@acme.eu"), seedAccount(globex, t, st, "cris@globex.eu")
	vino, dudosa, deAcme := clavePropiaNueva(cris.ID), clavePropiaNueva(cris.ID), clavePropiaNueva(ana.ID)
	conMensaje(globex, t, st, cris, vino)
	conMensaje(globex, t, st, cris, dudosa)
	conMensaje(acme, t, st, ana, deAcme)
	anotarPrefijo(globex, t, admin, vino, "absorbida")
	anotarPrefijo(globex, t, admin, dudosa, "")
	anotarPrefijo(acme, t, admin, deAcme, "absorbida")

	contrato := func(ctx context.Context, tx pgx.Tx) error {
		_, err := purgarCorreoPrivado(ctx, tx, "globex", nil, pg.DepartedTenantPurge)
		return err
	}
	if res, err := pg.PurgarTenant(globex, h.Pool, "globex", contrato); err != nil || !res.Completa() {
		t.Fatalf("purga de globex: %+v %v", res, err)
	}
	if got, quiere := prefijosAnotados(acme, t, admin), map[string]string{deAcme: "absorbida"}; !maps.Equal(got, quiere) {
		t.Fatalf("anotado %v, quiero %v", got, quiere)
	}
}

// Con la captura de alguien reteniéndola, la clave que vino por una fusión se anota
// con la organización donde está su objeto, no con la de quien purga.
func TestLaClaveRetenidaQueVinoPorFusionSeAnotaConSuOrganizacion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("globex")
	ana, bea := seedAccount(ctx, t, st, "ana@globex.eu"), seedAccount(ctx, t, st, "bea@globex.eu")
	key := clavePropiaNueva(ana.ID)
	anotarPrefijo(ctx, t, admin, key, "acme")
	deAna := conMensaje(ctx, t, st, ana, key)
	deBea := conMensaje(ctx, t, st, bea, key)
	congelar(ctx, t, st, ana)
	// Como en clavePropiaRetenida: el mensaje de una cuenta congelada solo se borra
	// con su guarda apagada.
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		for _, q := range []string{
			`ALTER TABLE messages DISABLE TRIGGER mail_private_messages_guard`,
			`DELETE FROM messages WHERE id = '` + deAna.ID.String() + `'`,
			`ALTER TABLE messages ENABLE TRIGGER mail_private_messages_guard`,
		} {
			if _, err := tx.Exec(ctx, q); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if huerfanas := purgarBorrado(ctx, t, st, bea.ID, deBea.ID); len(huerfanas) != 0 {
		t.Fatalf("la clave retenida se devolvió para borrar: %v", huerfanas)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_claves_propias_retenidas WHERE slug='acme' AND key=$1`, key); n != 1 {
		t.Fatalf("la clave retenida no está anotada con su organización (%d)", n)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_claves_propias_retenidas WHERE slug='globex'`); n != 0 {
		t.Fatalf("la clave retenida se anotó bajo globex, donde no está (%d)", n)
	}
}

// Si no se sabe bajo qué organización está su objeto, la clave ni se devuelve ni se
// encola ni se anota: en la duda no se borra.
func TestLaClaveDudosaNoSeBorraEnNingunSitio(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("globex")
	cris := seedAccount(ctx, t, st, "cris@globex.eu")
	key := clavePropiaNueva(cris.ID)
	anotarPrefijo(ctx, t, admin, key, "")

	if huerfanas := purgarBorrado(ctx, t, st, cris.ID, conMensaje(ctx, t, st, cris, key).ID); len(huerfanas) != 0 {
		t.Fatalf("la clave dudosa se devolvió para borrar: %v", huerfanas)
	}
	for _, tabla := range []string{"mail_private_purge_objects", "mail_claves_propias_retenidas"} {
		if n := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE key=$1`, key); n != 0 {
			t.Errorf("la clave dudosa acabó en %s (%d)", tabla, n)
		}
	}
}

// La bajada de la 0052 se niega con un prefijo anotado: deshacerla perdería dónde
// está su objeto.
func TestLaBajadaDeLa0052SeNiegaConPrefijosAnotados(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	anotarPrefijo(ctx, t, admin, clavePropiaNueva(uuid.New()), "acme")
	migrador := bajarHasta(t, h, 52)
	if err := migrador.Steps(-1); err == nil || !strings.Contains(err.Error(), "mail_prefijo_real guarda 1 clave(s) propia(s)") {
		t.Fatalf("la bajada debía negarse: %v", err)
	}
}

// Y deja de negarse cuando el trabajador ha borrado el objeto anotado, que es lo
// que su HINT dice. Va en otra base: la bajada que se niega deja la versión sucia,
// y el migrador no la vuelve a intentar.
func TestLaBajadaDeLa0052SigueCuandoElTrabajadorBorraElObjeto(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("acme")
	key := clavePropiaNueva(uuid.New())
	anotarPrefijo(ctx, t, admin, key, "acme")
	if _, err := admin.Exec(ctx, `INSERT INTO mail_private_purge_objects (slug, key) VALUES ('acme', $1)`, key); err != nil {
		t.Fatal(err)
	}
	if borradas := pasarTrabajador(ctx, t, st); !slices.Equal(borradas, []string{"acme|" + key}) {
		t.Fatalf("el trabajador borró %v", borradas)
	}
	migrador := bajarHasta(t, h, 52)
	if err := migrador.Steps(-1); err != nil {
		t.Fatalf("borrado el objeto, la bajada debía seguir: %v", err)
	}
}
