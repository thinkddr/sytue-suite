// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import "testing"

// PEDIDO (2026-12-22, «Sigue refinando la UI y UX de todas las apps»): un evento de 20
// minutos ocupa 16 px, y el título —borde, `py-0.5` y una línea de 15— pedía 21. Iba
// arriba como en los demás y el borde de abajo le pisaba la letra: 6 px de aire encima
// y ninguno debajo. Cuando no cabe holgado, va centrado, como en la web
// (`components/bloque-corto.test.tsx`).
func TestUnBloqueCortoNoPegaElTituloAlBorde(t *testing.T) {
	centro := func(r *bloqueRenderer) float32 {
		return r.titulo.Position().Y + r.titulo.Size().Height/2
	}
	corto := float32(MinutosMinimos * PxPorMinuto)
	if r := bloqueCon(t, "", corto); centro(r)-corto/2 > 1 || corto/2-centro(r) > 1 {
		t.Errorf("en %v px el título va centrado en %v, no en %v", corto, centro(r), corto/2)
	}
	// Con sitio, arriba como siempre: el de media hora y el de una hora empiezan igual.
	media, hora := bloqueCon(t, "", 30*PxPorMinuto), bloqueCon(t, "", 60*PxPorMinuto)
	if media.titulo.Position() != hora.titulo.Position() {
		t.Errorf("con sitio el título se mueve: %v en media hora, %v en una", media.titulo.Position(), hora.titulo.Position())
	}
	if hora.titulo.Position().Y > 4 {
		t.Errorf("con sitio el título no va arriba: %v", hora.titulo.Position())
	}
}
