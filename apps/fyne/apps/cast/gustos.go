// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"encoding/json"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/video"
)

// Gustos es cómo le gusta a cada persona el reproductor en este dispositivo, de un vídeo
// al siguiente: la pareja de lib/gustos.ts, con el mismo formato y los mismos casos
// (testdata/gustos.json).
type Gustos struct {
	Velocidad float64 `json:"velocidad"`
	// Volumen, de 0 a 1.
	Volumen  float64 `json:"volumen"`
	Silencio bool    `json:"silencio"`
	// Calidad es la altura elegida (720…); 0, «Automática».
	Calidad int `json:"calidad"`
}

// GustosDeFabrica son los de quien no ha tocado nada.
func GustosDeFabrica() Gustos { return Gustos{Velocidad: 1, Volumen: 1} }

// ValidarGustos lee lo guardado campo a campo: lo que no vale cae al de fábrica sin
// perder lo demás.
func ValidarGustos(crudo string) Gustos {
	g := GustosDeFabrica()
	var campos struct {
		Velocidad, Volumen, Calidad *float64
		Silencio                    bool
	}
	if json.Unmarshal([]byte(crudo), &campos) != nil {
		return g
	}
	if v := campos.Velocidad; v != nil && slices.Contains(video.Velocidades, *v) {
		g.Velocidad = *v
	}
	if v := campos.Volumen; v != nil && *v >= 0 && *v <= 1 {
		g.Volumen = *v
	}
	if q := campos.Calidad; q != nil && *q > 0 && *q <= 4320 && *q == math.Trunc(*q) {
		g.Calidad = int(*q)
	}
	g.Silencio = campos.Silencio
	return g
}

// CalidadPara es la calidad que toca de las que tiene ESTE vídeo: la elegida o, si no la
// tiene, la más alta por debajo; si todas pasan de ella, la más baja. 0, «Automática».
func CalidadPara(gusto int, alturas []int) int {
	if gusto == 0 || len(alturas) == 0 {
		return 0
	}
	mejor := 0
	for _, q := range alturas {
		if q <= gusto {
			mejor = max(mejor, q)
		}
	}
	if mejor == 0 {
		return slices.Min(alturas)
	}
	return mejor
}

// gustos son los de quien está dentro.
func (a *App) gustos() Gustos { return ValidarGustos(a.leerDe(claveGustos)) }

// anotarGusto cambia uno sin tocar los demás.
func (a *App) anotarGusto(cambio func(*Gustos)) {
	g := a.gustos()
	cambio(&g)
	a.guardarEn(claveGustos, g)
}
