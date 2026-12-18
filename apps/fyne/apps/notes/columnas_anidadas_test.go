// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// columnasDosAnidadas son unas columnas como las deja la web al insertarlas con texto.
const columnasDosAnidadas = `<div data-columnas="2"><div data-columna=""><p>izq</p></div><div data-columna=""><p>der</p></div></div>`

// anidadas son las formas en que la web deja unas columnas dentro de otra cosa (inserta
// su plantilla con `insertHTML` donde esté el cursor): en una celda, en una columna, en
// un panel y en un desplegable.
var anidadas = []struct{ nombre, html string }{
	{"celda", `<table><tbody><tr><td>` + columnasDosAnidadas + `</td><td><p>b</p></td></tr></tbody></table>`},
	{"columna", `<div data-columnas="2"><div data-columna="">` + columnasDosAnidadas + `</div><div data-columna=""><p>b</p></div></div>`},
	{"panel", `<div data-panel="info"><p>antes</p>` + columnasDosAnidadas + `<p>b</p></div>`},
	{"desplegable", `<details data-expandir="" open=""><summary>T</summary>` + columnasDosAnidadas + `<p>b</p></details>`},
}

// TestLasColumnasAnidadasSeConservanYLaNotaSeEdita: unas columnas dentro de una celda,
// de una columna, de un panel o de un desplegable ya no abren la nota en solo lectura:
// van en un bloque opaco que se escribe tal como vino, y lo de alrededor se edita.
// VISTO EN ROJO sin leerlas opacas (la nota no era fiel) y guardándolas con la etiqueta
// de la tabla.
func TestLasColumnasAnidadasSeConservanYLaNotaSeEdita(t *testing.T) {
	for _, c := range anidadas {
		t.Run(c.nombre, func(t *testing.T) {
			d := Leer(c.html)
			if !d.Fiel() {
				t.Fatalf("no es fiel: se reescribe %s", d.HTML())
			}
			opacas := 0
			for _, b := range d.Bloques {
				if b.Tipo == BloqueOpaco {
					opacas++
					if b.Etiqueta != opacoColumnas || b.Crudo != columnasDosAnidadas {
						t.Fatalf("van como %q: %s", b.Etiqueta, b.Crudo)
					}
					if !strings.Contains(b.Texto(), "izq") || !strings.Contains(b.Texto(), "der") {
						t.Fatalf("su texto para buscar es %q", b.Texto())
					}
				}
			}
			if opacas != 1 {
				t.Fatalf("hay %d bloques opacos", opacas)
			}
			// Escribir en el párrafo de detrás («b») no toca las columnas.
			e := d.ParaEditar()
			u := -1
			for i, b := range e.Bloques {
				if b.Texto() == "b" {
					u = i
				}
			}
			if u < 0 {
				t.Fatal("no está el párrafo de detrás")
			}
			e.Insertar(Pos{u, 1}, "2", Tramo{})
			if got, want := e.ParaGuardar(), strings.Replace(c.html, "<p>b</p>", "<p>b2</p>", 1); got != want {
				t.Fatalf("guarda %s\nen vez de %s", got, want)
			}
		})
	}
}

// TestLasColumnasAnidadasSePintanComoColumnas: las de dentro se pintan lado a lado,
// dentro de su panel con la misma sangría que el texto de al lado, y pegadas en una celda
// también, no como una tabla.
// VISTO EN ROJO maquetando su texto seguido en vez de como columnas, sin la sangría del
// panel y pegándolas en una celda con la etiqueta de la tabla.
func TestLasColumnasAnidadasSePintanComoColumnas(t *testing.T) {
	ladoALado := func(t *testing.T, m *Maquetado, bloque int) (izq, der LineaProsa) {
		t.Helper()
		var hay [2]bool
		for _, l := range m.Lineas {
			if l.Bloque != bloque || len(l.Trozos) == 0 {
				continue
			}
			switch l.Trozos[0].Texto {
			case "izq":
				izq, hay[0] = l, true
			case "der":
				der, hay[1] = l, true
			}
		}
		if !hay[0] || !hay[1] {
			t.Fatalf("no se pintan como columnas: %q", textoDeLineas(m, bloque))
		}
		if izq.Y != der.Y || der.X0 <= izq.X1 {
			t.Fatalf("no van lado a lado: izq en (%v, %v), der en (%v, %v)", izq.X0, izq.Y, der.X0, der.Y)
		}
		return izq, der
	}
	opaco := func(d *Documento) int {
		for i, b := range d.Bloques {
			if b.Tipo == BloqueOpaco {
				return i
			}
		}
		t.Fatal("sin bloque opaco")
		return -1
	}
	const ancho = 600
	for _, c := range anidadas {
		t.Run(c.nombre, func(t *testing.T) {
			d := Leer(c.html)
			m := Maquetar(d, ancho, tema.Claro)
			izq, der := ladoALado(t, m, opaco(d))
			if c.nombre != "panel" {
				return
			}
			var antes LineaProsa
			for _, l := range m.Lineas {
				if l.Bloque == 0 {
					antes = l
				}
			}
			if izq.X0 != antes.X0 || izq.X0 < pxCaja {
				t.Fatalf("en el panel empiezan en %v y su texto en %v", izq.X0, antes.X0)
			}
			if der.X1 > ancho-pxCaja {
				t.Fatalf("en el panel acaban en %v, fuera de su relleno", der.X1)
			}
		})
	}
	t.Run("pegadas en una celda", func(t *testing.T) {
		d := Leer(`<table><tbody><tr><td><p>a</p></td></tr></tbody></table>`).ParaEditar()
		d.InsertarDocumento(Pos{0, 1}, Leer(columnasDosAnidadas))
		i := opaco(d)
		if d.Bloques[i].Etiqueta != opacoColumnas {
			t.Fatalf("van como %q", d.Bloques[i].Etiqueta)
		}
		ladoALado(t, Maquetar(d, ancho, tema.Claro), i)
	})
}
