// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"unicode"
	"unicode/utf8"
)

// LAS LETRAS SEPARADAS de un correo: `letter-spacing`, `word-spacing` y `text-align: justify`.
//
// Un `canvas.Text` no sabe separar las suyas, así que el trozo sale en varios, cada uno donde lo
// mide medirTrozo, que es también donde caen el cursor y la selección.

// separado dice si al trozo no le vale con un solo texto.
func (s estiloTrozo) separado() bool { return s.entreLetras != 0 || s.entrePalabras != 0 }

// separacion es lo que un texto mide de más: el navegador lo pone detrás de cada letra, también de
// la última.
func (s estiloTrozo) separacion(texto string) float32 {
	return s.entreLetras*float32(utf8.RuneCountInString(texto)) + s.entrePalabras*float32(huecosDe(texto))
}

// huecosDe son los blancos que se estiran, los duros también.
func huecosDe(texto string) int {
	n := 0
	for _, r := range texto {
		if r == ' ' || r == '\u00a0' {
			n++
		}
	}
	return n
}

// piezaDeTrozo es un pedazo de un trozo, con lo que está a la derecha de su principio.
type piezaDeTrozo struct {
	texto  string
	x, tam float32
}

// apenasSeparado es la separación, en partes de la letra, que no llega a verse entre dos: la
// palabra va entera, con la letra ese pelo más grande o más pequeña. Los boletines la ponen en
// todo el texto, y serían miles de objetos.
const apenasSeparado = 0.04

// maxPiezasTrozo son los textos en los que se parte uno: cada uno mide todo lo que lleva delante.
// Con más, en un solo renglón, no es para leer.
const maxPiezasTrozo = 300

// piezasDeTrozo son los textos con los que se pinta uno: él mismo, si no está separado; sus
// palabras, o sus letras.
func piezasDeTrozo(texto string, s estiloTrozo) []piezaDeTrozo {
	tam := s.escalon.Tam
	if !s.separado() {
		return []piezaDeTrozo{{texto, 0, tam}}
	}
	if huecosDe(texto) >= maxPiezasTrozo {
		return []piezaDeTrozo{{texto, 0, tam}}
	}
	porLetras := max(s.entreLetras, -s.entreLetras) > apenasSeparado*tam && utf8.RuneCountInString(texto) <= maxPiezasTrozo
	junto := s
	junto.entreLetras, junto.entrePalabras = 0, 0
	var out []piezaDeTrozo
	desde := -1
	cerrar := func(hasta int) {
		if desde < 0 {
			return
		}
		p := piezaDeTrozo{texto[desde:hasta], medirTrozo(texto[:desde], s), tam}
		if s.entreLetras != 0 && !porLetras {
			if suyo := medirTrozo(p.texto, junto); suyo > 0 {
				p.tam *= min(max(medirTrozo(p.texto, s)/suyo, 0.5), 2)
			}
		}
		out = append(out, p)
		desde = -1
	}
	for i, r := range texto {
		switch {
		case r == ' ' || r == '\u00a0':
			cerrar(i)
		case desde < 0:
			desde = i
		case porLetras && !unicode.In(r, unicode.Mn, unicode.Me) && r != '\u200d':
			cerrar(i)
			desde = i
		}
	}
	cerrar(len(texto))
	return out
}
