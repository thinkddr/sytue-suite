// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strings"
	"testing"
)

// donde es el bloque que tiene ese texto y la runa en la que empieza.
func donde(t *testing.T, bs []Bloque, texto string) (b, p int) {
	t.Helper()
	for i, x := range bs {
		if antes, _, ok := strings.Cut(x.Texto(), texto); ok {
			return i, len([]rune(antes))
		}
	}
	t.Fatalf("no está %q", texto)
	return 0, 0
}

const paraCopiar = `<h2>Informe año</h2>` +
	`<p style="text-align: center">Uno <b>negrita 🚲 fin</b> y <a href="https://sytue.eu">enlace</a></p>` +
	`<p><br></p>` +
	`<ul><li>pan</li><li>leche &lt;b&gt;<ul><li>entera</li></ul></li><li>sal</li></ul>` +
	`<table><tbody><tr><td>A1</td><td>B1</td></tr><tr><td>A2</td><td>B2</td></tr></tbody></table>` +
	`<p>con <mark data-comment-id="c-7">nota</mark> y <ins data-track="i1" data-author="Ana" data-author-id="u-9" data-ts="1">alta</ins></p>`

// TestElFragmentoEsLoSeleccionado: lo que se copia es lo que hay entre los dos extremos, con
// su formato y sin nada de fuera ni de dentro de la casa.
func TestElFragmentoEsLoSeleccionado(t *testing.T) {
	d := Parse(paraCopiar)
	bs := d.Bloques()
	antes := d.HTML()
	for _, c := range []struct{ que, desde, hasta, quiero string }{
		{"dentro de un párrafo, sin partirlo", "grita", " y enl", `<b>grita 🚲 fin</b> y <a href="https://sytue.eu">enl</a>`},
		{"dos párrafos, cada uno desde donde toca", "año", "Uno", `<h2>año</h2><p style="text-align: center">Uno</p>`},
		{"dos elementos de una lista, con su lista", "an", "leche <b>", `<ul><li>an</li><li>leche &lt;b&gt;</li></ul>`},
		{"una lista con otra dentro", "leche", "sal", `<ul><li>leche &lt;b&gt;<ul><li>entera</li></ul></li><li>sal</li></ul>`},
		{"celdas, con las que faltan en blanco", "B1", "A2", `<table><tbody><tr><td><br></td><td><p>B1</p></td></tr><tr><td><p>A2</p></td><td><br></td></tr></tbody></table>`},
		{"sin el comentario ni el autor del cambio", "con", "alta", `con nota y <u>alta</u>`},
	} {
		a, p := donde(t, bs, c.desde)
		b, q := donde(t, bs, c.hasta)
		if got := d.Fragmento(bs, a, p, b, q+len([]rune(c.hasta))); got != c.quiero {
			t.Errorf("%s:\n  sale   %s\n  quiero %s", c.que, got, c.quiero)
		}
	}
	if d.HTML() != antes {
		t.Error("copiar ha cambiado el documento")
	}
	if s := d.Fragmento(bs, 1, 3, 1, 3); s != "" {
		t.Errorf("sin nada seleccionado sale %q", s)
	}
}

// TestLoCopiadoSePuedePegar: el documento entero va y vuelve por el camino de pegar, y sigue
// siendo uno que se edita. Los párrafos en blanco cuentan.
func TestLoCopiadoSePuedePegar(t *testing.T) {
	d := Parse(paraCopiar)
	bs := d.Bloques()
	n := len(bs) - 1
	p := ReducirPegado(d.Fragmento(bs, 0, 0, n, bs[n].Editar().Largo()))
	otro := Parse(p.HTML)
	if p.EnLinea || !otro.Editable() {
		t.Fatalf("no se puede editar (%v): %s", otro.NoEntendido(), p.HTML)
	}
	textos := func(bs []Bloque) (r []string) {
		for _, b := range bs {
			r = append(r, b.Texto())
		}
		return r
	}
	if a, b := textos(bs), textos(otro.Bloques()); !slices.Equal(a, b) {
		t.Errorf("se ha perdido texto:\n  %q\n  %q", a, b)
	}
}
