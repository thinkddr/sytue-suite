// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math/rand"
	"strings"
	"testing"
)

// fotoDePrueba es una imagen con manchas suaves y algo de grano: lo que en JPEG
// de calidad alta ocupa y al recomprimir baja.
func fotoDePrueba(w, h int) *image.RGBA {
	rnd := rand.New(rand.NewSource(5))
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			g := rnd.Intn(9)
			m.SetRGBA(x, y, color.RGBA{uint8(30 + 190*x/w + g), uint8(200 - 150*y/h + g), uint8(60 + 60*(x+y)/(w+h) + g), 255})
		}
	}
	return m
}

func enGris(m image.Image) *image.Gray {
	g := image.NewGray(m.Bounds())
	for y := range g.Rect.Dy() {
		for x := range g.Rect.Dx() {
			g.Set(x, y, m.At(x, y))
		}
	}
	return g
}

func jpegDe(t *testing.T, m image.Image, calidad int) string {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, &jpeg.Options{Quality: calidad}); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// crudoDe son las muestras de 8 bits de m, sin comprimir.
func crudoDe(m image.Image, nc int) string {
	var b bytes.Buffer
	for y := range m.Bounds().Dy() {
		for x := range m.Bounds().Dx() {
			c := rgbDe(m, x, y)
			for k := range nc {
				b.WriteByte(byte(c[k]))
			}
		}
	}
	return b.String()
}

// pdfConImagenEn pone la imagen, el objeto 5, a 200×200: su cuarto de abajo a la izquierda es la página.
func pdfConImagenEn(t *testing.T, w, h int, extra, datos string, otros ...string) []byte {
	t.Helper()
	img := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d %s /Length %d >>\nstream\n%s\nendstream",
		w, h, extra, len(datos), datos)
	return pdfConContenido(t, "q 200 0 0 200 0 0 cm /Im0 Do Q",
		`/Resources << /XObject << /Im0 5 0 R >> >>`, append([]string{img}, otros...)...)
}

const azulDeTinta = `[/Separation /Azul /DeviceRGB << /FunctionType 2 /Domain [0 1] /C0 [1 1 1] /C1 [0 0 1] /N 1 >>]`

// Comprimir recodifica las muestras de la imagen y no toca ni su espacio de color
// ni su /Decode: la página se ve igual, y el JPEG nuevo lleva las componentes que
// dice su /ColorSpace, sin lo cual PDFium no lo pinta. Antes se escribía siempre
// /DeviceRGB: el gris de un escáner desaparecía, y una tinta plana o un /Decode
// invertido cambiaban de color.
func TestComprimirNoCambiaLosColoresDeLaImagen(t *testing.T) {
	t.Parallel()
	const w, h = 480, 360
	foto := fotoDePrueba(w, h)
	gris := enGris(foto)
	jpgColor, jpgGris := jpegDe(t, foto, 98), jpegDe(t, gris, 98)
	for _, c := range []struct {
		nombre, extra, datos string
		comps                int
	}{
		{"JPEG en gris", "/ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /DCTDecode", jpgGris, 1},
		{"JPEG en gris invertido", "/ColorSpace /DeviceGray /BitsPerComponent 8 /Decode [1 0] /Filter /DCTDecode", jpgGris, 1},
		{"JPEG de una tinta plana", "/ColorSpace " + azulDeTinta + " /BitsPerComponent 8 /Filter /DCTDecode", jpgGris, 1},
		{"JPEG en color", "/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode", jpgColor, 3},
		{"suelta en gris", "/ColorSpace /DeviceGray /BitsPerComponent 8", crudoDe(gris, 1), 1},
		{"suelta en gris calibrado, invertida", "/ColorSpace [/CalGray << /WhitePoint [0.95 1 1.09] >>] /BitsPerComponent 8 /Decode [1 0]", crudoDe(gris, 1), 1},
		{"suelta en color", "/ColorSpace /DeviceRGB /BitsPerComponent 8", crudoDe(foto, 3), 3},
	} {
		orig := pdfConImagenEn(t, w, h, c.extra, c.datos)
		antes := renderPagina(t, orig)
		for _, nivel := range []NivelCompresion{CompresionEquilibrada, CompresionFuerte} {
			doc, err := LeerPDF(orig)
			if err != nil {
				t.Fatal(err)
			}
			out, res, err := ComprimirPDF(doc, nivel)
			if err != nil {
				t.Fatalf("%s: %v", c.nombre, err)
			}
			if res.ImagenesTocadas != 1 {
				t.Errorf("%s, nivel %v: no recodificó la imagen", c.nombre, nivel)
				continue
			}
			im := imagenesDelFichero(t, out)[0]
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(im.datos))
			if err != nil {
				t.Fatalf("%s: %v", c.nombre, err)
			}
			if esGris := cfg.ColorModel == color.GrayModel; esGris != (c.comps == 1) {
				t.Errorf("%s: el JPEG no lleva %d componentes", c.nombre, c.comps)
			}
			despues := renderPagina(t, out)
			for _, p := range [][2]int{{5, 5}, {50, 50}, {95, 20}, {30, 90}} {
				a, b := rgbDe(antes, p[0], p[1]), rgbDe(despues, p[0], p[1])
				for k := range 3 {
					if d := a[k] - b[k]; d > 6 || d < -6 {
						t.Fatalf("%s, nivel %v: en %v había %v y sale %v", c.nombre, nivel, p, a, b)
					}
				}
			}
		}
	}
}

// Lo que un JPEG estropearía se queda como está, byte a byte en sus muestras. Las tintas de una
// foto de imprenta no: van a un JPEG de cuatro componentes.
func TestComprimirNoPasaAJPEGLoQueNoDebe(t *testing.T) {
	t.Parallel()
	const w, h = 256, 256
	foto := fotoDePrueba(w, h)
	jpg := jpegDe(t, foto, 98)
	paleta := "/ColorSpace [/Indexed /DeviceGray 255 <" + strings.Repeat("0102030405060708090a0b0c0d0e0f10", 16) + ">]"
	cmyk := string(jpegPrueba{
		ancho: w, alto: h, adobe: 0, comps: []compJPEGPrueba{{1, 1, 1}, {2, 1, 1}, {3, 1, 1}, {4, 1, 1}},
		valor: func(c, _, _ int) int { return 50 * c },
	}.codificar().datos) + strings.Repeat("\x00", 50000)
	mascara := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 %%s /Length %d >>\nstream\n%s\nendstream",
		w, h, w*h, crudoDe(enGris(foto), 1))
	color8 := "/ColorSpace /DeviceRGB /BitsPerComponent 8 "
	for _, c := range []struct {
		nombre, extra, datos string
		w, h, tocadas        int
		otros                []string
	}{
		{"CMYK, con sus cuatro tintas", "/ColorSpace /DeviceCMYK /BitsPerComponent 8 /Filter /DCTDecode", cmyk, w, h, 1, nil},
		{"un icono", color8, crudoDe(fotoDePrueba(99, 99), 3), 99, 99, 0, nil},
		{"en Lab", "/ColorSpace [/Lab << /WhitePoint [0.95 1 1.09] >>] /BitsPerComponent 8 /Filter /DCTDecode", jpg, w, h, 0, nil},
		{"suelta de una tinta plana", "/ColorSpace " + azulDeTinta + " /BitsPerComponent 8", crudoDe(foto, 1), w, h, 0, nil},
		{"una paleta", paleta + " /BitsPerComponent 8", crudoDe(foto, 1), w, h, 0, nil},
		{"de un bit", "/ColorSpace /DeviceGray /BitsPerComponent 1", crudoDe(foto, 1)[:w*h/8], w, h, 0, nil},
		{"un estarcido", "/ImageMask true /BitsPerComponent 1", crudoDe(foto, 1)[:w*h/8], w, h, 0, nil},
		{"con clave de color", color8 + "/Mask [0 10 0 10 0 10] /Filter /DCTDecode", jpg, w, h, 0, nil},
		{"con otras componentes que su espacio", "/ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /DCTDecode", jpg, w, h, 0, nil},
		{"de otro tamaño que el que dice", color8 + "/Filter /DCTDecode", jpg, w, h - 9, 0, nil},
		{"un JPEG cortado", color8 + "/Filter /DCTDecode", jpg[:len(jpg)/2], w, h, 0, nil},
		{"con /Matte en su máscara", color8 + "/SMask 6 0 R /Filter /DCTDecode", jpg, w, h, 0, []string{fmt.Sprintf(mascara, "/Matte [0 0 0]")}},
		// La imagen sí, y su máscara no.
		{"con máscara suave", color8 + "/SMask 6 0 R /Filter /DCTDecode", jpg, w, h, 1, []string{fmt.Sprintf(mascara, "")}},
	} {
		doc, err := LeerPDF(pdfConImagenEn(t, c.w, c.h, c.extra, c.datos, c.otros...))
		if err != nil {
			t.Fatal(err)
		}
		_, res, err := ComprimirPDF(doc, CompresionFuerte)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		if res.ImagenesTocadas != c.tocadas {
			t.Errorf("%s: %d imágenes pasadas a JPEG, quería %d", c.nombre, res.ImagenesTocadas, c.tocadas)
		}
	}
}

// Al reducir se promedia lo que cae en cada píxel. Tomar una muestra de cada
// tantas, como se hacía, deja una rejilla fina en blanco o en negro.
func TestReducirPromedia(t *testing.T) {
	t.Parallel()
	g := image.NewGray(image.Rect(0, 0, 400, 300))
	for i := range g.Pix {
		if (i%400)%2 == 0 {
			g.Pix[i] = 255
		}
	}
	r, ok := reducir(g, 100, 75).(*image.Gray)
	if !ok || r.Rect != image.Rect(0, 0, 100, 75) {
		t.Fatalf("debería seguir en gris y medir 100×75: %T", reducir(g, 100, 75))
	}
	for i, v := range r.Pix {
		if v < 118 || v > 138 {
			t.Fatalf("muestra %d: %d, quería el gris de la rejilla", i, v)
		}
	}
}
