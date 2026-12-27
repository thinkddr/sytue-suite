// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"strings"
)

// Bordes de nube (§12.5.4): /BE << /S /C /I n >> en un cuadrado, un círculo o
// un polígono. Es la «nube» de las herramientas de revisión de Acrobat y Foxit,
// con la que se rodea lo que hay que cambiar en un plano. Sin apariencia se
// dibujaba un borde recto.
//
// La nube es el contorno de fuera de una fila de círculos con el centro sobre
// el trazado y más juntos que su diámetro: un arco hacia fuera por cada uno, y
// un pico hacia dentro donde se corta con el siguiente. La intensidad /I (0 a
// 2) agranda los círculos; con 0 no hay nube.

// radioNube es el radio de cada arco: crece con la intensidad y con el grosor, a
// escala de Acrobat (~7 pt con intensidad 1 y trazo fino, ~14 pt con intensidad 2).
func radioNube(intensidad, grosor float64) float64 {
	return 6.5*intensidad + grosor/2
}

// pasoNube es la separación máxima entre centros contiguos de una nube.
func pasoNube(radio float64) float64 {
	return 1.65 * radio
}

// intensidadNube lee /BE: la intensidad de una nube, o 0 si el borde es recto.
func (m *marcado) intensidadNube() float64 {
	be, ok := m.l.d.resolver(m.ad["BE"]).(pdfDict)
	if !ok {
		return 0
	}
	if s, _ := m.l.d.resolver(be["S"]).(pdfName); s != "C" {
		return 0
	}
	i := comoReal(m.l.d.resolver(be["I"]))
	if math.IsNaN(i) || i <= 0 {
		return 0
	}
	return math.Min(i, 2)
}

// centrosPorLados reparte los centros por los lados de un polígono cerrado, a
// no más de `paso` unos de otros y con uno en cada esquina, que es donde las
// nubes de las herramientas de revisión doblan.
func centrosPorLados(pts [][2]float64, paso float64) [][2]float64 {
	var out [][2]float64
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		largo := math.Hypot(b[0]-a[0], b[1]-a[1])
		if largo < 1e-6 {
			continue
		}
		n := int(math.Ceil(largo / paso))
		for k := range n {
			t := float64(k) / float64(n)
			out = append(out, [2]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t})
		}
	}
	return out
}

// centrosElipse reparte los centros por la elipse inscrita en r, a ángulos
// iguales y a no más de `paso` unos de otros.
func centrosElipse(r [4]float64, paso float64) [][2]float64 {
	cx, cy := (r[0]+r[2])/2, (r[1]+r[3])/2
	rx, ry := (r[2]-r[0])/2, (r[3]-r[1])/2
	// El perímetro de Ramanujan basta para contar los arcos.
	h := (rx - ry) * (rx - ry) / ((rx + ry) * (rx + ry))
	perimetro := math.Pi * (rx + ry) * (1 + 3*h/(10+math.Sqrt(4-3*h)))
	n := max(8, int(math.Ceil(perimetro/paso)))
	out := make([][2]float64, n)
	for k := range out {
		a := 2 * math.Pi * float64(k) / float64(n)
		out[k] = [2]float64{cx + rx*math.Cos(a), cy + ry*math.Sin(a)}
	}
	return out
}

// sentidoAntihorario deja los puntos de un polígono en sentido contrario a las
// agujas del reloj, con el interior a la izquierda: así «fuera» es la derecha.
func sentidoAntihorario(pts [][2]float64) [][2]float64 {
	area := 0.0
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		area += a[0]*b[1] - b[0]*a[1]
	}
	if area >= 0 {
		return pts
	}
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[len(pts)-1-i] = p
	}
	return out
}

// dibujarNube escribe el contorno de la nube alrededor de los centros (en
// sentido antihorario) y devuelve false si no hay nube que dibujar.
//
// Cada círculo pone el arco de fuera entre sus cortes con el anterior y con el
// siguiente, que abarca π + giro − β₁ − β₂: el giro es el del trazado en su
// centro, positivo hacia dentro, y cada β, el ángulo entre la recta hacia el
// vecino y la de su corte. En un vértice cóncavo el giro es negativo y el arco
// puede no abarcar nada: los vecinos tapan por fuera todo el círculo, que no
// toca el contorno y se quita, cortando entonces el anterior con el siguiente.
// Dándole la vuelta, ese arco era un bucle cerrado por dentro de la figura.
func dibujarNube(b *strings.Builder, centros [][2]float64, radio float64) bool {
	n := len(centros)
	if n < 3 || radio <= 0 {
		return false
	}
	ant, sig := make([]int, n), make([]int, n)
	for k := range n {
		ant[k], sig[k] = (k+n-1)%n, (k+1)%n
	}
	// rumbo y beta miden la recta de un centro al otro y el ángulo, desde
	// ella, al que está su corte de fuera. Los vecinos que quedan al quitar un
	// círculo se tocan, porque entre los dos lo tapaban; el tope de Min solo
	// guarda el dominio del arcocoseno.
	rumbo := func(a, c [2]float64) float64 { return math.Atan2(c[1]-a[1], c[0]-a[0]) }
	beta := func(a, c [2]float64) float64 {
		return math.Acos(math.Min(1, math.Hypot(c[0]-a[0], c[1]-a[1])/(2*radio)))
	}
	abarca := func(k int) (desde, arco float64) {
		p, c, s := centros[ant[k]], centros[k], centros[sig[k]]
		entra, sale := rumbo(p, c), rumbo(c, s)
		giro := math.Remainder(sale-entra, 2*math.Pi)
		desde = entra + math.Pi + beta(p, c)
		return desde, math.Pi + giro - beta(p, c) - beta(c, s)
	}
	quedan := n
	pendientes := make([]int, 0, n)
	for k := range n {
		pendientes = append(pendientes, k)
	}
	fuera := make([]bool, n)
	for len(pendientes) > 0 && quedan >= 3 {
		k := pendientes[len(pendientes)-1]
		pendientes = pendientes[:len(pendientes)-1]
		if fuera[k] {
			continue
		}
		if _, arco := abarca(k); arco > 1e-9 {
			continue
		}
		fuera[k] = true
		quedan--
		sig[ant[k]], ant[sig[k]] = sig[k], ant[k]
		pendientes = append(pendientes, ant[k], sig[k])
	}
	if quedan < 3 {
		return false
	}
	primero := 0
	for fuera[primero] {
		primero++
	}
	k := primero
	for i := range quedan {
		c := centros[k]
		desde, arco := abarca(k)
		if i == 0 {
			fmt.Fprintf(b, "%s %s m\n", numPDF(c[0]+radio*math.Cos(desde)), numPDF(c[1]+radio*math.Sin(desde)))
		}
		arcoBezier(b, c, radio, desde, desde+arco)
		k = sig[k]
	}
	b.WriteString("h\n")
	return true
}

// arcoBezier sigue un arco de circunferencia desde el ángulo a0 hasta a1, en
// trozos de no más de un cuarto de vuelta.
func arcoBezier(b *strings.Builder, c [2]float64, r, a0, a1 float64) {
	trozos := max(1, int(math.Ceil(math.Abs(a1-a0)/(math.Pi/2))))
	paso := (a1 - a0) / float64(trozos)
	k := 4.0 / 3.0 * math.Tan(paso/4) * r
	for i := range trozos {
		t0, t1 := a0+paso*float64(i), a0+paso*float64(i+1)
		s0, c0 := math.Sincos(t0)
		s1, c1 := math.Sincos(t1)
		fmt.Fprintf(b, "%s %s %s %s %s %s c\n",
			numPDF(c[0]+r*c0-k*s0), numPDF(c[1]+r*s0+k*c0),
			numPDF(c[0]+r*c1+k*s1), numPDF(c[1]+r*s1-k*c1),
			numPDF(c[0]+r*c1), numPDF(c[1]+r*s1))
	}
}

// nube dibuja con borde de nube la figura cuyos centros da `centros` (ya en
// sentido antihorario) y ensancha la caja hasta donde llegan los arcos.
func (m *marcado) nube(centros [][2]float64, radio, grosor float64, relleno string) bool {
	var arcos strings.Builder
	if !dibujarNube(&arcos, centros, radio) {
		return false
	}
	m.b.WriteString("1 j\n" + arcos.String())
	m.pintar(grosor, relleno)
	for _, c := range centros {
		m.incluir(c[0], c[1], radio+grosor/2)
	}
	return true
}

// figuraNube es un cuadrado o un círculo con borde de nube. Con /RD, la nube
// sale del rectángulo de dentro hacia el margen que aparta, que es como la
// escriben Acrobat y Foxit (sin pasarse de ese margen); sin él, se mete entera
// en /Rect. Dice si cabe.
func (m *marcado) figuraNube(r [4]float64, rd []float64, circulo bool, radio, grosor float64, relleno string) bool {
	if len(rd) == 4 {
		margen := min(rd[0], rd[1], rd[2], rd[3])
		if margen > grosor/2 {
			radio = math.Min(radio, margen-grosor/2)
		} else {
			e := radio + grosor/2
			r = [4]float64{r[0] + e, r[1] + e, r[2] - e, r[3] - e}
		}
	} else {
		e := radio + grosor/2
		r = [4]float64{r[0] + e, r[1] + e, r[2] - e, r[3] - e}
	}
	if r[2]-r[0] <= 0 || r[3]-r[1] <= 0 {
		return false
	}
	paso := pasoNube(radio)
	if circulo {
		return m.nube(centrosElipse(r, paso), radio, grosor, relleno)
	}
	esquinas := [][2]float64{{r[0], r[1]}, {r[2], r[1]}, {r[2], r[3]}, {r[0], r[3]}}
	return m.nube(centrosPorLados(esquinas, paso), radio, grosor, relleno)
}
