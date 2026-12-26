// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCuentasSonLasDeLaWeb pasa los casos de `testdata/cuentas.json`, los mismos que
// `lib/cuentas.test.ts`: un céntimo de diferencia entre las dos versiones se ve aquí.
func TestCuentasSonLasDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/cuentas.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos struct {
		Billetes []struct {
			Total    int64
			Billetes []int64
		}
		Cambios []struct {
			Recibido, Total int64
			Cambio          *int64
		}
		Descuadres []struct{ Contado, Fondo, Efectivo, Descuadre int64 }
		Tramos     []struct{ Hoy, Vencimiento, Fecha, Tramo string }
		Prevision  []struct {
			Nombre, Hoy   string
			Cobros, Pagos []Abierta
			Filas         []FilaPrevision
		}
		Grupos []struct {
			Nombre     string
			Saldos     []api.ERPSaldoCuenta
			Resultados Resultados
			Situacion  Situacion
		}
		Formas []struct {
			Campo, Escrito, Pais string
			Formas               []string
		}
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos.Billetes) == 0 || len(casos.Prevision) == 0 || len(casos.Grupos) == 0 || len(casos.Formas) == 0 {
		t.Fatal("faltan casos")
	}
	for _, c := range casos.Billetes {
		if b := BilletesPara(c.Total); !slices.Equal(b, c.Billetes) {
			t.Errorf("BilletesPara(%d) = %v, quería %v", c.Total, b, c.Billetes)
		}
	}
	for _, c := range casos.Cambios {
		if d, ok := CambioDe(c.Recibido, c.Total); ok != (c.Cambio != nil) || (ok && d != *c.Cambio) {
			t.Errorf("CambioDe(%d, %d) = %d, %v", c.Recibido, c.Total, d, ok)
		}
	}
	for _, c := range casos.Descuadres {
		if d := DescuadreDe(c.Contado, c.Fondo, c.Efectivo); d != c.Descuadre {
			t.Errorf("DescuadreDe%+v = %d", c, d)
		}
	}
	for _, c := range casos.Tramos {
		if tr := TramoDe(Abierta{Vencimiento: c.Vencimiento, Fecha: c.Fecha}, c.Hoy); tr != c.Tramo {
			t.Errorf("TramoDe%+v = %s", c, tr)
		}
	}
	for _, c := range casos.Prevision {
		if f := Prevision(c.Cobros, c.Pagos, c.Hoy); !slices.Equal(f, c.Filas) {
			t.Errorf("%s:\n%+v\nquería\n%+v", c.Nombre, f, c.Filas)
		}
	}
	for _, c := range casos.Grupos {
		if r := ResultadosDe(c.Saldos); !reflect.DeepEqual(r, c.Resultados) {
			t.Errorf("%s: %+v, quería %+v", c.Nombre, r, c.Resultados)
		}
		if s := SituacionDe(c.Saldos); !reflect.DeepEqual(s, c.Situacion) {
			t.Errorf("%s: %+v, quería %+v", c.Nombre, s, c.Situacion)
		}
	}
	for _, c := range casos.Formas {
		if f := FormasDe(c.Campo, c.Escrito, c.Pais); !slices.Equal(f, c.Formas) {
			t.Errorf("FormasDe(%q, %q) = %q, quería %q", c.Campo, c.Escrito, f, c.Formas)
		}
	}
}
