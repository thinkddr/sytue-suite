// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"context"
	"image"
)

// # Los lienzos de las capas
//
// Un grupo, o una capa con efectos, se pinta en un lienzo de lo que ocupa, y uno dentro de
// otro los tiene vivos a la vez: en una foto de 40 Mpx son 160 MB cada uno, y caben ocho. En
// un ordenador es memoria de más; en el servicio, que tiene 512 MB, una caída. Allí los que
// no caben van a un fichero temporal ya borrado, que el sistema trae y se lleva a trozos.
//
// Solo donde se pide ([ConLienzosEnDisco]): el editor de fotos cifradas pinta con este mismo
// código, y lo suyo no se escribe en ningún disco.

type claveDisco struct{}

// ConLienzosEnDisco deja en memoria `enMemoria` bytes de lienzos como mucho, por receta, y
// los demás, en ficheros temporales.
func ConLienzosEnDisco(ctx context.Context, enMemoria int) context.Context {
	return context.WithValue(ctx, claveDisco{}, enMemoria)
}

// almacen reparte los lienzos de una receta.
type almacen struct {
	tope  int // cuánto cabe en memoria; con menos de cero, todo
	vivos int
}

func almacenDe(ctx context.Context) *almacen {
	if tope, ok := ctx.Value(claveDisco{}).(int); ok {
		return &almacen{tope: tope}
	}
	return enMemoria()
}

func enMemoria() *almacen { return &almacen{tope: -1} }

// nuevo es un lienzo vacío, y cómo soltarlo: después no se puede volver a mirar.
func (a *almacen) nuevo(r image.Rectangle) (m *image.NRGBA, soltar func()) {
	n := 4 * r.Dx() * r.Dy()
	if a.tope >= 0 && a.vivos+n > a.tope {
		if pix, cerrar, err := enFichero(n); err == nil {
			return &image.NRGBA{Pix: pix, Stride: 4 * r.Dx(), Rect: r}, cerrar
		}
	}
	a.vivos += n
	return image.NewNRGBA(r), func() { a.vivos -= n }
}

// copia es una copia de un rectángulo de la imagen, en sus mismas coordenadas.
func (a *almacen) copia(img *image.NRGBA, caja image.Rectangle) (m *image.NRGBA, soltar func()) {
	m, soltar = a.nuevo(caja)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		copy(m.Pix[m.PixOffset(caja.Min.X, y):][:4*caja.Dx()], img.Pix[img.PixOffset(caja.Min.X, y):])
	}
	return m, soltar
}
