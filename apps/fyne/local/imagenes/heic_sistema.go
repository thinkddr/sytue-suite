// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android

package imagenes

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/ajpeg"
)

func sistemaConvierte() bool { return ajpeg.Disponible() }

func convertirSistema(ctx context.Context, ruta string) (string, func(), error) {
	return ajpeg.Convertir(ctx, ruta)
}
