// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
)

// porFilas reparte las filas entre los núcleos. Cada una se hace una vez y sin mirar a las
// demás, así que el resultado no depende del reparto.
func porFilas(h int, una func(y int)) { repartir(h, max(1, h/64), una) }

// repartir hace `cuantas` tareas, hasta `aLaVez` a la vez.
func repartir(cuantas, aLaVez int, una func(i int)) {
	n := min(runtime.GOMAXPROCS(0), aLaVez)
	if n <= 1 {
		for i := range cuantas {
			una(i)
		}
		return
	}
	var siguiente atomic.Int64
	var espera sync.WaitGroup
	for range n {
		espera.Go(func() {
			for {
				i := int(siguiente.Add(1)) - 1
				if i >= cuantas {
					return
				}
				una(i)
			}
		})
	}
	espera.Wait()
}

// desenfocar es un desenfoque gaussiano de desviación `sigma`, en píxeles, primero por filas
// y luego por columnas. Por debajo de 4 px, con la campana de verdad; por encima, con tres
// medias móviles seguidas, que se le parecen y cuestan lo mismo sea cual sea el radio. Las
// dos cambian de forma continua con `sigma`: si el radio se redondeara a píxeles, la previa
// y el original no saldrían iguales.
func desenfocar(src *image.NRGBA, sigma float64) *image.NRGBA {
	if sigma < 0.05 {
		return src
	}
	dst := image.NewNRGBA(image.Rect(0, 0, src.Rect.Dx(), src.Rect.Dy()))
	desenfocarEn(dst, src, sigma)
	return dst
}

func desenfocarEn(dst, src *image.NRGBA, sigma float64) {
	porLineas(src, dst, func(lin []float64, n int) []float64 { return desenfocarLinea(lin, n, 3, sigma) })
}

// porLineas cambia las filas de `src`, y luego las columnas de lo que sale, que queda en `dst`:
// `linea` recibe tres canales por muestra, y puede devolver los mismos números ya cambiados.
func porLineas(src, dst *image.NRGBA, linea func(lin []float64, n int) []float64) {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	enLinea := func(n int, de *image.NRGBA, inicio, salto int) {
		lin := make([]float64, 3*n)
		for i := range n {
			o := inicio + i*salto
			lin[3*i], lin[3*i+1], lin[3*i+2] = float64(de.Pix[o]), float64(de.Pix[o+1]), float64(de.Pix[o+2])
		}
		lin = linea(lin, n)
		for i := range n {
			o := inicio + i*salto
			for c := range 3 {
				dst.Pix[o+c] = uint8(min(255, math.Floor(lin[3*i+c]+0.5)))
			}
			dst.Pix[o+3] = de.Pix[o+3]
		}
	}
	porFilas(h, func(y int) { enLinea(w, src, y*src.Stride, 4) })
	porFilas(w, func(x int) { enLinea(h, dst, 4*x, dst.Stride) }) // cada columna se lee entera antes
}

// desenfocarLinea desenfoca `n` muestras de `cs` canales cada una.
func desenfocarLinea(lin []float64, n, cs int, sigma float64) []float64 {
	out := make([]float64, len(lin))
	if sigma < 4 {
		r := int(math.Ceil(3 * sigma))
		pesos, suma := make([]float64, r+1), 0.0
		for i := range pesos {
			pesos[i] = math.Exp(-float64(i*i) / (2 * sigma * sigma))
			suma += pesos[i]
			if i > 0 {
				suma += pesos[i]
			}
		}
		for i := range n {
			for c := range cs {
				t := lin[cs*i+c] * pesos[0]
				for k := 1; k <= r; k++ {
					t += (lin[cs*max(0, i-k)+c] + lin[cs*min(n-1, i+k)+c]) * pesos[k]
				}
				out[cs*i+c] = t / suma
			}
		}
		return out
	}
	// Media móvil de ancho no entero («extended box blur»): los dos extremos pesan menos.
	v := sigma * sigma / 3
	l := int(math.Floor((math.Sqrt(12*v+1) - 1) / 2))
	fl := float64(l)
	borde := (2*fl + 1) * (fl*(fl+1) - 3*v) / (6 * (v - (fl+1)*(fl+1)))
	for range 3 {
		mediaMovil(lin, out, n, cs, l, borde)
		lin, out = out, lin
	}
	return lin
}

// mediaMovil deja en `out` la media de cada muestra con las `l` de cada lado, y con las dos
// siguientes, que pesan `borde`.
func mediaMovil(lin, out []float64, n, cs, l int, borde float64) {
	ancho := 2*borde + 2*float64(l) + 1
	for c := range cs {
		suma := 0.0
		for k := -l; k <= l; k++ {
			suma += lin[cs*min(n-1, max(0, k))+c]
		}
		for i := range n {
			fuera := lin[cs*max(0, i-l-1)+c] + lin[cs*min(n-1, i+l+1)+c]
			out[cs*i+c] = (suma + borde*fuera) / ancho
			suma += lin[cs*min(n-1, i+l+1)+c] - lin[cs*max(0, i-l)+c]
		}
	}
}

// arrastrar es el desenfoque de movimiento: la media a lo largo de un segmento.
func arrastrar(src *image.NRGBA, largo, angulo float64) *image.NRGBA {
	sen, cos := math.Sincos(angulo * math.Pi / 180)
	return barrer(src, largo, func(d float64) [6]float64 { return [6]float64{1, 0, d * cos, 0, 1, d * sen} })
}

// barrer es la media de lo que cada píxel encuentra al recorrer `largo` píxeles de un camino:
// `donde` da la transformación afín que lo lleva a `d` de él. En pasadas de cuatro muestras
// cada vez más juntas, que hacen la de 64 con doce.
func barrer(src *image.NRGBA, largo float64, donde func(d float64) [6]float64) *image.NRGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	var libre *image.NRGBA // la de hace dos pasadas, que ya no se lee
	entrada := src
	for paso := largo / 4; paso > 0.125 && paso*64 > largo/4; paso /= 4 {
		dst := libre
		if dst == nil {
			dst = image.NewNRGBA(image.Rect(0, 0, w, h))
		}
		de := src
		var sitios [4][6]float64
		for i := range sitios {
			sitios[i] = donde((float64(i) - 1.5) * paso)
		}
		porFilas(h, func(y int) {
			var m [4]uint8
			for x := range w {
				var s [3]float64
				fx, fy := float64(x), float64(y)
				for i := range sitios {
					t := &sitios[i]
					bilineal(de, t[0]*fx+t[1]*fy+t[2], t[3]*fx+t[4]*fy+t[5], m[:])
					s[0], s[1], s[2] = s[0]+float64(m[0]), s[1]+float64(m[1]), s[2]+float64(m[2])
				}
				o := dst.PixOffset(x, y)
				for c := range 3 {
					dst.Pix[o+c] = uint8(math.Floor(s[c]/4 + 0.5))
				}
				dst.Pix[o+3] = de.Pix[o+3]
			}
		})
		if src != entrada {
			libre = src
		}
		src = dst
	}
	return src
}

// pixelar deja cada cuadro de `lado` píxeles con su color medio.
func pixelar(src *image.NRGBA, lado float64) *image.NRGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	n := max(1, int(math.Floor(lado+0.5)))
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	porFilas((h+n-1)/n, func(fila int) {
		y0, y1 := fila*n, min(h, fila*n+n)
		for x0 := 0; x0 < w; x0 += n {
			x1 := min(w, x0+n)
			var s [3]int
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					o := src.PixOffset(x, y)
					s[0], s[1], s[2] = s[0]+int(src.Pix[o]), s[1]+int(src.Pix[o+1]), s[2]+int(src.Pix[o+2])
				}
			}
			cuantos := float64((y1 - y0) * (x1 - x0))
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					o := dst.PixOffset(x, y)
					for c := range 3 {
						dst.Pix[o+c] = uint8(math.Floor(float64(s[c])/cuantos + 0.5))
					}
					dst.Pix[o+3] = src.Pix[o+3]
				}
			}
		}
	})
	return dst
}
