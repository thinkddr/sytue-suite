// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
package iconos

import (
	"image/color"
	"math"
	"regexp"
	"strconv"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// insigniaSy es el badge del isotipo «sy:» de las ilustraciones: 30×30, esquina 8.
var insigniaSy = regexp.MustCompile(`<rect x="([0-9.]+)" y="([0-9.]+)" width="30" height="30" rx="8"`)

// distanciaInsignia es la distancia con signo de (x, y) a la LÍNEA del badge que empieza
// en (x0, y0): negativa dentro, positiva fuera. El trazo de 2,4 llega hasta 1,2.
func distanciaInsignia(x, y, x0, y0 float64) float64 {
	const medio, radio = 15.0, 8.0
	qx := math.Abs(x-(x0+medio)) - (medio - radio)
	qy := math.Abs(y-(y0+medio)) - (medio - radio)
	fuera := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	return fuera + math.Min(math.Max(qx, qy), 0) - radio
}

// TestLaInsigniaNoPisaElDibujo: el «sy:» va sobre la esquina de la figura, como el
// contador de una app sobre su icono, y es line-art SIN relleno. Si los trazos de la
// figura siguen por debajo, se ven a través: la línea del sobre de `empty-mail` cruzaba
// el monograma, y en `empty-photos` pasaban los dos marcos y casi el sol. Los trazos se
// cortan con un hueco alrededor de la insignia —el «knockout» de un badge—, en el
// propio dibujo y no con `mask`, que oksvg no sabe pintar.
//
// Aquí: dentro de la insignia y hasta 2 por fuera de su trazo no hay más tinta que la
// suya (el badge y el monograma, en `primary-500`).
//
// Visto en ROJO el 2026-12-22: empty-mail tenía tinta gris bajo la insignia, y
// empty-photos también.
func TestLaInsigniaNoPisaElDibujo(t *testing.T) {
	const k = 4 // píxeles por unidad del viewBox
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro} {
		primario := tema.Color("primary-500", v)
		for _, i := range []Ilustracion{VacioMail, VacioFotos} {
			svg := i.leer()
			p := insigniaSy.FindSubmatch(svg)
			if p == nil {
				t.Errorf("%s: no está la insignia «sy:» de 30×30", i)
				continue
			}
			x0, _ := strconv.ParseFloat(string(p[1]), 64)
			y0, _ := strconv.ParseFloat(string(p[2]), 64)
			m := i.MedidaNatural()
			img := rasteriza(conTokens(svg, v), int(m.Width)*k, int(m.Height)*k)
			ajenos := 0
			for py := img.Rect.Min.Y; py < img.Rect.Max.Y; py++ {
				for px := img.Rect.Min.X; px < img.Rect.Max.X; px++ {
					ux, uy := (float64(px)+0.5)/k, (float64(py)+0.5)/k
					if distanciaInsignia(ux, uy, x0, y0) > 1.2+2 {
						continue
					}
					c := img.NRGBAAt(px, py)
					if c.A < 32 || parecido(c, primario) {
						continue
					}
					ajenos++
				}
			}
			if ajenos > 0 {
				t.Errorf("%s en tema %v: %d píxeles de otros trazos bajo la insignia o pegados a ella", i, v, ajenos)
			}
		}
	}
}

// parecido dice si c es el color p con cualquier opacidad (el borde suavizado del trazo).
func parecido(c, p color.NRGBA) bool {
	d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	return d(c.R, p.R) <= 24 && d(c.G, p.G) <= 24 && d(c.B, p.B) <= 24
}
