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
	sigue bool // es contenido que se desplaza y continúa más abajo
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

// margenCostura es cuánto hacia dentro se busca el color de la franja: más que una barra de
// desplazamiento, el foco de un botón o la marca de una fila, que se quedan en su sitio.
const margenCostura float32 = 16

// puntosCostura son los puntos, uno cada 8, que tienen que fallar igual en un lado: la
// sombra de un botón flotante cae sobre la franja, y ahí cada uno es de un color. Abajo hace
// falta un quinto del ancho: la pestaña de una hoja acaba donde acaba.
const puntosCostura = 5

// Costuras mira lo que el sistema se queda a los lados y abajo: la cámara de un iPhone
// tumbado o de un iPhone Duo y la barra de inicio. Lo que llega al borde de lo útil sigue
// hasta el de la pantalla (ui.sangrar y ui.FondoHastaElPie), así que el color de la franja
// tiene que estar también justo al lado, por dentro.
//
// Falla lo que no casa ni en lo pintado ni en el fondo de la pieza (pintorEn): lo primero
// descarta un botón o un tinte translúcido que cae justo en el punto; lo segundo, una foto
// o una tarjeta a medio desplazar.
func Costuras(c fyne.Canvas) (fallos []string) {
	pos, util := c.InteractiveArea()
	x0, x1, y1, tam := pos.X, pos.X+util.Width, pos.Y+util.Height, c.Size()
	if c.Overlays().Top() != nil || (x0 <= 0 && x1 >= tam.Width && y1 >= tam.Height) {
		return nil
	}
	img := c.Capture()
	escala := float32(img.Bounds().Dx()) / tam.Width
	en := func(p fyne.Position) color.NRGBA { return nrgba(img.At(int(p.X*escala), int(p.Y*escala))) }
	vistos := map[string]int{}
	mirar := func(lado string, minimo int, borde, fuera, dentro fyne.Position) {
		franja := en(fuera)
		for d := float32(1); d < margenCostura; d++ {
			if casi(en(borde.AddXY(dentro.X*d, dentro.Y*d)), franja) {
				return
			}
		}
		aqui := borde.AddXY(dentro.X*margenCostura/2, dentro.Y*margenCostura/2)
		fondo := pintorEn(c.Content(), aqui)
		if casi(fondo.color, franja) || (fondo.sigue && dentro.Y != 0) {
			return
		}
		f := fmt.Sprintf("%s pinta %s y la franja de %s sigue %s", fondo.pieza, hex(fondo.color), lado, hex(franja))
		vistos[f]++
		if vistos[f] == minimo {
			fallos = append(fallos, fmt.Sprintf("%s (%.0f, %.0f)", f, aqui.X, aqui.Y))
		}
	}
	for y := pos.Y + 2; y < y1; y += 8 {
		if x0 > 0 {
			mirar("la izquierda", puntosCostura, fyne.NewPos(x0, y), fyne.NewPos(x0/2, y), fyne.NewPos(1, 0))
		}
		if x1 < tam.Width {
			mirar("la derecha", puntosCostura, fyne.NewPos(x1, y), fyne.NewPos((x1+tam.Width)/2, y), fyne.NewPos(-1, 0))
		}
	}
	if y1 < tam.Height {
		for x := x0 + 4; x < x1; x += 8 {
			mirar("abajo", max(puntosCostura, int(util.Width/8/5)), fyne.NewPos(x, y1), fyne.NewPos(x, (y1+tam.Height)/2), fyne.NewPos(0, -1))
		}
	}
	return fallos
}

// casi es el mismo color a la vista: el borde de una sombra difuminada lo mueve unos
// niveles, y esa diferencia entre dos fondos no se nota.
func casi(a, b color.NRGBA) bool {
	cerca := func(x, y uint8) bool { return max(x, y)-min(x, y) <= 4 }
	return cerca(a.R, b.R) && cerca(a.G, b.G) && cerca(a.B, b.B)
}

// pintorEn es el último rectángulo opaco que se pinta en `p`, con los tintes que lleve
// encima. De lo que hay dentro de un desplazamiento solo cuenta lo que va de lado a lado de
// la página: es su fondo, y una tarjeta o una tabla que asoman abajo solo están de paso.
func pintorEn(raiz fyne.CanvasObject, p fyne.Position) (ultimo pintor) {
	sigue := false
	var ir func(o fyne.CanvasObject, base fyne.Position, pieza string, corte caja, minimo float32)
	ir = func(o fyne.CanvasObject, base fyne.Position, pieza string, corte caja, minimo float32) {
		if o == nil || !o.Visible() {
			return
		}
		pos, t := base.Add(o.Position()), o.Size()
		ve := caja{pos.X, pos.Y, pos.X + t.Width, pos.Y + t.Height}.y(corte)
		if r, es := o.(*canvas.Rectangle); es {
			tinta := nrgba(r.FillColor)
			if ve.x1-ve.x0 < minimo || p.X < ve.x0 || p.X >= ve.x1 || p.Y < ve.y0 || p.Y >= ve.y1 {
				return
			}
			switch tinta.A {
			case 0:
			case 255:
				ultimo = pintor{tinta, pieza, sigue}
			default: // un tinte: el fin de semana del calendario
				ultimo.color = sobre(tinta, ultimo.color)
			}
			return
		}
		s, desliza := o.(*container.Scroll)
		if desliza && s.Content != nil && s.Content.Size().Height > s.Offset.Y+t.Height+1 {
			defer func(antes bool) { sigue = antes }(sigue)
			sigue = true
		}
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
