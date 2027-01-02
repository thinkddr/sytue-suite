// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package office

import (
	_ "embed"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Las portadas prediseñadas de Docus («Insertar → Portada»), las mismas en la web y en la nativa: la
// fuente es `portadas.json`, y `scripts/sync-office-catalog.sh` publica la copia de build de la web. Lo que
// se hace con ellas está contado en `canvas/portada.ts`.

//go:embed portadas.json
var datosPortadas []byte

// Portada es un diseño.
type Portada struct {
	ID       string `json:"id"`
	LabelKey string `json:"labelKey"`
	// Dibujo es su miniatura, en una hoja de 52×68.
	Dibujo []TrazoDePortada `json:"dibujo"`
	HTML   string           `json:"html"`
}

// TrazoDePortada es un rectángulo de la miniatura; el Tono es «a» (el acento), «t» (texto) o «b» (texto
// sobre el acento).
type TrazoDePortada struct {
	X, Y, Ancho, Alto float32
	Tono              string
}

// UnmarshalJSON lee `[x, y, ancho, alto, tono]`.
func (t *TrazoDePortada) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &[]any{&t.X, &t.Y, &t.Ancho, &t.Alto, &t.Tono})
}

// Portadas son los diseños, en su orden.
var Portadas = sync.OnceValue(func() []Portada {
	var ps []Portada
	if err := json.Unmarshal(datosPortadas, &ps); err != nil {
		panic("office: portadas.json: " + err.Error()) // va dentro del binario
	}
	return ps
})

// TextosDePortada son los huecos que se escriben en una.
var TextosDePortada = [5]string{"titulo", "subtitulo", "autor", "fecha", "organizacion"}

// textoDePortada es lo que ocupa el texto de una con el título en dos renglones, en px: los huecos
// (`{y:30}`) son partes de lo que queda, y así cabe también en una hoja apaisada.
const textoDePortada = 300

// Escribir es el HTML de la portada en una hoja con ese alto para el texto, en px, y sus huecos ya escapados.
func (p Portada) Escribir(huecos map[string]string, alto float64) string {
	var b strings.Builder
	resto := p.HTML
	for {
		antes, sigue, hay := strings.Cut(resto, "{")
		b.WriteString(antes)
		if !hay {
			return b.String()
		}
		hueco, detras, _ := strings.Cut(sigue, "}")
		if y, ok := strings.CutPrefix(hueco, "y:"); ok {
			n, _ := strconv.ParseFloat(y, 64)
			b.WriteString(strconv.Itoa(int(math.Floor(n*max(alto-textoDePortada, 0)/100 + 0.5))))
		} else {
			b.WriteString(huecos[hueco])
		}
		resto = detras
	}
}
