// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"math/rand/v2"
	"testing"
)

func pixel(t *testing.T, datos []byte, x, y int) (r, g, b uint32) {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ = img.At(x, y).RGBA()
	return r >> 8, g >> 8, b >> 8
}

const shRojoAzul = `<< /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 100 0] /Extend [true true] ` +
	`/Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> >>`

// Un degradado axial de rojo a azul, con `sh` y como patrón de relleno: a la
// izquierda rojo, a la derecha azul y en medio mitad y mitad. Antes la página
// entera salía del color medio.
func TestElPNGPintaDegradadosAxiales(t *testing.T) {
	casos := map[string][2]string{
		"sh":     {"/Sh0 sh", `/Resources << /Shading << /Sh0 ` + shRojoAzul + ` >> >>`},
		"patrón": {"/Pattern cs /P0 scn 0 0 100 100 re f", `/Resources << /Pattern << /P0 << /PatternType 2 /Shading ` + shRojoAzul + ` >> >> >>`},
	}
	for nombre, c := range casos {
		salida := rasterizar(t, pdfConContenido(t, c[0], c[1]), OpcionesRender{})
		if r, _, b := pixel(t, salida, 3, 50); r < 230 || b > 25 {
			t.Errorf("%s: a la izquierda (%d, %d) debería ser rojo", nombre, r, b)
		}
		if r, _, b := pixel(t, salida, 96, 50); b < 230 || r > 25 {
			t.Errorf("%s: a la derecha (%d, %d) debería ser azul", nombre, r, b)
		}
		if r, _, b := pixel(t, salida, 50, 50); r < 100 || r > 155 || b < 100 || b > 155 {
			t.Errorf("%s: en medio (%d, %d) debería ser mitad y mitad", nombre, r, b)
		}
	}
}

// Radial de blanco (centro) a negro (radio 40) sin extender: el centro claro, a
// 30 de él oscuro y fuera del círculo el papel.
func TestElPNGPintaDegradadosRadiales(t *testing.T) {
	sh := `<< /ShadingType 3 /ColorSpace /DeviceGray /Coords [50 50 0 50 50 40] ` +
		`/Function << /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 1 >> >>`
	salida := rasterizar(t, pdfConContenido(t, "/Sh0 sh", `/Resources << /Shading << /Sh0 `+sh+` >> >>`), OpcionesRender{})
	if v, _, _ := pixel(t, salida, 50, 50); v < 240 {
		t.Errorf("centro = %d, quería casi blanco", v)
	}
	if v, _, _ := pixel(t, salida, 50, 80); v > 80 {
		t.Errorf("a 30 del centro = %d, quería oscuro", v)
	}
	if v, _, _ := pixel(t, salida, 2, 2); v < 250 {
		t.Errorf("fuera del círculo = %d, quería el papel", v)
	}
}

// La inversa de la matriz deshace la matriz.
func TestMatrizInversa(t *testing.T) {
	m := matriz{2, 1, -1, 3, 10, -4}
	inv, ok := m.inversa()
	if !ok {
		t.Fatal("sin inversa")
	}
	if p := m.por(inv); !casiIdentidad(p) {
		t.Fatalf("m·m⁻¹ = %v", p)
	}
}

func casiIdentidad(m matriz) bool {
	for i, v := range identidad {
		if d := m[i] - v; d > 1e-9 || d < -1e-9 {
			return false
		}
	}
	return true
}

// Un degradado cuya función cambia de golpe (costura de dos constantes en
// 0,2001) sobre un eje de 1.600 píxeles: el rojo acaba en el píxel 320,16. Con
// 256 muestras para todo el eje, cada una cubría más de seis píxeles y el rojo
// seguía hasta el 322 (en issue10572.pdf de pdf.js, franjas desiguales).
func TestDegradadoConSaltoEnSuSitio(t *testing.T) {
	sh := `<< /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 100 0] /Function << /FunctionType 3 ` +
		`/Domain [0 1] /Bounds [0.2001] /Encode [0 1 0 1] /Functions [` +
		`<< /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [1 0 0] /N 1 >> ` +
		`<< /FunctionType 2 /Domain [0 1] /C0 [0 0 1] /C1 [0 0 1] /N 1 >>] >> >>`
	salida := rasterizar(t, pdfConContenido(t, "/Sh0 sh", `/Resources << /Shading << /Sh0 `+sh+` >> >>`),
		OpcionesRender{Escala: 16})
	if r, _, b := pixel(t, salida, 319, 10); r < 250 || b > 5 {
		t.Errorf("píxel 319 = (%d, %d), quería rojo", r, b)
	}
	if r, _, b := pixel(t, salida, 321, 10); b < 250 || r > 5 {
		t.Errorf("píxel 321 = (%d, %d), quería azul", r, b)
	}
}

// soloAt esconde RGBA64At: image/draw compone entonces con At, el camino de
// siempre, que es la referencia.
type soloAt struct{ image.Image }

// TestDegradadoPorRGBA64AtPintaLoMismo: componer un degradado por RGBA64At da los
// mismos bytes que por At, en axiales, radiales y de tipo 1, opacos y con
// opacidad, sin máscara y con una, sobre un fondo cualquiera; y sin reservar
// memoria por píxel.
func TestDegradadoPorRGBA64AtPintaLoMismo(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, "", "", psTintaGuardada, shGuardadoAxial, shGuardadoRadial, shGuardadoTipo1))
	if err != nil {
		t.Fatal(err)
	}
	l := &lienzo{d: d, r: &rasterizador{escala: 1.7}}
	rnd := rand.New(rand.NewPCG(7, 21))
	caja := image.Rect(3, 5, 83, 77)
	for _, num := range []int{6, 7, 8} {
		for _, m := range []matriz{{60, 0, 0, 60, 2, 4}, {0, 35, -35, 0, 50, 3}, {20, 10, -6, 30, 9, 1}} {
			g := l.degradadoDe(d.resolver(pdfRef{Num: num}), m, num == 8)
			if g == nil {
				t.Fatalf("objeto %d: sin degradado", num)
			}
			for _, alfa := range []float64{1, 0.6} {
				for _, conMascara := range []bool{false, true} {
					var mascara image.Image
					if conMascara {
						a := image.NewAlpha(image.Rect(0, 0, 90, 90))
						for i := range a.Pix {
							a.Pix[i] = uint8(rnd.IntN(256))
						}
						mascara = a
					}
					fondo := image.NewRGBA(image.Rect(0, 0, 90, 90))
					for i := 0; i < len(fondo.Pix); i += 4 {
						a := uint8(rnd.IntN(256))
						fondo.Pix[i+3] = a
						for c := range 3 {
							fondo.Pix[i+c] = uint8(rnd.IntN(int(a) + 1))
						}
					}
					porAt, porRGBA64 := image.NewRGBA(fondo.Rect), image.NewRGBA(fondo.Rect)
					copy(porAt.Pix, fondo.Pix)
					copy(porRGBA64.Pix, fondo.Pix)
					h := g.conAlfa(alfa)
					draw.DrawMask(porAt, caja, soloAt{h}, caja.Min, mascara, caja.Min, draw.Over)
					draw.DrawMask(porRGBA64, caja, h, caja.Min, mascara, caja.Min, draw.Over)
					if !bytes.Equal(porAt.Pix, porRGBA64.Pix) {
						t.Fatalf("objeto %d, matriz %v, alfa %g, máscara %v: RGBA64At pinta distinto que At",
							num, m, alfa, conMascara)
					}
				}
			}
		}
	}

	g := l.degradadoDe(d.resolver(pdfRef{Num: 6}), matriz{60, 0, 0, 60, 0, 0}, false)
	dst := image.NewRGBA(image.Rect(0, 0, 200, 200))
	if n := testing.AllocsPerRun(3, func() {
		draw.Draw(dst, dst.Rect, g, image.Point{}, draw.Over)
	}); n > 2 {
		t.Fatalf("componer 200 × 200 píxeles reserva %.0f veces: va píxel a píxel por la interfaz", n)
	}
}
