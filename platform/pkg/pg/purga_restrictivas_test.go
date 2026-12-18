// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	"slices"
	"strings"
	"testing"
)

// La purga de un tenant borra y cuenta las tablas no ligadas con `app.merge='on'`.
// Una RESTRICTIVE que en ese contexto esconde filas se las esconde también al
// DELETE y al count(*): la tabla daría 0 filas y la purga se daría por completa
// con filas dentro, y Sytue ID mandaría borrar sus objetos. Con el juicio de la
// fusión (TenantMergeInventory.Restrictivas), la tabla no se toca y sale retenida
// aunque no se vea ninguna fila, con el nombre de la política.
//
// VISTO EN ROJO (2026-12-14): anotando solo las retenidas con filas visibles (`n >
// 0`, como antes), `matrix_native_consents` con su política de antes de Rooms 0090
// y 0 filas a la vista no salía retenida y la purga quedaba Completa.
func TestUnaRestrictivaQueEscondeFilasRetieneLaPurga(t *testing.T) {
	inv := inventarioDePrueba()
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "matrix_native_consents", Nombre: "matrix_native_consents_consumer_contract", Cmd: "ALL", Using: consumidorAntes},
	})
	tablas := tablasDePurga(inv)
	pendientes, retenidas := apartarRestrictivas(tablas)

	nombres := make([]string, 0, len(pendientes))
	for _, p := range pendientes {
		nombres = append(nombres, p.nombre)
	}
	// Ni se intenta borrar: lo que borrara sería solo lo que la política deja ver.
	if !slices.Equal(nombres, []string{"matrix_storage_publications", "notes"}) {
		t.Fatalf("pendientes = %v: la tabla con la RESTRICTIVE no se borra", nombres)
	}

	var res ResultadoPurga
	// Lo que verían el DELETE y el count(*) con la política: nada.
	if err := anotarRetenidas(tablas, retenidas, &res, func(tablaPurga) (int, error) { return 0, nil }); err != nil {
		t.Fatal(err)
	}
	if res.Completa() || len(res.Retenidas) != 1 || res.Retenidas[0].Tabla != "matrix_native_consents" ||
		!strings.Contains(res.Retenidas[0].Motivo, "matrix_native_consents_consumer_contract") {
		t.Fatalf("Retenidas = %+v: la purga no puede darse por completa", res.Retenidas)
	}
}

// Lo que el juicio deja pasar se purga como siempre, y una tabla retenida por otro
// motivo sigue saliendo solo si conserva filas.
//
// VISTO EN ROJO (2026-12-14): anotando toda tabla retenida aunque no se vea ninguna
// fila (sin distinguir las de una RESTRICTIVE), `notes` sin filas y con un guardián
// dejaba la purga sin completar.
func TestUnaRestrictivaQueLaFusionVeNoRetieneNada(t *testing.T) {
	inv := inventarioDePrueba()
	juzgarRestrictivas(&inv, []politicaRestrictiva{
		{Tabla: "matrix_native_consents", Nombre: "matrix_native_consents_consumer_contract", Cmd: "ALL", Using: consumidorDespues},
	})
	tablas := tablasDePurga(inv)
	pendientes, retenidas := apartarRestrictivas(tablas)
	if len(pendientes) != len(tablas) || len(retenidas) != 0 {
		t.Fatalf("pendientes = %v, retenidas = %v: la política de Rooms 0090 deja pasar la fusión", pendientes, retenidas)
	}
	retenidas["notes"] = "un guardián"
	var res ResultadoPurga
	if err := anotarRetenidas(tablas, retenidas, &res, func(tablaPurga) (int, error) { return 0, nil }); err != nil {
		t.Fatal(err)
	}
	if !res.Completa() {
		t.Fatalf("Retenidas = %+v: sin filas, un guardián no retiene nada", res.Retenidas)
	}
}
