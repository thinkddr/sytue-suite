// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import "testing"

// TestLaEstrellaMarcadaVaRellena: en «Recientes» y «Favoritos» la estrella de un
// favorito va RELLENA (`Glyph filled={starred}` en FileBrowser.tsx), no solo en otro
// tono. Con el mismo dibujo en los dos estados, la marcada y las apagadas solo se
// distinguían por el color del filete. La pareja web es `estrella-rellena.test.tsx`.
func TestLaEstrellaMarcadaVaRellena(t *testing.T) {
	p := NuevaVistaPlana(traductor(t), Recientes, map[string]bool{"fav": true})
	for _, c := range []struct {
		id    string
		lleno bool
	}{{"fav", true}, {"otro", false}} {
		e := p.fila(Elemento{ID: c.id, Nombre: c.id + ".md"}).Botones[0]
		if e.Lleno != c.lleno {
			t.Errorf("la estrella de %q va rellena=%v y tiene que ir %v", c.id, e.Lleno, c.lleno)
		}
	}
}
