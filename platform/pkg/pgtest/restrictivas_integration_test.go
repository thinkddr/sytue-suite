// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package pgtest_test

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
)

// El juicio de las RESTRICTIVE compara contra lo que publica pg_policies. Esta
// prueba es la que dice que la forma esperada es la de verdad: con una política
// escrita como la escribiría un servicio (sin `::text`, sin paréntesis de más),
// el término de la fusión tiene que reconocerse, y sin él la tabla tiene que salir
// sin contrato y con el nombre de la política.
func TestUnaRestrictivaSeJuzgaContraElCatalogoDeVerdad(t *testing.T) {
	h := pgtest.New(t, pg.WithScopeBoundMergeDDL(fstest.MapFS{"migrations/0001_init.up.sql": &fstest.MapFile{Data: []byte(`
-- sytue:scope-bound-merge-v1
CREATE TABLE abiertas(tenant text NOT NULL, consumidor text NOT NULL DEFAULT '');
ALTER TABLE abiertas ENABLE ROW LEVEL SECURITY;
ALTER TABLE abiertas FORCE ROW LEVEL SECURITY;
CREATE POLICY abiertas_merge ON abiertas USING(current_setting('app.merge',true)='on') WITH CHECK(current_setting('app.merge',true)='on');
CREATE POLICY abiertas_contrato ON abiertas AS RESTRICTIVE
    USING(consumidor='' OR current_setting('app.contrato',true)='1' OR current_setting('app.merge',true)='on')
    WITH CHECK(consumidor='' OR current_setting('app.contrato',true)='1' OR current_setting('app.merge',true)='on');

CREATE TABLE cerradas(tenant text NOT NULL, consumidor text NOT NULL DEFAULT '');
ALTER TABLE cerradas ENABLE ROW LEVEL SECURITY;
ALTER TABLE cerradas FORCE ROW LEVEL SECURITY;
CREATE POLICY cerradas_merge ON cerradas USING(current_setting('app.merge',true)='on') WITH CHECK(current_setting('app.merge',true)='on');
CREATE POLICY cerradas_contrato ON cerradas AS RESTRICTIVE
    USING(consumidor='' OR current_setting('app.contrato',true)='1')
    WITH CHECK(consumidor='' OR current_setting('app.contrato',true)='1');

CREATE TABLE ligadas(tenant text NOT NULL, pin text NOT NULL);
ALTER TABLE ligadas ENABLE ROW LEVEL SECURITY;
ALTER TABLE ligadas FORCE ROW LEVEL SECURITY;
CREATE POLICY ligadas_contrato ON ligadas AS RESTRICTIVE
    USING(current_setting('app.contrato',true)='1' OR sytue_scope_merge_preflight(tenant))
    WITH CHECK(current_setting('app.contrato',true)='1');
SELECT sytue_scope_merge_register('ligadas'::regclass);
`)}}), "migrations")
	ctx := t.Context()
	inv, err := pg.ConsultaInventarioDeFusion(ctx, h.Pool)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(inv.Missing, []string{"cerradas"}) || !slices.Equal(inv.Restrictivas["cerradas"], []string{"cerradas_contrato"}) {
		t.Fatalf("Missing = %v, Restrictivas = %v: solo `cerradas` esconde filas a la fusión", inv.Missing, inv.Restrictivas)
	}
	// `cerradas` sigue en Movable: el juicio solo añade a Missing (que ya para la
	// fusión) y no saca nada de lo que también leen la purga y la admisión.
	if !slices.Equal(inv.Movable, []string{"abiertas", "cerradas"}) || !slices.Equal(inv.ScopeBound, []string{"ligadas"}) {
		t.Fatalf("inventario: %+v", inv)
	}

	// Y lo que el juicio da por bueno es verdad: la fusión ve y mueve la fila con
	// consumidor, y el ensayo ve la ligada.
	admin := h.PoolSinRLS(t)
	for _, sql := range []string{`INSERT INTO abiertas VALUES('source','mail')`, `INSERT INTO ligadas VALUES('source','pin')`} {
		if _, err := admin.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE abiertas SET tenant='target' WHERE tenant='source'`)
		if err == nil && tag.RowsAffected() != 1 {
			t.Fatalf("la fusión no ve la fila con consumidor: %d", tag.RowsAffected())
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		inspection, err := pg.InspectScopeBoundMerge(ctx, tx, inv, "source", "target")
		if err == nil && (len(inspection.Blockers) != 1 || inspection.Blockers[0].Table != "ligadas") {
			t.Fatalf("el ensayo no ve la fila ligada: %+v", inspection.Blockers)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
