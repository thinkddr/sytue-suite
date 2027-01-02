// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js && !edicionlocal

package llamada

import (
	"image"

	"github.com/thesyncim/govpx"

	"git.sytue.eu/sytue/one/apps/fyne/llamada/comun"
)

// ImagenI420 es la de `comun`: la usa también el reproductor de vídeo.
func ImagenI420(f govpx.Image) *image.YCbCr { return comun.ImagenI420(f) }
