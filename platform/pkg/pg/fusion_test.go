// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	"strings"
	"testing"
)

// La consulta de claves repetidas tiene que contar exactamente lo que haría fallar
// el UPDATE de MoveService: las claves del índice SIN `tenant`, con su WHERE si es
// parcial, y sin contar dos NULL como iguales salvo NULLS NOT DISTINCT. Y tiene que
// saber de quién son cuando la clave lleva owner_sub o subject.
//
// VISTO EN ROJO (2026-12-07): dejando `tenant` entre las claves, la consulta de
// org_settings comparaba el tenant del origen con el del destino y no encontraba
// nunca nada; y sin el IS NOT NULL, dos filas con NULL contaban como choque.
func TestConsultaDeClaveRepetida(t *testing.T) {
	sql, ok := consultaDeClaveRepetida("org_settings", indiceUnico{
		nombre: "org_settings_pkey", claves: []string{"tenant"}, columnas: []string{"tenant"},
	})
	const ajustes = `SELECT count(*),'{}'::text[] FROM (SELECT 1 AS c1 FROM "org_settings" WHERE tenant=$1 INTERSECT SELECT 1 FROM "org_settings" WHERE tenant=$2) x`
	if !ok || sql != ajustes {
		t.Fatalf("org_settings (solo tenant):\n  got:  %s\n  want: %s", sql, ajustes)
	}

	sql, ok = consultaDeClaveRepetida("calendars", indiceUnico{
		nombre:    "calendars_unique_name",
		claves:    []string{"tenant", "owner_sub", "lower(name)"},
		columnas:  []string{"tenant", "owner_sub", ""},
		predicado: "(deleted_at IS NULL)",
	})
	const calendarios = `SELECT count(*),coalesce(array_agg(DISTINCT x.c1::text),'{}') FROM (` +
		`SELECT (owner_sub) AS c1,(lower(name)) AS c2 FROM "calendars" WHERE tenant=$1 AND ((deleted_at IS NULL)) AND (owner_sub) IS NOT NULL AND (lower(name)) IS NOT NULL ` +
		`INTERSECT SELECT (owner_sub),(lower(name)) FROM "calendars" WHERE tenant=$2 AND ((deleted_at IS NULL)) AND (owner_sub) IS NOT NULL AND (lower(name)) IS NOT NULL) x`
	if !ok || sql != calendarios {
		t.Fatalf("calendars_unique_name:\n  got:  %s\n  want: %s", sql, calendarios)
	}

	// `tenant` detrás y la persona por `subject`; NULLS NOT DISTINCT sin IS NOT NULL.
	sql, ok = consultaDeClaveRepetida("presence", indiceUnico{
		nombre: "presence_pkey", claves: []string{"subject", "tenant"}, columnas: []string{"subject", "tenant"}, nullsIguales: true,
	})
	if !ok || !strings.Contains(sql, "array_agg(DISTINCT x.c1::text)") || strings.Contains(sql, "IS NOT NULL") ||
		!strings.Contains(sql, `SELECT (subject) AS c1 FROM "presence" WHERE tenant=$1 INTERSECT`) {
		t.Fatalf("presence: %s", sql)
	}

	// Sin `tenant` en la clave, reetiquetar no cambia el índice: no hay consulta.
	if _, ok := consultaDeClaveRepetida("accounts", indiceUnico{
		nombre: "accounts_address_idx", claves: []string{"lower(address)"}, columnas: []string{""},
	}); ok {
		t.Fatal("un índice sin tenant no puede chocar al reetiquetar")
	}
}

// Un índice con `tenant` dentro de una expresión o del WHERE no se puede comprobar
// comparando las claves sin `tenant`: reetiquetar cambia el valor indexado o qué
// filas entran. Antes se saltaba en silencio y el informe decía «nada impide»;
// ahora se dice que no se ha comprobado. Y no se confunde con `tenant_id`.
//
// VISTO EN ROJO (2026-12-07): con claveSinComprobar devolviendo siempre "", los
// cuatro primeros casos pasaban por comprobados.
func TestClaveSinComprobar(t *testing.T) {
	casos := []struct {
		nombre    string
		ix        indiceUnico
		comprobar bool
	}{
		{"tenant en una expresión", indiceUnico{claves: []string{"lower((tenant || name))"}, columnas: []string{""}}, false},
		{"tenant en el WHERE", indiceUnico{claves: []string{"owner_sub"}, columnas: []string{"owner_sub"}, predicado: "(tenant <> 'sistema'::text)"}, false},
		{"tenant columna y también en una expresión", indiceUnico{claves: []string{"tenant", "(tenant || name)"}, columnas: []string{"tenant", ""}}, false},
		{"tenant entre comillas", indiceUnico{claves: []string{`lower("tenant")`}, columnas: []string{""}}, false},
		{"calendario único por nombre", indiceUnico{claves: []string{"tenant", "owner_sub", "lower(name)"}, columnas: []string{"tenant", "owner_sub", ""}, predicado: "(deleted_at IS NULL)"}, true},
		{"tenant_id no es tenant", indiceUnico{claves: []string{"lower(tenant_id)"}, columnas: []string{""}, predicado: "(tenants > 0)"}, true},
		{"sin tenant", indiceUnico{claves: []string{"lower(address)"}, columnas: []string{""}}, true},
	}
	for _, c := range casos {
		if motivo := claveSinComprobar(c.ix); (motivo == "") != c.comprobar {
			t.Errorf("%s: motivo %q, comprobable quería %v", c.nombre, motivo, c.comprobar)
		}
	}
}
