// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import "strings"

// El mensaje tal como llegó, para leerlo sin bajarlo: cabeceras a un lado y el resto al
// otro. Es texto y como texto se pinta; aquí solo se corta, y se quitan los controles que
// descolocarían la vista.
//
// Gemelo de `apps/frontend/apps/mail/src/lib/original.ts`; los casos, en
// `testdata/original.json`.

// topeOriginal: más de esto no se pinta, que un adjunto en base64 de 20 MB no lo lee nadie.
const topeOriginal = 200_000

// Original es el mensaje partido. Cortado dice que es más largo de lo que se enseña.
type Original struct {
	Cabeceras, Cuerpo string
	Cortado           bool
}

// PartirOriginal parte los bytes de un .eml.
func PartirOriginal(datos []byte, tope int) Original {
	limpio := textoSinControles(datos[:min(len(datos), tope)])
	cabeceras, cuerpo, _ := strings.Cut(limpio, "\n\n")
	return Original{Cabeceras: strings.TrimRight(cabeceras, " \n\t"), Cuerpo: cuerpo, Cortado: len(datos) > tope}
}

// textoSinControles es el texto con saltos «\n» y un punto en vez de cada control.
func textoSinControles(datos []byte) string {
	s := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(strings.ToValidUTF8(string(datos), "\uFFFD"))
	return strings.Map(func(r rune) rune {
		if r < ' ' && r != '\n' && r != '\t' || r == 0x7f {
			return '·'
		}
		return r
	}, s)
}
