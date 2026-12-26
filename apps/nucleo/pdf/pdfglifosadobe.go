// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	_ "embed"
	"strconv"
	"strings"
)

// glifosAdobe es la Adobe Glyph List entera (4.089 nombres; BSD-3-Clause, el aviso en
// datos/LICENCIA-glifos-adobe.txt), una línea «nombre;XXXX[ XXXX…]» por nombre y ordenada por
// bytes, para buscar en ella sin leerla antes. Faltan los nombres que Adobe manda a la zona de
// uso privado (versalitas, cifras de estilo antiguo, piezas de Symbol): ahí no hay carácter.
//
//go:embed datos/glifos-adobe.txt
var glifosAdobe string

// textoDeListaAdobe busca un nombre en la lista de Adobe. Las tablas de pdffont.go y
// pdfcodificacion.go traen los de cada día; el resto —«universal», «aleph», «alphatonos»,
// «nahiragana»— están aquí. Sin ella, el texto de una fuente de matemáticas o de griego
// politónico sin /ToUnicode salía por su código: «8x 2 A» por «∀x ∈ A».
func textoDeListaAdobe(nombre string) (string, bool) {
	ini, fin := 0, len(glifosAdobe)
	for ini < fin {
		medio := ini + (fin-ini)/2
		// La línea en la que cae el medio.
		a := strings.LastIndexByte(glifosAdobe[ini:medio], '\n') + 1 + ini
		linea, _, _ := strings.Cut(glifosAdobe[a:fin], "\n")
		n, codigos, _ := strings.Cut(linea, ";")
		switch strings.Compare(nombre, n) {
		case -1:
			fin = a
		case 1:
			ini = a + len(linea) + 1
		default:
			return textoDeCodigosHex(codigos)
		}
	}
	return "", false
}

func textoDeCodigosHex(codigos string) (string, bool) {
	var b strings.Builder
	for h := range strings.FieldsSeq(codigos) {
		// La lista escribe cada carácter con cuatro cifras hexadecimales: 16 bits.
		v, err := strconv.ParseUint(h, 16, 16)
		if err != nil {
			return "", false
		}
		b.WriteRune(rune(v))
	}
	return b.String(), true
}
