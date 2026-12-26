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

// CopiaImagenes dice si este sistema deja poner una imagen en el portapapeles.
const CopiaImagenes = true

var (
	iniciar   sync.Once
	errInicio error
)

func preparado() error {
	iniciar.Do(func() { errInicio = clipboard.Init() })
	return errInicio
}

// ImagenPNG es la imagen del portapapeles en PNG (la biblioteca convierte la TIFF de
// macOS y el DIB de Windows), o ErrSinImagen.
func ImagenPNG(ctx context.Context) ([]byte, error) {
	if err := preparado(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSinImagen, err)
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

// PonerImagenPNG deja una imagen en el portapapeles. Va en PNG, el único formato que
// todas las aplicaciones aceptan pegar.
func PonerImagenPNG(ctx context.Context, png []byte) error {
	if err := preparado(); err != nil {
		return fmt.Errorf("%w: %w", ErrNoSePuede, err)
	}
	if _, err := clipboard.Write(ctx, clipboard.FmtImage, png); err != nil {
		return fmt.Errorf("%w: %w", ErrNoSePuede, err)
	}
	return nil
}
