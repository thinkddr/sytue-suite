// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package encuadrar

import (
	"image"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Las cuentas de los diálogos de tamaño. El navegador hace las mismas en `editor/medidas.ts`, con los
// casos de `testdata/medidas.json`.

// Unidades son en las que se escribe una medida.
var Unidades = []string{"px", "%", "mm", "cm", "in"}

// PPPDeOficio son los puntos por pulgada de una foto que no dice los suyos: los de imprimir bien.
const PPPDeOficio = 300

const milimetros = 25.4 // los de una pulgada

// DeImprimir dice si es de las de una hoja de papel: con ellas cuentan los puntos por pulgada.
func DeImprimir(unidad string) bool { return unidad != "px" && unidad != "%" }

// Cabe dice si una foto puede medir eso.
func Cabe(mide image.Point) bool {
	return max(mide.X, mide.Y) <= model.MaxLadoDelMarco && mide.X*mide.Y <= model.MaxPixelesDelMarco
}

// EnPixeles son los de una medida; `todo`, los de lo que es el cien por cien.
func EnPixeles(v float64, unidad string, todo int, ppp float64) float64 {
	switch unidad {
	case "%":
		return v * float64(todo) / 100
	case "mm":
		return v * ppp / milimetros
	case "cm":
		return v * ppp / milimetros * 10
	case "in":
		return v * ppp
	}
	return v
}

// UnidadReal es la de un dibujo que dice lo que mide de verdad.
const UnidadReal = "real"

// Metros son los de cada unidad en la que se dice, por su número en `medida`: milímetros, centímetros,
// metros, kilómetros, pulgadas, pies, yardas y millas.
var Metros = [...]float64{0.001, 0.01, 1, 1000, 0.0254, 0.3048, 0.9144, 1609.344}

// DeRegla son los píxeles que hay en una unidad de la regla de ese eje; `q` son las ayudas de la foto. Sin
// que diga lo que mide de verdad, van en píxeles.
func DeRegla(unidad string, q map[string]float64, marco image.Point, eje int, ppp float64) float64 {
	if metros := q["metros"]; unidad == UnidadReal && metros > 0 {
		cual := model.MedidaDeOficio
		if v, hay := q["medida"]; hay {
			cual = int(v)
		}
		return float64(max(marco.X, marco.Y)) * Metros[cual] / metros
	}
	return EnPixeles(1, unidad, [2]int{marco.X, marco.Y}[eje], ppp)
}

// MetrosDelMarco son los que mide el lado largo de un dibujo en el que `largo` píxeles son `n` de esas
// unidades.
func MetrosDelMarco(largo, n float64, medida int, marco image.Point) float64 {
	return n * Metros[medida] * float64(max(marco.X, marco.Y)) / largo
}

// EnUnidad es lo contrario de [EnPixeles], con los decimales que se escriben de cada una.
func EnUnidad(px float64, unidad string, todo int, ppp float64) float64 {
	decimales := 100.0
	switch unidad {
	case "%":
		px = px * 100 / float64(todo)
	case "mm":
		px = px * milimetros / ppp
	case "cm":
		px = px * milimetros / 10 / ppp
	case "in":
		px, decimales = px/ppp, 1000
	default:
		decimales = 1
	}
	return math.Floor(px*decimales+0.5) / decimales
}

// Anclada es la ventana de un lienzo que pasa a medir `a`: `ancla` dice, a lo ancho y a lo alto, si lo
// que había se queda al principio (0), en medio (1) o al final (2).
func Anclada(marco, a image.Point, ancla [2]int) image.Rectangle {
	en := func(hay, habra, donde int) int { return int(math.Floor(float64(hay-habra)*float64(donde)/2 + 0.5)) }
	de := image.Pt(en(marco.X, a.X, ancla[0]), en(marco.Y, a.Y, ancla[1]))
	return image.Rectangle{Min: de, Max: de.Add(a)}
}

// EnLinea son los grados que hay que girar para que una línea quede a nivel o a plomo, lo que tenga más
// cerca. Mide lo que mida el marco, va en sus píxeles.
func EnLinea(dx, dy float64) float64 {
	if dx == 0 && dy == 0 {
		return 0
	}
	g := math.Atan2(dy, dx) * 180 / math.Pi
	return -(g - 90*math.Floor(g/90+0.5))
}

// Enderezada son los grados a los que hay que poner el paso de enderezar de una receta para que quede
// a nivel, o a plomo, una línea del marco que va (dx, dy) píxeles.
func Enderezada(r model.Receta, dx, dy float64) float64 {
	dentro := func(grados float64) float64 { return min(model.MaxEnderezar, max(-model.MaxEnderezar, grados)) }
	// Lo que se hizo después de enderezar también se lo hizo a la línea.
	x, y := dx, dy
	for _, p := range slices.Backward(r.Pasos) {
		q := p.Params
		switch {
		case p.Tipo == model.PasoEnderezar:
			return dentro(q["grados"] + EnLinea(x, y))
		case p.Tipo == model.PasoEspejo && p.Eje == "h":
			x = -x
		case p.Tipo == model.PasoEspejo:
			y = -y
		case p.Tipo == model.PasoTamanyo:
			x, y = x/q["ancho"], y/q["alto"]
		case p.Tipo == model.PasoGiro && int(q["grados"])%180 != 0:
			x, y = y, -x
		}
	}
	return dentro(EnLinea(dx, dy))
}

// Real es lo que mide de verdad la foto de la que `copia` es una más pequeña. La que va tumbada en el
// fichero se guarda con sus medidas sin girar, y su copia ya está de pie. Cero, o si no se parecen en
// nada, lo que mida la copia.
func Real(foto, copia image.Point) image.Point {
	parecido := func(w, h int) float64 {
		return math.Abs(math.Log(float64(w) / float64(h) * float64(copia.Y) / float64(copia.X)))
	}
	if foto.X < 1 || foto.Y < 1 || copia.X < 1 || copia.Y < 1 {
		return copia
	}
	if parecido(foto.Y, foto.X) < parecido(foto.X, foto.Y) {
		foto.X, foto.Y = foto.Y, foto.X
	}
	if parecido(foto.X, foto.Y) > 0.05 {
		return copia
	}
	return foto
}
