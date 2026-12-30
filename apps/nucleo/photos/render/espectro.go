// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"math/bits"
	"math/cmplx"
	"slices"
)

// ladoDeEspectro es el de los cuadros en los que se mira la foto y el de la imagen que sale.
const ladoDeEspectro = 512

// Espectro dibuja las ondas que hay en una foto: en el centro, la de cero; a la derecha las que
// van a lo ancho y abajo las que van a lo alto, cada vez más finas hacia fuera. Lo que se repite
// —la trama de un escaneo, el muaré— sale como un punto claro. El borde es una onda de dos
// píxeles: cuántas son, de lado a lado, lo dice [Encuadre.Ondas].
func Espectro(img image.Image) *image.NRGBA {
	suma, n, _ := Potencias(NRGBA(img), ladoDeEspectro, math.MaxInt, func(p []uint8) float64 {
		return luminancia(float64(p[0]), float64(p[1]), float64(p[2])) * float64(p[3]) / 255
	})
	return enLogaritmo(suma, n)
}

// Potencias suma lo que hay de cada onda en cuadros de n píxeles de lado —`lado`, o menos si la foto es
// pequeña—: en y*n+x, la de x vueltas a lo ancho del cuadro e y a lo alto. `luz` es lo que se mira de
// cada píxel, de 0 a 255, y `cuadros`, los que se miran como mucho en cada sentido.
//
// Es la transformada de muchos cuadros a medio tapar (Welch): así una trama se ve aunque esté solo en
// una parte.
func Potencias(m *image.NRGBA, lado, cuadros int, luz func(pix []uint8) float64) (suma []float64, n, cuantos int) {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	n = 16
	for n < lado && 2*n <= min(w, h) {
		n *= 2
	}
	// Sin apagar los bordes de cada cuadro, el salto de uno al siguiente sale como una cruz.
	ventana := make([]float64, n)
	for i := range ventana {
		ventana[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n))
	}
	enCada := func(mide int) (int, func(i int) int) {
		caben := max(1, 2*mide/n-1)
		if caben <= cuadros {
			return caben, func(i int) int { return i * n / 2 }
		}
		return cuadros, func(i int) int { return i * (mide - n) / max(1, cuadros-1) }
	}
	cols, enX := enCada(w)
	filas, enY := enCada(h)
	porFila := make([][]float64, filas)
	porFilas(filas, func(j int) {
		suma, cuadro, columna := make([]float64, n*n), make([]complex128, n*n), make([]complex128, n)
		for i := range cols {
			for y := range n {
				for x := range n {
					p := m.Pix[m.PixOffset(m.Rect.Min.X+min(w-1, enX(i)+x), m.Rect.Min.Y+min(h-1, enY(j)+y)):][:4]
					cuadro[y*n+x] = complex(luz(p)*ventana[x]*ventana[y], 0)
				}
				transformar(cuadro[y*n : (y+1)*n])
			}
			for x := range n {
				for y := range n {
					columna[y] = cuadro[y*n+x]
				}
				transformar(columna)
				for y, v := range columna {
					suma[y*n+x] += real(v)*real(v) + imag(v)*imag(v)
				}
			}
		}
		porFila[j] = suma
	})
	suma = porFila[0]
	for _, otra := range porFila[1:] {
		for i, v := range otra {
			suma[i] += v
		}
	}
	return suma, n, cols * filas
}

// enLogaritmo pinta de negro a blanco unas potencias, con la frecuencia cero en el centro. La
// luz de la foto se queda fuera de la cuenta: con ella, lo demás no se vería.
func enLogaritmo(potencia []float64, n int) *image.NRGBA {
	blanco := 0.0
	for i, v := range potencia {
		potencia[i] = math.Log(v + 1)
		// La ventana reparte cada onda entre las de al lado: la de cero llega a sus vecinas.
		if x, y := (i%n+1)%n, (i/n+1)%n; x > 2 || y > 2 {
			blanco = max(blanco, potencia[i])
		}
	}
	negro := slices.Sorted(slices.Values(potencia))[len(potencia)/20]
	out := image.NewNRGBA(image.Rect(0, 0, n, n))
	for i, v := range potencia {
		x, y := (i%n+n/2)%n, (i/n+n/2)%n
		gris := a8((v - negro) / max(1e-6, blanco-negro))
		copy(out.Pix[out.PixOffset(x, y):], []uint8{gris, gris, gris, 255})
	}
	return out
}

// transformar es la rápida de Fourier, en su sitio; `v` mide una potencia de dos.
func transformar(v []complex128) {
	n := len(v)
	for i := range v {
		if j := int(bits.Reverse32(uint32(i)) >> (32 - bits.Len(uint(n-1)))); j > i { //nolint:gosec // 512 como mucho
			v[i], v[j] = v[j], v[i]
		}
	}
	for lado := 2; lado <= n; lado *= 2 {
		giro := cmplx.Rect(1, -2*math.Pi/float64(lado))
		for i := 0; i < n; i += lado {
			k := complex(1, 0)
			for j := i; j < i+lado/2; j++ {
				a, b := v[j], v[j+lado/2]*k
				v[j], v[j+lado/2] = a+b, a-b
				k *= giro
			}
		}
	}
}
