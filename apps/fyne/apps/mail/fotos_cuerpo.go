// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// Las fotos de un correo de solo texto (`ImagenesDelCuerpo` de MessageReader.tsx): iPhone Mail
// manda las suyas como partes en línea, sin HTML que las cite, y van debajo del texto. Son
// partes del propio mensaje, ya bajadas: no hay nada que bloquear.

// aireFotos es el `mt-3` del bloque y el `gap-3` entre fotos.
var aireFotos = tema.Espacio(3)

// srcDeParte es el `src` con el que se le pide a Lector.Imagen la parte i del mensaje, tenga
// o no Content-ID.
func srcDeParte(i int) string { return prefijoParte + strconv.Itoa(i) }

const prefijoParte = "parte:"

// esFotoEnLinea es la condición de `imagenesEnLinea` (cid.ts): solo los tipos ráster que
// el lector sabe pintar en línea (SVG, HEIC o TIFF se quedan en la lista de adjuntos).
func esFotoEnLinea(a eml.Adjunto) bool {
	if !a.Inline {
		return false
	}
	tipo, _ := eml.ParseContentType(a.Tipo)
	switch tipo {
	case "image/jpeg", "image/jpg", "image/pjpeg", "image/png", "image/x-png",
		"image/gif", "image/webp", "image/avif", "image/bmp",
		"image/x-icon", "image/vnd.microsoft.icon":
		return true
	}
	return false
}

// fotos son las imágenes que van bajo el texto; las que no se puedan leer quedan, como
// siempre, en la lista de adjuntos.
func (t *TarjetaMensaje) fotos() []image.Image {
	if !t.Expandida || t.L == nil || t.L.Imagen == nil {
		return nil
	}
	c, ya := t.L.cuerpoDe(t.Mensaje.ID)
	if !ya || c.HTML != "" || c.Texto == "" {
		return nil
	}
	var out []image.Image
	for i, a := range c.Adjuntos {
		if !esFotoEnLinea(a) {
			continue
		}
		if im := t.L.Imagen(t.Mensaje, srcDeParte(i), false); im != nil && !im.Bounds().Empty() {
			out = append(out, im)
		}
	}
	return out
}

// medidaFoto es `h-auto max-w-full border`: la suya, o encogida al ancho que hay.
func medidaFoto(im image.Image, util float32) fyne.Size {
	b := im.Bounds()
	ancho, alto := float32(b.Dx()), float32(b.Dy())
	cabe := max(min(ancho, util-2*tema.Borde), 1)
	return fyne.NewSize(cabe+2*tema.Borde, alto*cabe/ancho+2*tema.Borde)
}

func altoFotos(fotos []image.Image, util float32) float32 {
	var alto float32
	for _, im := range fotos {
		alto += aireFotos + medidaFoto(im, util).Height
	}
	return alto
}

// fotoPintada es una foto con su filete.
type fotoPintada struct {
	im    *canvas.Image
	marco *canvas.Rectangle
}

// pintarFotos rehace las fotos si han cambiado y dice si lo han hecho.
func (r *tarjetaRenderer) pintarFotos(v tema.Variante) bool {
	fotos, borde := r.t.fotos(), tema.Color("border-subtle", v)
	cambia := len(fotos) != len(r.fotos)
	for i := 0; !cambia && i < len(fotos); i++ {
		cambia = r.fotos[i].im.Image != fotos[i]
	}
	if cambia {
		r.fotos = nil
		for _, im := range fotos {
			r.fotos = append(r.fotos, fotoPintada{
				im:    &canvas.Image{Image: im, FillMode: canvas.ImageFillContain, ScaleMode: canvas.ImageScaleSmooth, CornerRadius: tema.RadioMD},
				marco: &canvas.Rectangle{StrokeWidth: tema.Borde, CornerRadius: tema.RadioMD},
			})
		}
	}
	for _, f := range r.fotos {
		f.marco.StrokeColor = borde
	}
	return cambia
}

func (r *tarjetaRenderer) colocarFotos(x, y, util float32) float32 {
	for _, f := range r.fotos {
		m := medidaFoto(f.im.Image, util)
		y += aireFotos
		f.marco.Move(fyne.NewPos(x, y))
		f.marco.Resize(m)
		f.im.Move(fyne.NewPos(x+tema.Borde, y+tema.Borde))
		f.im.Resize(m.SubtractWidthHeight(2*tema.Borde, 2*tema.Borde))
		y += m.Height
	}
	return y
}
