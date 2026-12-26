// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import "testing"

// TestCuandoPideSilencioElEscritorio: lo dicen Plasma o GNOME, y sin respuesta de ninguno la
// llamada suena. VISTO EN ROJO tomando por silencio que gsettings no esté.
func TestCuandoPideSilencioElEscritorio(t *testing.T) {
	for _, c := range []struct {
		inhibido bool
		gnome    string
		quiere   bool
	}{
		{false, "", false}, {false, "true\n", false}, {false, "false\n", true}, {true, "", true}, {true, "true\n", true},
	} {
		if got := silencioPedido(c.inhibido, c.gnome); got != c.quiere {
			t.Errorf("inhibido %v y gsettings %q: silencio %v", c.inhibido, c.gnome, got)
		}
	}
}

// TestQueCambiosDeDconfImportan: las tres formas en que dconf nombra lo cambiado. Con
// cualquier otra cosa —el lanzador apunta algo a cada rato— no se vuelve a preguntar. VISTO
// EN ROJO comparando solo la clave entera.
func TestQueCambiosDeDconfImportan(t *testing.T) {
	for _, c := range []struct {
		prefijo string
		cambios []string
		quiere  bool
	}{
		{claveAvisosGNOME, []string{""}, true},
		{"/org/gnome/desktop/notifications/", []string{"show-in-lock-screen", "show-banners"}, true},
		{"/org/gnome/desktop/", []string{"notifications/"}, true},
		{"/org/gnome/desktop/notifications/", []string{"application/"}, false},
		{"/org/gnome/desktop/interface/", []string{"color-scheme"}, false},
		{claveAvisosGNOME, nil, false},
	} {
		if got := dconfToca(claveAvisosGNOME, c.prefijo, c.cambios); got != c.quiere {
			t.Errorf("%s %q: %v", c.prefijo, c.cambios, got)
		}
	}
}
