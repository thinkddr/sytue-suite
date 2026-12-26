// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/hex"
	"fmt"
	"image"
	"math"
	"testing"
)

func pintarPaginaRGBA(t *testing.T, contenido, recursos string, objs ...string) *image.RGBA {
	t.Helper()
	d, err := LeerPDF(pdfConContenido(t, contenido, "/Resources "+recursos, objs...))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func cercaDe(t *testing.T, img *image.RGBA, x, y int, r, g, b uint8, que string) {
	t.Helper()
	c := img.RGBAAt(x, y)
	dif := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	if dif(c.R, r) > 2 || dif(c.G, g) > 2 || dif(c.B, b) > 2 {
		t.Errorf("%s: (%d,%d) = %v; se esperaba ≈ (%d,%d,%d)", que, x, y, c, r, g, b)
	}
}

// Un DeviceN de tres tintas lleva una función muestreada de tres entradas. Antes
// solo se interpolaban dos y la tercera se quedaba en su primera muestra: una
// tinta negra al 100 % salía en blanco. La segunda tinta es /None con dominio de
// ancho cero, que no debe dividir entre cero (devicen-none-zero-domain.pdf de
// pdf.js).
func TestFuncionMuestreadaDeTresEntradas(t *testing.T) {
	// Tabla de 2×2×2 muestras CMYK: la primera tinta aporta C=1 M=0,2 Y=0,72 y
	// la tercera K=1. La segunda no cambia nada.
	muestras := hex.EncodeToString([]byte{
		0, 0, 0, 0, 255, 51, 184, 0,
		0, 0, 0, 0, 255, 51, 184, 0,
		0, 0, 0, 255, 255, 51, 184, 255,
		0, 0, 0, 255, 255, 51, 184, 255,
	}) + ">"
	fn := fmt.Sprintf("<< /FunctionType 0 /Domain [0 1 0 0 0 1] /Range [0 1 0 1 0 1 0 1] "+
		"/Size [2 2 2] /BitsPerSample 8 /Filter /ASCIIHexDecode /Length %d >>\nstream\n%s\nendstream",
		len(muestras), muestras)
	img := pintarPaginaRGBA(t,
		"/CS0 cs 0.5 0 0 scn 10 10 30 30 re f 0 0 1 scn 60 10 30 30 re f 0.5 0 1 scn 10 60 30 30 re f",
		"<< /ColorSpace << /CS0 [/DeviceN [/Spot /None /Black] /DeviceCMYK 5 0 R] >> >>", fn)

	r, g, b := rgbDeCMYK(0.5, 0.1, 0.36, 0)
	cercaDe(t, img, 25, 75, uint8(r*255+0.5), uint8(g*255+0.5), uint8(b*255+0.5), "solo la tinta plana")
	cercaDe(t, img, 75, 75, 35, 31, 32, "solo la tinta negra")
	r, g, b = rgbDeCMYK(0.5, 0.1, 0.36, 1)
	cercaDe(t, img, 25, 25, uint8(r*255+0.5), uint8(g*255+0.5), uint8(b*255+0.5), "las dos")
}

// Una función de tipo 4 con un operador que no está en la tabla 42 es inválida:
// el degradado que depende de ella no se pinta, como en el resto de lectores, en
// vez de sacar un color de lo que quede en la pila (bug2086012.pdf de pdf.js,
// cuya función es `{+}`).
func TestFuncionPSConOperadorInvalido(t *testing.T) {
	degradado := func(ps string) *image.RGBA {
		return pintarPaginaRGBA(t, "/Sh1 sh",
			"<< /Shading << /Sh1 << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 100 0] "+
				"/Function 5 0 R /Extend [true true] >> >> >>",
			fmt.Sprintf("<< /FunctionType 4 /Domain [0 1] /Range [0 1 0 1 0 1] /Length %d >>\nstream\n%s\nendstream",
				len(ps), ps))
	}
	cercaDe(t, degradado("{+}"), 90, 50, 255, 255, 255, "operador + (no es de la tabla 42)")
	cercaDe(t, degradado("{0 0 add exch dup}"), 90, 50, 0, 230, 230, "control: add, exch y dup sí lo son")
}

// `{}` es un bloque vacío, no la ausencia de bloque: es la función identidad, y
// `true {} if` no hace nada. Antes el bloque vacío se perdía y `if` tomaba como
// condición la entrada.
func TestFuncionPSConBloqueVacio(t *testing.T) {
	for _, ps := range []string{"{}", "{ true {} if }", "{ false {pop 1} {} ifelse }"} {
		img := pintarPaginaRGBA(t, "/CS0 cs 0.25 scn 0 0 100 100 re f",
			"<< /ColorSpace << /CS0 [/Separation /Gris /DeviceGray 5 0 R] >> >>",
			fmt.Sprintf("<< /FunctionType 4 /Domain [0 1] /Range [0 1] /Length %d >>\nstream\n%s\nendstream",
				len(ps), ps))
		cercaDe(t, img, 50, 50, 64, 64, 64, ps)
	}
}

// Una exponencial (tipo 2) usa la entrada tal cual, recortada a su dominio, sin
// llevarla a [0 1] (§7.10.3). En issue7339_reduced.pdf un cosido codifica cada
// tramo en [0 1] dentro de subfunciones de /Domain [0 161,4]: a mitad del
// primer tramo el color es el punto medio de azul y amarillo, no el azul.
func TestExponencialNoNormalizaSuDominio(t *testing.T) {
	tramo := func(c0, c1 []float64) *funcionPDF {
		return &funcionPDF{tipo: 2, dominio: []float64{0, 161.4}, c0: c0, c1: c1, exp: 1}
	}
	cosida := &funcionPDF{
		tipo: 3, dominio: []float64{0, 161.4}, limites: []float64{53.8, 107.6}, codifica: []float64{0, 1, 0, 1, 0, 1},
		trozos: []*funcionPDF{
			tramo([]float64{0, 0, 1}, []float64{1, 1, 0}),
			tramo([]float64{1, 1, 0}, []float64{1, 0.5, 0}),
			tramo([]float64{1, 0.5, 0}, []float64{1, 0, 0}),
		},
	}
	got := cosida.evaluar(26.9)
	for i, w := range []float64{0.5, 0.5, 0.5} {
		if math.Abs(got[i]-w) > 1e-9 {
			t.Fatalf("a mitad del primer tramo da %v; se esperaba [0.5 0.5 0.5]", got)
		}
	}
	// Y fuera de [0 1] extrapola, como manda la fórmula: x = 2 da 2·C1 − C0.
	if v := tramo([]float64{0}, []float64{0.25}).evaluar(2); math.Abs(v[0]-0.5) > 1e-9 {
		t.Errorf("x = 2 da %v; se esperaba 0,5", v)
	}
}
