// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Espacios calibrados: CalGray y CalRGB (§8.6.5.2 y §8.6.5.3).
//
// Se leían como DeviceGray y DeviceRGB. Para el CalRGB que escribe Distiller
// —blanco D65, gamma 2,2 y la matriz de sRGB— da casi lo mismo, pero el espacio
// dice otra cosa en cuanto cambia un parámetro: un CalRGB de gamma 1 es lineal,
// y leído como sRGB sale oscuro (`calrgb.pdf` y `calgray.pdf` de pdf.js, que
// Poppler, pdf.js y Acrobat pintan con su colorimetría). Aquí se hace lo que dice
// la norma: cada componente elevado a su gamma, la matriz a XYZ, y de ahí a sRGB
// llevando su blanco al blanco. Cómo se lleva no lo dice la norma, y se hace como
// PDFium: cada primario de sRGB, dividido por lo que tiene de él el blanco. Con la
// adaptación de Bradford, que es como lo hace Poppler, un blanco cercano al D65 daba lo mismo, pero uno D50 o de lámpara movía los colores
// vivos hasta 86 y 149 niveles de 255 (medido con 512 colores de diez espacios; así
// se quedan en 3).
//
// /BlackPoint no se aplica: es una compensación del punto negro que casi nunca
// viene distinta de cero, y Poppler tampoco la hace.
package pdf

import (
	"math"
	"sync"
)

// blancoD50 es el blanco de los perfiles ICC y el de `srgbDesdeXYZD50`.
var blancoD50 = [3]float64{0.9642, 1.0, 0.8249}

// aPrimariosSRGB lleva un XYZ a los primarios de sRGB (0,64 0,33 · 0,30 0,60 · 0,15 0,06)
// sin repartirles la luz del blanco: es la inversa de la matriz de sus coordenadas.
var aPrimariosSRGB = [9]float64{
	2.0883534, -0.9906292, -0.3212851,
	-1.1552878, 2.2360553, 0.0495315,
	0.0669344, -0.2454262, 1.2717537,
}

// pasosCurva es la resolución de las curvas tabuladas. Con interpolación lineal
// el error de la de sRGB queda por debajo de una cienmilésima, muy lejos del
// 1/255 que se ve, y ahorra dos `Pow` por componente y píxel: medido en un
// escaneo CalRGB de 5,8 Mpx, de 3,3-4,2 s a lo mismo que uno en DeviceRGB.
const pasosCurva = 4096

// curva es f(v) en [0, 1] tabulada en pasosCurva tramos.
type curva []float64

func tabular(f func(float64) float64) curva {
	t := make(curva, pasosCurva+1)
	for i := range t {
		t[i] = f(float64(i) / pasosCurva)
	}
	return t
}

func (t curva) en(v float64) float64 {
	// acotar01 deja pasar NaN, e int(NaN) no es un índice: el NaN de una
	// función de tinta en PostScript (`10 400 exp dup sub`) sobre un CalRGB o
	// un Lab tumbaba el proceso. Cuenta como 0, como en interpolarRejilla4.
	if math.IsNaN(v) {
		v = 0
	}
	x := acotar01(v) * pasosCurva
	i := int(x)
	if i >= pasosCurva {
		return t[pasosCurva]
	}
	return t[i] + (x-float64(i))*(t[i+1]-t[i])
}

// curvaSRGB es la función de transferencia de sRGB, de luz lineal a código.
var curvaSRGB = sync.OnceValue(func() curva {
	return tabular(func(v float64) float64 {
		if v <= 0.0031308 {
			return 12.92 * v
		}
		return 1.055*math.Pow(v, 1/2.4) - 0.055
	})
})

// codificarSRGB pasa luz lineal a sRGB; lo de fuera de [0, 1] se acota.
func codificarSRGB(v float64) float64 { return curvaSRGB().en(v) }

// calibrado es lo que hace falta para pintar un CalGray o un CalRGB en sRGB.
type calibrado struct {
	gris  bool
	gamma [3]float64
	// curvas son v^gamma tabuladas, o nil donde no compensa: con gamma 1 no hay
	// nada que calcular, y por debajo de 1 la curva es tan vertical junto al
	// cero que tabulada perdería las sombras.
	curvas [3]curva
	// aLineal lleva (A^GR, B^GG, C^GB) a sRGB lineal: la /Matrix del espacio y el
	// reparto de su blanco. En CalGray no hace falta: los tres son su luminancia.
	aLineal [9]float64
}

// espacioCalibrado interpreta [/CalGray <<…>>] o [/CalRGB <<…>>]. Sin un
// /WhitePoint válido, que es obligatorio, se queda en el de dispositivo, como
// antes.
func (l *lienzo) espacioCalibrado(v pdfArray, gris bool) *espacioColor {
	sinCalibrar := espacioRGB
	if gris {
		sinCalibrar = espacioGris
	}
	if len(v) < 2 {
		return sinCalibrar
	}
	dict, _ := l.d.resolver(v[1]).(pdfDict)
	wp, ok := l.blancoDeEspacio(dict)
	if !ok {
		return sinCalibrar
	}
	cal := &calibrado{gris: gris, gamma: [3]float64{1, 1, 1}}
	if gris {
		// En CalGray, /Gamma es un número, no un array como en CalRGB.
		if g := comoReal(l.d.resolver(dict["Gamma"])); g > 0 {
			cal.gamma = [3]float64{g, g, g}
		}
	} else {
		if g := l.reales(dict["Gamma"]); len(g) == 3 && g[0] > 0 && g[1] > 0 && g[2] > 0 {
			cal.gamma = [3]float64{g[0], g[1], g[2]}
		}
		cal.aLineal = aLinealSRGB(wp, l.reales(dict["Matrix"]))
	}
	for k, g := range cal.gamma {
		if g > 1 {
			cal.curvas[k] = tabular(func(v float64) float64 { return math.Pow(v, g) })
		}
	}
	n := 3
	if gris {
		n = 1
	}
	return &espacioColor{clase: "Cal", n: n, cal: cal}
}

// espacioLab interpreta [/Lab <<…>>]. Su /Range solo cuenta en una paleta (cssIndexado): ni
// un color ni una imagen se acotan con él, como en PDFium.
func (l *lienzo) espacioLab(v pdfArray) *espacioColor {
	ec := &espacioColor{clase: "Lab", n: 3, rango: [4]float64{-100, 100, -100, 100}}
	if len(v) >= 2 {
		dict, _ := l.d.resolver(v[1]).(pdfDict)
		if g := l.reales(dict["Range"]); len(g) == 4 {
			ec.rango = [4]float64(g)
		}
	}
	return ec
}

// blancoDeEspacio lee el /WhitePoint de un espacio calibrado o /Lab: obligatorio, con X y Z
// positivas y con Y igual a 1.
func (l *lienzo) blancoDeEspacio(dict pdfDict) (wp []float64, ok bool) {
	wp = l.reales(dict["WhitePoint"])
	return wp, len(wp) == 3 && wp[0] > 0 && wp[2] > 0 && math.Abs(wp[1]-1) <= 1e-3
}

// aLinealSRGB es la matriz que lleva los tres componentes, ya con su gamma, a sRGB lineal: la
// /Matrix del espacio (la identidad si no trae una entera) y el blanco `wp` llevado al blanco.
func aLinealSRGB(wp, m []float64) [9]float64 {
	matriz := [9]float64{1, 0, 0, 0, 1, 0, 0, 0, 1}
	// /Matrix va por columnas: [XA YA ZA XB YB ZB XC YC ZC].
	if len(m) == 9 {
		for i := range 3 {
			for j := range 3 {
				matriz[i*3+j] = m[j*3+i]
			}
		}
	}
	out := multiplicar3(aPrimariosSRGB, matriz)
	for i := range 3 {
		p := aPrimariosSRGB[i*3:]
		blanco := p[0]*wp[0] + p[1]*wp[1] + p[2]*wp[2]
		for j := range 3 {
			out[i*3+j] /= blanco
		}
	}
	return out
}

// css pinta los componentes de un espacio calibrado.
func (cal *calibrado) css(c []float64) string {
	if cal.gris {
		// A^G es la luminancia: con ella por todo color, el blanco sale blanco.
		g := codificarSRGB(cal.potencia(0, valorEn(c, 0)))
		return cssRGB(g, g, g)
	}
	r, g, b := cal.potencia(0, valorEn(c, 0)), cal.potencia(1, valorEn(c, 1)), cal.potencia(2, valorEn(c, 2))
	m := &cal.aLineal
	return cssRGB(
		codificarSRGB(m[0]*r+m[1]*g+m[2]*b),
		codificarSRGB(m[3]*r+m[4]*g+m[5]*b),
		codificarSRGB(m[6]*r+m[7]*g+m[8]*b),
	)
}

// potencia es el componente k, acotado a [0, 1], elevado a su gamma.
func (cal *calibrado) potencia(k int, v float64) float64 {
	v = acotar01(v)
	switch {
	case cal.curvas[k] != nil:
		return cal.curvas[k].en(v)
	case cal.gamma[k] == 1:
		return v
	default:
		return math.Pow(v, cal.gamma[k])
	}
}

// multiplicar3 multiplica dos matrices de 3×3 guardadas por filas.
func multiplicar3(a, b [9]float64) [9]float64 {
	var out [9]float64
	for i := range 3 {
		for j := range 3 {
			out[i*3+j] = a[i*3]*b[j] + a[i*3+1]*b[3+j] + a[i*3+2]*b[6+j]
		}
	}
	return out
}
