// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// circuloBezier es un círculo de cuatro cúbicas, en el sentido de las agujas del
// reloj o al contrario: dos, uno dentro del otro y en sentidos opuestos, son un
// anillo con la regla no-cero.
func circuloBezier(cx, cy, r float64, horario bool) string {
	k := 0.5523 * r
	s := 1.0
	if horario {
		s = -1
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%.4f %.4f m ", cx+r, cy)
	for i := range 4 {
		a0 := s * float64(i) * math.Pi / 2
		a1 := s * float64(i+1) * math.Pi / 2
		// La tangente en el ángulo a, en el sentido del recorrido, es s·(−sen a, cos a).
		x0, y0 := cx+r*math.Cos(a0), cy+r*math.Sin(a0)
		x3, y3 := cx+r*math.Cos(a1), cy+r*math.Sin(a1)
		x1, y1 := x0-s*k*math.Sin(a0), y0+s*k*math.Cos(a0)
		x2, y2 := x3+s*k*math.Sin(a1), y3-s*k*math.Cos(a1)
		fmt.Fprintf(&b, "%.4f %.4f %.4f %.4f %.4f %.4f c ", x1, y1, x2, y2, x3, y3)
	}
	b.WriteString("h ")
	return b.String()
}

// Un anillo de pocos píxeles —el tamaño de una «o» en un texto de 10 pt— lleva
// la tinta de su área. Antes cada cuarto de curva salía de un solo tramo y el
// anillo era un rombo con un 36 % menos de tinta; en la «o» de Times de
// issue-982-example.pdf (pdfplumber), el trazo izquierdo se borraba en dos filas.
//
// VISTO EN ROJO (2026-12-21): sin tramosParaTolerancia, los tres de menos de
// 4 px se quedan en el 64 % de la tinta. El de 4,5 px, con dos tramos por cuarto,
// ya pasaba: está para que el arreglo no le quite tinta.
func TestCurvaPequenaLlevaSuArea(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ cx, cy, r float64 }{
		{20, 20, 3.4}, {40.3, 20.6, 3.4}, {60.5, 20.25, 2.6}, {80.75, 20.5, 4.5},
	} {
		dentro := 0.6 * c.r
		contenido := "0 g " + circuloBezier(c.cx, c.cy, c.r, false) + circuloBezier(c.cx, c.cy, dentro, true) + "f"
		img := pintarPaginaRGBA(t, contenido, "<< >>")
		tinta := 0.0
		for y := 0; y < 40; y++ {
			for x := int(c.cx) - 8; x <= int(c.cx)+8; x++ {
				tinta += float64(255-img.RGBAAt(x, 100-1-y).R) / 255
			}
		}
		area := math.Pi * (c.r*c.r - dentro*dentro)
		if q := tinta / area; q < 0.95 || q > 1.05 {
			t.Errorf("anillo de radio %.2f en (%.2f, %.2f): %.2f px² de tinta para %.2f de área (%.0f %%)",
				c.r, c.cx, c.cy, tinta, area, q*100)
		}
	}
}

// La poligonal de aplanarCubica no se aparta de la curva más de toleranciaCurva,
// sea corta o larga, siempre que no llegue al tope de tramos.
func TestAplanarCubicaAcotaLaDesviacion(t *testing.T) {
	t.Parallel()
	cuarto := func(r float32) [4]punto {
		k := 0.5523 * r
		return [4]punto{{r, 0}, {r, k}, {k, r}, {0, r}}
	}
	curvas := [][4]punto{
		cuarto(1), cuarto(2.5), cuarto(3.4), cuarto(10), cuarto(30), cuarto(75),
		{{0, 0}, {10, 30}, {20, -30}, {30, 0}}, // una ese
		{{0, 0}, {2, 5}, {4, 5}, {6, 0}},       // un arco de un glifo pequeño
	}
	for _, c := range curvas {
		pol := append([]punto{c[0]}, aplanarCubica(c[0], c[1], c[2], c[3])...)
		if len(pol)-1 >= maxTramosCurva {
			t.Fatalf("la curva %v llega al tope de tramos: la prueba no la mide", c)
		}
		peor := 0.0
		for i := 0; i <= 1000; i++ {
			tt := float32(i) / 1000
			u := 1 - tt
			p := punto{
				x: u*u*u*c[0].x + 3*u*u*tt*c[1].x + 3*u*tt*tt*c[2].x + tt*tt*tt*c[3].x,
				y: u*u*u*c[0].y + 3*u*u*tt*c[1].y + 3*u*tt*tt*c[2].y + tt*tt*tt*c[3].y,
			}
			mejor := math.Inf(1)
			for j := 1; j < len(pol); j++ {
				mejor = math.Min(mejor, distanciaASegmento(p, pol[j-1], pol[j]))
			}
			peor = math.Max(peor, mejor)
		}
		if peor > toleranciaCurva*1.01 {
			t.Errorf("curva %v en %d tramos: se aparta %.3f px", c, len(pol)-1, peor)
		}
	}
}

func distanciaASegmento(p, a, b punto) float64 {
	ax, ay := float64(a.x), float64(a.y)
	dx, dy := float64(b.x)-ax, float64(b.y)-ay
	px, py := float64(p.x)-ax, float64(p.y)-ay
	l := dx*dx + dy*dy
	s := 0.0
	if l > 0 {
		s = math.Max(0, math.Min(1, (px*dx+py*dy)/l))
	}
	return math.Hypot(px-s*dx, py-s*dy)
}
