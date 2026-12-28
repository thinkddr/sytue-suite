// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import "fyne.io/fyne/v2"

// Envuelta es `flex flex-wrap gap-N` en un ancho dado: los hijos a su medida, uno tras otro,
// bajando de línea cuando no caben. Centrada es `items-center`.
type Envuelta struct {
	Hueco, Ancho float32
	Centrada     bool
}

func (e Envuelta) lineas(objs []fyne.CanvasObject, ancho float32) (pos []fyne.Position, alto float32) {
	x, y, altoLinea, primero := float32(0), float32(0), float32(0), 0
	cerrar := func(hasta int) {
		for i := primero; e.Centrada && i < hasta; i++ {
			pos[i].Y += (altoLinea - objs[i].MinSize().Height) / 2
		}
		primero = hasta
	}
	for i, o := range objs {
		m := o.MinSize()
		if x > 0 && x+m.Width > ancho {
			cerrar(i)
			x, y = 0, y+altoLinea+e.Hueco
			altoLinea = 0
		}
		pos = append(pos, fyne.NewPos(x, y))
		x += m.Width + e.Hueco
		altoLinea = max(altoLinea, m.Height)
	}
	cerrar(len(objs))
	return pos, y + altoLinea
}

func (e Envuelta) MinSize(objs []fyne.CanvasObject) fyne.Size {
	_, alto := e.lineas(objs, e.Ancho)
	return fyne.NewSize(e.Ancho, alto)
}

func (e Envuelta) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	pos, _ := e.lineas(objs, t.Width)
	for i, o := range objs {
		o.Move(pos[i])
		o.Resize(o.MinSize())
	}
}
