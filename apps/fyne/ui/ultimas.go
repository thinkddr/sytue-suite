// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import "image"

// Ultimas guarda por id las últimas imágenes que han llegado. Una miniatura de 512 px ocupa 300 KB
// descodificada, y un mapa sin tope se las quedaba todas mientras la app estuviera abierta: una
// carpeta de dos mil fotos recorrida entera eran 600 MB. El cero sirve.
//
// Los topes son de sobra para lo que se ve a la vez: con menos, dos de las que se ven se echarían la
// una a la otra y se pedirían sin fin.
type Ultimas struct {
	imagenes map[string]image.Image
	orden    []string
}

func topeUltimas() int {
	if EsTactil() {
		return 128
	}
	return 512
}

// Dar es la de ese id; una que se puso a nil está, y es nil.
func (u *Ultimas) Dar(id string) (image.Image, bool) {
	img, ok := u.imagenes[id]
	return img, ok
}

// Poner la guarda, y suelta la más vieja si ya no caben.
func (u *Ultimas) Poner(id string, img image.Image) {
	if u.imagenes == nil {
		u.imagenes = map[string]image.Image{}
	}
	if _, ya := u.imagenes[id]; !ya {
		u.orden = append(u.orden, id)
	}
	u.imagenes[id] = img
	for len(u.orden) > topeUltimas() {
		delete(u.imagenes, u.orden[0])
		u.orden = u.orden[1:]
	}
}

// Vaciar las suelta todas.
func (u *Ultimas) Vaciar() { *u = Ultimas{} }
