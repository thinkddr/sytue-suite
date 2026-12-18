// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build android || ios || js || wasm

package portapapeles

import "context"

// ImagenPNG no tiene imagen en el teléfono ni en el navegador (ver el paquete).
func ImagenPNG(context.Context) ([]byte, error) { return nil, ErrSinImagen }
