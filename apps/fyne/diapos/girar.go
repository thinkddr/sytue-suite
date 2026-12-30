// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// # Cajas giradas, volteadas, con sombra o con opacidad
//
// `SlideBox.rot` gira la caja alrededor de su centro (slides/girar.ts de la web, la
// propiedad `rotate` de CSS). Fyne no gira objetos, así que una caja girada se pinta como
// el navegador la compone: su contenido, pintado una vez con el pintor de software a la
// resolución de la pantalla (ui.Instantanea), y ese mapa girado (iconos.GirarImagen) en un
// `canvas.Raster` del tamaño de su envolvente. El raster lo genera a los píxeles que le
// toquen, así que no se pinta a una escala y se estira a otra (ver
// TestElEscenarioEscalaSinRasterizar). El volteo, la sombra y la opacidad van por el mismo camino,
// sobre el mismo mapa. Se gira con su asa (seleccion.go) o, de 90° en 90°, desde «Organizar».

// GiroDe es el giro de una caja tal y como se pinta, en [0, 360): 0 si no lleva o no es
// un número (`giroDe` de la web).
func GiroDe(c Caja) float64 { return dibujo.Giro(c.Giro) }

func aspectoDe(c Caja, k float32) dibujo.Aspecto {
	h, v := VolteoDe(c)
	a := dibujo.Aspecto{Giro: GiroDe(c), VolteoH: h, VolteoV: v, Sombra: cierto(c.Sombra), Opacidad: OpacidadDe(c), K: k}
	if seVoltea(c) {
		a.Resplandor, a.Suave = escena.SanearResplandor(c.Resplandor), escena.BordesSuaves(c.Suave)
		a.Reflejo = escena.SanearReflejo(c.Reflejo)
		a.Interior, a.Bisel = escena.SanearInterior(c.Interior), escena.SanearBisel(c.Bisel)
	}
	return a
}

// ladoMinimo es el menor lado de una caja al redimensionarla, en % del escenario.
const ladoMinimo = 4

// redimensionarGirada pone en `c` las medidas de `o` —una caja girada— al arrastrar su esquina
// (dx, dy) px del escenario: el arrastre va en los ejes de la caja y la esquina opuesta no se mueve
// (`redimensionarGirada` de slides/girar.ts). `alto` es el del escenario.
func redimensionarGirada(c *Caja, o Caja, dx, dy, alto float64) {
	const ancho = float64(AnchoEscenario)
	r := dibujo.RedimensionarGirada(dibujo.Rect{X: o.X / 100 * ancho, Y: o.Y / 100 * alto, W: o.W / 100 * ancho, H: o.H / 100 * alto},
		GiroDe(o), dx, dy, ladoMinimo*ancho/100, ladoMinimo*alto/100, 0)
	c.X, c.Y = dibujo.R3(r.X/ancho*100), dibujo.R3(r.Y/alto*100)
	c.W, c.H = dibujo.R3(r.W/ancho*100), dibujo.R3(r.H/alto*100)
}
