// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// campoConSugerencias es un campo que ofrece siempre eso a cada letra, con otro detrás.
func campoConSugerencias(t *testing.T, opciones ...string) (fyne.Window, *Entrada, *Entrada, *Sugerencias) {
	t.Helper()
	uno, otro, s := NuevaEntrada(""), NuevaEntrada(""), &Sugerencias{}
	uno.Rotulo = "Nombre"
	w := test.NewTempWindow(t, container.NewWithoutLayout(uno, otro))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(400, 600))
	uno.Resize(fyne.NewSize(120, 30))
	uno.Move(fyne.NewPos(20, 40))
	otro.Resize(fyne.NewSize(120, 30))
	otro.Move(fyne.NewPos(20, 300))
	uno.AlCambiar(func(string) { s.Poner(w.Canvas(), opciones) })
	w.Canvas().Focus(uno)
	return w, uno, otro, s
}

func pulsa(w fyne.Window, k fyne.KeyName) {
	w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: k})
}

// TestSeSigueEscribiendoConLasSugerencias: la lista se abre bajo el campo y todo lo que no la mueve
// llega a él, que no se entera de que ha perdido el teclado.
func TestSeSigueEscribiendoConLasSugerencias(t *testing.T) {
	w, uno, _, s := campoConSugerencias(t, "Mario", "Marina")
	salidas := 0
	uno.AlEnfocar = func(si bool) {
		if !si {
			salidas++
		}
	}
	w.Canvas().Focused().TypedRune('M')
	if !s.Abiertas() || w.Canvas().Focused() != fyne.Focusable(s) || CampoDe(w.Canvas().Focused()) != uno {
		t.Fatalf("con una letra no se abren, o el teclado es de %T", w.Canvas().Focused())
	}
	if quiero := fyne.NewPos(20, 40+30+tema.Espacio(1)); s.Position() != quiero {
		t.Errorf("la lista va en %v, no bajo el campo (%v)", s.Position(), quiero)
	}
	w.Canvas().Focused().TypedRune('a')
	pulsa(w, fyne.KeyHome)
	w.Canvas().Focused().TypedRune('¡')
	pulsa(w, fyne.KeyDelete)
	if uno.Texto() != "¡a" || !s.Abiertas() {
		t.Errorf("queda %q (abiertas: %v)", uno.Texto(), s.Abiertas())
	}
	a := w.Canvas().Focused().(fyne.Shortcutable)
	a.TypedShortcut(&fyne.ShortcutSelectAll{})
	if uno.SelectedText() != "¡a" || !s.Abiertas() {
		t.Error("«Seleccionar todo» no es del campo, o cierra la lista")
	}
	a.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault})
	if s.Abiertas() {
		t.Error("un atajo de la ventana deja la lista puesta")
	}
	if salidas != 0 || w.Canvas().Focused() != fyne.Focusable(uno) {
		t.Errorf("se ha salido del campo %d veces y escribe %T", salidas, w.Canvas().Focused())
	}
}

// TestConMayusculasSeSeleccionaBajoLasSugerencias: el editor sabe que está pulsada.
func TestConMayusculasSeSeleccionaBajoLasSugerencias(t *testing.T) {
	w, uno, _, s := campoConSugerencias(t, "Mario")
	w.Canvas().Focus(uno.editor) // como al entrar con el ratón
	w.Canvas().Focused().TypedRune('M')
	s.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	pulsa(w, fyne.KeyLeft)
	if uno.SelectedText() != "M" {
		t.Errorf("se selecciona %q", uno.SelectedText())
	}
	s.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	pulsa(w, fyne.KeyRight)
	pulsa(w, fyne.KeyLeft)
	if uno.SelectedText() != "" {
		t.Errorf("sin Mayúsculas sigue seleccionando %q", uno.SelectedText())
	}
}

// TestElegirUnaSugerencia con el teclado y pulsándola: entra en el campo, con el cursor detrás, y no
// se vuelve a ofrecer nada.
func TestElegirUnaSugerencia(t *testing.T) {
	for _, c := range []struct {
		nombre string
		teclas []fyne.KeyName
		texto  string
		sigue  bool // en el mismo campo
	}{
		{"la primera", []fyne.KeyName{fyne.KeyDown, fyne.KeyReturn}, "Mario", true},
		{"con el Intro del teclado numérico", []fyne.KeyName{fyne.KeyDown, fyne.KeyDown, fyne.KeyEnter}, "Marina", true},
		{"hacia arriba, la última", []fyne.KeyName{fyne.KeyUp, fyne.KeyReturn}, "Marta", true},
		{"da la vuelta", []fyne.KeyName{fyne.KeyUp, fyne.KeyDown, fyne.KeyReturn}, "Mario", true},
		{"Tab la pone y pasa al siguiente", []fyne.KeyName{fyne.KeyDown, fyne.KeyTab}, "Mario", false},
		{"Tab sin señalar ninguna pasa sin más", []fyne.KeyName{fyne.KeyTab}, "M", false},
		{"Escape la cierra y se sigue en el campo", []fyne.KeyName{fyne.KeyDown, fyne.KeyEscape}, "M", true},
		{"«Atrás» del teléfono también", []fyne.KeyName{mobile.KeyBack}, "M", true},
	} {
		w, uno, otro, s := campoConSugerencias(t, "Mario", "Marina", "Marta")
		w.Canvas().Focused().TypedRune('M')
		for _, k := range c.teclas {
			pulsa(w, k)
		}
		if uno.Texto() != c.texto || s.Abiertas() || w.Canvas().Overlays().Top() != nil {
			t.Errorf("%s: queda %q (abiertas: %v)", c.nombre, uno.Texto(), s.Abiertas())
		}
		quiero := uno
		if !c.sigue {
			quiero = otro
		}
		if CampoDe(w.Canvas().Focused()) != quiero {
			t.Errorf("%s: el teclado no es de quien toca", c.nombre)
			continue
		}
		if c.sigue {
			w.Canvas().Focused().TypedRune('!')
			if uno.Texto() != c.texto+"!" {
				t.Errorf("%s: el cursor no queda al final (%q)", c.nombre, uno.Texto())
			}
		}
	}

	// Pulsándola, también la que está señalada.
	w, uno, _, s := campoConSugerencias(t, "Mario", "Marina")
	w.Canvas().Focused().TypedRune('M')
	pulsa(w, fyne.KeyDown)
	test.Tap(s.panel.hijos[0].(*opcion))
	if uno.Texto() != "Mario" || s.Abiertas() || CampoDe(w.Canvas().Focused()) != uno {
		t.Errorf("al pulsarla queda %q", uno.Texto())
	}
}

// TestIntroSinSenalarEsDelCampo: cierra la lista y hace lo que hiciera en él. Escape solo la cierra.
func TestIntroSinSenalarEsDelCampo(t *testing.T) {
	w, uno, _, s := campoConSugerencias(t, "Mario")
	enviado := false
	uno.AlTeclear = func(k *fyne.KeyEvent) bool {
		enviado = k.Name == fyne.KeyReturn && !s.Abiertas()
		return enviado
	}
	w.Canvas().Focused().TypedRune('M')
	pulsa(w, fyne.KeyReturn)
	if !enviado {
		t.Error("Intro no llega al campo, o llega con la lista abierta")
	}
	uno.AlTeclear = func(k *fyne.KeyEvent) bool {
		t.Errorf("al campo le llega %s", k.Name)
		return true
	}
	w.Canvas().Focused().TypedRune('a')
	pulsa(w, fyne.KeyEscape)
	if s.Abiertas() {
		t.Error("Escape no cierra la lista")
	}
}

// TestLasSugerenciasCambianConLoEscrito sin cerrarse, y se van cuando no queda ninguna, al dejar el
// campo o si no se escribe en ninguno.
func TestLasSugerenciasCambianConLoEscrito(t *testing.T) {
	w, uno, _, s := campoConSugerencias(t)
	c := w.Canvas()
	s.Poner(c, []string{"Mario", "Marina"})
	antes := s.capa
	pulsa(w, fyne.KeyDown)
	s.Poner(c, []string{"Marina", "Un texto bastante más largo que el campo"})
	if s.capa != antes || len(c.Overlays().List()) != 1 || s.lista.Elegida != ninguna {
		t.Error("al cambiar se abre otra, o sigue señalada una que ya no está")
	}
	if s.AccessibilityLabel() != "Nombre" {
		t.Errorf("sin señalar ninguna se llama %q", s.AccessibilityLabel())
	}
	pulsa(w, fyne.KeyDown)
	if s.AccessibilityLabel() != "Marina" {
		t.Errorf("la señalada se llama %q", s.AccessibilityLabel())
	}
	largo := Medir("Un texto bastante más largo que el campo", tema.TextoBase, Normal).Width
	fila := s.panel.hijos[1].(*opcion)
	if cabe := fila.Size().Width - 2*margenXOpcion; cabe < largo || s.Size().Width <= uno.Size().Width {
		t.Errorf("a la más larga (%v) le quedan %v", largo, cabe)
	}
	s.Poner(c, []string{string(slices.Repeat([]rune("ancho "), 40))})
	if s.Size().Width != 400-2*MargenVentana || s.Position().X != MargenVentana {
		t.Errorf("se sale de la ventana: mide %v desde %v", s.Size().Width, s.Position().X)
	}
	s.Poner(c, nil)
	if s.Abiertas() || len(c.Overlays().List()) != 0 {
		t.Error("sin ninguna que ofrecer la lista sigue abierta")
	}
	s.Poner(c, []string{"Mario"})
	c.Overlays().Top().(*capa).fondo.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	if s.Abiertas() {
		t.Error("el clic de fuera no la cierra")
	}
	c.Unfocus()
	s.Poner(c, []string{"Mario"})
	if s.Abiertas() {
		t.Error("se ofrece sin nadie que escriba")
	}
	s.Poner(nil, []string{"Mario"})

	// Dentro de un cajón: al cerrarse se la lleva, y vuelve a salir en el siguiente campo.
	cajon := nuevaCapa(NuevoVelo(false, nil), NuevaEntrada(""), func(t fyne.Size) (fyne.Position, fyne.Size) { return fyne.Position{}, t })
	previo := mostrar(c, cajon)
	c.Focus(cajon.panel.(*Entrada))
	s.Poner(c, []string{"Mario"})
	ocultar(c, cajon, previo)
	if s.Abiertas() {
		t.Error("dice que sigue abierta sin su cajón")
	}
	c.Focus(uno)
	s.Poner(c, []string{"Mario"})
	if !s.Abiertas() || len(c.Overlays().List()) != 1 {
		t.Error("tras cerrarse el cajón ya no se ofrece nada")
	}
}

// TestLasSugerenciasEnElTelefono: sigue el teclado en pantalla, no lo pisan, y se eligen con el dedo.
func TestLasSugerenciasEnElTelefono(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	antes, antesTeclado := esMovil, AltoTeclado
	t.Cleanup(func() { esMovil, AltoTeclado = antes, antesTeclado })
	esMovil = func() bool { return true }
	AltoTeclado = func(fyne.Canvas) float32 { return 300 }
	w, uno, _, s := campoConSugerencias(t, "Mario", "Marina", "Marta", "Marcos", "Mar")
	uno.Move(fyne.NewPos(20, 230))
	w.Canvas().Focused().TypedRune('M')
	if w.Canvas().Focused() != fyne.Focusable(s) {
		t.Fatal("la lista no se queda con el teclado: se cerraría")
	}
	if fila := s.panel.hijos[0].Size().Height; fila < 44 {
		t.Errorf("cada una mide %v de alto", fila)
	}
	if abajo := s.Position().Y + s.Size().Height; abajo > 230 || s.Position().Y < 0 {
		t.Errorf("con el teclado puesto la lista va de %v a %v, y el campo está en 230", s.Position().Y, abajo)
	}
	// La señalada, a la vista aunque no quepan todas.
	pulsa(w, fyne.KeyUp)
	if y := s.panel.hijos[4].Position().Y; y+44 > s.Size().Height {
		t.Errorf("la señalada queda en %v de una lista de %v", y, s.Size().Height)
	}
	pulsa(w, fyne.KeyReturn)
	if uno.Texto() != "Mar" || CampoDe(w.Canvas().Focused()) != uno {
		t.Errorf("al elegir queda %q, y el teclado se va con %T", uno.Texto(), w.Canvas().Focused())
	}
}

// TestLasSugerenciasConTituloYAccion: el título no se señala ni se pulsa, y la última fila se
// hace en vez de escribirse en el campo.
func TestLasSugerenciasConTituloYAccion(t *testing.T) {
	w, uno, _, s := campoConSugerencias(t, "playa", "gato")
	hechas := 0
	s.Titulo, s.Accion, s.AlAccion = "Recientes", "Borrar las recientes", func() { hechas++ }
	s.Poner(w.Canvas(), []string{"playa", "gato"})
	if s.AccessibilityLabel() != "Nombre, Recientes" {
		t.Errorf("se anuncia %q", s.AccessibilityLabel())
	}
	s.panel.hijos[0].(fyne.Tappable).Tapped(nil)
	if !s.Abiertas() {
		t.Fatal("pulsar el título hace algo")
	}
	vistas := make([]string, 0, 4)
	for range 4 {
		pulsa(w, fyne.KeyDown)
		vistas = append(vistas, s.lista.Valor())
	}
	if quiero := []string{"playa", "gato", "Borrar las recientes", "playa"}; !slices.Equal(vistas, quiero) {
		t.Errorf("las flechas pasan por %q, quiero %q", vistas, quiero)
	}
	pulsa(w, fyne.KeyUp)
	pulsa(w, fyne.KeyReturn)
	if hechas != 1 || uno.Texto() != "" || s.Abiertas() {
		t.Errorf("la acción se hace %d veces y el campo dice %q", hechas, uno.Texto())
	}
}

func TestLaCamaraNoDesplazaDosVecesLasSugerencias(t *testing.T) {
	w, campo, _, s := campoConSugerencias(t, "Mario")
	w.Canvas().(interface {
		SetInteractiveInsets(left, top, right, bottom float32)
	}).SetInteractiveInsets(60, 44, 20, 76)
	campo.Move(fyne.NewPos(90, 110))
	w.Canvas().Focused().TypedRune('M')
	t.Cleanup(s.Cerrar)
	pos := s.Position()
	if quiero := campo.Position().AddXY(0, campo.Size().Height+tema.Espacio(1)); pos != quiero {
		t.Errorf("sugerencias en %v, bajo el campo es %v", pos, quiero)
	}
}
