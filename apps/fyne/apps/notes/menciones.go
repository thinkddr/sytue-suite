// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// MENCIONES SIN ENLAZAR: las notas que nombran a otra sin apuntar a ella, y el paso de
// nombrarla a enlazarla. Se busca aquí, entre las notas del cuaderno abierto ya leídas: el
// servicio no puede mirar dentro de una cifrada, ni hace falta que sepa qué se está
// buscando. Espejo de `client/menciones.ts`, con los casos de `testdata/menciones.json`.

// minimoMencion: un título más corto («A», «Yo») sale en cualquier texto y no dice nada.
const minimoMencion = 3

func esLetraONumero(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

// nombradoEn es dónde está `titulo` en `r` como palabra entera, sin mirar tildes ni
// mayúsculas, en runas.
func nombradoEn(r []rune, titulo string) [][2]int {
	return slices.DeleteFunc(buscar.Rangos(r, titulo), func(x [2]int) bool {
		return x[0] > 0 && esLetraONumero(r[x[0]-1]) || x[1] < len(r) && esLetraONumero(r[x[1]])
	})
}

// mencionable dice si en ese tramo una palabra puede ser una mención: ni lo que ya es un
// enlace, ni código, ni una fecha.
func mencionable(t Tramo) bool {
	return !t.Salto && t.Imagen == nil && t.Enlace == "" && t.Fecha == "" && !slices.Contains(t.Marcas, "code")
}

// recorrerMenciones llama a `f` con cada tramo que nombra a `titulo` y dice cuántas veces
// en total. `f` devuelve los tramos que lo sustituyen.
func (d *Documento) recorrerMenciones(titulo string, f func(Tramo, [][2]int) []Tramo) int {
	titulo = strings.TrimSpace(titulo)
	if d == nil || len([]rune(titulo)) < minimoMencion {
		return 0
	}
	n := 0
	for i := range d.Bloques {
		b := &d.Bloques[i]
		if b.Tipo == Codigo || b.Tipo == BloqueOpaco {
			continue
		}
		var tramos []Tramo
		for k, t := range b.Tramos {
			var donde [][2]int
			if mencionable(t) {
				donde = nombradoEn([]rune(t.Texto), titulo)
			}
			n += len(donde)
			switch {
			case f == nil:
			case len(donde) > 0:
				if tramos == nil {
					tramos = slices.Clone(b.Tramos[:k])
				}
				tramos = append(tramos, f(t, donde)...)
			case tramos != nil:
				tramos = append(tramos, t)
			}
		}
		if tramos != nil {
			b.Tramos = tramos
		}
	}
	return n
}

// vecesNombrada es cuántas veces nombra el documento a `titulo` sin enlazarlo.
func (d *Documento) vecesNombrada(titulo string) int { return d.recorrerMenciones(titulo, nil) }

// enlazarMenciones vuelve un enlace a `url` cada mención de `titulo`.
func (d *Documento) enlazarMenciones(titulo, url string) int {
	return d.recorrerMenciones(titulo, func(t Tramo, donde [][2]int) []Tramo {
		r, desde := []rune(t.Texto), 0
		var out []Tramo
		trozo := func(hasta int, enlace string) {
			if hasta > desde {
				x := t
				x.Texto, x.Enlace = string(r[desde:hasta]), enlace
				out = append(out, x)
			}
			desde = hasta
		}
		for _, x := range donde {
			trozo(x[0], "")
			trozo(x[1], url)
		}
		trozo(len(r), "")
		return out
	})
}

// notaQueNombra es una nota que nombra a otra sin enlazarla, y cuántas veces.
type notaQueNombra struct {
	nota  Nota
	veces int
}

// notasQueNombran son las de `notas` que nombran a `n`, de la que más a la que menos.
func notasQueNombran(notas []Nota, n Nota) []notaQueNombra {
	var out []notaQueNombra
	for _, x := range notas {
		if x.ID == n.ID || x.Tipo != "text" && x.Tipo != "todo" {
			continue
		}
		if v := x.Doc.vecesNombrada(n.Titulo); v > 0 {
			out = append(out, notaQueNombra{x, v})
		}
	}
	slices.SortStableFunc(out, func(a, b notaQueNombra) int { return b.veces - a.veces })
	return out
}
