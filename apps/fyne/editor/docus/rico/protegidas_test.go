// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"testing"

	"golang.org/x/net/html/atom"
)

const conFirmas = `<p>uno</p><section data-sytue-seccion="firmas" data-sytue-puede="ana leo" data-sytue-grupos="legal"><p>dos</p><p>tres</p></section>`

// TestSeccionProtegida: el marcado de la web se entiende, vuelve sin tocar y se pone y se quita
// igual que allí (`test/docs-secciones.test.tsx`).
func TestSeccionProtegida(t *testing.T) {
	d := Parse(conFirmas)
	if !d.Editable() || d.HTML() != conFirmas {
		t.Fatalf("no se entiende: %v\n%s", d.NoEntendido(), d.HTML())
	}
	bs := d.Bloques()
	if len(bs) != 3 || bs[0].Protegida != nil || bs[1].Protegida == nil || bs[1].Protegida != bs[2].Protegida {
		t.Fatalf("los bloques no dicen su sección: %+v", bs)
	}
	p := bs[1].Protegida
	if p.ID != "firmas" || len(p.Personas) != 2 || p.Personas[1] != "leo" || len(p.Grupos) != 1 {
		t.Fatalf("sección mal leída: %+v", p)
	}
	if _, ok := d.Desproteger(p); !ok || d.HTML() != "<p>uno</p><p>dos</p><p>tres</p>" {
		t.Fatalf("al quitarla queda %s", d.HTML())
	}
	if _, ok := d.Proteger(d.Bloques(), 1, 2, Protegida{ID: "firmas", Personas: []string{"ana", "leo"}, Grupos: []string{"legal"}}); !ok || d.HTML() != conFirmas {
		t.Fatalf("al ponerla queda %s", d.HTML())
	}
	d.Permitir(d.Protegidas()[0], []string{"eva"}, nil)
	if got := d.Protegidas()[0].HTML(); got != `<section data-sytue-seccion="firmas" data-sytue-puede="eva"><p>dos</p><p>tres</p></section>` {
		t.Fatalf("al cambiar quién puede queda %s", got)
	}
}

// TestSeccionProtegidaNoSeAnida: ni una dentro de otra, ni las notas ni el pie; y dentro de una
// se puede numerar una lista, que en las notas no.
func TestSeccionProtegidaNoSeAnida(t *testing.T) {
	for _, h := range []string{
		conFirmas,
		`<p>uno</p><section data-footnotes=""><ol><li id="fn-1">nota</li></ol></section>`,
		`<p>uno</p><div data-doc-footer="">pie</div>`,
	} {
		d := Parse(h)
		if _, ok := d.Proteger(d.Bloques(), 0, 1, Protegida{ID: "x"}); ok {
			t.Errorf("se ha protegido %s", h)
		}
	}
	if d := Parse(`<section data-sytue-seccion="a"><section data-sytue-seccion="b"><p>x</p></section></section>`); d.Editable() {
		t.Error("una sección dentro de otra no se edita")
	}
	if d := Parse(conFirmas); subirA(d.Bloques()[1].cont, atom.Section) != nil || enSeccion(d.Bloques()[1].cont) {
		t.Error("una sección protegida no es de las que escribe el editor")
	}
}
