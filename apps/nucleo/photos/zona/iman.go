// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package zona

import (
	"container/heap"
	"image"
	"math"
)

// Iman busca el camino que sigue los bordes de una foto, el del lazo magnético: por cada píxel se
// paga tanto menos cuanto más cambia la foto en él (Mortensen y Barrett, «Intelligent Scissors»).
type Iman struct {
	w, h   int
	cuesta []float32
}

// NuevoIman prepara el de una foto; se puede preguntar muchas veces.
func NuevoIman(foto *image.NRGBA) *Iman {
	m := &Iman{w: foto.Rect.Dx(), h: foto.Rect.Dy()}
	m.cuesta = make([]float32, m.w*m.h)
	en := func(x, y, c int) float64 {
		return float64(foto.Pix[min(m.h-1, max(0, y))*foto.Stride+4*min(m.w-1, max(0, x))+c])
	}
	mayor := 1.0
	for y := range m.h {
		for x := range m.w {
			fuerte := 0.0
			for c := range 3 {
				dx := en(x+1, y-1, c) + 2*en(x+1, y, c) + en(x+1, y+1, c) - en(x-1, y-1, c) - 2*en(x-1, y, c) - en(x-1, y+1, c)
				dy := en(x-1, y+1, c) + 2*en(x, y+1, c) + en(x+1, y+1, c) - en(x-1, y-1, c) - 2*en(x, y-1, c) - en(x+1, y-1, c)
				fuerte = max(fuerte, dx*dx+dy*dy)
			}
			fuerte = math.Sqrt(fuerte)
			m.cuesta[y*m.w+x], mayor = float32(fuerte), max(mayor, fuerte)
		}
	}
	// Con la raíz, un borde flojo sigue tirando aunque haya otro muy fuerte en la foto.
	for i, v := range m.cuesta {
		m.cuesta[i] = float32(1.02 - math.Sqrt(float64(v)/mayor))
	}
	return m
}

// margenDeIman es cuánto se puede apartar el camino de la recta, sobre lo que mide.
const margenDeIman = 0.5

// Camino son los puntos del borde que va de uno a otro, los dos incluidos.
func (m *Iman) Camino(de, a Punto) []Punto {
	aPixel := func(p Punto) (int, int) {
		return min(m.w-1, max(0, int(p[0]*float64(m.w)))), min(m.h-1, max(0, int(p[1]*float64(m.h))))
	}
	x0, y0 := aPixel(de)
	x1, y1 := aPixel(a)
	if x0 == x1 && y0 == y1 {
		return []Punto{de, a}
	}
	margen := 8 + int(margenDeIman*math.Hypot(float64(x1-x0), float64(y1-y0)))
	caja := image.Rect(min(x0, x1)-margen, min(y0, y1)-margen, max(x0, x1)+margen+1, max(y0, y1)+margen+1).Intersect(image.Rect(0, 0, m.w, m.h))
	bw := caja.Dx()
	n := bw * caja.Dy()
	lejos, viene := make([]float32, n), make([]int32, n)
	for i := range lejos {
		lejos[i], viene[i] = math.MaxFloat32, -1
	}
	enCaja := func(x, y int) int { return (y-caja.Min.Y)*bw + x - caja.Min.X }
	inicio, fin := enCaja(x0, y0), enCaja(x1, y1)
	lejos[inicio] = 0
	cola := monton{{inicio, 0}}
	for len(cola) > 0 {
		k := heap.Pop(&cola).(paso) //nolint:errcheck,forcetypeassert // la cola solo lleva pasos
		if k.donde == fin {
			break
		}
		if k.lleva > lejos[k.donde] {
			continue
		}
		x, y := k.donde%bw+caja.Min.X, k.donde/bw+caja.Min.Y
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				p := image.Pt(x+dx, y+dy)
				if (dx == 0 && dy == 0) || !p.In(caja) {
					continue
				}
				v := m.cuesta[p.Y*m.w+p.X]
				if dx != 0 && dy != 0 {
					v *= math.Sqrt2
				}
				if i := enCaja(p.X, p.Y); k.lleva+v < lejos[i] {
					lejos[i], viene[i] = k.lleva+v, int32(k.donde) //nolint:gosec // no hay fotos de dos mil millones de píxeles
					heap.Push(&cola, paso{i, lejos[i]})
				}
			}
		}
	}
	var camino []Punto
	for i := fin; i >= 0; i = int(viene[i]) {
		camino = append(camino, Punto{(float64(i%bw+caja.Min.X) + 0.5) / float64(m.w), (float64(i/bw+caja.Min.Y) + 0.5) / float64(m.h)})
	}
	for i, j := 0, len(camino)-1; i < j; i, j = i+1, j-1 {
		camino[i], camino[j] = camino[j], camino[i]
	}
	camino[0], camino[len(camino)-1] = de, a
	return Simplificada(camino, 0.7/float64(max(m.w, m.h)))
}

type paso struct {
	donde int
	lleva float32
}

type monton []paso

func (m monton) Len() int           { return len(m) }
func (m monton) Less(i, j int) bool { return m[i].lleva < m[j].lleva }
func (m monton) Swap(i, j int)      { m[i], m[j] = m[j], m[i] }
func (m *monton) Push(x any)        { *m = append(*m, x.(paso)) } //nolint:errcheck,forcetypeassert // la llama solo container/heap
func (m *monton) Pop() any {
	v := *m
	p := v[len(v)-1]
	*m = v[:len(v)-1]
	return p
}
