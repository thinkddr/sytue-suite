// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// VISTO EN ROJO (24-12-2026) mirando solo la tecla física: en un teclado francés Ctrl+Z
// cerraba la ventana.
func TestQueTeclaEsDeLaVentana(t *testing.T) {
	for nombre, c := range map[string]struct {
		p    pulsacion
		cual tecla
	}{
		"F11":                               {pulsacion{EsF11: true, Suelta: true}, completa},
		"Alt+F11":                           {pulsacion{EsF11: true}, ninguna},
		"Ctrl+F11":                          {pulsacion{EsF11: true, Ctrl: true}, ninguna},
		"Ctrl+W":                            {pulsacion{EsW: true, Nombre: "w", Ctrl: true}, cierre},
		"w":                                 {pulsacion{EsW: true, Nombre: "w", Suelta: true}, ninguna},
		"Ctrl+Mayús+W":                      {pulsacion{EsW: true, Nombre: "w"}, ninguna},
		"Ctrl+Z en un teclado francés":      {pulsacion{EsW: true, Nombre: "z", Ctrl: true}, ninguna},
		"Ctrl+W en un teclado francés":      {pulsacion{Nombre: "w", Ctrl: true}, cierre},
		"Ctrl+W en un teclado griego":       {pulsacion{EsW: true, Nombre: "ς", Ctrl: true}, cierre},
		"Ctrl+W en un teclado búlgaro":      {pulsacion{EsW: true, Nombre: "у", Ctrl: true}, cierre},
		"Ctrl+W si no se sabe qué escribe":  {pulsacion{EsW: true, Ctrl: true}, cierre},
		"Ctrl+una letra griega que no es W": {pulsacion{Nombre: "σ", Ctrl: true}, ninguna},
	} {
		if got := c.p.cual(); got != c.cual {
			t.Errorf("%s: se entiende como %d y era %d", nombre, got, c.cual)
		}
	}
}

// VISTO EN ROJO cerrando con `w.Close()`: la app residente se cerraba en vez de irse a la
// bandeja, y un documento sin guardar se perdía sin preguntar.
func TestLasTeclasDeLaVentana(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	cerrada, comoLaX := false, 0
	w.SetOnClosed(func() { cerrada = true })
	antes := cerrarComoLaX
	cerrarComoLaX = func(fyne.Window) { comoLaX++ }
	t.Cleanup(func() { cerrarComoLaX = antes })

	if !pulsada(w, cierre) || comoLaX != 1 {
		t.Error("Ctrl+W no hace lo que la X")
	}
	if cerrada {
		t.Error("Ctrl+W cierra la ventana sin pasar por la X: ni bandeja ni «sin guardar»")
	}
	pulsada(w, completa)
	if !w.FullScreen() {
		t.Error("F11 no pone la pantalla completa")
	}
	pulsada(w, completa)
	if w.FullScreen() {
		t.Error("el segundo F11 no la quita")
	}
	if pulsada(w, ninguna) {
		t.Error("una tecla que no es de la ventana no llega a la app")
	}
}

func TestEnMacYEnElMovilLasTeclasNoLasPoneLaApp(t *testing.T) {
	for _, c := range []struct {
		so    string
		movil bool
		hay   bool
	}{{"windows", false, true}, {"linux", false, true}, {"darwin", false, false}, {"android", true, false}, {"ios", true, false}} {
		if got := hayTeclas(c.so, c.movil); got != c.hay {
			t.Errorf("%s (móvil %v): %v", c.so, c.movil, got)
		}
	}
}
