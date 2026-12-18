// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	idhttp "git.sytue.eu/sytue/one/services/id/internal/http"
)

// El resumen dice lo que quien opera tiene que ver para decidir: qué organizaciones
// se saltaron porque su slug podría ser hoy de otra (y no se tocaron), lo que
// conserva una retención legal y los fallos, agrupados como en el relleno de lo
// muerto.
//
// VISTO EN ROJO (2026-12-14): sin la línea de las saltadas, «falta "saltadas, porque
// su organización ya no tiene ese slug y podría ser de otra: renombrada\n"».
func TestElResumenDeLaEntradaDiceLoSaltadoYLoRetenido(t *testing.T) {
	var w bytes.Buffer
	escribirResumenEntradaPrivada(&w, idhttp.ResumenEntradaPrivada{
		Organizaciones: 2, Saltadas: []string{"renombrada"},
		Filas: map[string]int{"hub": 4, "calendar": 6}, Personas: 3,
		Retenidas: []string{"calendar en globex: PTP01"},
		Fallos:    []error{errors.New("hub caído"), errors.New("hub caído")},
	})
	for _, linea := range []string{
		"organizaciones purgadas: 2\n",
		"saltadas, porque su organización ya no tiene ese slug y podría ser de otra: renombrada\n",
		"calendar: 6 filas borradas\nhub: 4 filas borradas\n",
		"personas suprimidas: 3\n",
		"retenidas: 1\n  calendar en globex: PTP01\n",
		"fallos: 2\n  hub caído (2 veces)\n",
		"repetirlo es seguro",
	} {
		if !strings.Contains(w.String(), linea) {
			t.Errorf("falta %q en:\n%s", linea, w.String())
		}
	}
	w.Reset()
	escribirResumenEntradaPrivada(&w, idhttp.ResumenEntradaPrivada{Seco: true, Organizaciones: 2})
	if !strings.Contains(w.String(), "en seco: no se ha borrado nada") || strings.Contains(w.String(), "repetirlo") {
		t.Errorf("en seco:\n%s", w.String())
	}
}
