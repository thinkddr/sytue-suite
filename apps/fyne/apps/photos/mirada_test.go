// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

// TestLosCasosDeLaMirada son los de la web (`testdata/mirada.json`, `lib/mirada.test.ts`): la misma
// sesión, paso a paso, mirando siempre a lo mismo.
func TestLosCasosDeLaMirada(t *testing.T) {
	datos, err := os.ReadFile("testdata/mirada.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Pasos [][]any
		Casos []struct {
			Nombre string
			Hueco  [5]float64
			Salen  [][]float64
		}
	}
	if err := json.Unmarshal(datos, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Casos) == 0 {
		t.Fatal("no hay casos")
	}
	for _, c := range f.Casos {
		h, v := huecoDeFoto{ancho: c.Hueco[0], alto: c.Hueco[1], sitio: punto{c.Hueco[2], c.Hueco[3]}, escala: c.Hueco[4]}, deEntrada
		for i, p := range f.Pasos {
			var n [5]float64
			for k, x := range p[1:] {
				n[k], _ = x.(float64)
			}
			switch p[0] {
			case "ampliar":
				v = v.ampliada(h, n[0], punto{n[1], n[2]})
			case "correr":
				v = v.corrida(h, n[0], n[1])
			case "girar":
				v = v.girada(h, n[0], punto{n[1], n[2]})
			case "mirar":
				v = h.mirandoA(punto{n[0], n[1]}, n[2], n[3])
			case "acercar":
				v = h.acercadaA(punto{n[0], n[1]}, punto{n[2], n[3]}, n[4])
			case "entera":
				v = h.entera(n[0])
			default:
				t.Fatalf("no se conoce %v", p[0])
			}
			salen := []float64{v.Z, v.X, v.Y, v.Giro}
			for _, e := range v.loQueSeVe(h) {
				salen = append(salen, e[0], e[1])
			}
			m := v.aMesa(h, punto{0.3, 0.8})
			salen = append(salen, m[0], m[1])
			if len(salen) != len(c.Salen[i]) {
				t.Fatalf("%s, %v: salen %d y no %d", c.Nombre, p, len(salen), len(c.Salen[i]))
			}
			for k, x := range salen {
				if math.Abs(x-c.Salen[i][k]) > 1e-6 {
					t.Errorf("%s, %v: el %d es %v y no %v", c.Nombre, p, k, x, c.Salen[i][k])
				}
			}
		}
	}
}
