// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	idhttp "git.sytue.eu/sytue/one/services/id/internal/http"
)

// El resumen dice cada producto que aparece en cualquiera de las cuentas, también
// el que solo tiene fuentes retenidas por una retención legal, que es justo lo que
// quien opera tiene que ver.
//
// Los fallos iguales (una base caída falla igual en cada cuenta) salen una vez,
// con cuántas veces, y en el orden en que aparecieron.
//
// VISTO EN ROJO (2026-12-13): recorriendo solo los productos de Fuentes, la línea
// de drive (una fuente retenida y nada purgado) no salía; y escribiendo cada
// fallo, el del hub salía dos veces y sin «(2 veces)».
func TestElResumenDelRellenoDiceLoRetenido(t *testing.T) {
	var w bytes.Buffer
	escribirResumenLoMuerto(&w, idhttp.ResumenLoMuerto{
		Personas:   3,
		Fuentes:    map[string]int{"calendar": 2},
		Filas:      map[string]int{"calendar": 7},
		Retenidas:  map[string]int{"drive": 1},
		SinFuncion: []string{"notes"},
		Fallos: []error{
			errors.New("lo muerto de la cuenta en hub: caída"),
			errors.New("lo muerto de la cuenta en notes: tabla rota"),
			errors.New("lo muerto de la cuenta en hub: caída"),
		},
	})
	for _, linea := range []string{
		"personas que no vuelven: 3\n",
		"calendar: 7 filas borradas en 2 fuentes, 0 con retención legal\n",
		"drive: 0 filas borradas en 0 fuentes, 1 con retención legal\n",
		"notes: la base aún no sabe borrar lo muerto",
		"fallos: 3\n  lo muerto de la cuenta en hub: caída (2 veces)\n  lo muerto de la cuenta en notes: tabla rota\n",
	} {
		if !strings.Contains(w.String(), linea) {
			t.Errorf("falta %q en:\n%s", linea, w.String())
		}
	}

	w.Reset()
	escribirResumenLoMuerto(&w, idhttp.ResumenLoMuerto{Seco: true, Fuentes: map[string]int{"calendar": 2}})
	if !strings.Contains(w.String(), "en seco: no se ha borrado nada") || !strings.Contains(w.String(), "calendar: 2 fuentes que purgar, 0 con retención legal\n") {
		t.Errorf("en seco no lo dice:\n%s", w.String())
	}
}
