// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestPantallaCompletaEnElEscritorio: la F y el botón ponen el reproductor a toda la
// ventana, no solo la ventana a toda la pantalla; las teclas siguen valiendo, los avisos se
// ven encima y Escape vuelve a la página.
func TestPantallaCompletaEnElEscritorio(t *testing.T) {
	a, w := appDePrueba(t, servicioCompleto(), true)
	a.Arrancar()
	a.AbrirVideo("v01")
	_ = w.Canvas().Capture()
	enLaPagina := a.visor.Medido()
	ampliado := func() bool {
		c, ok := w.Canvas().Overlays().Top().(*capaAmpliada)
		return ok && c.visor == a.visor.Objeto() && c.Size() == w.Canvas().Size()
	}
	boton := func() string {
		for _, o := range a.visor.barra.Objects {
			if b, ok := o.(*ui.BotonIcono); ok && (b.AccessibilityLabel() == a.v.Traduce("player.fullscreen") ||
				b.AccessibilityLabel() == a.v.Traduce("player.exitFullscreen")) {
				return b.AccessibilityLabel()
			}
		}
		return ""
	}

	a.tecla(&fyne.KeyEvent{Name: fyne.KeyF})
	if !ampliado() || !w.FullScreen() {
		t.Fatalf("la F no pone el reproductor a toda la pantalla (capa %v, ventana %v)", ampliado(), w.FullScreen())
	}
	_ = w.Canvas().Capture()
	if m := a.visor.Medido(); m.Width <= enLaPagina.Width || m.Width != w.Canvas().Size().Width {
		t.Errorf("el vídeo mide %v a pantalla completa y %v en la página", m, enLaPagina)
	}
	if got := boton(); got != a.v.Traduce("player.exitFullscreen") {
		t.Errorf("a pantalla completa el botón dice %q", got)
	}
	a.avisar(ui.AvisoInfo, "Un aviso")
	if objs := test.WidgetRenderer(a.movil.ampliado).Objects(); objs[len(objs)-1] != fyne.CanvasObject(a.avisos) {
		t.Error("los avisos se quedan en la página, debajo del vídeo")
	}
	// La misma F sale: la pantalla completa no cuenta como algo encima que se quede las teclas.
	a.tecla(&fyne.KeyEvent{Name: fyne.KeyF})
	if ampliado() || w.FullScreen() {
		t.Fatal("la segunda F no sale de la pantalla completa")
	}
	if got := boton(); got != a.v.Traduce("player.fullscreen") {
		t.Errorf("de vuelta en la página el botón dice %q", got)
	}

	a.pantallaCompleta()
	w.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if ampliado() || w.FullScreen() || a.ruta != RutaVer {
		t.Error("Escape no vuelve a la página del vídeo")
	}
	// Una ventana que ya estaba a pantalla completa se queda como estaba.
	w.SetFullScreen(true)
	a.pantallaCompleta()
	a.pantallaCompleta()
	if !w.FullScreen() {
		t.Error("salir del vídeo quita una pantalla completa que no había puesto él")
	}
	w.SetFullScreen(false)
	// Y al irse a otra página no se queda nada encima.
	a.pantallaCompleta()
	a.Ir(RutaInicio)
	if w.Canvas().Overlays().Top() != nil || w.FullScreen() {
		t.Error("al cambiar de página el reproductor sigue tapándola")
	}
}

// TestLosMandosSeEscondenAPantallaCompleta: sonando y sin mover el puntero, los mandos se
// van y el vídeo ocupa toda la pantalla; vuelven al moverlo, y en pausa o con el puntero en
// la barra no se esconden.
func TestLosMandosSeEscondenAPantallaCompleta(t *testing.T) {
	a, w := appDePrueba(t, servicioCompleto(), true)
	vaciar := colaDeInterfaz(t, a)
	a.AbrirMedia = nil
	var espera func()
	a.tras = func(d time.Duration, f func()) {
		if d == esperaMandos {
			espera = f
		}
	}
	a.AbrirVideo("v01")
	vaciar("el reproductor", func() bool { return a.reproductor != nil })
	a.pantallaCompleta()
	capa := a.movil.ampliado
	pasa := func() {
		espera()
		pasado := false
		a.enLaInterfaz(func() { pasado = true })
		vaciar("la espera", func() bool { return pasado })
	}
	a.visor.toque.MouseIn(nil)
	pasa()
	if capa.ocultos {
		t.Error("en pausa los mandos se esconden")
	}
	a.reproductor.Reproducir()
	pasa()
	if !capa.ocultos {
		t.Fatal("sonando y quieto, los mandos no se esconden")
	}
	if alto := a.visor.Medido().Height; alto != w.Canvas().Size().Height {
		t.Errorf("sin mandos el vídeo mide %v de alto y la pantalla %v", alto, w.Canvas().Size().Height)
	}
	a.visor.toque.MouseMoved(nil)
	if capa.ocultos || a.visor.Medido().Height >= w.Canvas().Size().Height {
		t.Error("al mover el puntero los mandos no vuelven")
	}
	a.visor.toque.MouseOut() // a la barra
	pasa()
	if capa.ocultos {
		t.Error("con el puntero en la barra los mandos se esconden")
	}
	a.reproductor.Pausar()
}

// TestMasOpcionesDiceDeQueSonSusGrupos: en «Más opciones», los subtítulos y el temporizador
// llevan su título, como en la web: «15 minutos» a secas no dice de qué.
func TestMasOpcionesDiceDeQueSonSusGrupos(t *testing.T) {
	a, w := appDePrueba(t, servicioCompleto(), true)
	vaciar := colaDeInterfaz(t, a)
	a.AbrirMedia = nil
	a.ElegirSubtitulos = func() (string, error) { return "", nil }
	a.AbrirVideo("v01")
	vaciar("el reproductor", func() bool { return a.reproductor != nil })
	a.menuMas(a.visor.Objeto())
	m, hay := primero(w.Canvas().Overlays().Top(), func(*ui.Menu) bool { return true })
	if !hay {
		t.Fatal("no se abre el menú")
	}
	for clave, detras := range map[string]string{"player.captions": "player.captionsOpen", "player.timer": "player.timerOff"} {
		titulo := -1
		for i, o := range m.Elementos {
			if _, es := o.(*ui.ElementoMenu); !es && slices.Contains(textosDePantalla(o), a.v.Traduce(clave)) {
				titulo = i
			}
		}
		if titulo < 0 {
			t.Errorf("no está el título de %s", clave)
			continue
		}
		if e, ok := m.Elementos[titulo+1].(*ui.ElementoMenu); !ok || e.Texto != a.v.Traduce(detras) {
			t.Errorf("tras el título de %s no va %s", clave, detras)
		}
	}
}
