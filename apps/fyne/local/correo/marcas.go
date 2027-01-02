// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2027 Daniel Delgado Ramos

package correo

import (
	"embed"
	"image"
	"image/png"
)

// Marcas locales para mostrar los proveedores sin hacer solicitudes de red.
// El origen de los iconos consta en marcas/ORIGEN.txt.
//
//go:embed marcas/*.png
var marcas embed.FS

func logoProveedor(proveedor string) image.Image {
	f, err := marcas.Open("marcas/" + proveedor + ".png")
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _ := png.Decode(f)
	return img
}
