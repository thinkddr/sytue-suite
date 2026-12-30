// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package zona convierte lo que se señala en una foto en la línea que lo rodea: de un toque, lo
// que se le parece; de dos puntos, el borde que va del uno al otro; de unos píxeles cualesquiera,
// su contorno. Una línea pesa poco, vale igual en la previa y en el original, y se puede corregir.
package zona

import (
	"image"
	"math"
	"math/bits"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Punto son dos coordenadas; en fracciones de la foto, salvo donde diga que son píxeles.
type Punto [2]float64

const (
	// MaxPuntos es lo que puede gastar una zona de los puntos de la receta.
	MaxPuntos = 400
	// mota: un hueco o una mancha menor que esto, en píxeles, es ruido de la foto y no se rodea.
	mota = 24
)

// Parecida es la zona que se parece al color de `donde`: la que está unida a él o, sin `unida`,
// toda la foto. `tolerancia`, en 0..1; false si no queda ninguna. La misma cuenta que
// `editor/varita.ts`, con los casos de `testdata/varita.json`.
func Parecida(foto *image.NRGBA, donde Punto, tolerancia float64, unida bool) (model.Trazo, bool) {
	w, h := foto.Rect.Dx(), foto.Rect.Dy()
	x := min(w-1, max(0, int(math.Floor(donde[0]*float64(w)))))
	y := min(h-1, max(0, int(math.Floor(donde[1]*float64(h)))))
	dentro := parecidos(foto, x, y, tolerancia*255)
	if unida {
		soloUnidos(dentro, w, y*w+x)
	}
	return rodear(dentro, w, h, MaxPuntos)
}

// Rodear es la línea de lo que coge una máscara, con `maximo` puntos como mucho; false si no hay
// nada que rodear.
func Rodear(coge *image.Alpha, maximo int) (model.Trazo, bool) {
	w, h := coge.Rect.Dx(), coge.Rect.Dy()
	dentro := make([]uint8, w*h)
	for y := range h {
		for x, a := range coge.Pix[y*coge.Stride:][:w] {
			dentro[y*w+x] = a >> 7
		}
	}
	return rodear(dentro, w, h, maximo)
}

func rodear(dentro []uint8, w, h, maximo int) (model.Trazo, bool) {
	lineas := contornosDe(alisada(dentro, w, h), w, h)
	if len(lineas) == 0 {
		return model.Trazo{}, false
	}
	for fino := 0.75; ; fino *= 1.5 {
		var simples [][]Punto
		for _, l := range lineas {
			cerrada := Simplificada(append(slices.Clone(l), l[0]), fino)
			simples = append(simples, cerrada[:len(cerrada)-1])
		}
		puntos := unaSola(simples)
		if len(puntos) > maximo {
			continue
		}
		if len(puntos) < 3 {
			return model.Trazo{}, false
		}
		for i, p := range puntos {
			puntos[i] = Punto{p[0] / float64(w), p[1] / float64(h)}
		}
		return model.Trazo{Puntos: EnTrazo(puntos)}, true
	}
}

// parecidos son los píxeles que se separan de la media de alrededor de (x, y) menos de
// `lejos`. De lo que se transparenta cuenta lo que se ve: el color por lo que tapa, y lo que tapa.
func parecidos(foto *image.NRGBA, x, y int, lejos float64) []uint8 {
	w, h := foto.Rect.Dx(), foto.Rect.Dy()
	en := func(o, c int) float64 {
		v := float64(foto.Pix[o+c])
		if c < 3 {
			v = v * float64(foto.Pix[o+3]) / 255
		}
		return v
	}
	var media [4]float64
	n := 0.0
	for j := max(0, y-1); j <= min(h-1, y+1); j++ {
		for i := max(0, x-1); i <= min(w-1, x+1); i++ {
			for c := range media {
				media[c] += en(foto.PixOffset(i, j), c)
			}
			n++
		}
	}
	dentro := make([]uint8, w*h)
	for k := range dentro {
		o, cerca := foto.PixOffset(k%w, k/w), true
		for c := range media {
			cerca = cerca && math.Abs(en(o, c)-media[c]/n) <= lejos
		}
		if cerca {
			dentro[k] = 1
		}
	}
	dentro[y*w+x] = 1
	return dentro
}

// soloUnidos deja solo los que se alcanzan desde `inicio` sin salir de la zona.
func soloUnidos(dentro []uint8, w, inicio int) {
	dentro[inicio] = 2
	for cola := []int{inicio}; len(cola) > 0; {
		k := cola[len(cola)-1]
		cola = cola[:len(cola)-1]
		vecinos := [...]int{-1, -1, k - w, k + w}
		if k%w > 0 {
			vecinos[0] = k - 1
		}
		if k%w < w-1 {
			vecinos[1] = k + 1
		}
		for _, v := range vecinos {
			if v >= 0 && v < len(dentro) && dentro[v] == 1 {
				dentro[v] = 2
				cola = append(cola, v)
			}
		}
	}
	for k, v := range dentro {
		dentro[k] = v / 2
	}
}

// alisada es, en cada píxel, lo que sea la mayoría de los nueve de alrededor: el grano de la
// foto deja el borde a mordiscos, y rodearlos se comería los puntos de la receta.
func alisada(dentro []uint8, w, h int) []uint8 {
	lisa := make([]uint8, len(dentro))
	for y := range h {
		for x := range w {
			n, total := 0, 0
			for j := max(0, y-1); j <= min(h-1, y+1); j++ {
				for i := max(0, x-1); i <= min(w-1, x+1); i++ {
					n += int(dentro[j*w+i])
					total++
				}
			}
			if 2*n > total {
				lisa[y*w+x] = 1
			}
		}
	}
	return lisa
}

// ladosDePixel es hacia dónde va cada lado, en el sentido del reloj: este, sur, oeste y norte.
var ladosDePixel = [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

// contornosDe son las líneas que separan lo de dentro de lo de fuera, huecos incluidos, por
// las esquinas de los píxeles y de mayor a menor.
func contornosDe(dentro []uint8, w, h int) [][]Punto {
	ancho := w + 1
	salen := ladosQueSalen(dentro, w, h)
	type linea struct {
		puntos []Punto
		area   float64
	}
	var lineas []linea
	for k := range salen {
		for salen[k] != 0 {
			var l linea
			x, y, hacia := k%ancho, k/ancho, -1
			for {
				quedan := salen[y*ancho+x]
				d := ladoSiguiente(quedan, hacia)
				salen[y*ancho+x] = quedan &^ (1 << d)
				if d != hacia {
					l.puntos = append(l.puntos, Punto{float64(x), float64(y)})
				}
				dx, dy := ladosDePixel[d][0], ladosDePixel[d][1]
				l.area += float64(x*dy-y*dx) / 2
				x, y, hacia = x+dx, y+dy, d
				if y*ancho+x == k {
					break
				}
			}
			if l.area = math.Abs(l.area); l.area >= mota {
				lineas = append(lineas, l)
			}
		}
	}
	slices.SortStableFunc(lineas, func(a, b linea) int { return int(2 * (b.area - a.area)) })
	puntos := make([][]Punto, len(lineas))
	for i, l := range lineas {
		puntos[i] = l.puntos
	}
	return puntos
}

// ladosQueSalen apunta, de cada esquina, un bit por cada lado que sale de ella, con lo de
// dentro a su derecha.
func ladosQueSalen(dentro []uint8, w, h int) []uint8 {
	fuera := func(x, y int) bool { return x < 0 || y < 0 || x >= w || y >= h || dentro[y*w+x] == 0 }
	ancho := w + 1
	salen := make([]uint8, ancho*(h+1))
	for y := range h {
		for x := range w {
			if fuera(x, y) {
				continue
			}
			k := y*ancho + x
			if fuera(x, y-1) {
				salen[k] |= 1
			}
			if fuera(x+1, y) {
				salen[k+1] |= 2
			}
			if fuera(x, y+1) {
				salen[k+ancho+1] |= 4
			}
			if fuera(x-1, y) {
				salen[k+ancho] |= 8
			}
		}
	}
	return salen
}

// ladoSiguiente es por dónde se sigue. Donde se tocan dos por la esquina se sigue el mismo
// píxel: primero, a la derecha.
func ladoSiguiente(quedan uint8, hacia int) int {
	if hacia >= 0 {
		for _, giro := range [...]int{1, 0, 3} {
			if d := (hacia + giro) % 4; quedan&(1<<d) != 0 {
				return d
			}
		}
	}
	return bits.TrailingZeros8(quedan)
}

// unaSola junta todas las líneas en una: a cada una se va desde la primera y se vuelve por el
// mismo camino, que por la regla de par e impar no pinta nada.
func unaSola(lineas [][]Punto) []Punto {
	lineas = slices.DeleteFunc(lineas, func(l []Punto) bool { return len(l) < 3 })
	if len(lineas) < 2 {
		return slices.Concat(lineas...)
	}
	base := lineas[0][:1]
	una := slices.Concat(lineas[0], base)
	for _, l := range lineas[1:] {
		una = slices.Concat(una, l, l[:1], base)
	}
	return una
}
