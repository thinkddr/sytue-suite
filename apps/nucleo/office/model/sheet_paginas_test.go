// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// TestLosCortesDePaginaSonLosDeLaWeb: los mismos vectores que `sheets/paginas.ts`. Con
// SYTUE_VECTORES=1 imprime lo que sale aquí.
func TestLosCortesDePaginaSonLosDeLaWeb(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../frontend/packages/office/test/vectores/calcus-paginas.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos []struct {
			Nota     string           `json:"nota"`
			Hoja     json.RawMessage  `json:"hoja"`
			Cajas    [][4]float64     `json:"cajas"`
			Esperado analisis.Paginas `json:"esperado"`
		} `json:"casos"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Casos {
		var sd sheetData
		if err := json.Unmarshal(c.Hoja, &sd); err != nil {
			t.Fatal(c.Nota, err)
		}
		m := &sheetModel{Sheets: []sheetData{sd}}
		l := nuevoLibroImpreso(m, "", pdfdoc.Nuevo(pdfdoc.Opciones{}))
		h, err := l.hoja(l.nombres[0], l.filtrada(0))
		if err != nil {
			t.Fatal(c.Nota, err)
		}
		if len(c.Cajas) > 0 {
			var flotan []flotante
			for _, b := range c.Cajas {
				flotan = append(flotan, flotante{x: b[0], y: b[1], w: b[2], h: b[3]})
			}
			if h.areas, err = areasDeImpresion(h.p, *l.filtrada(0), flotan); err != nil {
				t.Fatal(c.Nota, err)
			}
		}
		got := h.p.Paginar(h.areas, h.filasFijas, h.colsFijas)
		if os.Getenv("SYTUE_VECTORES") != "" {
			b, _ := json.Marshal(got)
			t.Logf("%s: %s", c.Nota, b)
		}
		if math.Abs(got.Escala-c.Esperado.Escala) > 1e-6 || !reflect.DeepEqual(got.Areas, c.Esperado.Areas) {
			t.Errorf("%s: %+v, quiero %+v", c.Nota, got, c.Esperado)
		}
	}
}

// TestLosSaltosCortanElPapel: el PDF tiene las páginas que dice el reparto, y cada una empieza
// donde el salto.
func TestLosSaltosCortanElPapel(t *testing.T) {
	t.Parallel()
	sd := tablaLarga(12, 6)
	sd.Print = &impresionHoja{analisis.Impresion{RowBreaks: []int{5, 9}, ColBreaks: []int{4}}}
	pdf := impresa(t, sd)
	capturar(t, pdf, "saltos", 6)
	p := textoDePDF(t, pdf)
	if len(p) != 6 {
		t.Fatalf("%d páginas, quiero 6", len(p))
	}
	// Hacia abajo y luego hacia la derecha.
	for i, quiero := range []string{"f1c1", "f5c1", "f9c1", "f1c4", "f5c4", "f9c4"} {
		if !strings.HasPrefix(strings.TrimSpace(p[i]), quiero) {
			t.Errorf("la página %d no empieza por %s: %q", i+1, quiero, p[i])
		}
	}
}
