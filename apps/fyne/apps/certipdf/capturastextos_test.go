// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestCapturasDeLosTextos deja en SYTUE_CAPTURAS la herramienta en uso, con el motor de verdad.
func TestCapturasDeLosTextos(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w, _, listo := conHerramientaDeTexto(t)
	foto := func(nombre string) {
		t.Helper()
		fotoDeLaPantalla(t, dir, "texto-"+nombre, p, w, listo, fyne.NewSize(1280, 900))
	}
	h := func() *Hoja { return p.hojas[0] }
	foto("herramienta")
	for k, nombre := range []string{"suelto", "de-dos", "lista", "girado", "titulo", "justificado"} {
		q := elMedio(h(), p.bloques.de[0][k])
		p.pasarPor(h(), q, true)
		pulsarEn(h(), q, 0)
		foto("elegido-" + nombre)
		pulsarEn(h(), q, 2)
		foto("escribir-" + nombre)
		tecla(w, fyne.KeyEscape)
		tecla(w, fyne.KeyEscape)
	}
	q := enHoja(p, 80, 440)
	pulsarEn(h(), q, 0)
	foto("hueco")
	teclear(w, "Un texto que se añade")
	foto("anadir")
	tecla(w, fyne.KeyEscape)
	h().AlGesto(h(), Gesto{Desde: enHoja(p, 300, 460), Hasta: enHoja(p, 420, 440)}, true)
	teclear(w, "Un texto que se añade en una columna")
	foto("anadir-columna")
	p.escribe.salir(nil)
	foto("anadido-columna")
	pulsarOpcion(t, h().marco, "Quitar")
	foto("quitado")
	k := slices.Index(losTextos(p), parrafo)
	pulsarEn(h(), elMedio(h(), p.bloques.de[0][k]), 2)
	teclear(w, "MUY ")
	p.escribe.salir(nil)
	foto("escrito-justificado")
	h().marco.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	desde := strings.Index(p.escribe.editor.Texto(), "buena fe")
	seleccionar(p.escribe, len([]rune(p.escribe.editor.Texto()[:desde])), 8)
	foto("seleccion")
	p.escribe.cambiar(map[string]any{"negrita": true})
	foto("seleccion-negrita")
	p.escribe.salir(nil)
	foto("negrita")
	p.IrA(2)
	esperarQue(t, listo, "leer la segunda", func() bool { return len(p.bloques.de[1]) == 1 })
	h2 := p.hojas[1]
	q = elMedio(h2, p.bloques.de[1][0])
	pulsarEn(h2, q, 0)
	foto("girada-elegido")
	pulsarEn(p.hojas[1], q, 2)
	foto("girada-escribir")
	teclear(w, " y sigue")
	p.escribe.salir(nil)
	foto("girada-escrito")
}

func fotoDeLaPantalla(t *testing.T, dir, nombre string, p *Pantalla, w fyne.Window, listo <-chan struct{}, tam fyne.Size) {
	t.Helper()
	esperarQue(t, listo, "verse las hojas", func() bool {
		return !p.Trabajando && p.bloques.alLeer == nil && p.objetos.alLeer == nil && len(p.hojas) > 0 && p.hojas[0].estado == HojaDibujada
	})
	w.Resize(tam.Add(fyne.NewDelta(0, 1)))
	w.Resize(tam)
	f, err := os.Create(filepath.Join(dir, nombre+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, w.Canvas().Capture()); err != nil {
		t.Error(err)
	}
	_ = f.Close()
}

// Lo demás: moverlo, el ancho, lo que falla, un firmado, con el dedo y con otro papel.
func TestMasCapturasDeLosTextos(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w, _, listo := conHerramientaDeTexto(t)
	tam := fyne.NewSize(1280, 900)
	foto := func(nombre string) { t.Helper(); fotoDeLaPantalla(t, dir, "texto-"+nombre, p, w, listo, tam) }
	h := func() *Hoja { return p.hojas[0] }
	p.panel.Abrir(PanelEditar)
	p.PanelAbierto = true
	p.Recomponer()
	foto("panel")
	p.PanelAbierto = false
	p.Recomponer()
	q := elMedio(h(), p.bloques.de[0][elDeDos])
	h().AlGesto(h(), Gesto{Desde: q, Hasta: alLado(q, 90, -30)}, false)
	foto("moviendo")
	h().AlGesto(h(), Gesto{Desde: q, Hasta: alLado(q, 90, -30)}, true)
	foto("movido")
	for _, x := range []struct {
		nombre  string
		k, cual int
		dx, dy  float64
	}{{"ancho-derecho", elJustificado, 0, -80, 0}, {"ancho-izquierdo", elJustificado, 1, -30, 0}, {"ancho-girado", elGirado, 0, 0, -60}} {
		pulsarEn(h(), elMedio(h(), p.bloques.de[0][x.k]), 0)
		m, z := h().marco, h().zoom
		en := m.mangos()[x.cual]
		d := fyne.NewDelta(float32(x.dx*z), float32(x.dy*z))
		m.Dragged(&fyne.DragEvent{Dragged: d, PointEvent: fyne.PointEvent{Position: fyne.NewPos(float32(en[0]*z), float32(en[1]*z)).Subtract(m.Position()).Add(d)}})
		foto(x.nombre + "-1")
		m.DragEnd()
		foto(x.nombre + "-2")
	}
	conTecla(t, &mayusculas, true)
	pulsarEn(h(), elMedio(h(), p.bloques.de[0][elSuelto]), 0)
	foto("varios")
	mayusculas = func() bool { return false }
	p.bloques.de[0][elTitulo].SoloMover = "letras"
	pulsarEn(h(), elMedio(h(), p.bloques.de[0][elTitulo]), 0)
	foto("solo-mover")
	e := abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("Madrid \U00012000, 3 de mayo")
	e.salir(nil)
	foto("letra-que-no-hay")
	e.cerrar()
	p.Error = ""
	p.ponerPapel(papelNoche)
	foto("noche-elegido")
	abrirTexto(t, p, elJustificado)
	foto("noche-escribir")
	p.escribe.cerrar()
	p.ponerPapel(papelBlanco)

	defer ui.TactilDePrueba(true)()
	tam = fyne.NewSize(390, 780)
	p.Recomponer()
	foto("dedo")
	pulsarEn(h(), elMedio(h(), p.bloques.de[0][elSuelto]), 0)
	foto("dedo-elegido")
	abrirTexto(t, p, elJustificado)
	foto("dedo-escribir")
	p.escribe.cerrar()
}

func TestCapturaDeUnTextoFirmado(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	p, w, _, listo := abrirParaEscribir(t, conUnaFirma(t, conTextos(t)))
	e := abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("Lugo")
	e.salir(nil)
	esperarQue(t, listo, "preguntar", func() bool { return w.Canvas().Overlays().Top() != nil })
	fotoDeLaPantalla(t, dir, "texto-firmado", p, w, listo, fyne.NewSize(1280, 900))
}
