// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLaRejillaRehaceLasFilasAlCambiarDeDensidad: el alto de cada fila sale del botón
// «abrir», que con el dedo mide 44. La rejilla guardaba el alto de la primera vez y
// solo lo rehacía con otros datos u otra variante; al pasar a táctil seguía a 44 (32 +
// el relleno) y la primera captura de teléfono de Bases salía más apretada que las
// otras tres.
func TestLaRejillaRehaceLasFilasAlCambiarDeDensidad(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(false))
	p, _ := abrir(t, nuevoFalso(3))
	g := p.abierta.rejilla
	antes := g.r.alto
	ui.TactilDePrueba(true)
	g.Refresh()
	if g.r.alto <= antes || g.r.alto < ui.SueloTactilBarra {
		t.Fatalf("con el dedo la fila sigue en %.0f (antes %.0f); el botón de abrir pide %.0f", g.r.alto, antes, ui.SueloTactilBarra)
	}
}
