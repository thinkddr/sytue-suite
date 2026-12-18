// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !ios && !js && !wasm

package portapapeles

import (
	"context"
	"fmt"
	"sync"

	"golang.design/x/clipboard"
)

var (
	iniciar   sync.Once
	errInicio error
)

// ImagenPNG es la imagen del portapapeles en PNG (la biblioteca convierte la TIFF de
// macOS y el DIB de Windows), o ErrSinImagen.
func ImagenPNG(ctx context.Context) ([]byte, error) {
	iniciar.Do(func() { errInicio = clipboard.Init() })
	if errInicio != nil {
		return nil, fmt.Errorf("%w: %w", ErrSinImagen, errInicio)
	}
	b, err := clipboard.Read(ctx, clipboard.FmtImage)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSinImagen, err)
	}
	if len(b) == 0 {
		return nil, ErrSinImagen
	}
	return b, nil
}
