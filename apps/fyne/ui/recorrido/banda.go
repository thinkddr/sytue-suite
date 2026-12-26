// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"fmt"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// PieDeTelefono es lo que ocupa la barra de inicio de un iPhone sin botón, en puntos.
const PieDeTelefono float32 = 34

// pintor es el fondo opaco que queda encima de los demás en un punto, y la pieza de la
// app que lo pinta.
type pintor struct {
	color color.NRGBA
	pieza string
}

// Banda busca la tira de otro color entre el borde de abajo de la app y el de la
// pantalla: los `pie` píxeles de la barra de inicio del iPhone, que el driver deja fuera
// del contenido. Quien llega hasta abajo prolonga su fondo (ui.FondoHastaElPie); si no, se
// ve el de la ventana. Devuelve un fallo por cada columna que no casa, con quien pinta
// justo encima.
//
// Con una capa abierta no mira nada: la hoja lleva su propio faldón.
func Banda(c fyne.Canvas, pie float32) (fallos []string) {
	if c.Overlays().Top() != nil {
		return nil
	}
	tam := c.Size()
	vistos := map[string]bool{}
	for _, x := range []float32{tam.Width * 0.03, tam.Width / 2, tam.Width * 0.97} {
		sobre := pintorEn(c.Content(), fyne.NewPos(x, tam.Height-1))
		bajo := pintorEn(c.Content(), fyne.NewPos(x, tam.Height+pie/2))
		if sobre.color == bajo.color {
			continue
		}
		f := fmt.Sprintf("%s pinta %02x%02x%02x abajo y sigue %02x%02x%02x", sobre.pieza,
			sobre.color.R, sobre.color.G, sobre.color.B, bajo.color.R, bajo.color.G, bajo.color.B)
		if !vistos[f] {
			vistos[f] = true
			fallos = append(fallos, f)
		}
	}
	return fallos
}

// pintorEn es el último rectángulo opaco que se pinta en `p`. De lo que hay dentro de un
// desplazamiento solo cuenta lo que va de lado a lado de la página: es su fondo, y una
// tarjeta o una tabla que asoman abajo solo están de paso.
func pintorEn(raiz fyne.CanvasObject, p fyne.Position) (ultimo pintor) {
	var ir func(o fyne.CanvasObject, base fyne.Position, pieza string, corte caja, minimo float32)
	ir = func(o fyne.CanvasObject, base fyne.Position, pieza string, corte caja, minimo float32) {
		if o == nil || !o.Visible() {
			return
		}
		pos, t := base.Add(o.Position()), o.Size()
		ve := caja{pos.X, pos.Y, pos.X + t.Width, pos.Y + t.Height}.y(corte)
		if r, es := o.(*canvas.Rectangle); es {
			tinta := nrgba(r.FillColor)
			if tinta.A == 255 && ve.x1-ve.x0 >= minimo && p.X >= ve.x0 && p.X < ve.x1 && p.Y >= ve.y0 && p.Y < ve.y1 {
				ultimo = pintor{tinta, pieza}
			}
			return
		}
		_, desliza := o.(*container.Scroll)
		_, tira := o.(interface{ AnchoContenido() float32 }) // ui.TiraDeslizable y ui.DesplazaLado
		if desliza || tira {
			corte, minimo = ve, max(minimo, ve.x1-ve.x0-2)
		}
		if _, es := o.(fyne.Widget); es {
			pieza = fmt.Sprintf("%T", o)
		}
		for _, h := range hijos(o) {
			ir(h, pos, pieza, corte, minimo)
		}
	}
	todo := float32(math.MaxFloat32)
	ir(raiz, fyne.Position{}, "la ventana", caja{-todo, -todo, todo, todo}, 0)
	return ultimo
}
