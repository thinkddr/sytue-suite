// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"encoding/json"
	"slices"
	"strings"
)

// Los emoji usados hace poco, de esta persona en este dispositivo: la primera fila del
// selector y los de la barra rápida de un mensaje. Gemelo de lib/emojiRecientes.ts con los
// mismos casos (testdata/compartido.json).

// ClaveRecientes es donde se guardan en el almacén por persona.
const ClaveRecientes = "sytue-rooms-emoji-recientes"

// TopeRecientes son dos filas del selector.
const TopeRecientes = 16

// ReaccionesRapidas son los de la barra de un mensaje mientras no hay cuatro usados
// (`RAPIDAS`).
var ReaccionesRapidas = []string{"👍", "❤️", "😄", "🎉"}

// AnadirReciente lo pone el primero, sin repetirlo. Los de la organización (`:nombre:`) no
// entran: son una imagen que puede dejar de existir.
func AnadirReciente(lista []string, emoji string) []string {
	if emoji == "" || strings.HasPrefix(emoji, ":") {
		return slices.Clone(lista)
	}
	out := append([]string{emoji}, slices.DeleteFunc(slices.Clone(lista), func(e string) bool { return e == emoji })...)
	return out[:min(len(out), TopeRecientes)]
}

// Rapidas son los cuatro de la barra: los últimos usados y, si faltan, los de siempre.
func Rapidas(recientes []string) []string {
	var out []string
	for _, e := range slices.Concat(recientes, ReaccionesRapidas) {
		if len(out) < len(ReaccionesRapidas) && !slices.Contains(out, e) {
			out = append(out, e)
		}
	}
	return out
}

// anotarEmoji apunta un emoji usado y lo guarda.
func (sa *Sala) anotarEmoji(emoji string) {
	sa.extras.Recientes = AnadirReciente(sa.extras.Recientes, emoji)
	sa.ponerJSON(ClaveRecientes, sa.extras.Recientes)
}

// ponerJSON y leerJSON guardan y leen del almacén de la persona. Sin almacén, lo puesto
// vive lo que dure la ventana; lo que no se entiende se da por no guardado.
func (sa *Sala) ponerJSON(clave string, v any) {
	if sa.Almacen == nil {
		return
	}
	if datos, err := json.Marshal(v); err == nil {
		sa.Almacen.Poner(clave, string(datos))
	}
}

func (sa *Sala) leerJSON(clave string, v any) {
	if sa.Almacen != nil {
		_ = json.Unmarshal([]byte(sa.Almacen.Leer(clave)), v)
	}
}
