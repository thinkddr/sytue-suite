// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Censura de un JPEG que no cabe como RGBA, sobre sus planos de luma y croma.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"strings"
	"testing"
)

// jpegConComentario codifica la imagen y le mete un segmento COM con `secreto`:
// son bytes del flujo original que no pueden sobrevivir a la censura.
func jpegConComentario(t *testing.T, img image.Image, secreto string) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	com := []byte{0xFF, 0xFE, byte((len(secreto) + 2) >> 8), byte(len(secreto) + 2)}
	return append(append(append([]byte{0xFF, 0xD8}, com...), secreto...), buf.Bytes()[2:]...)
}

// pdfConJPEG pone el JPEG cubriendo la página de 200×200.
func pdfConJPEG(t *testing.T, w, h int, espacio string, datos []byte) []byte {
	t.Helper()
	return pdfDe200(t, "q 200 0 0 200 0 0 cm /Im0 Do Q\n", recursosConImagen, "",
		flujoPDF(fmt.Sprintf(`/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /%s `+
			`/BitsPerComponent 8 /Filter /DCTDecode`, w, h, espacio), datos))
}

// unicoJPEG devuelve la única imagen del fichero, decodificada.
func unicoJPEG(t *testing.T, out []byte) (pdfDict, image.Image) {
	t.Helper()
	imgs := imagenesDelFichero(t, out)
	if len(imgs) != 1 {
		t.Fatalf("debería quedar una imagen: %d", len(imgs))
	}
	if f, _ := imgs[0].dict["Filter"].(pdfName); f != "DCTDecode" {
		t.Fatalf("lo que llegó como JPEG debe salir como JPEG: %v", imgs[0].dict["Filter"])
	}
	img, err := jpeg.Decode(bytes.NewReader(imgs[0].datos))
	if err != nil {
		t.Fatalf("la imagen nueva no se decodifica: %v", err)
	}
	return imgs[0].dict, img
}

func TestRedactarJPEGEnColorQueNoCabeComoRGBA(t *testing.T) {
	// 5201×5199 son 27 Mpx: como RGBA no caben (tope de 24 Mi). Impar a
	// propósito: la última muestra de croma cubre un solo píxel. La zona central
	// son las columnas 1300..3900 y las filas 1299..3899; dentro, un cuadrado ROJO
	// que se vería si la croma de la zona sobreviviera a la luma puesta a cero.
	const w, h = 5201, 5199
	m := image.NewYCbCr(image.Rect(0, 0, w, h), image.YCbCrSubsampleRatio420)
	for i := range m.Y {
		m.Y[i] = 150
	}
	for i := range m.Cb {
		m.Cb[i], m.Cr[i] = 170, 110
	}
	for y := 1320; y < 3880; y++ {
		for x := 1320; x < 3880; x++ {
			m.Y[m.YOffset(x, y)] = 76
			m.Cb[m.COffset(x, y)], m.Cr[m.COffset(x, y)] = 85, 255
		}
	}
	const secreto = "SECRETO-EN-EL-JPEG"
	out := redactarOK(t, pdfConJPEG(t, w, h, "DeviceRGB", jpegConComentario(t, m, secreto)), zonaCentral)

	if bytes.Contains(todoElFichero(t, out), []byte(secreto)) {
		t.Error("los bytes del JPEG original siguen en el fichero")
	}
	dict, img := unicoJPEG(t, out)
	if img.Bounds().Dx() != w || img.Bounds().Dy() != h || dict["ColorSpace"] != pdfName("DeviceRGB") {
		t.Fatalf("la imagen nueva debe ser la misma: %v, %v", img.Bounds(), dict["ColorSpace"])
	}
	for y := 1302; y < 3898; y += 23 {
		for x := 1303; x < 3899; x += 19 {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 > 24 || g>>8 > 24 || b>>8 > 24 {
				t.Fatalf("el píxel (%d,%d), en la zona, no es negro: %d %d %d", x, y, r>>8, g>>8, b>>8)
			}
		}
	}
	for _, p := range []image.Point{{10, 10}, {5000, 100}, {100, 5000}, {5190, 5190}, {1200, 2600}, {4000, 2600}} {
		r, g, b, _ := img.At(p.X, p.Y).RGBA()
		er, eg, eb, _ := m.At(p.X, p.Y).RGBA()
		if difiere(r, er) || difiere(g, eg) || difiere(b, eb) {
			t.Errorf("el píxel %v, fuera de la zona, cambió: %d %d %d en vez de %d %d %d", p,
				r>>8, g>>8, b>>8, er>>8, eg>>8, eb>>8)
		}
	}
}

func difiere(a, b uint32) bool {
	return max(a, b)>>8-min(a, b)>>8 > 10
}

func TestRedactarJPEGEnGrisQueNoCabeComoRGBA(t *testing.T) {
	const w, h = 5200, 5000
	m := image.NewGray(image.Rect(0, 0, w, h))
	for i := range m.Pix {
		m.Pix[i] = 230
	}
	for y := 1400; y < 3600; y++ {
		for x := 1400; x < 3800; x += 2 {
			m.Pix[y*m.Stride+x] = 20 // rayas: un texto escaneado
		}
	}
	const secreto = "SECRETO-EN-EL-GRIS"
	out := redactarOK(t, pdfConJPEG(t, w, h, "DeviceGray", jpegConComentario(t, m, secreto)), zonaCentral)

	if bytes.Contains(todoElFichero(t, out), []byte(secreto)) {
		t.Error("los bytes del JPEG original siguen en el fichero")
	}
	_, img := unicoJPEG(t, out)
	g, ok := img.(*image.Gray)
	if !ok {
		t.Fatalf("un JPEG en gris debe seguir en gris: %T", img)
	}
	for y := 1302; y < 3698; y += 7 {
		for x := 1303; x < 3898; x++ {
			if v := g.Pix[y*g.Stride+x]; v > 24 {
				t.Fatalf("el píxel (%d,%d), en la zona, vale %d", x, y, v)
			}
		}
	}
	for _, x := range []int{0, 500, 1200, 4000, 5199} {
		if v := g.Pix[100*g.Stride+x]; v < 220 {
			t.Errorf("el píxel (%d,100), fuera de la zona, cambió: %d", x, v)
		}
	}
}

func TestRedactarJPEGQueNoCabeNiPorPlanosSeNiegaSinDecodificarlo(t *testing.T) {
	// 7000×7000 en 4:4:4 son 147 MB de planos, por encima del tope de una imagen:
	// se niega por lo que dice la cabecera. Los datos de detrás son basura; si se
	// decodificara, la negativa sería otra («no se puede decodificar»).
	sof := []byte{0xFF, 0xC0, 0, 17, 8, 0x1B, 0x58, 0x1B, 0x58, 3, 1, 0x11, 0, 2, 0x11, 1, 3, 0x11, 1}
	sos := []byte{0xFF, 0xDA, 0, 12, 3, 1, 0, 2, 0x11, 3, 0x11, 0, 63, 0}
	datos := append(append(append([]byte{0xFF, 0xD8}, sof...), sos...), bytes.Repeat([]byte{0x55}, 64)...)
	datos = append(datos, 0xFF, 0xD9)
	doc, err := LeerPDF(pdfConJPEG(t, 7000, 7000, "DeviceRGB", datos))
	if err != nil {
		t.Fatal(err)
	}
	_, err = RedactarPDF(doc, []AreaRedaccion{zonaCentral})
	if !errors.Is(err, ErrRedaccionImagenIlegible) || !strings.Contains(fmt.Sprint(err), "demasiado grande") {
		t.Fatalf("debe negarse por tamaño, sin decodificar: %v", err)
	}
}

func TestCensurarPlanosPintaLaCromaDeTodoLoQueToca(t *testing.T) {
	// 9×7 en 4:2:0, a 10 pt por píxel: 5×4 muestras de croma, y la última columna
	// de croma cubre un solo píxel. La zona A toca solo el píxel (7, 6), que está
	// en la muestra de croma (3, 3); con la croma mal colocada (estirada a 1,8
	// píxeles por muestra) caería en la (4, 3). La zona B toca los píxeles 2..4 ×
	// 3..5, en las muestras 1..2 × 1..2.
	m := image.NewYCbCr(image.Rect(0, 0, 9, 7), image.YCbCrSubsampleRatio420)
	for i := range m.Y {
		m.Y[i] = 200
	}
	for i := range m.Cb {
		m.Cb[i], m.Cr[i] = 50, 60
	}
	c := &censor{
		sesionCensura: &sesionCensura{pres: nuevoPresupuestoCensura()},
		zonas: []AreaRedaccion{
			{X1: 72, Y1: 2, X2: 78, Y2: 8},
			{X1: 25, Y1: 15, X2: 45, Y2: 35},
		},
	}
	n, err := c.pintarZonaEnPlanos(m, matrizPDF{90, 0, 0, 70, 0, 0}, []uint32{0, 0, 0}, "Im0")
	if err != nil || n != 10 {
		t.Fatalf("debería pintar 10 píxeles: %d, %v", n, err)
	}
	var luma, croma []string
	for y := 0; y < 7; y++ {
		for x := 0; x < 9; x++ {
			if m.Y[m.YOffset(x, y)] == 0 {
				luma = append(luma, fmt.Sprint(x, y))
			}
		}
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 5; x++ {
			switch cb, cr := m.Cb[y*m.CStride+x], m.Cr[y*m.CStride+x]; {
			case cb == 128 && cr == 128:
				croma = append(croma, fmt.Sprint(x, y))
			case cb != 50 || cr != 60:
				t.Errorf("la croma (%d,%d) vale %d %d", x, y, cb, cr)
			}
		}
	}
	if got := strings.Join(luma, ","); got != "2 3,3 3,4 3,2 4,3 4,4 4,2 5,3 5,4 5,7 6" {
		t.Errorf("luma pintada: %s", got)
	}
	if got := strings.Join(croma, ","); got != "1 1,2 1,1 2,2 2,3 3" {
		t.Errorf("croma pintada: %s", got)
	}
}

func TestCabeceraJPEG(t *testing.T) {
	m := image.NewYCbCr(image.Rect(0, 0, 33, 17), image.YCbCrSubsampleRatio420)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, m, nil); err != nil {
		t.Fatal(err)
	}
	cab, ok := leerCabeceraJPEG(buf.Bytes())
	if !ok || cab.ancho != 33 || cab.alto != 17 || cab.comps != 3 || cab.rgb || cab.progresivo {
		t.Fatalf("cabecera: %+v, %v", cab, ok)
	}
	// Planos con relleno hasta el MCU de 16×16: 48×32 de luma y dos de 24×16.
	if n, ok := cab.bytesAlDecodificar(); !ok || n != 48*32+2*24*16 {
		t.Errorf("bytes al decodificar: %d, %v", n, ok)
	}
	adobeRGB := append([]byte{0xFF, 0xD8, 0xFF, 0xEE, 0, 14, 'A', 'd', 'o', 'b', 'e', 0, 100, 0, 0, 0, 0, 0},
		buf.Bytes()[2:]...)
	if cab, ok := leerCabeceraJPEG(adobeRGB); !ok || !cab.rgb {
		t.Errorf("Adobe con transformación 0 es RGB: %+v, %v", cab, ok)
	}
}
