// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"fmt"
	"strings"
	"time"
)

// Dentro de una llamada: las teclas, el reloj y el aviso de «estás silenciado». Gemelo de
// lib/enLlamada.ts con los mismos casos (testdata/compartido.json).

// Los ajustes de la llamada en el almacén por persona.
const (
	ClaveAvisoSilenciado = "sytue-rooms-aviso-silenciado"
	ClavePulsarHablar    = "sytue-rooms-pulsar-para-hablar"
)

// AccionDeLlamada es lo que hace una tecla suelta en la llamada.
type AccionDeLlamada string

// Las tres, y ninguna.
const (
	AccionNinguna AccionDeLlamada = ""
	AccionMicro   AccionDeLlamada = "micro"
	AccionCamara  AccionDeLlamada = "camara"
	AccionMano    AccionDeLlamada = "mano"
)

// AccionDeTecla es M, V y H a secas.
func AccionDeTecla(tecla string) AccionDeLlamada {
	switch strings.ToLower(tecla) {
	case "m":
		return AccionMicro
	case "v":
		return AccionCamara
	case "h":
		return AccionMano
	}
	return AccionNinguna
}

// RelojDeLlamada es `4:05`, `1:02:09`: lo que lleva la llamada.
func RelojDeLlamada(d time.Duration) string {
	s := int(max(d, 0) / time.Second)
	if h := s / 3600; h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, s%3600/60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

const (
	// nivelVoz es el nivel (0-1) desde el que se da por hecho que alguien habla y no que
	// teclea lejos.
	nivelVoz = 0.12
	// Lo que hay que hablar para avisar, lo que puede durar una pausa sin empezar de
	// nuevo, lo que se enseña el aviso y cada cuánto se repite.
	hablandoAviso  = 400 * time.Millisecond
	pausaAviso     = 300 * time.Millisecond
	visibleAviso   = 5 * time.Second
	repeticionCada = 30 * time.Second
)

// Silenciado recuerda el aviso entre dos medidas del micrófono.
type Silenciado struct{ desde, ultimaVoz, avisado time.Time }

// Medir es una medida más: dice si el aviso está a la vista.
func (s *Silenciado) Medir(nivel float64, ahora time.Time) bool {
	switch {
	case nivel >= nivelVoz:
		if s.desde.IsZero() {
			s.desde = ahora
		}
		s.ultimaVoz = ahora
	case ahora.Sub(s.ultimaVoz) > pausaAviso:
		s.desde = time.Time{}
	}
	if !s.desde.IsZero() && ahora.Sub(s.desde) >= hablandoAviso &&
		(s.avisado.IsZero() || ahora.Sub(s.avisado) >= repeticionCada) {
		s.avisado = ahora
	}
	return !s.avisado.IsZero() && ahora.Sub(s.avisado) < visibleAviso
}
