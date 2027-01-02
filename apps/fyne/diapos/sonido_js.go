// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build js

package diapos

import (
	"errors"
	"image"
)

var errSinSonido = errors.New("diapos: sin sonido en js")

// abrirSonido no existe en `js`, que solo se compila para comprobar tipos (`make fyne-cmd-check`).
func abrirSonido(string, func()) (Sonido, error) { return nil, errSinSonido }

// abrirMedio tampoco.
func abrirMedio(string, func(), func(image.Image)) (Sonido, error) { return nil, errSinSonido }
