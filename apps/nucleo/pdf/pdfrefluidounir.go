// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// JuntarLaPalabra pasa a una página el resto de la palabra que parte con un guion y acaba en la
// siguiente. Dice si la había. Una palabra compuesta partida por su guion lo pierde, como entre dos
// renglones.
func JuntarLaPalabra(a, b *PaginaRefluida) bool {
	antes, _ := parrafoCorriente(a.Bloques, true)
	despues, _ := parrafoCorriente(b.Bloques, false)
	if antes == nil || despues == nil {
		return false
	}
	t := &antes.Trozos[len(antes.Trozos)-1]
	if !acabaEnGuion(t.Texto, despues.Trozos[0].Texto) {
		return false
	}
	_, guion := utf8.DecodeLastRuneInString(t.Texto)
	t.Texto = t.Texto[:len(t.Texto)-guion]
	for len(despues.Trozos) > 0 {
		resto := despues.Trozos[0]
		i := strings.IndexFunc(resto.Texto, unicode.IsSpace)
		if i < 0 {
			antes.Trozos, despues.Trozos = append(antes.Trozos, resto), despues.Trozos[1:]
			continue
		}
		despues.Trozos[0].Texto = strings.TrimLeftFunc(resto.Texto[i:], unicode.IsSpace)
		resto.Texto = resto.Texto[:i]
		antes.Trozos = append(antes.Trozos, resto)
		break
	}
	return true
}

// parrafoCorriente es el párrafo con el que empieza, o acaba, el texto corriente de esos bloques: ni una
// nota, ni una imagen con su pie, ni letra pequeña. Con nil dice si es que hay antes otra cosa, que
// no continúa la página anterior.
func parrafoCorriente(bs []BloqueRefluido, delFinal bool) (suyo *BloqueRefluido, otraCosa bool) {
	for i := range bs {
		if delFinal {
			i = len(bs) - 1 - i
		}
		b := &bs[i]
		switch {
		case slices.Contains([]string{"Figure", "Form", "Formula", "Caption", "Note"}, b.Tipo) || b.Tam > 0 && b.Tam < 1:
		case b.Tipo == "P" || b.Tipo == "LBody" || b.Tipo == "LI" && (delFinal || b.Rotulo == ""):
			if len(b.Trozos) > 0 {
				return b, false
			}
			fallthrough
		case slices.Contains([]string{"L", "BlockQuote", "Div", "Sect", "Part", "Art", "Document"}, b.Tipo):
			if x, otra := parrafoCorriente(b.Bloques, delFinal); x != nil || otra {
				return x, otra
			}
		default:
			return nil, true
		}
	}
	return nil, false
}
