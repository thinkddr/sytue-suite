// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import "strings"

// Cómo se reparte un párrafo entre dos páginas: las propiedades de apps/nucleo/office/model/
// reparto_paginas.go, que son las de «Líneas y saltos de página» de Word.

// Reparto es lo que dice un bloque de su paso de página.
type Reparto struct {
	Siguiente bool // no se separa del que le sigue (`break-after: avoid`)
	Juntas    bool // no se parte (`break-inside: avoid`)
	Antes     bool // empieza página (`break-before: page`)
	Sueltas   bool // puede dejar un renglón suelto (`orphans` y `widows` a 1)
	Enteras   bool // sus palabras no se dividen aunque las del documento sí (`hyphens: manual`)
}

// repartoCSS es lo que dice el estilo de un elemento; en las dos primeras, si un título lo niega. No se hereda.
type repartoCSS struct {
	siguiente, juntas dicho
	antes             bool
	orphans, widows   bool // a 1
	enteras           bool
}

type dicho uint8

const (
	callado dicho = iota
	si
	no
)

func (d dicho) o(siempre bool) bool { return d == si || d == callado && siempre }

// Reparto es el del bloque.
func (b *Bloque) Reparto() Reparto { return b.Base.reparto.en(b.Tipo == Titulo) }

// Reparto es el del bloque abierto, con lo que se le haya puesto.
func (e *Edicion) Reparto() Reparto {
	return aplicar(estiloBase, e.cont).reparto.en(e.Tipo() == Titulo)
}

// en es lo que hace: un título, si no dice otra cosa, va con lo que le sigue y no se parte.
func (r repartoCSS) en(titulo bool) Reparto {
	return Reparto{Siguiente: r.siguiente.o(titulo), Juntas: r.juntas.o(titulo), Antes: r.antes, Sueltas: r.orphans && r.widows, Enteras: r.enteras}
}

// repartir lee una de esas propiedades, también con su nombre de antes (`page-break-after`).
func (e *Estilo) repartir(prop, valor string) bool {
	r := &e.reparto
	switch strings.TrimPrefix(prop, "page-") + ":" + valor {
	case "break-after:avoid":
		r.siguiente = si
	case "break-after:auto":
		r.siguiente = no
	case "break-inside:avoid":
		r.juntas = si
	case "break-inside:auto":
		r.juntas = no
	case "break-before:page", "break-before:always":
		r.antes = true
	case "break-before:auto":
		r.antes = false
	case "orphans:1", "orphans:2":
		r.orphans = valor == "1"
	case "widows:1", "widows:2":
		r.widows = valor == "1"
	default:
		return false
	}
	return true
}

// SinNumeros dice si el bloque, o uno de los que lo envuelven, no lleva números de línea.
func (b *Bloque) SinNumeros() bool { return b.Base.sinNumeros }
