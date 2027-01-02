// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
)

// centroEnlace devuelve un punto de la página (px de pantalla) sobre la primera pieza del bloque
// cuyo estilo lleva ese href.
func centroEnlace(t *testing.T, f *Folio, bloque int, href string) fyne.Position {
	t.Helper()
	c := f.cajas[bloque]
	z := f.escala()
	ox, oy := f.pag.origen()
	for _, l := range c.lineas {
		top := c.y + c.arribaTexto + l.y
		for _, pz := range l.piezas {
			if pz.est.Enlace == href && pz.ancho > 0 {
				mx := c.izq + l.x0 + pz.x + pz.ancho/2
				my := top + l.alto/2
				return fyne.NewPos(ox+mx*z, oy+my*z)
			}
		}
	}
	t.Fatalf("no se encontró un enlace %q en el bloque %d", href, bloque)
	return fyne.Position{}
}

func pulsarRaton(p *pagina, pos fyne.Position, mod fyne.KeyModifier) {
	ev := &desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: pos},
		Button:     desktop.MouseButtonPrimary,
		Modifier:   mod,
	}
	p.MouseDown(ev)
	p.MouseUp(ev)
}

// TestPulsarEnlaceDeTablaDeContenidos: pulsar un enlace del índice (ratón o toque, editando o
// en solo lectura) lleva el cursor y la vista al título destino, repinta la ventana visible y
// no dispara al pulsar el blanco a la derecha del renglón.
func TestPulsarEnlaceDeTablaDeContenidos(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<p>Portada</p><h1>Primero</h1>`)
	for range 45 {
		b.WriteString(`<p>Relleno de texto para separar los capítulos en páginas distintas del documento.</p>`)
	}
	b.WriteString(`<h2>Capítulo lejano</h2><p>Final</p>`)

	f := folioCon(t, b.String())
	f.Resize(fyne.NewSize(900, 600))
	f.scroll.Resize(fyne.NewSize(900, 600))
	f.pag.Resize(f.pag.MinSize())
	// Forzar la creación del renderer para cubrir también la ventana virtualizada al saltar.
	r := f.pag.CreateRenderer()
	r.Layout(f.pag.Size())

	ponerCursor(t, f, "Portada", 0)
	f.Mandar(editor.InsertarIndice, "")
	f.pag.Resize(f.pag.MinSize())
	r.Layout(f.pag.Size())

	bIndice := bloqueDe(t, f, "Capítulo lejano")
	bDestino := -1
	for i := bIndice + 1; i < len(f.bloques); i++ {
		if f.bloques[i].Texto() == "Capítulo lejano" {
			bDestino = i
			break
		}
	}
	if bDestino < 0 {
		t.Fatal("falta el título destino tras insertar el índice")
	}

	pos := centroEnlace(t, f, bIndice, "#h-2")

	// Al pasar el ratón por encima, el puntero es la mano; sobre el blanco a la derecha, la I.
	f.pag.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: pos}})
	if got := f.pag.Cursor(); got != desktop.PointerCursor {
		t.Errorf("sobre el enlace del índice el cursor es %v, quiero PointerCursor", got)
	}
	blanco := fyne.NewPos(pos.X+400, pos.Y)
	f.pag.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: blanco}})
	if got := f.pag.Cursor(); got != desktop.TextCursor {
		t.Errorf("en el blanco a la derecha el cursor es %v, quiero TextCursor", got)
	}

	// Pulsar en el blanco a la derecha del enlace NO navega.
	pulsarRaton(f.pag, blanco, 0)
	if f.cur.b == bDestino {
		t.Fatal("pulsar en el blanco a la derecha del enlace no debe saltar al destino")
	}

	// Pulsar sobre el enlace del índice con ratón lleva al título y desplaza el scroll.
	var avisadoScroll bool
	origScrolled := f.scroll.OnScrolled
	f.scroll.OnScrolled = func(off fyne.Position) {
		avisadoScroll = true
		if origScrolled != nil {
			origScrolled(off)
		}
	}
	pulsarRaton(f.pag, pos, 0)
	if f.cur.b != bDestino {
		t.Fatalf("clic en índice lleva al bloque %d, quiero %d", f.cur.b, bDestino)
	}
	if f.scroll.Offset.Y <= 0 {
		t.Errorf("el scroll no ha bajado al destino: Offset.Y = %v", f.scroll.Offset.Y)
	}
	if !avisadoScroll {
		t.Error("saltar a otra página no ha avisado a OnScrolled para repintar la ventana visible")
	}

	// En modo solo lectura y por toque (móvil), volver a subir y pulsar también lleva al destino.
	f.desplazarA(fyne.NewPos(0, 0))
	f.ctx.SoloLectura = true
	f.porRaton = false
	f.mover(punto{0, 0}, false)
	f.pag.Tapped(&fyne.PointEvent{Position: pos})
	if f.cur.b != bDestino || f.scroll.Offset.Y <= 0 {
		t.Errorf("toque en solo lectura: bloque %d (quiero %d), scroll Y=%v", f.cur.b, bDestino, f.scroll.Offset.Y)
	}
}

// TestPulsarEnlacesInternosYExternos: referencias cruzadas, marcadores (también codificados),
// notas al pie/final con vuelta a su llamada en línea y enlaces externos seguros.
func TestPulsarEnlacesInternosYExternos(t *testing.T) {
	f := folioCon(t,
		`<p>Ver <a href="#Introducci%C3%B3n">intro</a> · `+
			`<a data-xref="cap-1" href="#cap-1">Figura 1</a> · `+
			`<a href="#mi_marca">marca</a> · `+
			`nota<sup data-footnote-ref="1" id="fnref-1"><a href="#fn-1">1</a></sup> · `+
			`final<sup data-endnote-ref="1" id="enref-1"><a href="#en-1">i</a></sup> · `+
			`<a href="https://sytue.eu/docus">web</a> · `+
			`<a href="mailto:hola@sytue.eu">correo</a> · `+
			`<a href="javascript:alert(1)">malo</a></p>`+
			`<h1 id="Introducción">Introducción</h1>`+
			`<p data-caption="figura" id="cap-1">Figura 1. Esquema</p>`+
			`<p id="mi_marca">Párrafo marcado</p>`+
			`<section data-footnotes=""><ol><li id="fn-1" value="1">Texto nota <a href="#fnref-1">↩</a></li></ol></section>`+
			`<section data-endnotes=""><ol><li id="en-1" value="1">Nota final <a href="#enref-1">↩</a></li></ol></section>`)

	var abiertos []string
	f.AbrirEnlace = func(href string) { abiertos = append(abiertos, href) }

	// Marcador con acento codificado en porcentaje.
	pulsarRaton(f.pag, centroEnlace(t, f, 0, "#Introducci%C3%B3n"), 0)
	if f.cur.b != 1 {
		t.Errorf("marcador codificado lleva a %d, quiero 1", f.cur.b)
	}

	// Referencia cruzada (data-xref).
	pulsarRaton(f.pag, centroEnlace(t, f, 0, "#cap-1"), 0)
	if f.cur.b != 2 {
		t.Errorf("referencia cruzada lleva a %d, quiero 2", f.cur.b)
	}

	// Marcador de párrafo.
	pulsarRaton(f.pag, centroEnlace(t, f, 0, "#mi_marca"), 0)
	if f.cur.b != 3 {
		t.Errorf("marcador de párrafo lleva a %d, quiero 3", f.cur.b)
	}

	// Nota al pie y vuelta a la llamada en línea (`<sup id="fnref-1">` dentro del bloque 0).
	pulsarRaton(f.pag, centroEnlace(t, f, 0, "#fn-1"), 0)
	bNota := bloqueDe(t, f, "Texto nota ↩")
	if f.cur.b != bNota {
		t.Fatalf("llamada de nota lleva a %d, quiero %d", f.cur.b, bNota)
	}
	pulsarRaton(f.pag, centroEnlace(t, f, bNota, "#fnref-1"), 0)
	if f.cur.b != 0 || f.cur.p == 0 {
		t.Errorf("vuelta de nota lleva a %+v, quiero bloque 0 en la llamada", f.cur)
	}

	// Nota al final y vuelta a su llamada en línea (`<sup id="enref-1">` dentro del bloque 0).
	pulsarRaton(f.pag, centroEnlace(t, f, 0, "#en-1"), 0)
	bFinal := bloqueDe(t, f, "Nota final ↩")
	if f.cur.b != bFinal {
		t.Fatalf("llamada de nota al final lleva a %d, quiero %d", f.cur.b, bFinal)
	}
	pulsarRaton(f.pag, centroEnlace(t, f, bFinal, "#enref-1"), 0)
	if f.cur.b != 0 || f.cur.p == 0 {
		t.Errorf("vuelta de nota al final lleva a %+v, quiero bloque 0 en la llamada", f.cur)
	}

	// Externos seguros se abren; javascript: nunca.
	pulsarRaton(f.pag, centroEnlace(t, f, 0, "https://sytue.eu/docus"), 0)
	pulsarRaton(f.pag, centroEnlace(t, f, 0, "mailto:hola@sytue.eu"), 0)
	pulsarRaton(f.pag, centroEnlace(t, f, 0, "javascript:alert(1)"), 0)
	if len(abiertos) != 2 || abiertos[0] != "https://sytue.eu/docus" || abiertos[1] != "mailto:hola@sytue.eu" {
		t.Errorf("enlaces externos abiertos = %q", abiertos)
	}

	// Ancla vacía en línea (documento importado en solo lectura): lleva a su párrafo, no al siguiente.
	ctx := &editor.Contexto{Tipo: editor.Documento, Zoom: 100, Regla: true, SoloLectura: true}
	ro := NuevoFolio(ctx)
	ctx.Lienzo = ro
	ro.Cargar(`<p><a href="#ancla_vacia">ir</a></p><p>Final con <span id="ancla_vacia"></span>marca</p><p>Despues</p>`)
	pulsarRaton(ro.pag, centroEnlace(t, ro, 0, "#ancla_vacia"), 0)
	if ro.cur.b != 1 {
		t.Errorf("ancla vacía en línea lleva a %d, quiero 1", ro.cur.b)
	}
}

// TestArrastrarMayusYBrochaNoAbrenElEnlace: seleccionar el texto de un enlace o pintar formato
// sobre él no dispara la navegación; Ctrl+clic sí la fuerza.
func TestArrastrarMayusYBrochaNoAbrenElEnlace(t *testing.T) {
	f := folioCon(t, `<p>Ir a <a href="#fin">Capítulo final</a></p><h1 id="fin">Capítulo final</h1>`)
	pos := centroEnlace(t, f, 0, "#fin")

	// Arrastrar desde el enlace para seleccionar texto: no navega.
	f.pag.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: pos}, Button: desktop.MouseButtonPrimary})
	f.pag.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(pos.X+30, pos.Y)}})
	f.pag.DragEnd()
	f.pag.MouseUp(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: pos}, Button: desktop.MouseButtonPrimary})
	if f.cur.b != 0 {
		t.Fatalf("arrastrar sobre un enlace no debe navegar: bloque %d", f.cur.b)
	}

	// Mayús+clic para extender selección: no navega.
	ponerCursor(t, f, "Ir a Capítulo final", 0)
	pulsarRaton(f.pag, pos, fyne.KeyModifierShift)
	if f.cur.b != 0 || !f.haySeleccion() {
		t.Fatalf("Mayús+clic debe extender selección sin navegar: cur=%+v anc=%+v", f.cur, f.anc)
	}

	// Con la brocha armada, clic simple no navega; Ctrl+clic sí.
	ponerCursor(t, f, "Ir a Capítulo final", 0)
	f.alternarBrocha()
	pulsarRaton(f.pag, pos, 0)
	if f.cur.b != 0 {
		t.Fatalf("con la brocha armada no debe navegar: bloque %d", f.cur.b)
	}
	pulsarRaton(f.pag, pos, fyne.KeyModifierControl)
	if f.cur.b != 1 {
		t.Errorf("Ctrl+clic debe llevar al destino: bloque %d", f.cur.b)
	}
}
