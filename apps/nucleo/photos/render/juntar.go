// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"image/color"
	"math"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// canales son los nombres de los de cada espacio, en una fórmula de [domain.PasoAplicar]; los de
// la otra foto llevan delante una s. El último es siempre lo que tapa el píxel.
var canales = [...][]string{
	domain.EspacioRGB:  {"r", "g", "b", "o"},
	domain.EspacioGris: {"l", "o"},
	domain.EspacioCMYK: {"c", "m", "y", "k", "o"},
	domain.EspacioLab:  {"l", "a", "b", "o"},
}

// VariablesDeAplicar son las que puede usar una fórmula en ese espacio: primero el color de
// debajo, que es lo que cambia, y luego el de la otra foto.
func VariablesDeAplicar(espacio int) []string {
	suyos := canales[min(max(0, espacio), len(canales)-1)]
	todos := append([]string(nil), suyos...)
	for _, c := range suyos {
		todos = append(todos, "s"+c)
	}
	return todos
}

// juntar aplica la fórmula de una capa a cada píxel con el de la otra foto, o consigo mismo.
func (q *pintor) juntar(p domain.Paso) func(*image.NRGBA) *image.NRGBA {
	f, err := LeerFormula(p)
	if err != nil {
		return func(src *image.NRGBA) *image.NRGBA { return src }
	}
	espacio := int(p.Params["espacio"])
	n := len(canales[espacio])
	return func(src *image.NRGBA) *image.NRGBA {
		otra := src
		if p.Foto != "" {
			if otra = q.enElMarco(p, int(p.Params["encaje"])); otra == nil {
				return src
			}
		}
		dst := q.hoja(src.Rect)
		porFilas(src.Rect.Dy(), func(y int) {
			m := f.Memoria()
			for x := range src.Rect.Dx() {
				o := src.PixOffset(x, y)
				aEspacio(espacio, src.Pix[o:o+4], m[:n])
				aEspacio(espacio, otra.Pix[otra.PixOffset(x, y):][:4], m[n:2*n])
				f.Hacer(m)
				deEspacio(espacio, m[:n], dst.Pix[o:o+4])
			}
		})
		return dst
	}
}

// aEspacio pasa un píxel a los canales de un espacio, todos de 0 a 1. En Lab, el gris es a = b =
// 0,5; en CMYK, sin perfil: todo lo negro que se pueda.
func aEspacio(espacio int, pix []uint8, en []float64) {
	enEspacio(espacio, rgb{float64(pix[0]) / 255, float64(pix[1]) / 255, float64(pix[2]) / 255}, en)
	en[len(en)-1] = float64(pix[3]) / 255
}

// EnEspacio es un color en los canales de un espacio, sin lo que tapa, como los mira una fórmula.
func EnEspacio(espacio int, c color.NRGBA) []float64 {
	en := make([]float64, len(canales[espacio])-1)
	enEspacio(espacio, deOcho(c), en)
	return en
}

// EnTSL es el tono (de 0 a 360), la saturación y la luminosidad de un color.
func EnTSL(c color.NRGBA) (h, s, l float64) {
	h, s, l, _ = aTSL(deOcho(c))
	return h, s, l
}

func deOcho(c color.NRGBA) rgb {
	return rgb{float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255}
}

func enEspacio(espacio int, c rgb, en []float64) {
	switch espacio {
	case domain.EspacioGris:
		en[0] = luminancia(c[0], c[1], c[2])
	case domain.EspacioCMYK:
		blanco := max(c[0], c[1], c[2])
		for i := range c {
			en[i] = 0
			if blanco > 0 {
				en[i] = 1 - c[i]/blanco
			}
		}
		en[3] = 1 - blanco
	case domain.EspacioLab:
		c = aLab(c)
		copy(en, c[:])
	default:
		copy(en, c[:])
	}
}

func deEspacio(espacio int, de []float64, pix []uint8) {
	var c rgb
	switch espacio {
	case domain.EspacioGris:
		c = rgb{de[0], de[0], de[0]}
	case domain.EspacioCMYK:
		for i := range c {
			c[i] = (1 - de[i]) * (1 - de[3])
		}
	case domain.EspacioLab:
		c = deLab(rgb{de[0], de[1], de[2]})
	default:
		copy(c[:], de)
	}
	pix[0], pix[1], pix[2], pix[3] = a8(c[0]), a8(c[1]), a8(c[2]), a8(de[len(de)-1])
}

// El blanco de sRGB (D65), y la matriz que lleva su luz a XYZ dividida por él.
var (
	aXYZ = matriz{
		0.4124564 / 0.95047, 0.3575761 / 0.95047, 0.1804375 / 0.95047,
		0.2126729, 0.7151522, 0.0721750,
		0.0193339 / 1.08883, 0.1191920 / 1.08883, 0.9503041 / 1.08883,
	}
	deXYZ = func() matriz {
		m := aXYZ.Inversa()
		d := aXYZ[0]*m[0] + aXYZ[1]*m[3] + aXYZ[2]*m[6]
		for i := range m {
			m[i] /= d
		}
		return m
	}()
)

const (
	codoDeLab = 6.0 / 29
	anchoDeAB = 255.0 // de −128 a 127, como en un fichero de ocho bits
	medioDeAB = 128.0
)

func aLab(c rgb) rgb {
	for i := range c {
		if c[i] <= 0.04045 {
			c[i] /= 12.92
		} else {
			c[i] = math.Pow((c[i]+0.055)/1.055, 2.4)
		}
	}
	c = porMatriz(&aXYZ, c)
	for i := range c {
		if c[i] > codoDeLab*codoDeLab*codoDeLab {
			c[i] = math.Cbrt(c[i])
		} else {
			c[i] = c[i]/(3*codoDeLab*codoDeLab) + 4.0/29
		}
	}
	return rgb{
		1.16*c[1] - 0.16,
		(500*(c[0]-c[1]) + medioDeAB) / anchoDeAB,
		(200*(c[1]-c[2]) + medioDeAB) / anchoDeAB,
	}
}

func deLab(c rgb) rgb {
	y := (c[0] + 0.16) / 1.16
	c = rgb{y + (c[1]*anchoDeAB-medioDeAB)/500, y, y - (c[2]*anchoDeAB-medioDeAB)/200}
	for i := range c {
		if c[i] > codoDeLab {
			c[i] = c[i] * c[i] * c[i]
		} else {
			c[i] = 3 * codoDeLab * codoDeLab * (c[i] - 4.0/29)
		}
	}
	c = porMatriz(&deXYZ, c)
	for i := range c {
		if c[i] <= 0.0031308 {
			c[i] *= 12.92
		} else {
			c[i] = 1.055*math.Pow(c[i], 1/2.4) - 0.055
		}
	}
	return c
}

func porMatriz(m *matriz, c rgb) rgb {
	return rgb{m[0]*c[0] + m[1]*c[1] + m[2]*c[2], m[3]*c[0] + m[4]*c[1] + m[5]*c[2], m[6]*c[0] + m[7]*c[1] + m[8]*c[2]}
}
