// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package seleccion

import (
	"encoding/json"
	"os"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los mismos casos que la web (`editor/seleccion.test.ts`), en los que además lo que sale se puede
// guardar y lo que entra no cambia.
//
// VISTO EN ROJO (2026-12-28), cambiando cada rama de sitio.
func TestLosCasosDeLaWeb(t *testing.T) {
	datos, err := os.ReadFile("testdata/seleccion.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		Que, Hacer, Modo string
		De, Otra, Sale   *model.Mascara
		Params           map[string]float64
		D, Foto          Punto
		Capa, SaleCapa   *model.Paso
		Si               bool
		Nombre, A, Texto string
		Receta           model.Receta
		SaleReceta       *model.Receta
	}
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	escrito := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, c := range casos {
		antes, receta := escrito(c.De), escrito(c.Receta)
		var sale, quiero any = nil, c.Sale
		switch c.Hacer {
		case "junta":
			sale = Junta(c.De, *c.Otra, Modo(c.Modo))
		case "retocada":
			sale = Retocada(c.De, *c.Otra, c.Modo)
		case "invertida":
			sale = Invertida(c.De)
		case "conMandos":
			sale = ConMandos(c.De, c.Params)
		case "movida":
			sale = Movida(c.De, c.D, c.Foto)
		case "conSeleccion":
			p := EnLaCapa(*c.Capa, c.De)
			if err := p.Valida(); err != nil {
				t.Errorf("%s: %v", c.Que, err)
			}
			sale, quiero = p, c.SaleCapa
		case "cabe":
			sale, quiero = Cabe(c.De), c.Si
		case "guardada":
			sale, quiero = Guardada(c.Receta, c.Nombre, *c.Otra), c.SaleReceta
		case "renombrada":
			sale, quiero = Renombrada(c.Receta, c.Nombre, c.A), c.SaleReceta
		case "sinGuardada":
			r := SinGuardada(c.Receta, c.Nombre)
			if r.Selecciones != nil && len(r.Selecciones) == 0 { // sin ninguna es como si nunca hubiera habido
				t.Errorf("%s: deja una lista vacía", c.Que)
			}
			sale, quiero = r, c.SaleReceta
		case "fichero":
			datos, err := EnFichero(c.Nombre, *c.De)
			if err != nil {
				t.Fatal(err)
			}
			sale = DeFichero(datos)
		case "deFichero":
			sale = DeFichero([]byte(c.Texto))
		default:
			t.Fatalf("%s: no sé hacer %q", c.Que, c.Hacer)
		}
		if hay, toca := escrito(sale), escrito(quiero); hay != toca {
			t.Errorf("%s: sale\n%s\ny tocaba\n%s", c.Que, hay, toca)
		}
		if escrito(c.De) != antes || escrito(c.Receta) != receta {
			t.Errorf("%s: ha cambiado la que se le dio", c.Que)
		}
	}
}
