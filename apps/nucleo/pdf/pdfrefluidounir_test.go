// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"testing"
)

// Una palabra que empieza en una página y acaba en la siguiente se lee entera en la primera.
func TestLaPalabraPartidaEntreDosPaginas(t *testing.T) {
	p := func(textos ...string) BloqueRefluido {
		b := BloqueRefluido{Tipo: "P"}
		for i, x := range textos {
			b.Trozos = append(b.Trozos, TrozoRefluido{Texto: x, Negrita: i%2 == 1})
		}
		return b
	}
	de := func(tipo string, bs ...BloqueRefluido) BloqueRefluido { return BloqueRefluido{Tipo: tipo, Bloques: bs} }
	con := func(b BloqueRefluido, f func(b *BloqueRefluido)) BloqueRefluido { f(&b); return b }
	pequena := func(b *BloqueRefluido) { b.Tam = 0.8 }
	nota := func(b *BloqueRefluido) { b.Tipo = "Note" }
	punto := func(rotulo string) func(*BloqueRefluido) {
		return func(b *BloqueRefluido) { b.Tipo, b.Rotulo = "LI", rotulo }
	}
	var dice func(bs []BloqueRefluido) string
	dice = func(bs []BloqueRefluido) string {
		s := make([]string, len(bs))
		for i, b := range bs {
			s[i] = dice(b.Bloques)
			for _, z := range b.Trozos {
				if z.Negrita {
					z.Texto = "*" + z.Texto + "*"
				}
				s[i] += z.Texto
			}
		}
		return strings.Join(s, "|")
	}
	for nombre, x := range map[string]struct {
		a, b   []BloqueRefluido
		quedan string
	}{
		"con guion": {
			[]BloqueRefluido{p("Uno."), p("La informa-")},
			[]BloqueRefluido{p("ción, dicha."), p("Dos.")},
			"Uno.|La información,//dicha.|Dos.",
		},
		"con el guion que no se ve": {[]BloqueRefluido{p("La informa\u00ad")}, []BloqueRefluido{p("ción dicha")}, "La información//dicha"},
		"acaba el párrafo":          {[]BloqueRefluido{p("La informa-")}, []BloqueRefluido{p("ción."), p("Dos.")}, "La información.//|Dos."},
		"la letra cambia a la mitad": {
			[]BloqueRefluido{p("La ", "informa-")},
			[]BloqueRefluido{p("ci", "ón", " dicha")},
			"La *informa*ci*ón*//dicha",
		},
		"con notas y figuras en medio": {
			[]BloqueRefluido{p("La informa-"), con(p("La nota aca-"), pequena), con(p("Otra no-"), nota)},
			[]BloqueRefluido{de("Figure"), con(p("ba aquí"), pequena), p("ción dicha")},
			"La información|La nota aca-|Otra no-//|ba aquí|dicha",
		},
		"en una sección y en un punto": {
			[]BloqueRefluido{de("Sect", de("L", con(p("Uno"), punto("1.")), con(p("La informa-"), punto("2."))))},
			[]BloqueRefluido{de("Sect", de("L", con(p("ción dicha"), punto(""))))},
			"Uno|La información//dicha",
		},
		"otro punto de la lista": {
			[]BloqueRefluido{p("La informa-")}, []BloqueRefluido{de("L", con(p("ción"), punto("•"))), p("ción")}, "La informa-//ción|ción",
		},
		"un título":           {[]BloqueRefluido{p("La informa-")}, []BloqueRefluido{con(p("ción"), func(b *BloqueRefluido) { b.Tipo = "H1" }), p("ción")}, "La informa-//ción|ción"},
		"tras una tabla":      {[]BloqueRefluido{p("La informa-"), de("Table")}, []BloqueRefluido{p("ción")}, "La informa-|//ción"},
		"una raya":            {[]BloqueRefluido{p("Fin -")}, []BloqueRefluido{p("y sigue")}, "Fin -//y sigue"},
		"con mayúscula":       {[]BloqueRefluido{p("Madrid-")}, []BloqueRefluido{p("Barcelona")}, "Madrid-//Barcelona"},
		"sin nada que juntar": {nil, []BloqueRefluido{p("ción")}, "//ción"},
	} {
		a, b := PaginaRefluida{Bloques: x.a}, PaginaRefluida{Bloques: x.b}
		antes := dice(a.Bloques) + "//" + dice(b.Bloques)
		hay := JuntarLaPalabra(&a, &b)
		if quedan := dice(a.Bloques) + "//" + dice(b.Bloques); quedan != x.quedan || hay != (antes != quedan) {
			t.Errorf("%s: %q, %v", nombre, quedan, hay)
		}
		if JuntarLaPalabra(&a, &b) {
			t.Errorf("%s: la vuelve a juntar", nombre)
		}
	}
}
