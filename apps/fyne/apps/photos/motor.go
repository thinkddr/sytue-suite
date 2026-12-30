// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// El motor del editor es el del servicio (`apps/nucleo/photos/render`), el mismo cálculo que
// hace el navegador (`editor/capas.ts`). Se reparte como en la web: el retoque y la
// geometría solo cuando cambia un paso de esos (la «fuente»; el retoque, además, aparte:
// retocada.go), y las capas en cada movimiento de un deslizador, sobre la fuente ya reducida al
// tamaño del lienzo en pantalla.

// ladoFuente es lo más que mide la fuente en su lado largo: agrandada diez veces, en la pantalla
// cabe lo mismo.
const ladoFuente = 2048

// fuenteDe es la foto retocada y con su geometría, sin las capas.
func fuenteDe(src image.Image, r api.Receta, de render.Previa) *image.NRGBA {
	return render.NRGBA(render.Fuente(src, model.Receta(r), de))
}

// ---- La receta que tocan los mandos ----

// conPaso añade un paso al final (girar, espejar, recortar).
func conPaso(r api.Receta, p api.PasoReceta) api.Receta {
	c := r.Clonar()
	c.Pasos = append(c.Pasos, p)
	return c
}

// sinCapas es la receta sin ajustes ni capas: lo que enseña «Comparar con el original».
func sinCapas(r api.Receta) api.Receta {
	return conSolo(r, func(p api.PasoReceta) bool { return !p.EsCapa() })
}

// soloRetoque es lo que se le hace a la foto de partida, y soloGeometria, cómo se coloca después.
func soloRetoque(r api.Receta) api.Receta {
	return conSolo(r, func(p api.PasoReceta) bool { return p.EsDeRetoque() && !p.Oculto })
}

func soloGeometria(r api.Receta) api.Receta {
	return conSolo(r, func(p api.PasoReceta) bool { return !p.EsCapa() && !p.EsDeRetoque() })
}

func conSolo(r api.Receta, vale func(api.PasoReceta) bool) api.Receta {
	c := api.Receta{Version: r.Version}
	for _, p := range r.Pasos {
		if vale(p) {
			c.Pasos = append(c.Pasos, p)
		}
	}
	return c
}

// tieneCapas dice si hay algo que comparar con el original.
func tieneCapas(r api.Receta) bool {
	return slices.ContainsFunc(r.Pasos, func(p api.PasoReceta) bool { return p.EsCapa() && !p.Oculto })
}

// ---- El recorte ----

// Marco es el del recorte, en FRACCIONES del lienzo: es lo que la receta espera y lo que
// sobrevive a cualquier tamaño de pantalla.
type Marco struct{ X, Y, W, H float64 }

// Proporciones son las que ofrece el editor; 0 es libre.
var Proporciones = [...]float64{0, 1, 4.0 / 3, 3.0 / 2, 16.0 / 9, 3.0 / 4, 2.0 / 3, 9.0 / 16}

// conProporcion es la de `editor/proporcion.ts`: ajusta el marco a la proporción EN
// PÍXELES (el lienzo no es cuadrado) creciendo desde el ancla —donde empezó el
// arrastre— y sin salirse de donde puede llegar; se conserva el lado más pequeño, así nunca crece
// solo.
func conProporcion(m Marco, proporcion, anchoPx, altoPx, anclaX, anclaY float64, l limites) Marco {
	if anchoPx <= 0 || altoPx <= 0 || proporcion <= 0 {
		return m
	}
	wpx, hpx := m.W*anchoPx, m.H*altoPx
	if wpx/max(hpx, 1e-9) > proporcion {
		wpx = hpx * proporcion
	} else {
		hpx = wpx / proporcion
	}
	izquierda := m.X+m.W <= anclaX+1e-9
	arriba := m.Y+m.H <= anclaY+1e-9
	maxW, maxH := (l[1]-anclaX)*anchoPx, (l[1]-anclaY)*altoPx
	if izquierda {
		maxW = (anclaX - l[0]) * anchoPx
	}
	if arriba {
		maxH = (anclaY - l[0]) * altoPx
	}
	escala := min(1, maxW/max(wpx, 1e-9), maxH/max(hpx, 1e-9))
	w, h := wpx*escala/anchoPx, hpx*escala/altoPx
	x, y := anclaX, anclaY
	if izquierda {
		x = anclaX - w
	}
	if arriba {
		y = anclaY - h
	}
	return Marco{X: x, Y: y, W: w, H: h}
}
