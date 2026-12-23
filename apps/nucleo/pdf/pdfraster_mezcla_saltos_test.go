// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"math/rand/v2"
	"testing"
)

// sinTintas pinta para la pantalla.
var sinTintas = &rasterizador{}

// excluirCapa salta lo transparente de cuatro en cuatro píxeles, y lo que pinta
// tiene que ser lo mismo que componiendo píxel a píxel. El oráculo es la propia
// función llamada con una zona de 1×1 por cada píxel: con un solo píxel de ancho
// el salto no entra nunca, y lo que hace en cada uno no depende de los vecinos.
// Las capas llevan tramos transparentes de cualquier largo y en cualquier
// alineación, y las imágenes empiezan fuera del origen, que es donde un salto mal
// contado se come o repite un píxel.
func TestExcluirCapaSaltaLoTransparenteSinCambiarNada(t *testing.T) {
	rng := rand.New(rand.NewPCG(1905, 4))
	modos := []string{"", "multiply", "difference", "hue"}
	for caso := range 400 {
		org := image.Pt(rng.IntN(7)-3, rng.IntN(7)-3)
		w, h := 1+rng.IntN(41), 1+rng.IntN(5)
		marco := image.Rectangle{Min: org, Max: org.Add(image.Pt(w, h))}
		dst := rgbaPremultiplicadaAlAzar(rng, marco, 0)
		capa := rgbaPremultiplicadaAlAzar(rng, marco, 0.1+0.85*rng.Float64())
		var fondo *image.RGBA
		if rng.IntN(2) == 0 {
			fondo = rgbaPremultiplicadaAlAzar(rng, marco, 0.3)
		}
		var mascara *image.Alpha
		if rng.IntN(3) == 0 {
			mascara = image.NewAlpha(marco)
			for i := range mascara.Pix {
				mascara.Pix[i] = byte(rng.IntN(256))
			}
		}
		forma := formaCapa{amax: float64(1 + rng.IntN(255))}
		if rng.IntN(3) == 0 {
			forma = formaCapa{m: image.NewAlpha(marco)}
			for i := range forma.m.Pix {
				forma.m.Pix[i] = byte(rng.IntN(256))
			}
		}
		x0, y0 := org.X+rng.IntN(w), org.Y+rng.IntN(h)
		zona := image.Rect(x0, y0, x0+1+rng.IntN(org.X+w-x0), y0+1+rng.IntN(org.Y+h-y0))
		modo := modos[rng.IntN(len(modos))]
		alfa := rng.Float64() * 1.2

		dstA, capaA := clonarRGBA(dst), clonarRGBA(capa)
		excluirCapa(dstA, capaA, fondo, forma, sinTintas.fusionDe(modo, ningunaLibre), alfa, mascara, zona)
		dstB, capaB := clonarRGBA(dst), clonarRGBA(capa)
		for y := zona.Min.Y; y < zona.Max.Y; y++ {
			for x := zona.Min.X; x < zona.Max.X; x++ {
				excluirCapa(dstB, capaB, fondo, forma, sinTintas.fusionDe(modo, ningunaLibre), alfa, mascara, image.Rect(x, y, x+1, y+1))
			}
		}
		if !bytes.Equal(dstA.Pix, dstB.Pix) || !bytes.Equal(capaA.Pix, capaB.Pix) {
			t.Fatalf("caso %d (%v, zona %v, %s): componer la zona entera no da lo mismo que píxel a píxel", caso, marco, zona, modo)
		}
	}
}

// excluirCapa copia sin cuenta los píxeles opacos cuando no hay máscara ni
// opacidad y el modo es el normal. El oráculo es la cuenta entera, como estaba
// antes del atajo: capas con muchos píxeles opacos, con fondo y sin él, con la
// forma de la capa o la del alfa mayor, en modo normal y en los que mezclan, con
// opacidad 1 y menor, y con máscara o sin ella, que es cuando el atajo no vale.
func TestExcluirCapaCopiaLosOpacosComoLaCuenta(t *testing.T) {
	rng := rand.New(rand.NewPCG(4, 1905))
	modos := []string{"", "multiply", "difference", "hue"}
	for caso := range 600 {
		org := image.Pt(rng.IntN(7)-3, rng.IntN(7)-3)
		w, h := 1+rng.IntN(41), 1+rng.IntN(5)
		marco := image.Rectangle{Min: org, Max: org.Add(image.Pt(w, h))}
		dst := rgbaPremultiplicadaAlAzar(rng, marco, 0.2)
		capa := rgbaPremultiplicadaAlAzar(rng, marco, 0.4*rng.Float64())
		for i := 3; i < len(capa.Pix); i += 4 {
			if rng.IntN(2) == 0 {
				capa.Pix[i] = 0xff
			}
		}
		var fondo *image.RGBA
		if rng.IntN(2) == 0 {
			fondo = rgbaPremultiplicadaAlAzar(rng, marco, 0.3)
		}
		var mascara *image.Alpha
		if rng.IntN(4) == 0 {
			mascara = image.NewAlpha(marco)
			for i := range mascara.Pix {
				mascara.Pix[i] = byte(rng.IntN(256))
			}
		}
		forma := formaDeCapa(nivelCapa{capa: capa}, marco)
		if rng.IntN(5) == 0 {
			// Un alfa mayor que no es el de la zona: no pasa, pero el atajo no
			// debe suponerlo.
			forma = formaCapa{amax: float64(1 + rng.IntN(255))}
		}
		if rng.IntN(3) == 0 {
			forma = formaCapa{m: image.NewAlpha(marco)}
			for i := range forma.m.Pix {
				forma.m.Pix[i] = byte(rng.IntN(256))
			}
		}
		modo := ""
		if rng.IntN(3) == 0 {
			modo = modos[rng.IntN(len(modos))]
		}
		alfa := 1.0
		if rng.IntN(4) == 0 {
			alfa = rng.Float64() * 1.2
		}

		dstA, capaA := clonarRGBA(dst), clonarRGBA(capa)
		excluirCapa(dstA, capaA, fondo, forma, sinTintas.fusionDe(modo, ningunaLibre), alfa, mascara, marco)
		dstB, capaB := clonarRGBA(dst), clonarRGBA(capa)
		excluirCapaConLaCuenta(dstB, capaB, fondo, forma, modo, alfa, mascara, marco)
		if !bytes.Equal(dstA.Pix, dstB.Pix) || !bytes.Equal(capaA.Pix, capaB.Pix) {
			t.Fatalf("caso %d (%v, modo %q, alfa %v, máscara %v, fondo %v): el atajo no da lo mismo que la cuenta",
				caso, marco, modo, alfa, mascara != nil, fondo != nil)
		}
	}
}

// excluirCapaConLaCuenta es excluirCapa sin atajos: cada píxel con alfa pasa
// por la cuenta entera.
func excluirCapaConLaCuenta(dst, capa, fondo *image.RGBA, forma formaCapa, modo string, alfa float64, mascara *image.Alpha, zona image.Rectangle) {
	como := sinTintas.fusionDe(modo, ningunaLibre)
	alfa = acotar01(alfa)
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		for x := zona.Min.X; x < zona.Max.X; x++ {
			o := capa.PixOffset(x, y)
			a := capa.Pix[o+3]
			if a == 0 {
				continue
			}
			var b [4]byte
			if fondo != nil {
				f := fondo.PixOffset(x, y)
				copy(b[:], fondo.Pix[f:f+4])
			}
			s := max(forma.en(x, y, a), float64(a)/255)
			am := alfa * valorDeMascara(mascara, x, y) / s
			k := sobreElFondo(b, capa.Pix[o:o+4:o+4], am, como)
			d := dst.PixOffset(x, y)
			for c := range 4 {
				dst.Pix[d+c] = byteDe((1-s)*float64(dst.Pix[d+c])/255 + s*k[c])
			}
			capa.Pix[o], capa.Pix[o+1], capa.Pix[o+2], capa.Pix[o+3] = 0, 0, 0, 0
		}
	}
}

// formaDeCapa deja de buscar en cuanto encuentra un alfa de 255, y lo que da
// tiene que ser el mayor de la zona, esté donde esté: el 254 primero no basta.
func TestFormaDeCapaDaElAlfaMayor(t *testing.T) {
	rng := rand.New(rand.NewPCG(77, 1905))
	for caso := range 300 {
		marco := image.Rect(-2, 3, 1+rng.IntN(30), 4+rng.IntN(9))
		capa := image.NewRGBA(marco)
		for i := 3; i < len(capa.Pix); i += 4 {
			if rng.IntN(4) == 0 {
				capa.Pix[i] = byte(250 + rng.IntN(6))
			}
		}
		x0, y0 := marco.Min.X+rng.IntN(marco.Dx()), marco.Min.Y+rng.IntN(marco.Dy())
		zona := image.Rect(x0, y0, x0+1+rng.IntN(marco.Max.X-x0), y0+1+rng.IntN(marco.Max.Y-y0))
		var esperado byte
		for y := zona.Min.Y; y < zona.Max.Y; y++ {
			for x := zona.Min.X; x < zona.Max.X; x++ {
				esperado = max(esperado, capa.RGBAAt(x, y).A)
			}
		}
		if got := formaDeCapa(nivelCapa{capa: capa}, zona).amax; got != float64(esperado) {
			t.Fatalf("caso %d (zona %v): amax %v, se esperaba %d", caso, zona, got, esperado)
		}
	}
}

// rgbaPremultiplicadaAlAzar da una imagen de colores válidos (ningún canal por
// encima del alfa) con una fracción de píxeles transparentes, en tramos de
// cualquier largo.
func rgbaPremultiplicadaAlAzar(rng *rand.Rand, r image.Rectangle, transparente float64) *image.RGBA {
	m := image.NewRGBA(r)
	hueco := false
	for i := 0; i < len(m.Pix); i += 4 {
		if rng.IntN(5) == 0 {
			hueco = rng.Float64() < transparente
		}
		if hueco {
			continue
		}
		a := 1 + rng.IntN(255)
		if rng.IntN(3) == 0 {
			a = 255
		}
		for c := range 3 {
			m.Pix[i+c] = byte(rng.IntN(a + 1))
		}
		m.Pix[i+3] = byte(a)
	}
	return m
}

func clonarRGBA(m *image.RGBA) *image.RGBA {
	c := *m
	c.Pix = bytes.Clone(m.Pix)
	return &c
}
