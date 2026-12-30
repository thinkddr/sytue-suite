// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
)

const libroConTramos = `{"active":0,"sheets":[{"name":"H","cells":{` +
	`"A1":"uno <b>dos</b> <span style=\"color: #FF0000;\">rojo</span>",` +
	`"A2":"H<sub>2</sub>O y m<sup>2</sup>",` +
	`"A3":"una frase larga <b>con negrita</b> que <span style=\"font-size: 20pt;\">ocupa</span> varias líneas",` +
	`"A4":"<b>uno</b> dos"},"styles":{"A3":{"wrap":true},"A4":{"rot":30}},"colWidths":{"0":180},"rowHeights":{"2":120,"3":70}}]}`

// La letra de una parte del texto se pinta, un trozo por letra y sobre la misma línea base, y el libro se
// puede editar.
func TestTramosDeCeldaPintados(t *testing.T) {
	lz := lienzoEnVentana(t, libroConTramos)
	if _, ok := leer(libroConTramos); !ok {
		t.Fatal("un libro con parte de una celda en negrita se abre en solo lectura")
	}
	textos := textosDeCelda(lz, 0, 0)
	if len(textos) != 4 || textos[1].Text != "dos" || textos[3].Text != "rojo" {
		t.Fatalf("A1 se pinta en %d trozos", len(textos))
	}
	if textos[1].FontSource == textos[0].FontSource || textos[3].Color == textos[0].Color {
		t.Error("los trozos de A1 no llevan su letra")
	}
	if x := textos[0].Position().X + medirCon(textos[0], "uno "); textos[1].Position().X < x-0.5 || textos[1].Position().X > x+0.5 {
		t.Errorf("«dos» empieza en %v, no en %v", textos[1].Position().X, x)
	}
	indices := textosDeCelda(lz, 0, 1)
	if indices[1].TextSize >= indices[0].TextSize || indices[1].Position().Y <= indices[3].Position().Y {
		t.Error("el subíndice no va más pequeño y más abajo que el superíndice")
	}
	guarda(t, fyne.CurrentApp().Driver().CanvasForObject(lz.Rejilla).Capture())
}

// La letra va a lo seleccionado de la celda abierta, desde la cinta o con el teclado, y puesta a la celda
// entera manda sobre la de sus trozos.
func TestLetraEnParteDeUnaCelda(t *testing.T) {
	lz := lienzoEnVentana(t, `{"active":0,"sheets":[{"name":"H","cells":{"A1":"uno dos","A2":"12"}}]}`)
	r := lz.Rejilla
	abrir := func(f, desde, hasta int) {
		r.Seleccionar(0, f, false)
		r.Editar("")
		r.ed.Seleccionar(desde, hasta)
	}
	abrir(0, 4, 7)
	lz.Mandar(editor.Negrita, "")
	lz.Mandar(CmdEstilo, `{"color":"#FF0000"}`)
	if h := lz.Libro.HTML(0, 0); h != `uno <b><span style="color: #FF0000;">dos</span></b>` {
		t.Fatalf("A1 es %q", h)
	}
	if f := lz.Formato(); !f.Negrita {
		t.Error("la cinta no marca la negrita de lo elegido")
	}
	lz.Mandar(editor.Negrita, "")
	if h := lz.Libro.HTML(0, 0); h != `uno <span style="color: #FF0000;">dos</span>` {
		t.Errorf("quitarla deja %q", h)
	}

	abrir(0, 0, 3)
	r.ed.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyI, Modifier: fyne.KeyModifierShortcutDefault})
	if desde, hasta := r.ed.Seleccion(); !r.editando || desde != 0 || hasta != 3 {
		t.Errorf("tras Ctrl+I la celda abierta es %v y lo elegido, %d-%d", r.editando, desde, hasta)
	}
	r.ed.PonerTexto("unos dos")
	lz.Mandar(CmdEstilo, `{"fill":"#FFFF00"}`)
	if h := lz.Libro.HTML(0, 0); h != `<i>unos</i> <span style="color: #FF0000;">dos</span>` {
		t.Errorf("al escribir en ella queda %q", h)
	}

	r.Seleccionar(0, 0, false)
	lz.Mandar(CmdEstilo, `{"color":"#0000FF"}`)
	lz.Mandar(editor.Negrita, "")
	if h, e := lz.Libro.HTML(0, 0), lz.Libro.Estilo(0, 0); h != `<b><i>unos</i> dos</b>` || e.Tinta != "#0000FF" {
		t.Errorf("la letra de la celda entera deja %q con la tinta %q", h, e.Tinta)
	}

	abrir(0, 0, 4)
	lz.Mandar(CmdEstilo, `{"u":true,"size":18}`)
	r.Seleccionar(0, 0, false)
	lz.Mandar(CmdQuitarEstil, "")
	if h := lz.Libro.HTML(0, 0); h != `<b><i>unos</i> dos</b>` {
		t.Errorf("quitar el formato de la celda deja %q", h)
	}

	lz.Libro.poner(0, 0, 0, `uno <b><span style="color: #FF0000;">dos</span></b>`)
	lz.Mandar(CmdEstiloCelda, "good")
	if h := lz.Libro.HTML(0, 0); h != "uno dos" {
		t.Errorf("un estilo de celda deja %q", h)
	}

	abrir(1, 0, 1)
	lz.Mandar(editor.Negrita, "")
	if h := lz.Libro.HTML(0, 1); h != "<b>12</b>" {
		t.Errorf("un número es %q: su letra es de la celda entera", h)
	}
}

func textosDeCelda(lz *Lienzo, c, f int) (out []*canvas.Text) {
	vw, cps := lz.Rejilla.vista(), lz.Rejilla.r.celdas
	cp := cps[slices.IndexFunc(cps, func(cp *celdaPintada) bool {
		p := cp.caja.Position()
		return cp.texto.Visible() && p.X >= vw.x(c) && p.X < vw.x(c+1) && p.Y >= vw.y(f) && p.Y < vw.y(f+1)
	})]
	for _, t := range append([]*canvas.Text{cp.texto}, cp.mas...) {
		if t.Visible() {
			out = append(out, t)
		}
	}
	return out
}
