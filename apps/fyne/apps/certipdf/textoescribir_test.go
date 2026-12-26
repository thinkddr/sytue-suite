// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"image"
	"image/color"
	"math"
	"math/big"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// abrirTexto hace doble clic en él.
func abrirTexto(t *testing.T, p *Pantalla, k int) *escritura {
	t.Helper()
	h := p.hojas[0]
	pulsarEn(h, elMedio(h, p.bloques.de[0][k]), 2)
	if p.escribe == nil || h.escribe != p.escribe {
		t.Fatal("no se abre")
	}
	return p.escribe
}

func unaNota() api.PDFCambio {
	return api.PDFCambio{Op: "anotar", Datos: []AnotacionNueva{{Tipo: "caja", Rect: &Rect{300, 100, 340, 120}, Color: [3]float64{1, 0, 0}, Opacidad: 1, Grosor: 1}}}
}

func atajoDe(e *escritura, k fyne.KeyName) {
	e.editor.TypedShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: fyne.KeyModifierShortcutDefault})
}

// tintaEn es la caja de lo que no es del color del papel dentro de esa, en píxeles de la ventana.
func tintaEn(img image.Image, en image.Rectangle) image.Rectangle {
	out := image.Rectangle{}
	for y := en.Min.Y; y < en.Max.Y; y++ {
		for x := en.Min.X; x < en.Max.X; x++ {
			if r, g, b, _ := img.At(x, y).RGBA(); r+g+b < 3*0x9000 {
				out = out.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return out
}

// Se escribe encima del texto, a su tamaño y en su sitio, y el de debajo no se ve.
func TestSeEscribeEnSuSitio(t *testing.T) {
	p, w, _, listo := conHerramientaDeTexto(t)
	esperarQue(t, listo, "verse la hoja", func() bool { return p.hojas[0].estado == HojaDibujada })
	h := p.hojas[0]
	h.bloques = nil // solo las letras, sin contornos
	for _, k := range []int{elSuelto, elTitulo, elJustificado} {
		b := p.bloques.de[0][k]
		c := RectEnSVG(h.pagina, b.Rect)
		donde := func() image.Rectangle {
			en, z := absoluta(h), h.zoom
			return image.Rect(int(float64(en.X)+c.X*z), int(float64(en.Y)+c.Y*z), int(float64(en.X)+(c.X+c.Ancho)*z)+1, int(float64(en.Y)+(c.Y+c.Alto)*z)+1)
		}
		h.Refresh()
		antes := tintaEn(w.Canvas().Capture(), donde())
		d := donde().Min
		e := abrirTexto(t, p, k)
		w.Canvas().Unfocus() // sin cursor
		ahora := tintaEn(w.Canvas().Capture(), donde())
		antes, ahora = antes.Sub(d), ahora.Sub(donde().Min)
		if dx, dy := antes.Min.X-ahora.Min.X, antes.Min.Y-ahora.Min.Y; antes.Empty() || dx*dx > 4 || dy*dy > 4 || math.Abs(float64(antes.Max.Y-ahora.Max.Y)) > 2 {
			t.Errorf("%q estaba en %v y se escribe en %v", b.Texto, antes, ahora)
		}
		if k != elJustificado && math.Abs(float64(antes.Max.X-ahora.Max.X)) > 3 {
			t.Errorf("%q acababa en %v y escribiendo, en %v", b.Texto, antes.Max.X, ahora.Max.X)
		}
		e.editor.PonerTexto(" ")
		w.Canvas().Unfocus()
		if queda := tintaEn(w.Canvas().Capture(), donde().Inset(2)); !queda.Empty() {
			t.Errorf("%q se sigue viendo debajo en %v", b.Texto, queda)
		}
		e.cerrar()
	}
}

// Al pasar a la otra ventana, lo que se escribía se guarda.
func TestEscribirYPasarALaOtraVentana(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	p.dividir(ladoALado)
	abrirTexto(t, p, elSuelto)
	tecla(w, fyne.KeyEnd)
	teclear(w, " de 2026")
	otra := p.ventanas[1]
	p.activar(otra)
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := p.bloques.de[0][elSuelto].Texto; got != "Madrid, 3 de mayo de 2026" || p.escribe != nil || p.activa != otra {
		t.Errorf("queda %q, y la otra es la activa: %v", got, p.activa == otra)
	}
}

// Con doble clic, Intro o una letra se escribe; al pulsar fuera o con Ctrl+Intro se guarda, y
// Escape lo deja como estaba.
func TestEscribirEnUnTexto(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	if w.Canvas().Focused() != fyne.Focusable(e.editor) || p.hojas[0].marco != nil {
		t.Fatalf("el teclado está en %T", w.Canvas().Focused())
	}
	if at := e.editor.CursorTextOffset(); at < 6 || at > 11 {
		t.Errorf("el cursor queda en la letra %d, y se pulsó hacia la mitad", at)
	}
	tecla(w, fyne.KeyEnd)
	teclear(w, " de 2026")
	h := p.hojas[0]
	pulsarEn(h, enHoja(p, 300, 100), 0)
	trasGuardarTexto(t, p, caja, listo, 1)
	h = p.hojas[0]
	if got := p.bloques.de[0][elSuelto].Texto; got != "Madrid, 3 de mayo de 2026" || p.escribe != nil || h.escribe != nil {
		t.Errorf("queda %q, y se escribe en %v", got, p.escribe)
	}
	if elegido(p) != "Madrid, 3 de mayo de 2026" || h.marco == nil || w.Canvas().Focused() != fyne.Focusable(h.marco) {
		t.Errorf("queda elegido %q, y el teclado, en %T", elegido(p), w.Canvas().Focused())
	}

	tecla(w, fyne.KeyReturn)
	e = p.escribe
	if e == nil || e.editor.CursorTextOffset() != 25 {
		t.Fatal("Intro no lo abre con el cursor al final")
	}
	tecla(w, fyne.KeyReturn)
	teclear(w, "Firmado")
	if e.editor.Texto() != "Madrid, 3 de mayo de 2026\nFirmado" {
		t.Errorf("con Intro queda %q", e.editor.Texto())
	}
	atajoDe(e, fyne.KeyReturn)
	trasGuardarTexto(t, p, caja, listo, 2)
	if b := p.bloques.de[0][elSuelto]; strings.Join(strings.Fields(b.Texto), " ") != "Madrid, 3 de mayo de 2026 Firmado" || b.Alto < 2*b.Tamano {
		t.Errorf("con dos párrafos queda %q, de %v de alto", b.Texto, b.Alto)
	}

	teclear(w, "!") // sobre el marco
	if p.escribe == nil || !strings.HasSuffix(p.escribe.editor.Texto(), "Firmado!") {
		t.Fatal("al teclear no se escribe")
	}
	tecla(w, fyne.KeyEscape)
	if p.escribe != nil || p.Trabajando || elegido(p) == "" || p.HayRespuestas() || w.Canvas().Focused() != fyne.Focusable(p.hojas[0].marco) {
		t.Error("Escape no lo deja como estaba, elegido")
	}
	abrirTexto(t, p, elSuelto)
	pulsarEn(p.hojas[0], enHoja(p, 300, 100), 0)
	if p.escribe != nil || p.Trabajando {
		t.Error("sin cambiar nada, guarda")
	}

	// Vaciarlo lo quita.
	e = abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("")
	e.salir(nil)
	esperarQue(t, listo, "quitarlo", func() bool { return caja.guardados.Load() == 3 && len(p.bloques.de[0]) == 5 })
	if p.escribe != nil || elegido(p) != "" {
		t.Errorf("queda elegido %q", elegido(p))
	}
	abrirTexto(t, p, 0)
	teclear(w, "x")
	accionDe(t, p.escribe.opciones, "Quitar").AlPulsar()
	esperarQue(t, listo, "quitarlo", func() bool { return caja.guardados.Load() == 4 && len(p.bloques.de[0]) == 4 })
}

// Al desplazarse se leen los de otras páginas, y ni se suelta lo elegido ni se deja de escribir.
func TestLeerOtrasPaginasNoSueltaNada(t *testing.T) {
	p, _, _, _ := conHerramientaDeTexto(t)
	h := p.hojas[0]
	pulsarEn(h, elMedio(h, p.bloques.de[0][elSuelto]), 0)
	p.seguirConLosTextos()
	if elegido(p) != "Madrid, 3 de mayo" {
		t.Errorf("queda elegido %q", elegido(p))
	}
	e := abrirTexto(t, p, elSuelto)
	p.seguirConLosTextos()
	if p.escribe != e {
		t.Error("se deja de escribir")
	}
}

// Dos clics sobre el elegido, que tapa a la hoja, también lo abren.
func TestDobleClicSobreElElegido(t *testing.T) {
	p, _, _, _ := conHerramientaDeTexto(t)
	h := p.hojas[0]
	pulsarEn(h, elMedio(h, p.bloques.de[0][elSuelto]), 0)
	m := h.marco
	clic := &fyne.PointEvent{Position: fyne.NewPos(m.Size().Width/2, m.Size().Height/2)}
	m.Tapped(clic)
	m.pulsado = m.pulsado.Add(-plazoDoble)
	m.Tapped(clic)
	if p.escribe != nil {
		t.Fatal("dos clics sueltos lo abren")
	}
	m.Tapped(clic)
	if p.escribe == nil {
		t.Error("con doble clic no se abre")
	}
}

// Una lista lleva su tabulador, y el tabulador se escribe.
func TestEscribirEnUnaLista(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, laLista)
	e.cambiar(map[string]any{"color": "#0000ff"})
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := e.de.Texto; got != "1.\tPrimero\n2.\tSegundo" {
		t.Errorf("al cambiarle el color se vuelve a escribir: %q", got)
	}
	e.editor.PonerTexto(e.editor.Texto())
	// En uno vacío, Intro acaba la lista.
	tecla(w, fyne.KeyReturn)
	tecla(w, fyne.KeyReturn)
	if got := e.editor.Texto(); got != "1.\tPrimero\n2.\tSegundo\n" {
		t.Fatalf("la lista no se acaba: %q", got)
	}
	teclear(w, "3.")
	if !e.editor.AcceptsTab() {
		t.Fatal("el tabulador se sale")
	}
	tecla(w, fyne.KeyTab)
	teclear(w, "Tercero")
	e.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 2)
	if got := p.bloques.de[0][laLista].Texto; !strings.HasPrefix(got, "1.\tPrimero\n2.\tSegundo\n3.") || !strings.HasSuffix(got, "Tercero") {
		t.Errorf("queda %q", got)
	}
}

// Los justificados y los girados se escriben, y al guardarlos siguen siéndolo.
func TestEscribirEnUnoJustificadoYEnUnoGirado(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	antes := p.bloques.de[0]
	e := abrirTexto(t, p, elJustificado)
	e.editor.PonerCursor(len([]rune("Este ")))
	teclear(w, "nuevo ")
	e.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	b := p.bloques.de[0][elJustificado]
	if b.Texto != strings.Replace(parrafo, "Este ", "Este nuevo ", 1) || b.Alinear != "justificado" || math.Abs(b.Ancho-antes[elJustificado].Ancho) > 0.5 {
		t.Errorf("queda %q, %s y de %v", b.Texto, b.Alinear, b.Ancho)
	}
	e = abrirTexto(t, p, elGirado)
	if c := e.ocupa(p.hojas[0].pagina); c.X < 0 || c.X+c.Ancho > 600 || c.Ancho < antes[elGirado].Ancho || c.Ancho > 200 {
		t.Errorf("el girado se escribe en %+v", c)
	}
	e.editor.PonerTexto("Texto girado y más")
	e.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 2)
	if g := p.bloques.de[0][elGirado]; g.Texto != "Texto girado y más" || g.Giro != antes[elGirado].Giro || math.Abs(g.Rect[1]-antes[elGirado].Rect[1]) > 0.5 {
		t.Errorf("el girado queda %q en %v, a %v", g.Texto, g.Rect, g.Giro)
	}
}

// En una hoja girada se escribe derecho, según se ve.
func TestEscribirEnUnaHojaGirada(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	h := p.hojas[1]
	b := p.bloques.de[1][0]
	if b.Giro != 0 {
		t.Fatalf("en la hoja girada va a %v", b.Giro)
	}
	pulsarEn(h, elMedio(h, b), 2)
	c := RectEnSVG(h.pagina, b.Rect)
	if o := p.escribe.ocupa(h.pagina); !casiIgual(o.X, c.X) || !casiIgual(o.Y, c.Y) {
		t.Errorf("se escribe en %+v, y está en %+v", o, c)
	}
	tecla(w, fyne.KeyEnd)
	teclear(w, " y más")
	p.escribe.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := p.bloques.de[1][0]; got.Texto != "En la hoja girada y más" || elegido(p) != got.Texto {
		t.Errorf("queda %q, y elegido %q", got.Texto, elegido(p))
	}
	// Y ahí se añade otro.
	h = p.hojas[1]
	q := [2]float64{200, 400}
	pulsarEn(h, q, 0)
	if p.escribe == nil || p.escribe.de.Pagina != 1 {
		t.Fatal("no se abre otro en la segunda")
	}
	teclear(w, "Otro")
	p.escribe.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 2)
	otro := p.bloques.de[1][1]
	c = RectEnSVG(p.hojas[1].pagina, otro.Rect)
	if otro.Texto != "Otro" || otro.Giro != 0 || math.Abs(c.X-200) > 1 || math.Abs(c.Y+c.Alto/2-400) > 2 {
		t.Errorf("se añade %q a %v en %+v", otro.Texto, otro.Giro, c)
	}
}

// Con una parte seleccionada, la letra se le cambia solo a ella, junto con lo que se lleve escrito;
// y los botones dicen cómo está.
func TestLaLetraDeLoSeleccionado(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	tecla(w, fyne.KeyHome)
	teclear(w, "En ")
	seleccionar(e, 3, 6)
	if got := e.editor.SelectedText(); got != "Madrid" {
		t.Fatalf("seleccionado %q", got)
	}
	atajoDe(e, fyne.KeyB)
	trasGuardarTexto(t, p, caja, listo, 1)
	b := p.bloques.de[0][elSuelto]
	if b.Texto != "En Madrid, 3 de mayo" || !b.letraDe(3, 9).Negrita || b.letraDe(0, 2).Negrita || b.letraDe(10, 20).Negrita || b.letraDe(0, 9).Negrita {
		t.Fatalf("queda %q con %+v", b.Texto, b.Tramos)
	}
	if p.escribe != e || w.Canvas().Focused() != fyne.Focusable(e.editor) || e.editor.SelectedText() != "Madrid" || !e.como.Negrita {
		t.Fatalf("se deja de escribir, o de seleccionar: %q", e.editor.SelectedText())
	}
	if !conCintaActiva(t, e.opciones, "Negrita") {
		t.Error("el botón no dice que es negrita")
	}
	seleccionar(e, 10, 4)
	if conCintaActiva(t, e.opciones, "Negrita") {
		t.Error("el botón dice que es negrita lo que no lo es")
	}
	tecla(w, fyne.KeyHome)
	teclear(w, "Hoy, ")
	seleccionar(e, 8, 6)
	if !conCintaActiva(t, e.opciones, "Negrita") {
		t.Error("con algo sin guardar delante, ya no es negrita")
	}
	tecla(w, fyne.KeyHome)
	for range 5 {
		tecla(w, fyne.KeyDelete)
	}
	seleccionar(e, 3, 6)
	atajoDe(e, fyne.KeyB)
	trasGuardarTexto(t, p, caja, listo, 2)
	if b = p.bloques.de[0][elSuelto]; b.letraDe(3, 9).Negrita {
		t.Error("no se quita la negrita")
	}
	atajoDe(e, fyne.KeyI)
	trasGuardarTexto(t, p, caja, listo, 3)
	pulsarCinta(t, e.opciones, "Centrar")
	trasGuardarTexto(t, p, caja, listo, 4)
	b = p.bloques.de[0][elSuelto]
	if !b.letraDe(3, 9).Cursiva || b.letraDe(10, 20).Cursiva {
		t.Errorf("la cursiva queda en %+v", b.Tramos)
	}
	// Con todo, a todo.
	tecla(w, fyne.KeyHome)
	p.escribe.cambiar(map[string]any{"color": "#ff0000"})
	trasGuardarTexto(t, p, caja, listo, 5)
	if b = p.bloques.de[0][elSuelto]; b.letraDe(0, 20).Color != "#ff0000" {
		t.Errorf("sin seleccionar nada, el color queda en %+v", b.Tramos)
	}
	e.cerrar()
	if elegido(p) != "En Madrid, 3 de mayo" {
		t.Errorf("queda elegido %q", elegido(p))
	}
}

func conCintaActiva(t *testing.T, o fyne.CanvasObject, rotulo string) bool {
	t.Helper()
	return unoDe(t, o, func(b *editor.BotonCinta) bool { return b.Rotulo == rotulo }).Activo
}

// Un clic en un hueco abre otro que llega hasta el borde; un arrastre fija la columna. Vacío no
// guarda nada, y empieza con la última letra que se puso.
func TestAnadirUnTexto(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	h := func() *Hoja { return p.hojas[0] }
	pulsarEn(h(), enHoja(p, 80, 250), 0)
	e := p.escribe
	if e == nil || w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Fatal("un clic en un hueco no abre otro")
	}
	teclear(w, " ")
	pulsarEn(h(), enHoja(p, 80, 200), 0)
	if p.escribe != nil || p.Trabajando || h().escribe != nil {
		t.Fatal("vacío, guarda o no se cierra")
	}
	q := enHoja(p, 80, 250)
	h().AlGesto(h(), Gesto{Desde: q, Hasta: alLado(q, 4, 2)}, true) // al pulsar se tiembla
	e = p.escribe
	if n := len(unSelector(t, e.opciones).Opciones); n != 2 {
		t.Errorf("uno nuevo elige entre %d letras", n)
	}
	pulsarCinta(t, e.opciones, "Negrita")
	unSelector(t, e.opciones).AlElegir(1)
	if n := unSelector(t, e.opciones).Elegida; n != 1 {
		t.Errorf("con remates, está en la letra %d", n)
	}
	campo := campoDe(t, e.opciones)
	w.Canvas().Focus(campo)
	campo.PonerTexto("18")
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if p.Trabajando || w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Fatal("cambiar la letra de uno que aún no está, lo guarda, o se lleva el teclado")
	}
	teclear(w, "Un texto nuevo que no se parte porque cabe")
	atajoDe(e, fyne.KeyI)
	atajoDe(e, fyne.KeyI)
	if p.Trabajando {
		t.Fatal("con algo escrito, cambiarle la letra lo guarda")
	}
	e.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	b := p.bloques.de[0][6]
	if b.Texto != "Un texto nuevo que no se parte porque cabe" || !b.Negrita || b.Cursiva || !b.Remate || math.Abs(b.Tamano-18) > 0.05 || b.seReparte() || math.Abs(b.Rect[0]-80) > 1 || elegido(p) != b.Texto {
		t.Errorf("queda %+v, y elegido %q", b, elegido(p))
	}
	if b.Rect[1] > 250 || b.Rect[3] < 250 {
		t.Errorf("se pulsó en 250 y queda en %v", b.Rect)
	}

	// Hacia atrás, y con la letra del último.
	h().AlGesto(h(), Gesto{Desde: enHoja(p, 300, 180), Hasta: enHoja(p, 200, 150)}, false)
	if p.escribe != nil {
		t.Fatal("se abre antes de soltar")
	}
	h().AlGesto(h(), Gesto{Desde: enHoja(p, 300, 180), Hasta: enHoja(p, 200, 150)}, true)
	teclear(w, "Una columna estrecha")
	p.guardarRespuestas()
	trasGuardarTexto(t, p, caja, listo, 2)
	if n := len(unSelector(t, p.escribe.opciones).Opciones); n != 3 {
		t.Errorf("ya guardado, elige entre %d letras", n)
	}
	p.escribe.salir(nil)
	b = p.bloques.de[0][7]
	if strings.Join(strings.Fields(b.Texto), " ") != "Una columna estrecha" || b.Alto < 2*b.Tamano || !b.Negrita || math.Abs(b.Tamano-18) > 0.05 || math.Abs(b.Rect[0]-200) > 1 || math.Abs(b.Rect[3]-180) > 3 || b.Rect[2] > 301 {
		t.Errorf("en columna queda %+v", b)
	}
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape})

	// Sin ratón, desde la franja.
	accionDe(t, w.Content(), "Texto nuevo").AlPulsar()
	if p.escribe == nil || p.escribe.de.Pagina != 0 {
		t.Fatal("desde la franja no se abre")
	}
	// A una parte de uno nuevo: se guarda y luego se le cambia.
	teclear(w, "uno y dos")
	seleccionar(p.escribe, 0, 3)
	pulsarCinta(t, p.escribe.opciones, "Alinear a la derecha")
	if p.Trabajando || p.escribe.de.Alinear != "derecha" {
		t.Error("la alineación no es de todo")
	}
	p.escribe.cambiar(map[string]any{"negrita": false})
	esperarQue(t, listo, "guardarlo y cambiarlo", func() bool {
		return caja.guardados.Load() == 4 && !p.Trabajando && p.bloques.alLeer == nil && len(p.bloques.de[0]) == 9
	})
	if b = p.bloques.de[0][8]; b.Texto != "uno y dos" || b.letraDe(0, 3).Negrita || !b.letraDe(4, 9).Negrita || p.escribe == nil {
		t.Errorf("queda %q con %+v", b.Texto, b.Tramos)
	}
}

// En los que no se puede escribir se dice por qué, y lo demás se puede.
func TestUnTextoQueSoloSeMueve(t *testing.T) {
	p, w, _, _ := conHerramientaDeTexto(t)
	h := p.hojas[0]
	for motivo, clave := range map[string]string{"letras": "pdf.block.letters", "escritura": "pdf.block.script"} {
		p.elegirTextos(elegidos{})
		p.bloques.de[0][elSuelto].SoloMover = motivo
		pulsarEn(h, elMedio(h, p.bloques.de[0][elSuelto]), 2)
		if p.escribe != nil || h.marco == nil {
			t.Fatal("se escribe en él")
		}
		tecla(w, fyne.KeyReturn)
		teclear(w, "a")
		if p.escribe != nil || h.marco == nil || len(h.marco.mangos()) != 0 {
			t.Error("se escribe en él, o se ensancha")
		}
		que := []string{}
		todos(h.marco.opciones, func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ui.Parrafo:
				que = append(que, x.Texto)
			case *editor.BotonCinta, *ui.Selector:
				t.Error("deja cambiarle la letra")
			}
		})
		if !slices.Equal(que, []string{p.t(clave)}) {
			t.Errorf("dice %q", que)
		}
		if campoDe(t, h.marco.opciones).Texto() != "14" || h.marco.fijo() {
			t.Error("ni crece ni se mueve")
		}
	}
	// Con otro en el que sí, manda el que no.
	p.elegirTextos(p.bloques.elegidas.con(0, p.bloques.de[0][elTitulo].ID))
	hay := false
	todos(h.marco.opciones, func(o fyne.CanvasObject) { _, es := o.(*editor.BotonCinta); hay = hay || es })
	if hay || campoDe(t, h.marco.opciones).Texto() != "" {
		t.Error("con dos distintos deja cambiar la letra, o dice un cuerpo")
	}
}

// Una letra que no tiene ninguna fuente, o que no haya sitio, no se lleva lo escrito.
func TestSiNoSeGuardaSigueLoEscrito(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("Madrid \U00012000")
	pulsarEn(p.hojas[0], enHoja(p, 300, 100), 0)
	esperarQue(t, listo, "decirlo", func() bool { return p.Error != "" && !p.Trabajando })
	if p.Error != p.t("pdf.error.letterUnavailable") {
		t.Errorf("dice %q", p.Error)
	}
	sigue := func() {
		t.Helper()
		if p.escribe != e || e.hoja() == nil || e.editor.Texto() != "Madrid \U00012000" || w.Canvas().Focused() != fyne.Focusable(e.editor) || !p.HayRespuestas() {
			t.Fatalf("no sigue abierto: %v, %q", p.escribe == e, e.editor.Texto())
		}
	}
	sigue()
	// Con otra herramienta, vuelve a la suya para no perderlo.
	p.Error = ""
	elegir(p, Mano)
	esperarQue(t, listo, "decirlo otra vez", func() bool { return p.Error != "" && !p.Trabajando })
	if p.barra.Herramienta != EditarTexto {
		t.Error("se queda con la mano")
	}
	sigue()
	// Lo que esperaba a que se guardase tampoco se hace.
	p.Error = ""
	puesta := false
	p.Aplicar(unaNota(), "", func(bien bool) { puesta = bien })
	esperarQue(t, listo, "decirlo la tercera vez", func() bool { return p.Error != "" && !p.Trabajando })
	if puesta || caja.guardados.Load() != 0 {
		t.Error("sigue adelante sin guardarlo")
	}
	sigue()
	e.editor.PonerTexto("Madrid")
	caja.falla = errors.New("sin sitio")
	p.Error = ""
	e.salir(nil)
	dicho, bien := false, false
	p.guardarRelleno(func(si bool) { dicho, bien = true, si })
	w.Canvas().Unfocus()
	esperarQue(t, listo, "fallar", func() bool { return p.Error != "" && !p.Trabajando })
	caja.falla = nil
	if p.escribe != e || w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Fatal("se cierra, o pierde el teclado")
	}
	if !dicho || bien {
		t.Error("lo que esperaba a que se guardase se queda sin saberlo")
	}
	e.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if p.bloques.de[0][elSuelto].Texto != "Madrid" || p.escribe != nil {
		t.Errorf("queda %q", losTextos(p))
	}
}

// Lo que se teclea mientras se guarda no se pierde, y lo que se pida entonces se hace después.
func TestEscribirMientrasSeGuarda(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	tecla(w, fyne.KeyEnd)
	teclear(w, " de")
	e.cambiar(map[string]any{"tamano": 16.0})
	if !p.Trabajando {
		t.Fatal("no se está guardando")
	}
	teclear(w, " 2026")
	e.salir(nil)
	if p.escribe != e {
		t.Fatal("se cierra antes de guardar")
	}
	hoja := p.hojas[0]
	esperarQue(t, listo, "leer lo guardado", func() bool { return p.hojas[0] != hoja })
	if e.hoja() != p.hojas[0] || w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Error("la hoja nueva no enseña lo que se escribe, o se pierde el teclado")
	}
	esperarQue(t, listo, "guardar las dos veces", func() bool {
		return caja.guardados.Load() == 2 && !p.Trabajando && p.bloques.alLeer == nil && p.escribe == nil
	})
	if b := p.bloques.de[0][elSuelto]; b.Texto != "Madrid, 3 de mayo de 2026" || math.Abs(b.Tamano-16) > 0.05 {
		t.Errorf("queda %q a %v", b.Texto, b.Tamano)
	}

	// Escape entonces deja lo que se haya pedido y tira lo escrito después, aunque luego se pida guardar
	// o se pulse fuera.
	e = abrirTexto(t, p, elSuelto)
	seleccionar(e, 0, 6)
	atajoDe(e, fyne.KeyI)
	atajoDe(e, fyne.KeyB)
	e.cambiar(map[string]any{"color": "#ff0000"})
	tecla(w, fyne.KeyHome)
	teclear(w, "zzz")
	tecla(w, fyne.KeyEscape)
	p.guardarRespuestas()
	pulsarEn(p.hojas[0], enHoja(p, 300, 100), 0)
	esperarQue(t, listo, "guardar los tres", func() bool {
		return caja.guardados.Load() == 5 && !p.Trabajando && p.bloques.alLeer == nil && p.escribe == nil
	})
	if b := p.bloques.de[0][elSuelto]; b.Texto != "Madrid, 3 de mayo de 2026" || b.letraDe(0, 6) != (letra{Tamano: 16, Color: "#ff0000", Negrita: true, Cursiva: true}) || b.letraDe(7, 20) != (letra{Tamano: 16, Color: "#003399"}) || p.Trabajando {
		t.Errorf("queda %+v", b)
	}

	// Si se teclea tras pulsar fuera, no se cierra. Al cambiar de herramienta se guarda, y ya no se
	// elige nada.
	e = abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("Lug")
	e.salir(nil)
	teclear(w, "o")
	trasGuardarTexto(t, p, caja, listo, 6)
	if p.escribe != e || e.editor.Texto() != "Lugo" {
		t.Fatalf("queda %q", e.editor.Texto())
	}
	elegir(p, Mano)
	esperarQue(t, listo, "guardarlo", func() bool { return caja.guardados.Load() == 7 && p.escribe == nil && !p.Trabajando })
	if p.barra.Herramienta != Mano || len(p.bloques.elegidas.ids) != 0 {
		t.Error("vuelve la herramienta, o queda elegido")
	}
	elegir(p, EditarTexto)
	esperarQue(t, listo, "leerlos", func() bool { return len(p.bloques.de[0]) == 6 && p.bloques.alLeer == nil })
	if got := losTextos(p)[elSuelto]; got != "Lugo" {
		t.Errorf("queda %q", got)
	}
}

// Cualquier otro cambio, imprimir o Ctrl+S guardan antes lo que se esté escribiendo.
func TestLoEscritoSeGuardaAntesDeNada(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	tecla(w, fyne.KeyEnd)
	teclear(w, " de 2026")
	p.Recomponer()
	if !p.HayRespuestas() || franjaDe(w, p.t("pdf.fill.pending")) {
		t.Error("no hay nada que guardar, o es del formulario")
	}
	atajoDe(e, fyne.KeyS)
	if !p.Trabajando {
		t.Error("Ctrl+S no guarda")
	}
	conEllo := false
	p.conLasRespuestas(func() { conEllo = caja.guardados.Load() == 1 && !p.Trabajando })
	trasGuardarTexto(t, p, caja, listo, 1)
	if !conEllo {
		t.Error("imprime mientras se guarda, o no imprime")
	}
	if p.escribe != e || p.HayRespuestas() || w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Error("Ctrl+S lo cierra, o no guarda")
	}
	teclear(w, ".")
	siguio := false
	p.conLasRespuestas(func() { siguio = true })
	trasGuardarTexto(t, p, caja, listo, 2)
	if !siguio || p.HayRespuestas() {
		t.Error("imprimir no lo guarda antes, o no sigue")
	}
	teclear(w, " Fin")
	bien := false
	p.Aplicar(unaNota(), "", func(si bool) { bien = si })
	esperarQue(t, listo, "guardarlo y anotar", func() bool {
		return len(p.Contenido.Anotaciones) == 1 && !p.Trabajando && p.bloques.alLeer == nil && p.bloques.de[0] != nil
	})
	if !bien || p.escribe != nil || caja.guardados.Load() != 4 {
		t.Errorf("bien %v, y se guarda %d veces", bien, caja.guardados.Load())
	}
	if got := losTextos(p); !slices.Contains(got, "Madrid, 3 de mayo de 2026. Fin") {
		t.Errorf("quedan %q", got)
	}
	// Sin nada escrito, también sigue.
	abrirTexto(t, p, elSuelto)
	p.Aplicar(unaNota(), "", nil)
	esperarQue(t, listo, "anotar otra vez", func() bool { return len(p.Contenido.Anotaciones) == 2 && !p.Trabajando })
}

// Al abrir otro o cerrar se pregunta, y descartarlo lo tira.
func TestSePreguntaPorElTextoSinGuardar(t *testing.T) {
	p, w, caja, _ := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	if p.PreguntarSiHayRespuestas(func() {}) {
		t.Fatal("pregunta sin haber escrito nada")
	}
	teclear(w, "a")
	siguio := false
	if !p.PreguntarSiHayRespuestas(func() { siguio = true }) {
		t.Fatal("no pregunta")
	}
	d := w.Canvas().Overlays().Top()
	dice := false
	todos(d, func(o fyne.CanvasObject) {
		x, es := o.(*ui.Parrafo)
		dice = dice || es && x.Texto == p.t("header.save.dirty")
	})
	if !dice {
		t.Error("no dice que hay cambios sin guardar")
	}
	test.Tap(unoDe(t, d, func(b *ui.Boton) bool { return b.Texto == "Descartar" }))
	if !siguio || p.escribe == e || p.HayRespuestas() || caja.guardados.Load() != 0 {
		t.Error("descartar no lo tira")
	}
}

// Se escribe al zoom que haya, y con la hoja en otro sitio.
func TestElZoomRecolocaLoQueSeEscribe(t *testing.T) {
	p, _, _, _ := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elJustificado)
	medir := func() (en fyne.Position, tam fyne.Size, fila float32) {
		e.editor.PonerCursor(0)
		y := e.editor.CursorPosition().Y
		e.editor.PonerCursor(len([]rune(parrafo)))
		return e.caja.Position(), e.caja.Size(), (e.editor.CursorPosition().Y - y) / float32(e.editor.CursorRow)
	}
	z := p.Zoom
	en, tam, fila := medir()
	if quiero := float32(e.de.Interlineado * z); math.Abs(float64(fila-quiero)) > 0.1 {
		t.Errorf("las filas avanzan %v y no %v", fila, quiero)
	}
	p.CambiarZoom(0.5)
	k := float32(p.Zoom / z)
	en2, tam2, fila2 := medir()
	if d := en2.Subtract(fyne.NewPos(en.X*k, en.Y*k)); d.X*d.X+d.Y*d.Y > 8 || math.Abs(float64(tam2.Width-tam.Width*k)) > 8 || math.Abs(float64(fila2-fila*k)) > 0.1 {
		t.Errorf("con el zoom por %v pasa de %v, %v y %v a %v, %v y %v", k, en, tam, fila, en2, tam2, fila2)
	}
}

// El renglón en el que se escribe se tiene a la vista.
func TestLoQueSeEscribeSeAsoma(t *testing.T) {
	p, w, _, _ := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, laLista)
	alto := e.caja.Size().Height
	tecla(w, fyne.KeyReturn)
	if d := e.caja.Size().Height - alto; p.desplazar.Offset.Y != 0 || math.Abs(float64(d)-e.de.Interlineado*p.Zoom) > 3 {
		t.Errorf("con un renglón más la caja crece %v", d)
	}
	for range 30 {
		tecla(w, fyne.KeyReturn)
	}
	abajo := absoluta(e.editor.Objeto()).Y + e.editor.CursorPosition().Y - absoluta(p.desplazar).Y
	if p.desplazar.Offset.Y == 0 || abajo < 0 || abajo > p.desplazar.Size().Height {
		t.Errorf("el cursor queda a %v, con el documento en %v", abajo, p.desplazar.Offset.Y)
	}
}

// Girar la vista, otro texto nuevo o el atrás del sistema dejan de escribir y guardan; con otro
// documento no queda nada.
func TestLoQueDejaDeEscribir(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	for i, dejar := range []func(){
		func() { accionDe(t, w.Content(), "Texto nuevo").AlPulsar() },
		func() { p.atras() },
		p.girarVista,
	} {
		e := abrirTexto(t, p, elSuelto)
		e.editor.PonerTexto("Lugo " + strings.Repeat("I", i+1))
		dejar()
		esperarQue(t, listo, "guardarlo", func() bool {
			return caja.guardados.Load() == int32(i+1) && !p.Trabajando && p.escribe == nil && p.bloques.alLeer == nil
		})
	}
	if p.giro != 90 || p.barra.Herramienta != Mano || len(p.hojas) == 0 {
		t.Error("no gira")
	}
	p.girarVista()
	p.girarVista()
	p.girarVista()
	elegir(p, EditarTexto)
	esperarQue(t, listo, "leerlos", func() bool { return len(p.bloques.de[0]) == 6 })
	if got := losTextos(p)[elSuelto]; got != "Lugo III" {
		t.Errorf("queda %q", got)
	}
	abrirTexto(t, p, elSuelto)
	p.dejarDocumento()
	if p.escribe != nil || p.bloques.de != nil {
		t.Error("al dejar el documento se sigue escribiendo en él")
	}
}

// conVersiones abre los textos en un Drive que guarda las versiones; hay dice si ya van tantas y se
// han vuelto a leer.
func conVersiones(t *testing.T) (*Pantalla, *driveDePrueba, fyne.Window, func(int) func() bool) {
	t.Helper()
	temaDeLaSuite()
	p, d, w := abrirDeVerdad(t, conTextos(t))
	elegir(p, EditarTexto)
	return p, d, w, func(n int) func() bool {
		return func() bool {
			return d.versiones(p.doc.ID()) == n && !p.Trabajando && p.bloques.alLeer == nil && len(p.bloques.de[0]) == 6
		}
	}
}

// Deshacer no se lleva por delante lo escrito, y sin nada a medias vuelve atrás y deja de escribir.
func TestDeshacerMientrasSeEscribe(t *testing.T) {
	p, d, w, hay := conVersiones(t)
	hasta(t, hay(1))
	e := abrirTexto(t, p, elSuelto)
	e.cambiar(map[string]any{"negrita": true})
	hasta(t, hay(2))
	hasta(t, func() bool { return p.vuelta.previa > 0 })
	teclear(w, "a")
	p.deshacer()
	if d.versiones(p.doc.ID()) != 2 || p.escribe != e || p.Aviso != p.t("header.save.dirty") {
		t.Fatalf("con algo a medias dice %q", p.Aviso)
	}
	tecla(w, fyne.KeyEscape)
	abrirTexto(t, p, elSuelto)
	p.deshacer()
	if p.escribe != nil {
		t.Error("se sigue escribiendo")
	}
	hasta(t, func() bool { return hay(3)() && !p.bloques.de[0][elSuelto].Negrita })
}

// Al volver a una versión de antes se sigue escribiendo en el mismo texto, como esté en ella.
func TestRestaurarMientrasSeEscribe(t *testing.T) {
	p, _, w, hay := conVersiones(t)
	hasta(t, hay(1))
	e := abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("Lugo")
	e.salir(nil)
	hasta(t, hay(2))
	e = abrirTexto(t, p, elSuelto)
	tecla(w, fyne.KeyEnd)
	teclear(w, " y Vigo")
	if err := p.doc.Restaurar(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	p.versionRestaurada(p.doc, 1)
	hasta(t, func() bool { return hay(3)() && e.de.Texto == "Madrid, 3 de mayo" })
	if p.escribe != e || e.editor.Texto() != "Lugo y Vigo" || w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Fatalf("queda %q", e.editor.Texto())
	}
	e.salir(nil)
	hasta(t, hay(4))
	if got := losTextos(p); got[elSuelto] != "Lugo y Vigo" || got[elTitulo] != "Contrato de obra" {
		t.Errorf("quedan %q", got)
	}
	// Otro cambio del documento suelta lo elegido: ya no se llama igual.
	if elegido(p) != "Lugo y Vigo" {
		t.Errorf("queda elegido %q", elegido(p))
	}
	p.Aplicar(unaNota(), "", nil)
	hasta(t, hay(5))
	hasta(t, func() bool { return len(p.Contenido.Anotaciones) == 1 && len(p.bloques.de[0]) == 6 })
	if len(p.bloques.elegidas.ids) != 0 {
		t.Errorf("sigue elegido %q", p.bloques.elegidas.ids)
	}
}

// Con el dedo, todo lo que se pulsa mide lo suyo y las opciones se parten para caber.
func TestLasOpcionesDeUnTextoConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, w, _, _ := conHerramientaDeTexto(t)
	w.Resize(fyne.NewSize(390, 780))
	p.Recomponer()
	h := p.hojas[0]
	pulsarEn(h, elMedio(h, p.bloques.de[0][elSuelto]), 0)
	o := h.marco.opciones
	if o.Size().Width > 390 || o.Size().Height < 2*44 {
		t.Errorf("las opciones miden %v", o.Size())
	}
	n := 0
	todos(o, func(o fyne.CanvasObject) {
		switch o.(type) {
		case *editor.BotonCinta, *Accion, *ui.Selector, *ui.Entrada, *dianaMuestra:
			n++
			if o.Size().Height < 44 {
				t.Errorf("un %T mide %v", o, o.Size())
			}
		}
	})
	if n != 15 {
		t.Errorf("hay %d mandos", n)
	}
}

// Lo de un formulario a medio rellenar se guarda antes que el texto, y no se pierde ninguno.
func TestConElFormularioAMedias(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	test.Tap(zona(t, p, "acepto", 0))
	temaDeLaSuite()
	elegir(p, EditarTexto)
	esperarQue(t, listo, "leer los textos", func() bool { return len(p.bloques.de[0]) > 0 })
	antes := losTextos(p)[0]
	e := abrirTexto(t, p, 0)
	tecla(w, fyne.KeyEnd)
	teclear(w, " y más")
	quiero := e.editor.Texto()
	e.salir(nil)
	esperarQue(t, listo, "guardar los dos", func() bool {
		return caja.guardados.Load() == 2 && !p.Trabajando && p.bloques.alLeer == nil && p.escribe == nil && len(p.bloques.de[0]) > 0
	})
	marcado := slices.ContainsFunc(p.Contenido.Campos, func(x Campo) bool { return x.Nombre == "acepto" && x.Valor != "" && x.Valor != "Off" })
	if got := losTextos(p); !slices.Contains(got, quiero) || quiero == antes || !marcado || p.Error != "" {
		t.Errorf("quedan %q, la casilla %v, error %q", got[:1], marcado, p.Error)
	}
}

// Si el documento está firmado se pregunta antes, y con un no se sigue escribiendo.
func TestEscribirEnUnFirmado(t *testing.T) {
	p, w, caja, listo := abrirParaEscribir(t, conUnaFirma(t, conTextos(t)))
	if len(p.Contenido.Firmas) != 1 {
		t.Fatalf("tiene %d firmas", len(p.Contenido.Firmas))
	}
	e := abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("Lugo")
	e.salir(nil)
	pregunta := func() fyne.CanvasObject {
		esperarQue(t, listo, "preguntar", func() bool { return w.Canvas().Overlays().Top() != nil })
		return w.Canvas().Overlays().Top()
	}
	boton := func(texto string) *ui.Boton {
		return unoDe(t, pregunta(), func(b *ui.Boton) bool { return b.Texto == texto })
	}
	test.Tap(boton("Cancelar"))
	if p.escribe != e || e.editor.Texto() != "Lugo" || caja.guardados.Load() != 0 || e.saliendo {
		t.Fatal("con un no, se pierde o se guarda")
	}
	e.salir(nil)
	test.Tap(boton(p.t("pdf.signatures.invalidate.apply")))
	trasGuardarTexto(t, p, caja, listo, 1)
	if losTextos(p)[elSuelto] != "Lugo" || p.escribe != nil {
		t.Errorf("quedan %q", losTextos(p))
	}
}

func conUnaFirma(t *testing.T, raw []byte) []byte {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	x := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Ada"}, KeyUsage: x509.KeyUsageDigitalSignature,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, x, x, &clave.PublicKey, clave)
	if err != nil {
		t.Fatal(err)
	}
	pk, err := x509.MarshalPKCS8PrivateKey(clave)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := motor.LeerPDF(raw)
	if err != nil {
		t.Fatal(err)
	}
	out, err := motor.FirmarIncrementalPDF(doc, motor.OpcionesFirma{
		CertificadoPEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		ClavePEM:       pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pk}), Nombre: "Ada",
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Cómo va lo seleccionado, por sus tramos.
func TestLaLetraDeUnaParte(t *testing.T) {
	t.Parallel()
	b := TextoPuesto{letra: letra{Tamano: 10, Color: "#000000"}}
	if got := b.letraDe(2, 4); got != b.letra {
		t.Errorf("sin tramos, %+v", got)
	}
	poner := func(hasta int, l letra) {
		b.Tramos = append(b.Tramos, struct {
			letra
			Hasta int `json:"hasta"`
		}{l, hasta})
	}
	poner(5, letra{Tamano: 10, Color: "#000000"})
	poner(8, letra{Tamano: 10, Color: "#000000", Negrita: true, Cursiva: true})
	poner(12, letra{Tamano: 14, Color: "#ff0000", Negrita: true})
	for _, x := range []struct {
		desde, hasta int
		quiero       letra
	}{
		{0, 5, letra{Tamano: 10, Color: "#000000"}},
		{5, 8, letra{Tamano: 10, Color: "#000000", Negrita: true, Cursiva: true}},
		{4, 8, letra{Tamano: 10, Color: "#000000"}},
		{6, 12, letra{Negrita: true}},
		{8, 9, letra{Tamano: 14, Color: "#ff0000", Negrita: true}},
		{0, math.MaxInt, letra{}},
	} {
		if got := b.letraDe(x.desde, x.hasta); got != x.quiero {
			t.Errorf("de %d a %d, %+v", x.desde, x.hasta, got)
		}
	}
	e := &escritura{de: TextoPuesto{Texto: "uno dos tres"}, editor: ui.NuevoEditorPlanoMultilinea(tema.TextoBase, nil)}
	e.editor.Text = "uno y dos tres"
	for ahora, antes := range map[int]int{0: 0, 4: 4, 5: 4, 6: 4, 9: 7, 14: 12} {
		if got := e.enLoGuardado(ahora); got != antes {
			t.Errorf("la %d de lo escrito es la %d, y no la %d", ahora, got, antes)
		}
	}
}

// Un renglón suelto puede crecer hasta el borde, vaya hacia donde vaya; una columna, no.
func TestLoQueCabeEnUnTexto(t *testing.T) {
	t.Parallel()
	pag := Pagina{Numero: 1, Ancho: 600, Alto: 800, Caja: Rect{0, 0, 600, 800}}
	suelto := TextoPuesto{ID: "1", Texto: "uno", Rect: Rect{100, 688.5, 150, 700}, Ancho: 50, Alto: 11.5, Interlineado: 12, letra: letra{Tamano: 10}, Alinear: "izquierda"}
	columna := suelto
	columna.Alto, columna.Rect = 23.5, Rect{100, 676.5, 150, 700}
	justo := suelto
	justo.Alinear = "justificado"
	arriba := suelto
	arriba.Giro, arriba.Rect = -90, Rect{100, 700, 111.5, 750}
	nuevo := suelto
	nuevo.ID = ""
	sinAncho := nuevo
	sinAncho.Ancho, sinAncho.Rect = 0, Rect{100, 688.5, 100, 700}
	for que, x := range map[string]struct {
		t      TextoPuesto
		quiero float64
	}{"suelto": {suelto, 495}, "columna": {columna, 50}, "justificado": {justo, 50}, "hacia arriba": {arriba, 95}, "nuevo, arrastrado": {nuevo, 50}, "nuevo, de un clic": {sinAncho, 495}} {
		if got := x.t.cabe(pag); !casiIgual(got, x.quiero) {
			t.Errorf("%s: %v y no %v", que, got, x.quiero)
		}
	}
}

// Lo que tapa al de debajo es del color que tiene ahí la página, y no del de sus letras.
func TestElColorDelFondo(t *testing.T) {
	t.Parallel()
	blanco, azul := color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{B: 200, A: 255}
	img := image.NewNRGBA(image.Rect(0, 0, 600, 800))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for y := range 100 {
		for x := range 600 {
			if x%5 != 0 { // y unas letras blancas
				img.SetNRGBA(x, y, azul)
				img.SetNRGBA(x, 300+y, color.NRGBA{G: uint8(y), B: 200, A: 255}) // un degradado
			}
		}
	}
	h := &Hoja{pagina: Pagina{Ancho: 300, Alto: 400}}
	if got := h.colorDelFondo(CajaSVG{X: 10, Y: 10, Ancho: 100, Alto: 20}, blanco); got != ColorPapel {
		t.Errorf("sin dibujo, %v", got)
	}
	h.imagen = img
	if got := h.colorDelFondo(CajaSVG{X: 10, Y: 10, Ancho: 100, Alto: 20}, blanco); got != azul {
		t.Errorf("sobre azul, %v", got)
	}
	if got := h.colorDelFondo(CajaSVG{X: 10, Y: 100, Ancho: 100, Alto: 20}, azul); got != blanco {
		t.Errorf("en blanco, %v", got)
	}
	if got := h.colorDelFondo(CajaSVG{X: 10, Y: 155, Ancho: 100, Alto: 40}, blanco); got.B != 200 {
		t.Errorf("sobre un degradado, %v, que es el de las letras", got)
	}
}

// Con remates, de ancho fijo o ninguna de las dos, y en negrita y en cursiva.
func TestLaLetraConLaQueSeEscribe(t *testing.T) {
	for l, quiero := range map[letra]string{
		{}:                              "LiberationSans.ttf",
		{Negrita: true, Tamano: 9}:      "LiberationSans-Bold.ttf",
		{Remate: true, Color: "#fff"}:   "LiberationSerif.ttf",
		{Remate: true, Cursiva: true}:   "LiberationSerif-Italic.ttf",
		{AnchoFijo: true, Remate: true}: tema.Mono.Name(),
	} {
		if got := caraDe(l); got.Name() != quiero || len(got.Content()) < 1000 {
			t.Errorf("%+v se escribe con %s", l, got.Name())
		}
	}
}
