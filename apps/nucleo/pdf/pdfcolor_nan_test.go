// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "testing"

// TestColorNaNNoTumbaElPintado: una función de tinta en PostScript puede dar NaN
// (`10 400 exp` es infinito, e infinito menos infinito, NaN), y con él como
// componente de un CalRGB, un CalGray o un Lab, int(NaN) acababa de índice en la
// curva tabulada y el pánico tumbaba el proceso. Se prueba cada espacio base con
// relleno, trazo, DeviceN, sombreados de tipo 1, 2 y 3 e imagen, en PNG y SVG.
func TestColorNaNNoTumbaElPintado(t *testing.T) {
	nan := flujoPDF("/FunctionType 4 /Domain [0 1] /Range [0 1 0 1 0 1 0 1]",
		[]byte("{ pop 10 400 exp dup sub dup dup dup }"))
	nan2 := flujoPDF("/FunctionType 4 /Domain [0 1 0 1] /Range [0 1 0 1 0 1]",
		[]byte("{ pop pop 10 400 exp dup sub dup dup }"))
	icc3 := flujoPDF("/N 3", rgbDePrueba(gammaDePrueba(1.8)))
	icc4 := flujoPDF("/N 4", cmykDePrueba())
	for _, base := range []string{
		`[/CalRGB << /WhitePoint [0.9505 1 1.089] /Gamma [1.8 2.2 2.4] >>]`,
		`[/CalGray << /WhitePoint [0.9505 1 1.089] /Gamma 2.2 >>]`,
		`[/Lab << /WhitePoint [0.9505 1 1.089] >>]`,
		`[/ICCBased 7 0 R]`, `[/ICCBased 8 0 R]`,
		`/DeviceRGB`, `/DeviceCMYK`, `/DeviceGray`,
		`[/Indexed /DeviceRGB 1 <00FF00FF00FF>]`,
	} {
		sep := `[/Separation /X ` + base + ` 5 0 R]`
		recursos := `/Resources << /ColorSpace << /C0 ` + sep + ` /C1 [/DeviceN [/A /B] ` + base + ` 6 0 R] >> ` +
			`/Shading << /Sh2 << /ShadingType 2 /ColorSpace ` + sep + ` /Coords [0 0 50 0] ` +
			`/Function << /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >> >> ` +
			`/Sh1 << /ShadingType 1 /ColorSpace ` + base + ` /Function 6 0 R >> ` +
			`/Sh3 << /ShadingType 3 /ColorSpace ` + base + ` /Coords [20 20 0 20 20 20] /Function 6 0 R >> >> >>`
		contenido := "/C0 cs 0.5 scn /C0 CS 0.3 SCN 0 0 50 50 re B /C1 cs 0.2 0.4 scn 10 10 5 5 re f " +
			"/Sh2 sh /Sh1 sh /Sh3 sh q 40 0 0 40 0 0 cm BI /W 2 /H 2 /CS " + sep +
			" /BPC 8 ID \x00\x80\xff\x10 EI Q"
		datos := pdfConContenido(t, contenido, recursos, nan, nan2, icc3, icc4)
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: %v", base, r)
				}
			}()
			rasterizar(t, datos, OpcionesRender{})
			renderizar(t, datos)
		}()
	}
}
