// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"runtime"
	"slices"
)

// Los filtros que alisan: lo que sale de cada píxel es alguna clase de media de los de
// alrededor. Los radios, en píxeles del marco.

// enCaja es la media de un cuadro, y no de una campana.
func (q *pintor) enCaja(src *image.NRGBA, radio float64) *image.NRGBA {
	dst := q.hoja(src.Rect)
	l := int(radio)
	porLineas(src, dst, func(lin []float64, n int) []float64 {
		out := make([]float64, len(lin))
		mediaMovil(lin, out, n, 3, l, radio-float64(l))
		return out
	})
	return dst
}

// sinCruzar alisa sin cruzar los bordes (la forma recursiva de la transformada de dominio de
// Gastal y Oliveira): lo que pesa un vecino baja con lo que cambia el color por el camino. Da
// lo que un desenfoque bilateral y cuesta lo mismo con cualquier radio.
func (q *pintor) sinCruzar(src *image.NRGBA, sigma, tolerancia float64) *image.NRGBA {
	if sigma < 0.05 {
		return src
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := q.hoja(src.Rect)
	de := src
	const vueltas = 3
	for i := range vueltas {
		s := sigma * math.Sqrt(3) * math.Pow(2, vueltas-1-float64(i)) / math.Sqrt(math.Pow(4, vueltas)-1)
		// Lo que cambia el color entre dos píxeles es un entero: hay 766 pesos posibles.
		var pesos [766]float64
		for d := range pesos {
			pesos[d] = math.Exp(-math.Sqrt2 / s * (1 + sigma/tolerancia*float64(d)/255))
		}
		linea := func(de *image.NRGBA, n, inicio, salto int) {
			lin, peso := make([]float64, 3*n), make([]float64, n)
			for i := range n {
				o := inicio + i*salto
				d := 0
				for c := range 3 {
					lin[3*i+c] = float64(de.Pix[o+c])
					if i > 0 {
						d += abs(int(src.Pix[o+c]) - int(src.Pix[o-salto+c]))
					}
				}
				peso[i] = pesos[d]
			}
			deIdaYVuelta(lin, peso)
			for i := range n {
				o := inicio + i*salto
				for c := range 3 {
					dst.Pix[o+c] = uint8(math.Floor(lin[3*i+c] + 0.5))
				}
				dst.Pix[o+3] = src.Pix[o+3]
			}
		}
		porFilas(h, func(y int) { linea(de, w, y*src.Stride, 4) })
		porFilas(w, func(x int) { linea(dst, h, 4*x, dst.Stride) })
		de = dst
	}
	return dst
}

// deIdaYVuelta le pega a cada color de una línea el de al lado, lo que diga `peso`, primero en
// un sentido y luego en el otro.
func deIdaYVuelta(lin, peso []float64) {
	n := len(peso)
	for i := 1; i < n; i++ {
		for c := range 3 {
			lin[3*i+c] += (lin[3*i-3+c] - lin[3*i+c]) * peso[i]
		}
	}
	for i := n - 2; i >= 0; i-- {
		for c := range 3 {
			lin[3*i+c] += (lin[3*i+3+c] - lin[3*i+c]) * peso[i+1]
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// mediana es la del cuadro de `r` píxeles a cada lado, canal a canal. Cada columna guarda lo
// que hay en ella contado por valores, de uno en uno y de dieciséis en dieciséis, y al pasar
// al píxel siguiente solo entra una y sale otra (Perreault y Hébert): cuesta lo mismo con
// cualquier radio.
func (q *pintor) mediana(src *image.NRGBA, r int) *image.NRGBA {
	if r < 1 {
		return src
	}
	h := src.Rect.Dy()
	dst := q.hoja(src.Rect)
	n := min(runtime.GOMAXPROCS(0), max(1, h/(2*r+32)))
	repartir(3*n, 3*n, func(i int) {
		medianaDeFranja(src, dst, r, i%3, i/3*h/n, (i/3+1)*h/n)
	})
	for o := 3; o < len(src.Pix); o += 4 {
		dst.Pix[o] = src.Pix[o]
	}
	return dst
}

// cuentas son los valores de un canal que hay en las filas de alrededor, columna a columna: de
// uno en uno y de dieciséis en dieciséis.
type cuentas struct {
	src    *image.NRGBA
	canal  int
	fina   [][256]uint16
	gruesa [][16]uint16
}

// sumar cuenta con una fila más, o con una menos si `cuanto` es menos uno.
func (k *cuentas) sumar(y int, cuanto uint16) {
	pix := k.src.Pix[min(k.src.Rect.Dy()-1, max(0, y))*k.src.Stride+k.canal:]
	for x := range k.fina {
		v := pix[4*x]
		k.fina[x][v] += cuanto
		k.gruesa[x][v>>4] += cuanto
	}
}

func (k *cuentas) columna(x int) int { return min(len(k.fina)-1, max(0, x)) }

// trozo son las dieciséis cuentas finas de un tramo, sumadas hasta una columna.
type trozo struct {
	v     [16]uint32
	hasta int
}

// alDia lo deja con las columnas de `r` a cada lado de x.
func (t *trozo) alDia(k *cuentas, tramo, x, r int) {
	desde := t.hasta + 1
	if t.hasta < x-r { // más lejos de lo que mide el cuadro: de cero sale antes
		clear(t.v[:])
		desde = x - r
	}
	for j := desde; j <= x+r; j++ {
		for i, v := range k.fina[k.columna(j)][16*tramo : 16*tramo+16] {
			t.v[i] += uint32(v)
		}
		if desde > x-r {
			for i, v := range k.fina[k.columna(j-2*r-1)][16*tramo : 16*tramo+16] {
				t.v[i] -= uint32(v)
			}
		}
	}
	t.hasta = x + r
}

// pasar es el primer sitio en el que lo contado, desde `suma`, pasa de la mitad.
func pasar(v *[16]uint32, suma, mitad uint32) (int, uint32) {
	i := 0
	for ; suma+v[i] <= mitad; i++ {
		suma += v[i]
	}
	return i, suma
}

func medianaDeFranja(src, dst *image.NRGBA, r, canal, y0, y1 int) {
	w := src.Rect.Dx()
	k := &cuentas{src: src, canal: canal, fina: make([][256]uint16, w), gruesa: make([][16]uint16, w)}
	for y := y0 - r; y <= y0+r; y++ {
		k.sumar(y, 1)
	}
	mitad := uint32((2*r+1)*(2*r+1)) / 2 //nolint:gosec // el radio es de cientos
	for y := y0; y < y1; y++ {
		if y > y0 {
			k.sumar(y-r-1, ^uint16(0)) // menos uno
			k.sumar(y+r, 1)
		}
		var todo [16]uint32
		var trozos [16]trozo
		for i := range trozos {
			trozos[i].hasta = -2*r - 2
		}
		for x := -r; x <= r; x++ {
			for i, v := range &k.gruesa[k.columna(x)] {
				todo[i] += uint32(v)
			}
		}
		salida := dst.Pix[y*dst.Stride+canal:]
		for x := range w {
			if x > 0 {
				entra, sale := &k.gruesa[k.columna(x+r)], &k.gruesa[k.columna(x-r-1)]
				for i := range todo {
					todo[i] += uint32(entra[i]) - uint32(sale[i])
				}
			}
			tramo, suma := pasar(&todo, 0, mitad)
			t := &trozos[tramo]
			t.alDia(k, tramo, x, r)
			v, _ := pasar(&t.v, suma, mitad)
			salida[4*x] = uint8(16*tramo + v) //nolint:gosec // cada uno es de 0 a 15
		}
	}
}

// extremo es lo más claro, o lo más oscuro, de lo que hay a `r` píxeles, canal a canal. Redondo
// es un octógono: dos lados rectos y dos en diagonal.
func (q *pintor) extremo(src *image.NRGBA, r int, claro, redondo bool) *image.NRGBA {
	if r < 1 {
		return src
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := q.hoja(src.Rect)
	copy(dst.Pix, src.Pix)
	diagonal := 0
	if redondo {
		diagonal = int(math.Round(float64(r) * (1 - 1/math.Sqrt2)))
	}
	recto := r - 2*diagonal
	enLinea := func(inicio, salto, n, r int) {
		if r < 1 {
			return
		}
		lin := make([]uint8, 3*n)
		for c := range 3 {
			for i := range n {
				lin[i] = dst.Pix[inicio+i*salto+c]
			}
			for i, v := range extremoDeLinea(lin, n, r, claro) {
				dst.Pix[inicio+i*salto+c] = v
			}
		}
	}
	porFilas(h, func(y int) { enLinea(y*dst.Stride, 4, w, recto) })
	porFilas(w, func(x int) { enLinea(4*x, dst.Stride, h, recto) })
	if diagonal < 1 {
		return dst
	}
	// Las diagonales empiezan en la primera fila o en una de las columnas de los lados.
	porFilas(w+h-1, func(i int) {
		x, y := max(0, i-h+1), max(0, h-1-i)
		enLinea(y*dst.Stride+4*x, dst.Stride+4, min(w-x, h-y), diagonal)
	})
	porFilas(w+h-1, func(i int) {
		x, y := min(i, w-1), max(0, i-w+1)
		enLinea(y*dst.Stride+4*x, dst.Stride-4, min(x+1, h-y), diagonal)
	})
	return dst
}

// extremoDeLinea usa lo que sobra de `lin` para sus cuentas, y devuelve un trozo de él: el
// extremo desde el principio y desde el final de cada tramo del tamaño de la ventana (Van Herk).
func extremoDeLinea(lin []uint8, n, r int, claro bool) []uint8 {
	de := func(a, b uint8) uint8 { return min(a, b) }
	if claro {
		de = func(a, b uint8) uint8 { return max(a, b) }
	}
	tramo := 2*r + 1
	v, antes, luego := lin[:n], lin[n:2*n], lin[2*n:3*n]
	for i, x := range v {
		if i%tramo == 0 {
			antes[i] = x
		} else {
			antes[i] = de(antes[i-1], x)
		}
	}
	for i := n - 1; i >= 0; i-- {
		if i == n-1 || (i+1)%tramo == 0 {
			luego[i] = v[i]
		} else {
			luego[i] = de(luego[i+1], v[i])
		}
	}
	for i := range v {
		switch a, b := i-r, min(n-1, i+r); {
		case a <= 0: // cabe en el primer tramo
			v[i] = antes[b]
		case a/tramo == b/tramo: // y aquí, en el último
			v[i] = luego[a]
		default:
			v[i] = de(luego[a], antes[b])
		}
	}
	return v
}

// conPesos es la suma de cada píxel y los de al lado, cada uno con el suyo: nueve o veinticinco.
// Si no suman cero, se reparten para que un color liso se quede como está.
func (q *pintor) conPesos(src *image.NRGBA, pesos []float64, lejos, mas float64) *image.NRGBA {
	lado := 3
	if len(pesos) > 9 {
		lado = 5
	}
	suma := 0.0
	for _, p := range pesos {
		suma += p
	}
	if math.Abs(suma) < 1e-6 {
		suma = 1
	}
	return q.deCada(src, func(x, y float64, c *rgb) {
		*c = rgb{255 * mas, 255 * mas, 255 * mas}
		o := src.PixOffset(int(x), int(y))
		for i, p := range pesos {
			if p == 0 {
				continue
			}
			var m [4]uint8
			bilineal(src, x+float64(i%lado-lado/2)*lejos, y+float64(i/lado-lado/2)*lejos, m[:])
			for j := range c {
				// Uno transparente no tiene color: en su lugar cuenta el del centro.
				v := float64(src.Pix[o+j])
				c[j] += p / suma * (v + (float64(m[j])-v)*float64(m[3])/255)
			}
		}
	})
}

// deCada hace una imagen con el color que dé `f` en cada píxel, de 0 a 255, y la opacidad que
// tenía.
func (q *pintor) deCada(src *image.NRGBA, f func(x, y float64, c *rgb)) *image.NRGBA {
	dst := q.hoja(src.Rect)
	porFilas(dst.Rect.Dy(), func(y int) {
		var c rgb
		for x := range dst.Rect.Dx() {
			o := dst.PixOffset(x, y)
			f(float64(x), float64(y), &c)
			for i := range c {
				dst.Pix[o+i] = uint8(min(255, max(0, math.Floor(c[i]+0.5))))
			}
			dst.Pix[o+3] = src.Pix[src.PixOffset(x, y)+3]
		}
	})
	return dst
}

// segun desenfoca cada punto lo que diga `cuanto`, de 0 a 1 de `sigma`: entre dos fotos
// desenfocadas, cada una el doble que la de antes. Las muy borrosas se guardan más pequeñas, que
// no se nota: a tamaño real, una foto de 40 Mpx tardaba minutos.
func (q *pintor) segun(src *image.NRGBA, sigma float64, cuanto func(x, y float64) float64) *image.NRGBA {
	if sigma < 0.05 {
		return src
	}
	escalera := []peldanyo{{m: src, f: 1}}
	media := src
	f := 1.0
	for _, s := range tamanyosHasta(sigma) {
		for s >= 2.5*f {
			media, f = q.aLaMitad(media), 2*f
		}
		// Reducirla y volver a ampliarla ya desenfoca un poco.
		m := q.hoja(media.Rect)
		desenfocarEn(m, media, math.Sqrt(s*s/(f*f)-(1-1/(f*f))/4))
		escalera = append(escalera, peldanyo{m: m, f: f, sigma: s})
	}
	return q.deCada(src, func(x, y float64, c *rgb) {
		z := cuanto(x+0.5, y+0.5) * sigma
		n := 1
		for n < len(escalera)-1 && z > escalera[n].sigma {
			n++
		}
		a, b := &escalera[n-1], &escalera[n]
		// Mezclar dos campanas se parece a la de en medio si se reparten las varianzas.
		k := min(1, (z*z-a.sigma*a.sigma)/(b.sigma*b.sigma-a.sigma*a.sigma))
		if *c = a.en(x, y); k > 0 {
			d := b.en(x, y)
			for i := range c {
				c[i] += (d[i] - c[i]) * k
			}
		}
	})
}

// peldanyo es una foto desenfocada `sigma` y reducida `f` veces.
type peldanyo struct {
	m        *image.NRGBA
	f, sigma float64
}

func (p *peldanyo) en(x, y float64) (c rgb) {
	if p.f == 1 {
		o := p.m.PixOffset(int(x), int(y))
		return rgb{float64(p.m.Pix[o]), float64(p.m.Pix[o+1]), float64(p.m.Pix[o+2])}
	}
	w, h := p.m.Rect.Dx(), p.m.Rect.Dy()
	x, y = min(float64(w-1), max(0, (x+0.5)/p.f-0.5)), min(float64(h-1), max(0, (y+0.5)/p.f-0.5))
	i, j := int(x), int(y)
	fx, fy := x-float64(i), y-float64(j)
	o := p.m.PixOffset(i, j)
	alLado, abajo := 4*min(1, w-1-i), p.m.Stride*min(1, h-1-j)
	for e := range c {
		en := func(o int) float64 { return float64(p.m.Pix[o+e]) }
		a, b := en(o)+(en(o+alLado)-en(o))*fx, en(o+abajo)+(en(o+abajo+alLado)-en(o+abajo))*fx
		c[e] = a + (b-a)*fy
	}
	return c
}

// aLaMitad es la media de cada cuatro píxeles.
func (q *pintor) aLaMitad(src *image.NRGBA) *image.NRGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := q.hoja(image.Rect(0, 0, (w+1)/2, (h+1)/2))
	porFilas(dst.Rect.Dy(), func(y int) {
		arriba, abajo := src.Pix[2*y*src.Stride:], src.Pix[min(h-1, 2*y+1)*src.Stride:]
		for x := range dst.Rect.Dx() {
			i, j := 8*x, 4*min(w-1, 2*x+1)
			for c := range 4 {
				suma := int(arriba[i+c]) + int(arriba[j+c]) + int(abajo[i+c]) + int(abajo[j+c])
				dst.Pix[y*dst.Stride+4*x+c] = uint8((suma + 2) / 4) //nolint:gosec // la media de cuatro bytes
			}
		}
	})
	return dst
}

// tamanyosHasta son los desenfoques de [pintor.segun]: el último, y la mitad de cada uno
// mientras se note.
func tamanyosHasta(sigma float64) (s []float64) {
	for x := sigma; x > 0.7 || len(s) == 0; x /= 2 {
		s = append(s, x)
	}
	slices.Reverse(s)
	return s
}
