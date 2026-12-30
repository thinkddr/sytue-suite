// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package imagenes

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/carrete"
)

func sistemaConvierte() bool { return carrete.Disponible() }

func convertirSistema(ctx context.Context, ruta string) (string, func(), error) {
	return carrete.Convertir(ctx, ruta)
}
