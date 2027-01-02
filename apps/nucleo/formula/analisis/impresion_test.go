// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// TestImpresionComoLaWeb recorre los vectores que comparte con sheets/impresion.ts.
func TestImpresionComoLaWeb(t *testing.T) {
	datos, err := os.ReadFile("testdata/impresion.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos []struct {
			Op, Texto       string
			Crudo, Esperado any
			Antes           *Impresion
			Filas           bool
			Desde, Cantidad int
		}
	}
	if err := json.Unmarshal(datos, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Casos) == 0 {
		t.Fatal("sin vectores")
	}
	for i, c := range v.Casos {
		var got any
		texto := func(s string, ok bool) {
			if ok {
				got = s
			}
		}
		impresion := func(p *Impresion) {
			b, err := json.Marshal(p)
			if err != nil || json.Unmarshal(b, &got) != nil {
				t.Fatal(err)
			}
		}
		switch c.Op {
		case "area":
			texto(AreaDeImpresion(c.Texto))
		case "filas":
			texto(FilasDeTitulo(c.Texto))
		case "columnas":
			texto(ColumnasDeTitulo(c.Texto))
		case "sanear":
			impresion(SanearImpresion(c.Crudo))
		case "mover":
			d := formula.Desplazamiento{Filas: c.Filas, Desde: c.Desde, Cantidad: c.Cantidad, Tope: maxFilaHoja}
			impresion(c.Antes.Mover(func(ref string) (string, bool) {
				r := d.MoverReferencia(ref)
				return r, r != formula.RefRota
			}))
		default:
			t.Fatalf("caso %d: op desconocida %q", i, c.Op)
		}
		if !reflect.DeepEqual(got, c.Esperado) {
			t.Errorf("caso %d (%s %q): %v, quiero %v", i, c.Op, c.Texto, got, c.Esperado)
		}
	}
}
