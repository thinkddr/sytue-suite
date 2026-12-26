// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// MAYÚSCULAS, minúsculas y Tipo Título de lo seleccionado. Espejo de `client/caja.ts`, con
// los mismos casos (`testdata/caja.json`).

// Las tres cajas, que son también el valor de la orden «caja» del editor.
const (
	cajaMayusculas = "mayusculas"
	cajaMinusculas = "minusculas"
	cajaTitulo     = "titulo"
)

func letraDePalabra(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '\'' || r == '’'
}

// siguePalabra dice si tras la letra `r` se está dentro de una palabra. Una comilla abre una
// cita («'hola'»): solo sigue palabra si ya estaba dentro.
func siguePalabra(r rune, dentro bool) bool {
	return letraDePalabra(r) && (dentro || r != '\'' && r != '’')
}

// cambiarCaja cambia un trozo de texto. `seguido` dice que el trozo anterior acabó en mitad
// de una palabra, para que «ho<b>la</b>» no salga «Ho<b>La</b>».
func cambiarCaja(texto, caja string, l language.Tag, seguido bool) string {
	mayus, minus := cases.Upper(l), cases.Lower(l)
	switch caja {
	case cajaMayusculas:
		return mayus.String(texto)
	case cajaMinusculas:
		return minus.String(texto)
	}
	var out strings.Builder
	dentro := seguido
	for _, r := range texto {
		if letraDePalabra(r) && !dentro {
			out.WriteString(mayus.String(string(r)))
		} else {
			out.WriteString(minus.String(string(r)))
		}
		dentro = siguePalabra(r, dentro)
	}
	return out.String()
}

// acabaEnPalabra dice si `texto` acaba en mitad de una palabra (lo que recibe el siguiente).
func acabaEnPalabra(texto string, seguido bool) bool {
	for _, r := range texto {
		seguido = siguePalabra(r, seguido)
	}
	return seguido
}

// CambiarCaja cambia el texto entre `a` y `b` sin tocar su formato y devuelve los extremos de
// la selección, que pueden moverse («ß» en mayúsculas son dos letras).
func (d *Documento) CambiarCaja(a, b Pos, caja string, l language.Tag) (Pos, Pos) {
	a, b = ordenar(a, b)
	for i := a.B; i <= b.B && i < len(d.Bloques); i++ {
		bl := &d.Bloques[i]
		if bl.Tipo == Regla || bl.Tipo == BloqueOpaco {
			continue
		}
		ini, fin := 0, len(bl.Tramos)
		if i == a.B {
			ini = partirEn(bl, a.O)
			fin = len(bl.Tramos)
		}
		if i == b.B {
			fin = partirEn(bl, b.O)
		}
		seguido, letras := false, 0
		for k := range bl.Tramos[:fin] {
			t := &bl.Tramos[k]
			switch {
			case t.Salto || t.Imagen != nil:
				seguido = false
			default:
				if k >= ini {
					t.Texto = cambiarCaja(t.Texto, caja, l, seguido)
				}
				seguido = acabaEnPalabra(t.Texto, seguido)
			}
			letras += largoTramo(*t)
		}
		if i == b.B {
			b.O = letras
		}
		limpiar(bl)
	}
	return a, b
}
