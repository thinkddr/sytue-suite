// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"time"
)

// DeviceSignature es el recuadro visible de una firma que se hace en el
// dispositivo: el CMS y el anexo los monta el navegador (`pades.ts`), y aquí se
// dibuja con la misma letra incrustada que en el servicio.
type DeviceSignature struct {
	Name    string         `json:"nombre"`
	Date    time.Time      `json:"fecha"`
	Rect    [4]float64     `json:"rect"`
	Strokes [][][2]float64 `json:"trazos"`
	// Rotation es el /Rotate de la página, en cuartos de vuelta.
	Rotation int `json:"giro"`
	// First es el número del primer objeto, la apariencia; los demás le siguen.
	First int `json:"primero"`
}

// maxDeviceStrokePoints acota la rúbrica: una de verdad tiene unos cientos.
const maxDeviceStrokePoints = 100_000

// Objects devuelve los objetos PDF del dibujo, numerados de corrido desde First.
func (s DeviceSignature) Objects() ([][]byte, error) {
	ancho, alto := s.Rect[2]-s.Rect[0], s.Rect[3]-s.Rect[1]
	if s.First < 1 || s.First > math.MaxInt32 || !(ancho > 1 && ancho < 1e5 && alto > 1 && alto < 1e5) {
		return nil, fmt.Errorf("pdf: el recuadro de la firma no es válido")
	}
	puntos := 0
	for _, t := range s.Strokes {
		puntos += len(t)
	}
	if puntos > maxDeviceStrokePoints {
		return nil, fmt.Errorf("pdf: la rúbrica tiene demasiados puntos")
	}
	nuevos := map[int]objetoSalida{}
	siguiente := s.First + 1
	reservar := func() int { n := siguiente; siguiente++; return n }
	opts := OpcionesFirma{Nombre: s.Name, Fecha: s.Date, Rect: s.Rect, Trazos: s.Strokes}
	nuevos[s.First] = aparienciaDerecha(opts, s.Rotation, escritorEnAnexo{nuevos, reservar})
	out := make([][]byte, siguiente-s.First)
	for i := range out {
		out[i] = serializarSinCifrar(nuevos[s.First+i])
	}
	return out, nil
}
