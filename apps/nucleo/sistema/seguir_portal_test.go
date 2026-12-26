// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import "testing"

// TestElTextoGrandeNoSeAplicaDosVeces: en GNOME sobre Wayland la app va por XWayland y Fyne
// ya lee el tamaño de `Xft.dpi`. VISTO EN ROJO aplicándolo siempre que haya Wayland.
func TestElTextoGrandeNoSeAplicaDosVeces(t *testing.T) {
	for _, c := range []struct {
		caso, plataforma, wayland, display, escritorio string
		quiere                                         bool
	}{
		{"GNOME en Wayland", "", "wayland-0", ":0", "ubuntu:GNOME", true},
		{"GNOME en X11", "", "", ":0", "GNOME", false},
		{"Plasma en Wayland, nativo", "", "wayland-0", ":0", "KDE", false},
		{"Plasma, forzada a X11", "x11", "wayland-0", ":0", "KDE", true},
		{"GNOME, forzada a Wayland", "wayland", "wayland-0", ":0", "GNOME", false},
		{"sin XWayland", "", "wayland-0", "", "niri", false},
		{"otro que no se conoce", "", "wayland-0", ":0", "", true},
	} {
		if got := textoYaEscalado(c.plataforma, c.wayland, c.display, c.escritorio); got != c.quiere {
			t.Errorf("%s: %v", c.caso, got)
		}
	}
}

// TestSoloSeRepintaPorLoQueSeSigue: el portal avisa de cada ajuste del escritorio, y volver a
// preguntar los nuestros cuesta dos procesos.
func TestSoloSeRepintaPorLoQueSeSigue(t *testing.T) {
	for _, c := range []struct {
		espacio, clave string
		quiere         bool
	}{
		{"org.freedesktop.appearance", "contrast", true},
		{"org.gnome.desktop.interface", "text-scaling-factor", true},
		{"org.freedesktop.appearance", "accent-color", false},
		{"org.gnome.desktop.interface", "gtk-theme", false},
	} {
		if got := ajusteSeguido(c.espacio, c.clave); got != c.quiere {
			t.Errorf("%s %s: %v", c.espacio, c.clave, got)
		}
	}
}
