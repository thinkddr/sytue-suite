// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/uacheck"
)

// hojaConTodo son 90 filas por 12 columnas con lo que se imprime sobre una hoja: tabla, formato
// condicional, un gráfico, una forma y encabezado propio.
func hojaConTodo() sheetData {
	sd := tablaLarga(90, 12)
	for f := 2; f <= 90; f++ {
		sd.Cells["B"+strconv.Itoa(f)] = strconv.Itoa(f * 7 % 50)
	}
	sd.Tables = []sheetTable{{Name: "Datos", Range: "A1:L90", Style: "blue"}}
	sd.CondFormats = []condRule{{Range: "B2:B90", Kind: "dataBar", Color: "#93C5FD"}}
	g := graficoEn("g", "bar", 40+4*110, 28+28*20)
	g.Range, g.Title = "A1:B9", "Gráfico"
	sd.Charts = []sheetChart{g}
	sd.Figures = []sheetFigure{{ID: "f", Kind: "shape", Shape: "rect", Text: "Aviso", X: 40 + 2*110, Y: 28 + 28*4, W: 160, H: 60, Fill: "#FDE68A"}}
	return sd
}

// encabezadoContado numera las páginas abajo a la derecha.
func encabezadoContado() *analisis.EncabezadoHoja {
	return &analisis.EncabezadoHoja{CabeceraPie: analisis.CabeceraPie{Footer: analisis.Zonas{"", "", "hoja &P de &N"}}}
}

// TestElPapelConTodoALaVez: el área, los títulos de los dos lados, la escala, «ajustar a», los saltos
// a mano y el encabezado cuadran entre sí, y las páginas son las que dice la vista de saltos.
func TestElPapelConTodoALaVez(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nota    string
		p       analisis.Impresion
		paginas int
	}{
		{"a escala", analisis.Impresion{Scale: 80, Rows: "1:1", Cols: "A:A"}, 4},
		{"a lo ancho, apaisada", analisis.Impresion{Rows: "1:1", Cols: "A:A", Landscape: true}, 3},
		{"en dos por dos", analisis.Impresion{Rows: "1:1", Cols: "A:A", FitW: 2, FitH: 2}, 4},
		{"en una, con dos saltos que mandan", analisis.Impresion{Rows: "1:1", FitW: 1, FitH: 1, RowBreaks: []int{20, 40}}, 3},
		{"un área con un salto dentro y otro fuera", analisis.Impresion{Rows: "1:1", Cols: "A:A", Area: "C10:F40", RowBreaks: []int{20, 60}, ColBreaks: []int{5}}, 4},
	} { // las filas son de 18 pt y las columnas de 82,5, a la escala de cada caso
		sd := hojaConTodo()
		c.p.HeaderFooter = encabezadoContado()
		sd.Print = &impresionHoja{c.p}
		data := impresa(t, sd)
		paginas := textoDePDF(t, data)
		if len(paginas) != c.paginas {
			t.Errorf("%s: %d páginas, quiero %d", c.nota, len(paginas), c.paginas)
		}
		raw, err := json.Marshal(sheetModel{Sheets: []sheetData{sd}})
		if err != nil {
			t.Fatal(err)
		}
		vista := 0
		for _, a := range PaginasDeHoja(string(raw), 0).Areas {
			vista += len(a.Filas) * len(a.Cols)
		}
		if vista != len(paginas) {
			t.Errorf("%s: la vista enseña %d páginas y salen %d", c.nota, vista, len(paginas))
		}
		for i, p := range paginas {
			pie := "hoja " + strconv.Itoa(i+1) + " de " + strconv.Itoa(len(paginas))
			if !strings.Contains(p, pie) || c.p.Cols != "" && !strings.Contains(p, "f1c1") {
				t.Errorf("%s, página %d: sin su pie o sin los títulos: %.120q", c.nota, i+1, p)
			}
		}
		if errs := uacheck.Verificar(data); len(errs) > 0 {
			t.Errorf("%s: no es accesible: %v", c.nota, errs)
		}
		capturar(t, data, "todo-"+strings.ReplaceAll(c.nota[:8], " ", "-"), 4)
	}
}

// TestImprimirSoloLaSeleccion: ese rango de esa hoja, aunque no sea la primera, esté oculta o tenga
// otra área guardada, con sus títulos y su encabezado.
func TestImprimirSoloLaSeleccion(t *testing.T) {
	t.Parallel()
	otra := hojaConTodo()
	otra.Name = "Otra"
	otra.Print = &impresionHoja{analisis.Impresion{Area: "A1:B2", Rows: "1:1", HeaderFooter: encabezadoContado()}}
	raw, err := json.Marshal(sheetModel{Sheets: []sheetData{tablaLarga(3, 3), otra}})
	if err != nil {
		t.Fatal(err)
	}
	st := stateWithContent(t, "doc:sheet", string(raw))
	pide := func(que SeleccionImpresa) []string {
		data, _, err := PDFDeSeleccion(time.Now(), "Libro", "es", st, que)
		if err != nil {
			t.Fatal(err)
		}
		if errs := uacheck.Verificar(data); len(errs) > 0 {
			t.Errorf("no es accesible: %v", errs)
		}
		nativo, err := PDFDeSeleccionDe(time.Now(), "Libro", "es", string(raw), que)
		if err != nil || len(textoDePDF(t, nativo)) != len(textoDePDF(t, data)) {
			t.Errorf("%v: desde el modelo sale otra cosa (%v)", que, err)
		}
		return textoDePDF(t, data)
	}
	p := pide(SeleccionImpresa{1, "C10:D12"})
	if len(p) != 1 {
		t.Fatalf("%d páginas", len(p))
	}
	for _, x := range []struct {
		texto string
		si    bool
	}{{"f1c3", true}, {"f10c3", true}, {"f12c4", true}, {"f12c5", false}, {"f9c3", false}, {"f13c3", false}, {"hoja 1 de 1", true}} {
		if strings.Contains(p[0], x.texto) != x.si {
			t.Errorf("«%s» en la selección: %v", x.texto, !x.si)
		}
	}
	if p := pide(SeleccionImpresa{1, "K:L"}); !strings.Contains(p[len(p)-1], "f90c12") {
		t.Error("unas columnas enteras no llegan hasta lo último")
	}
	if p := pide(SeleccionImpresa{0, ""}); len(p) != 1 || !strings.Contains(p[0], "f3c3") {
		t.Errorf("toda la primera hoja: %q", p)
	}
	for _, mal := range []SeleccionImpresa{{2, "A1"}, {-1, "A1"}, {0, "esto no"}} {
		if _, _, err := PDFDeSeleccion(time.Now(), "Libro", "es", st, mal); !errors.Is(err, ErrInvalidFormat) {
			t.Errorf("%+v: %v", mal, err)
		}
	}
}
