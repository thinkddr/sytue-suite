// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build android || ios || js || wasm

package portapapeles

import "context"

// CopiaImagenes: en el teléfono y en el navegador no (ver el paquete).
const CopiaImagenes = false

// ImagenPNG no tiene imagen en el teléfono ni en el navegador (ver el paquete).
func ImagenPNG(context.Context) ([]byte, error) { return nil, ErrSinImagen }

// PonerImagenPNG no puede en el teléfono ni en el navegador (ver el paquete).
func PonerImagenPNG(context.Context, []byte) error { return ErrNoSePuede }
