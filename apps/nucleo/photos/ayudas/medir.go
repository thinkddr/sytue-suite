// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ayudas

import "math"

// Recta es `hasta` llevado a la dirección más cercana de esas, en grados, desde `de`.
func Recta(de, hasta Punto, rumbos []float64) Punto {
	dx, dy := hasta[0]-de[0], hasta[1]-de[1]
	sale, cerca := hasta, math.Inf(1)
	for _, g := range rumbos {
		sen, cos := math.Sincos(g * math.Pi / 180)
		sen, cos = limpio(sen), limpio(cos)
		if d := math.Abs(dy*cos - dx*sen); d < cerca-1e-9 {
			k := dx*cos + dy*sen
			sale, cerca = Punto{de[0] + k*cos, de[1] + k*sen}, d
		}
	}
	return sale
}

// Medida es lo que hay de un punto a otro; los grados van como en un transportador, con lo de arriba
// en positivo.
type Medida struct {
	Largo  float64 `json:"largo"`
	Grados float64 `json:"grados"`
}

// Entre mide de un punto a otro.
func Entre(a, b Punto) Medida {
	dx, dy := b[0]-a[0], b[1]-a[1]
	return Medida{math.Hypot(dx, dy), math.Atan2(-dy, dx)*180/math.Pi + 0}
}

// Area es la de un contorno cerrado, y Perimetro, lo que mide su borde; el de uno abierto no vuelve al
// principio.
func Area(borde []Punto) float64 {
	doble := 0.0
	for i, a := range borde {
		b := borde[(i+1)%len(borde)]
		doble += a[0]*b[1] - b[0]*a[1]
	}
	return math.Abs(doble) / 2
}

// Perimetro es lo que mide su borde; el de uno abierto no vuelve al principio.
func Perimetro(borde []Punto, abierto bool) (largo float64) {
	for i, a := range borde {
		if i+1 < len(borde) || !abierto {
			largo += Entre(a, borde[(i+1)%len(borde)]).Largo
		}
	}
	return largo
}

// Separacion son las líneas que hay entre dos cajas, a lo ancho y a lo alto; con una dentro de la otra,
// hasta los cuatro lados.
func Separacion(a, b Caja) (tramos []Tramo) {
	for eje := range 2 {
		otro := 1 - eje
		// Por la mitad de lo que comparten o, si no comparten nada, de la primera.
		desde, hasta := max(a.lado(otro, 0), b.lado(otro, 0)), min(a.lado(otro, 1), b.lado(otro, 1))
		medio := (desde + hasta) / 2
		if desde >= hasta {
			medio = a.medio(otro)
		}
		entre := func(p, q float64) {
			t := Tramo{}
			t[0][eje], t[1][eje] = p, q
			t[0][otro], t[1][otro] = medio, medio
			tramos = append(tramos, t)
		}
		a0, a1, b0, b1 := a.lado(eje, 0), a.lado(eje, 1), b.lado(eje, 0), b.lado(eje, 1)
		switch {
		case a1 <= b0:
			entre(a1, b0)
		case b1 <= a0:
			entre(b1, a0)
		default:
			if b0 != a0 {
				entre(min(a0, b0), max(a0, b0))
			}
			if b1 != a1 {
				entre(min(a1, b1), max(a1, b1))
			}
		}
	}
	return tramos
}
