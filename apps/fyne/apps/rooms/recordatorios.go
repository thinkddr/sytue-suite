// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"slices"
	"time"
)

// «Recordarme este mensaje»: un aviso en este dispositivo a la hora elegida.
//
// Se guarda solo DÓNDE está el mensaje y cuándo avisar, nunca lo que dice: el aviso lleva
// hasta él y es el historial, ya descifrado, quien lo enseña. El servicio no se entera, y
// por eso solo avisa con Rooms abierta: lo que venció cerrada sale al volver a abrirla.
// Gemelo de lib/recordatorios.ts con los mismos casos (testdata/compartido.json).

// ClaveRecordatorios es donde se guardan en el almacén por persona.
const ClaveRecordatorios = "sytue-rooms-recordatorios"

// Recordatorio es el canal, el mensaje y el instante (epoch ms).
type Recordatorio struct {
	Canal   string `json:"canal"`
	Mensaje string `json:"mensaje"`
	Cuando  int64  `json:"cuando"`
}

// SinRecordatorio es la lista sin el de ese mensaje.
func SinRecordatorio(lista []Recordatorio, mensaje string) []Recordatorio {
	return slices.DeleteFunc(slices.Clone(lista), func(r Recordatorio) bool { return r.Mensaje == mensaje })
}

// ConRecordatorio guarda uno por mensaje y por orden de hora: pedirlo otra vez lo cambia
// de hora.
func ConRecordatorio(lista []Recordatorio, nuevo Recordatorio) []Recordatorio {
	out := append(SinRecordatorio(lista, nuevo.Mensaje), nuevo)
	slices.SortStableFunc(out, func(a, b Recordatorio) int { return int(min(max(a.Cuando-b.Cuando, -1), 1)) })
	return out
}

// RepartirRecordatorios separa los que ya toca avisar de los que siguen esperando.
func RepartirRecordatorios(lista []Recordatorio, ahora int64) (vencidos, quedan []Recordatorio) {
	for _, r := range lista {
		if r.Cuando <= ahora {
			vencidos = append(vencidos, r)
		} else {
			quedan = append(quedan, r)
		}
	}
	return vencidos, quedan
}

// CadaRecordatorio es cada cuánto se mira si alguno ha vencido. Una mirada y no un
// temporizador por aviso: con el equipo dormido, uno largo se retrasa.
const CadaRecordatorio = 5 * time.Second
