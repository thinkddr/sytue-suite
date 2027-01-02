// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package comun es lo que la videollamada (`llamada`) comparte con quien solo suena o
// pinta: la tarjeta de sonido (`llamada/altavoz`) y el reproductor (`video`).
//
// Va aparte porque `llamada` enlaza el SDK de LiveKit y pion, y una app que no llama
// —Diapos, que reproduce la narración de una presentación— no tiene por qué llevarlos.
package comun

// Muestreo y tramo del sonido: 48 kHz mono en tramos de 20 ms, lo que WebRTC usa con Opus.
const (
	Muestreo = 48000
	Tramo    = Muestreo / 50 // 960 muestras = 20 ms
)

// Dispositivo es la tarjeta de sonido. Abrir arranca a la vez la captura y la
// reproducción: `capturado` recibe cada tramo del micrófono y `reproducir` rellena cada
// tramo del altavoz. Los dos se llaman desde la rutina de audio y no deben bloquear.
type Dispositivo interface {
	Abrir(capturado, reproducir func(pcm []int16)) (cerrar func(), err error)
}
