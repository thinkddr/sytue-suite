// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	"slices"
	"testing"
)

// Las expresiones son las que publica pg_policies (pg_get_expr) para las tres
// políticas RESTRICTIVE de Rooms, antes y después de su migración 0090, y para el
// contrato de ámbito ligado de la plataforma.
const (
	consumidorAntes   = `((native_consumer = ''::text) OR (current_setting('app.matrix_native_consumer_contract'::text, true) = '1'::text))`
	consumidorDespues = `((native_consumer = ''::text) OR (current_setting('app.matrix_native_consumer_contract'::text, true) = '1'::text) OR (current_setting('app.merge'::text, true) = 'on'::text))`
	publicacionAntes  = `(current_setting('app.matrix_publication_contract'::text, true) = '1'::text)`
	publicacionLeer   = `((current_setting('app.matrix_publication_contract'::text, true) = '1'::text) OR sytue_scope_merge_preflight(tenant))`
)

func inventarioDePrueba() TenantMergeInventory {
	return TenantMergeInventory{
		Tables:     []string{"matrix_native_consents", "matrix_storage_publications", "notes"},
		Movable:    []string{"matrix_native_consents", "notes"},
		ScopeBound: []string{"matrix_storage_publications"},
	}
}

// Una política RESTRICTIVE se suma con AND a todas las demás: la permisiva de
// fusión no la abre. Si esconde filas a la fusión, el ensayo no las ve, el UPDATE
// de `tenant` no las mueve, el recuento de restos no las cuenta y se quedan en una
// organización retirada sin que nada lo diga. La fusión solo sabe juzgar la que
// deja pasar su contexto como término OR de primer nivel; cualquier otra hace que
// la tabla cuente como sin contrato, y eso para la fusión antes de pedir la firma.
//
// VISTO EN ROJO (2026-12-14): con el inventario de antes (que no miraba las
// RESTRICTIVE), las tres políticas de Rooms tal como están en `main` dejaban
// `matrix_native_consents` en Movable y `matrix_storage_publications` en ScopeBound,
// y Missing salía vacío.
func TestUnaRestrictivaQueEscondeFilasALaFusionLaPara(t *testing.T) {
	inv := inventarioDePrueba()
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "matrix_native_consents", Nombre: "matrix_native_consents_consumer_contract", Cmd: "ALL", Using: consumidorAntes},
		{Tabla: "matrix_storage_publications", Nombre: "matrix_storage_publications_contract", Cmd: "ALL", Using: publicacionAntes, Check: publicacionAntes},
	})
	if !slices.Equal(inv.Missing, []string{"matrix_native_consents", "matrix_storage_publications"}) {
		t.Fatalf("Missing = %v: las dos tablas esconden filas a la fusión", inv.Missing)
	}
	if got := inv.Restrictivas["matrix_native_consents"]; !slices.Equal(got, []string{"matrix_native_consents_consumer_contract"}) {
		t.Fatalf("el informe tiene que decir qué política es: %v", got)
	}
}

// El juicio es de la fusión y no cambia lo que ven las demás: la purga de un tenant
// decide con ScopeBound con qué modo borra cada tabla, y la admisión exige su
// guardián en las de ScopeBound y PrivateStates. Una tabla ligada que saliera de
// ScopeBound se purgaría con `app.merge='on'`, donde su contrato de ámbito esconde
// todas las filas: la purga borraría 0, se daría por completa con las filas dentro, y
// la admisión dejaría de vigilarla. Para parar la fusión basta con Missing.
//
// VISTO EN ROJO (2026-12-14): con el juicio sacando de Movable y de ScopeBound las
// tablas que no sabe juzgar, `matrix_storage_publications` desaparecía de ScopeBound
// y `matrix_native_consents` de Movable.
func TestElJuicioNoCambiaLoQueVenLaPurgaYLaAdmision(t *testing.T) {
	inv := inventarioDePrueba()
	inv.PrivateStates = []string{"matrix_storage_publications"}
	antes := inventarioDePrueba()
	antes.PrivateStates = slices.Clone(inv.PrivateStates)
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "matrix_native_consents", Nombre: "consumidor", Cmd: "ALL", Using: consumidorAntes},
		{Tabla: "matrix_storage_publications", Nombre: "publicaciones", Cmd: "ALL", Using: publicacionAntes, Check: publicacionAntes},
	})
	if len(inv.Missing) != 2 {
		t.Fatalf("Missing = %v: las dos tienen que parar la fusión", inv.Missing)
	}
	for _, lista := range []struct {
		nombre         string
		antes, despues []string
	}{
		{"Tables", antes.Tables, inv.Tables},
		{"Movable", antes.Movable, inv.Movable},
		{"ScopeBound", antes.ScopeBound, inv.ScopeBound},
		{"PrivateStates", antes.PrivateStates, inv.PrivateStates},
	} {
		if !slices.Equal(lista.antes, lista.despues) {
			t.Errorf("%s = %v, y era %v: la purga del tenant y la admisión lo leen", lista.nombre, lista.despues, lista.antes)
		}
	}
}

// Con el término de su contexto, la misma política deja de parar: Rooms 0090 añade
// `app.merge` a las de los consentimientos (que se mueven) y la lectura del ensayo
// a la de las publicaciones (que están ligadas al ámbito y solo se cuentan).
//
// VISTO EN ROJO (2026-12-14): sin comprobar el WITH CHECK de una tabla movible, la
// política de consumidor con `app.merge` solo en el USING pasaba: el UPDATE de
// `tenant` fallaría con 42501 a mitad de la fusión.
func TestUnaRestrictivaQueDejaPasarSuContextoNoPara(t *testing.T) {
	inv := inventarioDePrueba()
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "matrix_native_consents", Nombre: "consumidor", Cmd: "ALL", Using: consumidorDespues, Check: consumidorDespues},
		// Solo SELECT importa en una tabla ligada: el ensayo la lee y la fusión no la
		// escribe nunca. Su WITH CHECK sigue cerrado.
		{Tabla: "matrix_storage_publications", Nombre: "publicaciones", Cmd: "ALL", Using: publicacionLeer, Check: publicacionAntes},
		// Una tabla que no tiene `tenant` no es de la fusión.
		{Tabla: "otra", Nombre: "cualquiera", Cmd: "ALL", Using: publicacionAntes},
	})
	if len(inv.Missing) != 0 || len(inv.Restrictivas) != 0 {
		t.Fatalf("Missing = %v, Restrictivas = %v: las dos dejan pasar su contexto", inv.Missing, inv.Restrictivas)
	}

	inv = inventarioDePrueba()
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "matrix_native_consents", Nombre: "consumidor", Cmd: "ALL", Using: consumidorDespues, Check: consumidorAntes},
	})
	if !slices.Equal(inv.Missing, []string{"matrix_native_consents"}) {
		t.Fatalf("Missing = %v: el WITH CHECK cerrado haría fallar el UPDATE de tenant", inv.Missing)
	}
}

// El término tiene que estar arriba, no dentro de un AND ni de un NOT: `(x AND
// app.merge)` no deja pasar a la fusión si x es falso. Y un paréntesis dentro de un
// literal no cuenta como paréntesis.
//
// VISTO EN ROJO (2026-12-14): buscando el término con strings.Contains, el AND y el
// NOT pasaban por buenos; y sin saltar lo que va entre comillas, el «)» del literal
// cerraba antes de tiempo y el término de la fusión no se encontraba.
func TestElTerminoDeLaFusionTieneQueEstarArriba(t *testing.T) {
	const fusion = `(current_setting('app.merge'::text, true) = 'on'::text)`
	malas := []string{
		`((purpose = ''::text) AND ` + fusion + `)`,
		`(NOT ` + fusion + `)`,
		``,
	}
	for _, expr := range malas {
		if dejaPasar(expr, terminoFusion) {
			t.Errorf("%q no deja pasar a la fusión", expr)
		}
	}
	buenas := []string{
		fusion,
		`((purpose = ''::text) OR ` + fusion + `)`,
		`(` + fusion + ` OR (purpose = ''::text))`,
		`(((a = 1) AND (b = 2)) OR ` + fusion + `)`,
		`((purpose = 'a)'::text) OR ` + fusion + `)`,
		`(((purpose = ''::text) OR (b = 1)) OR ` + fusion + `)`,
		`((((purpose = ''::text) OR ` + fusion + `)) OR (b = 1))`,
	}
	for _, expr := range buenas {
		if !dejaPasar(expr, terminoFusion) {
			t.Errorf("%q deja pasar a la fusión", expr)
		}
	}
}

// Cada orden mira la expresión que le toca: una política de INSERT no tiene USING
// y no esconde nada al leer, pero su WITH CHECK sí cuenta para los ganchos que
// insertan; una de DELETE solo esconde a la purga. Y una tabla con regla de lo
// muerto se purga con la fusión apagada: su contexto es `app.merge_purge`.
//
// VISTO EN ROJO (2026-12-14): juzgando solo el USING, la política de INSERT cerrada
// de una tabla movible pasaba.
func TestCadaOrdenMiraSuExpresion(t *testing.T) {
	inv := inventarioDePrueba()
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "notes", Nombre: "solo_insertar", Cmd: "INSERT", Check: publicacionAntes},
	})
	if !slices.Equal(inv.Missing, []string{"notes"}) {
		t.Fatalf("Missing = %v: un gancho que inserta en notes fallaría", inv.Missing)
	}

	inv = inventarioDePrueba()
	inv.DeadRules = map[string]string{"notes": DeadCapture}
	inv.DeadStates = map[string]string{"notes": "notes"}
	const fusion = `(current_setting('app.merge'::text, true) = 'on'::text)`
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "notes", Nombre: "borrar", Cmd: "DELETE", Using: fusion},
	})
	if !slices.Equal(inv.Missing, []string{"notes"}) {
		t.Fatalf("Missing = %v: la purga de lo muerto corre con app.merge apagado", inv.Missing)
	}

	inv = inventarioDePrueba()
	inv.DeadRules = map[string]string{"notes": DeadCapture}
	inv.DeadStates = map[string]string{"notes": "notes"}
	const purga = `(current_setting('app.merge_purge'::text, true) = 'on'::text)`
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "notes", Nombre: "borrar", Cmd: "DELETE", Using: `(` + fusion + ` OR ` + purga + ` OR sytue_scope_merge_preflight(tenant))`},
	})
	if len(inv.Missing) != 0 {
		t.Fatalf("Missing = %v: deja pasar la fusión, la purga y la lectura del ensayo", inv.Missing)
	}
}
