// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package portapapeles lleva del portapapeles del sistema, y a él, lo que el de Fyne no
// sabe: una imagen, ficheros y texto con formato. `fyne.Clipboard` solo lleva texto, así
// que una captura pegada en una nota no llegaba a ninguna parte, y «Copiar la imagen» de
// Photos no tenía dónde dejarla; la web hace las dos cosas.
//
// En escritorio (Linux con X11 o Wayland, macOS y Windows) lo hace golang.design/x/
// clipboard, sin cgo. En el teléfono no hay: esa biblioteca solo lleva texto allí, y su
// paquete de Android se ata a golang.org/x/mobile/app, que choca con la app de Fyne.
package portapapeles

import (
	"errors"

	"fyne.io/fyne/v2"
)

// ErrSinImagen es que no hay una imagen que pegar: el portapapeles lleva otra cosa, no
// se alcanza (un Linux sin pantalla) o la plataforma no lo permite (el teléfono).
var ErrSinImagen = errors.New("portapapeles: no hay imagen")

// ErrSinPDF es que el portapapeles no lleva un PDF ni un fichero `.pdf` copiado.
var ErrSinPDF = errors.New("portapapeles: no hay PDF")

// ErrPDFGrande es que el PDF copiado supera el tamaño admitido.
var ErrPDFGrande = errors.New("portapapeles: el PDF es demasiado grande")

// ErrNoSePuede es que aquí no se puede dejar lo que se pide: una imagen, ficheros, HTML.
var ErrNoSePuede = errors.New("portapapeles: aquí no se copia eso")

// CopiarConFormato deja en el portapapeles un fragmento de HTML y, al lado, el mismo texto
// llano: el programa donde se pega coge el que entienda. Donde el HTML no se puede copiar
// —el teléfono, un Linux sin pantalla, un fragmento enorme— queda el texto, que es lo que
// había antes. Sin HTML, también.
//
// El HTML lo compone quien llama, con lo suyo ya escapado: aquí no se sanea. Se llama en el
// hilo de la interfaz, como `fyne.Clipboard`.
func CopiarConFormato(html, texto string) error {
	if html != "" && copiarHTML(html, texto) == nil {
		return nil
	}
	a := fyne.CurrentApp()
	if a == nil {
		return ErrNoSePuede
	}
	a.Clipboard().SetContent(texto)
	return nil
}
