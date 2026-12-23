// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package portapapeles lleva del portapapeles del sistema, y a él, lo que el de Fyne no
// sabe: una imagen. `fyne.Clipboard` solo lleva texto, así que una captura pegada en una
// nota no llegaba a ninguna parte, y «Copiar la imagen» de Photos no tenía dónde dejarla;
// la web hace las dos cosas.
//
// En escritorio (Linux con X11 o Wayland, macOS y Windows) lo hace golang.design/x/
// clipboard, sin cgo. En el teléfono no hay: esa biblioteca solo lleva texto allí, y su
// paquete de Android se ata a golang.org/x/mobile/app, que choca con la app de Fyne.
package portapapeles

import "errors"

// ErrSinImagen es que no hay una imagen que pegar: el portapapeles lleva otra cosa, no
// se alcanza (un Linux sin pantalla) o la plataforma no lo permite (el teléfono).
var ErrSinImagen = errors.New("portapapeles: no hay imagen")

// ErrNoSePuede es que aquí no se puede dejar una imagen.
var ErrNoSePuede = errors.New("portapapeles: aquí no se copian imágenes")
