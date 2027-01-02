// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func filaConFoco(w fyne.Window) *FilaConversacion {
	f, _ := w.Canvas().Focused().(*FilaConversacion)
	return f
}

// TestLasFlechasRecorrenLaLista: la lista es una parada del tabulador —la fila del
// cursor—, ↑ ↓ Inicio Fin la recorren, Intro y Espacio abren y las demás letras llegan a
// los atajos (`List.tsx`).
//
// VISTO EN ROJO: la fila no se podía enfocar y la parada era el `widget.List`, que movía un
// resaltado que no se pinta.
func TestLasFlechasRecorrenLaLista(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 744))
	n := len(b.P.Bandeja.Conversaciones)
	if n < 2 {
		t.Fatalf("hacen falta dos conversaciones y hay %d", n)
	}
	var subida rune
	w.Canvas().SetOnTypedRune(func(r rune) { subida = r })

	for i := 0; i < 80 && filaConFoco(w) == nil; i++ {
		w.Canvas().FocusNext()
		if w.Canvas().Focused() == fyne.Focusable(b.P.Bandeja.r.lista) {
			t.Fatal("el tabulador para en la lista de Fyne y no en la fila")
		}
	}
	f := filaConFoco(w)
	if f == nil || b.P.Bandeja.filas[f] != 0 {
		t.Fatalf("el tabulador no llega a la primera fila: %v", w.Canvas().Focused())
	}
	if r := test.WidgetRenderer(f).(*filaRenderer); !r.tira.Visible() || !r.casilla.Visible() {
		t.Error("con el foco en la fila no están ni el triaje ni la casilla")
	}
	tecla := func(k fyne.KeyName) { w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: k}) }
	for _, c := range []struct {
		tecla fyne.KeyName
		en    int
	}{{fyne.KeyDown, 1}, {fyne.KeyUp, 0}, {fyne.KeyUp, 0}, {fyne.KeyEnd, n - 1}, {fyne.KeyDown, n - 1}, {fyne.KeyHome, 0}} {
		tecla(c.tecla)
		if f = filaConFoco(w); f == nil || b.P.Bandeja.filas[f] != c.en || !f.aroVisible() {
			t.Fatalf("%s: el foco está en %v y tocaba la fila %d, con aro", c.tecla, w.Canvas().Focused(), c.en)
		}
	}
	w.Canvas().Focused().TypedRune('j')
	if subida != 'j' {
		t.Error("con una fila enfocada los atajos de una letra no llegan a la ventana")
	}
	tecla(fyne.KeyDown)
	tecla(fyne.KeyReturn)
	if quiero := b.P.Bandeja.Conversaciones[1].HiloID; b.hiloID != quiero {
		t.Errorf("Intro abre %q y tocaba %q", b.hiloID, quiero)
	}
	// El foco dentro de la fila: la casilla sale y las flechas siguen valiendo.
	w.Canvas().FocusNext()
	c, es := w.Canvas().Focused().(*casillaFila)
	if !es {
		t.Fatalf("tras la fila no viene su casilla: %T", w.Canvas().Focused())
	}
	if r := test.WidgetRenderer(c.fila).(*filaRenderer); r.avatar.Visible() || !r.tira.Visible() {
		t.Error("con la casilla enfocada el avatar la tapa, o el triaje se ha ido")
	}
	w.Canvas().FocusNext()
	if _, es := w.Canvas().Focused().(*botonTriaje); !es {
		t.Fatalf("tras la casilla no viene el triaje: %T", w.Canvas().Focused())
	}
	tecla(fyne.KeyUp)
	if f = filaConFoco(w); f == nil || b.P.Bandeja.filas[f] != 0 {
		t.Errorf("↑ desde un botón del triaje no lleva a la fila de arriba: %T", w.Canvas().Focused())
	}
}

// TestElTecladoSigueALaConversacion: j y k llevan el foco a la fila que abren, volver lo
// deja en la que se cerró y un clic, en la pulsada, sin aro. Los botones del lector no se
// lo llevan (`moverCursor` y `cerrarLector` de MailApp.tsx).
//
// VISTO EN ROJO: después de cada una no había nada enfocado.
func TestElTecladoSigueALaConversacion(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 744))
	b.Atajo(w.Canvas(), 'j')
	b.Atajo(w.Canvas(), 'j')
	f := filaConFoco(w)
	if f == nil || b.P.Bandeja.filas[f] != 1 || f.Conv.HiloID != b.hiloID {
		t.Fatalf("«j» no lleva el foco a su fila: %v", w.Canvas().Focused())
	}
	b.P.Lector.AlNavegar(false)
	if b.P.Bandeja.filas[filaConFoco(w)] == 0 && filaConFoco(w) != nil {
		t.Error("el botón «Más reciente» del lector se lleva el foco a la lista")
	}
	w.Canvas().Unfocus()
	b.Atajo(w.Canvas(), 'u')
	if f = filaConFoco(w); f == nil || b.P.Bandeja.filas[f] != 0 {
		t.Fatalf("volver no deja el foco en la fila cerrada: %v", w.Canvas().Focused())
	}
	for x, i := range b.P.Bandeja.filas {
		if i == 1 && x.Visible() {
			f = x
		}
	}
	f.Tapped(&fyne.PointEvent{Position: fyne.NewPos(200, 20)})
	if filaConFoco(w) != f || f.aroVisible() {
		t.Fatalf("un clic no enfoca la fila sin aro: %v", w.Canvas().Focused())
	}
	f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF5})
	if !f.aroVisible() {
		t.Error("con la primera tecla el aro tiene que salir")
	}
	// Si la lista se va, el foco no se queda en una fila escondida.
	b.P.Bandeja.Estado = Cargando
	b.P.Bandeja.Refresh()
	if w.Canvas().Focused() != nil {
		t.Errorf("con el esqueleto delante sigue enfocada %T", w.Canvas().Focused())
	}
}

// TestEnElTelefonoLaFilaNoSacaElTeclado: enfocar una fila en un teléfono abre el teclado en
// pantalla (`ui.Enfocar`), así que ni tocarla ni volver la enfocan.
func TestEnElTelefonoLaFilaNoSacaElTeclado(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(390, 744))
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	b.P.AlVolver()
	if o := w.Canvas().Focused(); o != nil {
		t.Errorf("volver ha enfocado %T", o)
	}
}

// TestLosAtajosLleganConUnBotonEnfocado: una letra con el foco en una carpeta, un filtro o
// un botón de la bandeja sube al documento, como en la web (`esAtajoDeApp`).
//
// VISTO EN ROJO: Fyne se la da solo a lo enfocado, y ahí se perdía; ni «c» redactaba
// después de elegir carpeta con el tabulador.
func TestLosAtajosLleganConUnBotonEnfocado(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 744))
	subidas := 0
	lector := fyne.CurrentApp().Driver().AbsolutePositionForObject(b.P.Lector).X
	w.Canvas().SetOnTypedRune(func(rune) { subidas++ })
	mudos := map[string]bool{}
	primero, vistos := fyne.Focusable(nil), 0
	for range 200 {
		w.Canvas().FocusNext()
		f := w.Canvas().Focused()
		if f == nil || f == primero {
			break
		}
		if primero == nil {
			primero = f
		}
		switch f.(type) {
		case *ui.Entrada, *ui.Separador:
			continue // donde se escribe, y el tirador de la columna
		}
		if fyne.CurrentApp().Driver().AbsolutePositionForObject(f.(fyne.CanvasObject)).X >= lector {
			continue // el lector tiene los suyos
		}
		antes := subidas
		vistos++
		f.TypedRune('c')
		if subidas == antes {
			mudos[fmt.Sprintf("%T %q", f, f.(fyne.Accessible).AccessibilityLabel())] = true
		}
	}
	if vistos < 15 {
		t.Fatalf("el tabulador solo ha pasado por %d controles", vistos)
	}
	for m := range mudos {
		t.Errorf("%s se queda la letra", m)
	}
}
