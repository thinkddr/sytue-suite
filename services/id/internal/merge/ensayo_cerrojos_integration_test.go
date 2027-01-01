// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package merge

import (
	"context"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
)

// Segunda revisión de D2, hallazgo 3: el ensayo de claves corría el gancho
// platform_merge_prepare ANTES de contar, y el gancho toca filas vivas —en Docs,
// Rooms y Mail también de terceras organizaciones—. Esas filas quedaban bloqueadas
// todo lo que tardase en contar cada tabla del servicio, que en una organización
// grande es mucho, y cualquiera que escribiese en ellas esperaba.
//
// Ahora se cuenta primero sin gancho, que solo lee, y el gancho va al final, con un
// plazo de cerrojo corto, seguido solo del recuento de las tablas que ha tocado. La
// prueba para el ensayo mientras cuenta una tabla que el gancho no toca y mira si la
// fila de la tercera organización está libre.
//
// VISTO EN ROJO (2026-12-07): con el gancho antes de contar, la fila de la tercera
// organización estaba bloqueada mientras el ensayo esperaba (55P03 con NOWAIT).
func TestElEnsayoNoRetieneFilasVivasMientrasCuenta(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, fstest.MapFS{"migrations/0001_vacia.up.sql": &fstest.MapFile{Data: []byte(`SELECT 1;`)}}, "migrations")
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	admin := h.PoolSinRLS(t)
	tablaMovible(t, admin, `CREATE TABLE fusion_contactos(tenant text NOT NULL, owner_sub text NOT NULL, politica text NOT NULL,
	    CONSTRAINT fusion_contactos_una UNIQUE(tenant, owner_sub))`, "fusion_contactos")
	// Contar fusion_grande evalúa la expresión de su índice, y la expresión espera un
	// cerrojo consultivo: así la prueba para el ensayo justo mientras cuenta una tabla
	// que el gancho no toca, sin depender de cuánto tarde.
	if _, err := admin.Exec(ctx, `CREATE FUNCTION fusion_espera(x text) RETURNS text LANGUAGE plpgsql IMMUTABLE AS $f$
	    BEGIN PERFORM pg_advisory_xact_lock_shared(4242); RETURN x; END $f$`); err != nil {
		t.Fatal(err)
	}
	tablaMovible(t, admin, `CREATE TABLE fusion_grande(tenant text NOT NULL, clave text NOT NULL);
	    CREATE UNIQUE INDEX fusion_grande_una ON fusion_grande (tenant, fusion_espera(clave))`, "fusion_grande")
	// El gancho junta la política de contacto de quien está en las dos (como el de
	// Rooms) y, de paso, reescribe la de los contactos de terceras organizaciones.
	if _, err := admin.Exec(ctx, `INSERT INTO fusion_contactos VALUES($1,'ana','abierta'),($2,'ana','cerrada'),('tercera','luis','abierta')`, origen, destino); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO fusion_grande VALUES($1,'x'),($2,'x')`, origen, destino); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `CREATE FUNCTION `+PrepareFunc+`(source text, target text) RETURNS text LANGUAGE plpgsql AS $f$
	    BEGIN
	      UPDATE fusion_contactos SET politica = politica WHERE tenant NOT IN (source, target);
	      DELETE FROM fusion_contactos d WHERE d.tenant = target
	         AND EXISTS (SELECT 1 FROM fusion_contactos o WHERE o.tenant = source AND o.owner_sub = d.owner_sub);
	      RETURN 'políticas juntadas';
	    END $f$`); err != nil {
		t.Fatal(err)
	}

	bloqueador, err := admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = bloqueador.Rollback(context.WithoutCancel(ctx)) }()
	if _, err := bloqueador.Exec(ctx, `SELECT pg_advisory_xact_lock(4242)`); err != nil {
		t.Fatal(err)
	}

	type resultado struct {
		choques      []pg.ScopeBoundBlocker
		sinComprobar []string
		err          error
	}
	hecho := make(chan resultado, 1)
	go func() {
		var r resultado
		r.err = h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
			if err != nil {
				return err
			}
			r.choques, r.sinComprobar, err = clavesQueChocarian(ctx, tx, inventory, origen, destino)
			return err
		})
		hecho <- r
	}()
	if visto, err := pgtest.EsperarUnBloqueo(ctx, admin, nil); err != nil || !visto {
		t.Fatalf("el ensayo no llegó a esperar contando fusion_grande: %v", err)
	}
	libre := admin.QueryRow(ctx, `SELECT owner_sub FROM fusion_contactos WHERE tenant='tercera' FOR UPDATE NOWAIT`).Scan(new(string))
	if err := bloqueador.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	r := <-hecho
	if libre != nil {
		t.Fatalf("mientras el ensayo contaba, la fila de la tercera organización estaba bloqueada: %v", libre)
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
	// Y el resultado es el mismo que antes: lo que el gancho junta no bloquea; lo
	// que no toca, sí.
	if len(r.choques) != 1 || r.choques[0].Table != "fusion_grande" || len(r.sinComprobar) != 0 {
		t.Fatalf("choques %+v, sin comprobar %v: quiero solo fusion_grande", r.choques, r.sinComprobar)
	}
}

// Y lo que el gancho crea también se cuenta: el recuento tras el gancho no se
// limita a lo que chocaba sin él, sino a todo lo que ha tocado.
//
// VISTO EN ROJO (2026-12-07): dando por intactas todas las tablas, la raíz que el
// gancho crea en el destino no salía como choque.
func TestElEnsayoCuentaLoQueElGanchoCrea(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, fstest.MapFS{"migrations/0001_vacia.up.sql": &fstest.MapFile{Data: []byte(`SELECT 1;`)}}, "migrations")
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	tablaMovible(t, admin, `CREATE TABLE fusion_raices(tenant text NOT NULL, owner_sub text NOT NULL,
	    CONSTRAINT fusion_raices_una UNIQUE(tenant, owner_sub))`, "fusion_raices")
	if _, err := admin.Exec(ctx, `INSERT INTO fusion_raices VALUES($1,'ana')`, origen); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `CREATE FUNCTION `+PrepareFunc+`(source text, target text) RETURNS text LANGUAGE plpgsql AS $f$
	    BEGIN INSERT INTO fusion_raices VALUES(target, 'ana'); RETURN 'un gancho que se equivoca'; END $f$`); err != nil {
		t.Fatal(err)
	}
	choques, _ := ensayoDeClaves(t, h.Pool)
	if len(choques) != 1 || choques[0].Constraint != "fusion_raices_una" {
		t.Fatalf("lo que crea el gancho no se contó: %+v", choques)
	}
}
