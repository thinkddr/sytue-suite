// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	"context"
	"regexp"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// LAS TABLAS LIGADAS QUE SOLO VE SU DUEÑO (revisión de N5, 2026-12-14).
//
// La purga borra una tabla ligada al ámbito con la fusión apagada y `app.tenant`
// fijado. Varias tablas de Rooms (matrix_storage_authorities, _device_fences,
// _publications, _vault_handovers, matrix_resource_*…) solo dejan ver sus filas a
// su dueño (`app.matrix_authority_owner`, `app.resource_session_subject`…): ahí el
// DELETE no veía nada, el recuento daba 0 y la purga se daba por completa con las
// filas dentro. Contarlas como las lee el ensayo de la fusión
// (sytue_scope_merge_preflight, que todo contrato ligado declara y que el juicio de
// las RESTRICTIVE ya exige que pase) dice cuántas quedan de verdad.
//
// VISTO EN ROJO (2026-12-14): contando con el contexto del borrado (la fusión
// apagada y solo `app.tenant`), la tabla con dos filas del dueño daba 0.
func TestLaPurgaCuentaUnaLigadaComoElEnsayoDeLaFusion(t *testing.T) {
	tx := &txDeGUC{gucs: map[string]string{"app.merge": "on"}, tablas: map[string]tablaSimulada{
		// Como matrix_storage_device_fences: el contrato ligado y la política del dueño.
		"matrix_storage_device_fences": {filas: map[string]int{"p-se-va": 2, "se-queda": 1}},
		// Como e_ligada o matrix_storage_rooms: además, la del tenant.
		"matrix_storage_rooms": {filas: map[string]int{"p-se-va": 0, "se-queda": 4}, aislamiento: true},
	}}
	ctx := context.Background()

	n, err := contarDelTenant(ctx, tx, tablaPurga{nombre: "matrix_storage_device_fences", columna: "tenant", ligada: true}, "p-se-va")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("filas del dueño que quedan = %d, quiero 2: la purga no las ve y no puede darse por completa", n)
	}
	// La purga sigue después en su contexto: la fusión encendida para las tablas
	// movibles, y sin el origen del ensayo, que cerraría la llave de la entrada
	// privada (sytue_private_ingress_purging exige app.merge_source vacío).
	if tx.gucs["app.merge"] != "on" || tx.gucs["app.merge_preflight"] == "on" || tx.gucs["app.merge_source"] != "" {
		t.Fatalf("contexto tras contar = %v; quiero la fusión encendida y el ensayo apagado", tx.gucs)
	}

	// Una ligada que el tenant sí ve y ya está vacía sigue dando 0: la purga no se
	// queda retenida por tablas sin filas.
	if n, err := contarDelTenant(ctx, tx, tablaPurga{nombre: "matrix_storage_rooms", columna: "tenant", ligada: true}, "p-se-va"); err != nil || n != 0 {
		t.Fatalf("matrix_storage_rooms = %d, %v; quiero 0", n, err)
	}

	// Una movible se cuenta como se borra, con la fusión encendida y sin tocar nada.
	tx.sentencias = 0
	tx.tablas["notes"] = tablaSimulada{filas: map[string]int{"p-se-va": 3}, fusion: true}
	if n, err := contarDelTenant(ctx, tx, tablaPurga{nombre: "notes", columna: "tenant"}, "p-se-va"); err != nil || n != 3 || tx.sentencias != 0 {
		t.Fatalf("notes = %d, %v, %d set_config; quiero 3 sin cambiar el contexto", n, err, tx.sentencias)
	}
}

// El motivo de una ligada que conserva filas dice por qué, para quien decide.
//
// VISTO EN ROJO (2026-12-14): con el motivo genérico de antes, la retenida no decía
// que la purga no ve sus filas.
func TestElMotivoDeUnaLigadaQueConservaFilasDiceQueSoloLaVeSuDueno(t *testing.T) {
	if m := motivoSinBorrar(tablaPurga{nombre: "matrix_storage_device_fences", ligada: true}); m != motivoLigadaSinBorrar {
		t.Fatalf("motivo = %q", m)
	}
	if m := motivoSinBorrar(tablaPurga{nombre: "notes"}); m != motivoSinBorrarGenerico {
		t.Fatalf("motivo = %q", m)
	}
}

// tablaSimulada es una tabla con RLS forzada, como la ve la base según los GUC.
type tablaSimulada struct {
	filas map[string]int
	// aislamiento: tiene la política `tenant = current_setting('app.tenant')`.
	aislamiento bool
	// fusion: es movible (`current_setting('app.merge')='on'`); si no, está ligada
	// al ámbito (sytue_scope_merge_register) y solo su dueño la ve fuera del ensayo.
	fusion bool
}

func (s tablaSimulada) visibles(gucs map[string]string, tenant string) int {
	if s.fusion {
		if gucs["app.merge"] == "on" || (s.aislamiento && gucs["app.tenant"] == tenant) {
			return s.filas[tenant]
		}
		return 0
	}
	// scope_bound_merge_write (RESTRICTIVE): sytue_scope_merge_allowed().
	if gucs["app.merge"] == "on" {
		return 0
	}
	// scope_bound_merge_read: sytue_scope_merge_preflight(tenant).
	ensayo := gucs["app.merge_preflight"] == "on" && (gucs["app.merge_source"] == tenant || gucs["app.merge_target"] == tenant)
	if ensayo || (s.aislamiento && gucs["app.tenant"] == tenant) {
		return s.filas[tenant]
	}
	// La del dueño pide GUC que la purga no fija.
	return 0
}

// txDeGUC lleva los GUC que fija cada set_config y contesta a los count(*) con lo
// que la política de cada tabla deja ver con ellos.
type txDeGUC struct {
	pgx.Tx
	gucs       map[string]string
	tablas     map[string]tablaSimulada
	sentencias int
}

var (
	setConfigDePrueba = regexp.MustCompile(`set_config\('([a-z_.]+)',\s*(?:'([^']*)'|\$(\d+)),\s*true\)`)
	countDePrueba     = regexp.MustCompile(`^SELECT count\(\*\) FROM "([a-z_]+)" WHERE "tenant" = \$1$`)
)

func (t *txDeGUC) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	t.sentencias++
	for _, m := range setConfigDePrueba.FindAllStringSubmatch(sql, -1) {
		valor := m[2]
		if m[3] != "" {
			i, _ := strconv.Atoi(m[3])
			valor = args[i-1].(string)
		}
		t.gucs[m[1]] = valor
	}
	return pgconn.NewCommandTag("SELECT 1"), nil
}

func (t *txDeGUC) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	m := countDePrueba.FindStringSubmatch(sql)
	if m == nil {
		return filaGuion{err: errNoEsperada(sql)}
	}
	return filaDeRecuento(t.tablas[m[1]].visibles(t.gucs, args[0].(string)))
}

type filaDeRecuento int

func (f filaDeRecuento) Scan(dest ...any) error {
	*dest[0].(*int) = int(f)
	return nil
}

type errNoEsperada string

func (e errNoEsperada) Error() string { return "consulta no esperada: " + string(e) }
