// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

const tablaDeTres = `<table><tbody><tr><td>Mes</td><td>Ventas</td><td>Año</td></tr>` +
	`<tr><td>enero</td><td>120</td><td>2026</td></tr><tr><td>febrero</td><td>95</td><td>2026</td></tr>` +
	`<tr><td>total</td><td>215</td><td></td></tr></tbody></table>`

// TestLaGaleriaDeEstilosDeTabla: elegir uno lo pone en la tabla del cursor en un solo paso, las casillas
// encienden sus partes y «Sin estilo» lo quita. Con SYTUE_CAPTURA_TABLA_GALERIA deja la captura.
func TestLaGaleriaDeEstilosDeTabla(t *testing.T) {
	f := folioCon(t, tablaDeTres)
	f.cur, f.anc, f.conCursor = punto{0, 0}, punto{0, 0}, true
	c := &editor.Contexto{Tipo: editor.Documento, Zoom: 100, Lienzo: f}
	o := cuerpoEstilosDeTabla(c, f, nil)
	w := test.NewTempWindow(t, o)
	muestra := func(k int) *muestraDeEfecto { return deTipo[*muestraDeEfecto](o)[k] }
	casilla := func(k int) *ui.Eleccion { return deTipo[*ui.Eleccion](o)[k] }
	if n := len(deTipo[*muestraDeEfecto](o)); n != 24 || !casilla(0).Disabled() {
		t.Fatalf("%d muestras; sin estilo no hay partes que encender", n)
	}
	if got := muestra(13).Nombre; got != "watermark.size.medium, table.style.blue" {
		t.Errorf("la muestra se llama %q", got)
	}
	test.Tap(muestra(13))
	if !muestra(13).puesta || !casilla(0).Marcada || casilla(1).Marcada || !strings.Contains(f.Serializar(), `data-estilo-tabla="media-blue encabezado filas"`) {
		t.Errorf("no se pone: %s", f.Serializar())
	}
	test.Tap(casilla(1))
	if !casilla(1).Marcada || !strings.Contains(f.Serializar(), `data-estilo-tabla="media-blue encabezado total filas"`) {
		t.Errorf("la fila de totales no se enciende: %s", f.Serializar())
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_TABLA_GALERIA")
	f.Mandar(editor.Deshacer, "")
	f.Mandar(editor.Deshacer, "")
	if strings.Contains(f.Serializar(), tablas.Atributo) {
		t.Errorf("no se deshace en dos pasos: %s", f.Serializar())
	}
}

// deTipo son las piezas de ese tipo que hay a la vista en o.
func deTipo[T fyne.CanvasObject](o fyne.CanvasObject) (out []T) {
	for _, x := range test.LaidOutObjects(o) {
		if p, ok := x.(T); ok {
			out = append(out, p)
		}
	}
	return out
}

// TestCadaCeldaPintaSusBordes: en el folio, de dos bordes que caen en la misma raya gana el más grueso y,
// si son iguales, el de la celda de antes; sin decir ninguno, la rejilla de siempre. Con
// SYTUE_CAPTURA_TABLA_FOLIO deja la captura.
func TestCadaCeldaPintaSusBordes(t *testing.T) {
	f := folioCon(t, tablaDeTres)
	if f.cajas[0].tabla.propios != nil {
		t.Error("sin bordes suyos se pinta la rejilla")
	}
	f = folioCon(t, `<table><tbody><tr><td style="border-right: 1px solid #ff0000;">a</td><td style="border-left: 1px solid #00ff00;">b</td></tr>`+
		`<tr><td style="border-top: 3px solid #0000ff;">c</td><td>d</td></tr></tbody></table>`)
	var gana [2]bordeMaq
	for _, b := range f.cajas[0].tabla.propios {
		switch {
		case b.celda == 0 && b.lado == 1 || b.celda == 1 && b.lado == 3:
			gana[0] = b
		case b.celda == 0 && b.lado == 2 || b.celda == 2 && b.lado == 0:
			gana[1] = b
		}
	}
	if gana[0].Color.R != 255 || gana[1].Color.B != 255 || gana[1].Grosor != 3 {
		t.Errorf("ganan %+v", gana)
	}

	var h strings.Builder
	for _, familia := range tablas.Familias {
		h.WriteString("<p>" + familia + "</p>" + tablaDeTres)
	}
	f = folioCon(t, h.String())
	for k, familia := range tablas.Familias {
		tb := f.bloques[1+k*13].Celda.Tabla
		tb.PonerEstilo(familia + "-" + tablas.Colores[k+1])
		tb.PonerEstilo("parte:total")
	}
	f.reestructurado()
	w := test.NewTempWindow(t, f)
	w.Resize(fyne.NewSize(900, 800))
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_TABLA_FOLIO")
}
