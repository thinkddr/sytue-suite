// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build js

package video

import (
	"errors"
	"image"
	"io"
	"time"
)

// FotogramasGrabados es el de grabar.go.
const FotogramasGrabados = 15

// Grabacion en `js` existe por lo mismo que Reproductor: que Cast compile sin CGO. Grabar
// siempre falla, así que lo demás no llega a llamarse.
type Grabacion struct{}

// Grabar en `js` no tiene con qué codificar.
func Grabar(io.WriteSeeker, int, int, bool) (*Grabacion, error) {
	return nil, errors.New("video: sin grabadora en js")
}

func (g *Grabacion) Escrito() int64                           { return 0 }
func (g *Grabacion) Imagen(*image.YCbCr, time.Duration) error { return nil }
func (g *Grabacion) Sonido([]int16, time.Duration) error      { return nil }
func (g *Grabacion) Cerrar() error                            { return nil }
