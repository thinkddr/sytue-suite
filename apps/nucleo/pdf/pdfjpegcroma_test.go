// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"math/rand"
	"testing"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// La croma a media resolución se amplía como la amplía libjpeg: tres partes de la
// muestra propia y una de la vecina, con sus redondeos, y repetida donde libjpeg
// la repite. Los valores están calculados a mano; con estos muestreos y tamaños
// se comprobó que PDFium pinta exactamente lo mismo.
func TestCromaAmpliadaComoLibjpeg(t *testing.T) {
	t.Parallel()
	pix := []byte{
		10, 50, 90,
		130, 20, 200,
	}
	for _, c := range []struct {
		nombre      string
		fx, fy      int
		ancho, alto int
		y           int
		quiero      []byte
	}{
		{"4:2:2", 2, 1, 3, 2, 0, []byte{10, 20, 40, 60, 80, 90}},
		{"4:2:2, segunda fila", 2, 1, 3, 2, 1, []byte{130, 103, 47, 65, 155, 200}},
		{"4:2:0, primera fila: sin vecina de arriba", 2, 2, 3, 2, 0, []byte{10, 20, 40, 60, 80, 90}},
		// (3·10+130, 3·50+20, 3·90+200) = 160, 170, 470.
		{"4:2:0, segunda fila: con la de abajo", 2, 2, 3, 2, 1, []byte{40, 41, 42, 61, 99, 117}},
		// (3·130+10, 3·20+50, 3·200+90) = 400, 110, 690.
		{"4:2:0, tercera fila: con la de arriba", 2, 2, 3, 2, 2, []byte{100, 82, 46, 64, 136, 172}},
		{"4:4:0, segunda fila", 1, 2, 3, 2, 1, []byte{40, 43, 118}},
		{"4:4:0, tercera fila", 1, 2, 3, 2, 2, []byte{100, 27, 172}},
		{"4:2:0 de dos muestras de ancho: repetida", 2, 2, 2, 2, 1, []byte{10, 10, 50, 50}},
		{"4:1:1: repetida", 4, 1, 3, 2, 0, []byte{10, 10, 10, 10, 50, 50, 50, 50, 90, 90, 90, 90}},
	} {
		p := planoJPEG{pix: pix, paso: 3, ancho: c.ancho, alto: c.alto, fx: c.fx, fy: c.fy}
		n := len(c.quiero)
		if got := p.fila(make([]byte, n+2*c.fx), 0, n, c.y); !bytes.Equal(got, c.quiero) {
			t.Errorf("%s: %v, quería %v", c.nombre, got, c.quiero)
		}
		// Y por trozos sale lo mismo, también desde una columna impar.
		for x0 := range n {
			for x1 := x0 + 1; x1 <= n; x1++ {
				if got := p.fila(make([]byte, x1-x0+2*c.fx), x0, x1, c.y); !bytes.Equal(got, c.quiero[x0:x1]) {
					t.Fatalf("%s [%d, %d): %v, quería %v", c.nombre, x0, x1, got, c.quiero[x0:x1])
				}
			}
		}
	}
}

// La conversión a RGB de libjpeg redondea cada término; la de Go trunca la suma.
func TestRGBDeYCCComoLibjpeg(t *testing.T) {
	t.Parallel()
	for _, c := range [][6]byte{
		{0, 128, 128, 0, 0, 0},
		{255, 128, 128, 255, 255, 255},
		{100, 128, 129, 101, 99, 100},  // 1,402 → 1; −0,714 → −1
		{100, 129, 128, 100, 100, 102}, // −0,344 → 0; 1,772 → 2
		{100, 128, 130, 103, 99, 100},  // 2,804 → 3; −1,428 → −1
		{76, 85, 255, 254, 0, 0},
		{29, 255, 107, 0, 0, 254},
	} {
		if r, g, b := rgbDeYCC(c[0], c[1], c[2]); r != c[3] || g != c[4] || b != c[5] {
			t.Errorf("(%d, %d, %d) = (%d, %d, %d), quería (%d, %d, %d)", c[0], c[1], c[2], r, g, b, c[3], c[4], c[5])
		}
	}
}

// Al pintar solo se convierte a RGBA lo que se ve del JPEG, y sale lo mismo que
// convirtiéndolo entero.
func TestParaXImageDaSoloLoVisible(t *testing.T) {
	t.Parallel()
	rnd := rand.New(rand.NewSource(7))
	m := image.NewYCbCr(image.Rect(0, 0, 301, 233), image.YCbCrSubsampleRatio420)
	for _, p := range [][]byte{m.Y, m.Cb, m.Cr} {
		for i := range p {
			p[i] = byte(rnd.Intn(256))
		}
	}
	entera := trozoRGBA(m, m.Rect)
	dst := image.Rect(5, 9, 65, 58)
	menores := 0
	for caso := range 300 {
		s2d := matrizAlAzar(rnd, m.Rect, dst)
		if caso%3 == 0 { // ampliada: se ve un trozo
			e := 1.5 + 4*rnd.Float64()
			s2d = f64.Aff3{e, 0, -e * rnd.Float64() * 250, 0, e, -e * rnd.Float64() * 180}
		}
		q := []draw.Transformer{draw.NearestNeighbor, draw.BiLinear, draw.CatmullRom}[caso%3]
		a, b := image.NewRGBA(dst), image.NewRGBA(dst)
		img, sr := paraXImage(m, s2d, dst)
		q.Transform(a, s2d, img, sr, draw.Over, nil)
		q.Transform(b, s2d, entera, entera.Rect, draw.Over, nil)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Fatalf("caso %d (%v, trozo %v): no sale lo mismo que con la imagen entera", caso, s2d, sr)
		}
		if sr.Dx()*sr.Dy() < m.Rect.Dx()*m.Rect.Dy()/2 {
			menores++
		}
	}
	if menores < 50 {
		t.Errorf("solo %d de 300 convirtieron menos de media imagen", menores)
	}
}

// El CMYK con las tintas de color a media resolución también se suaviza: el
// decodificador de Go las repite, y pasa por el propio aunque Go lo lea.
func TestTintasReducidasSeSuavizan(t *testing.T) {
	t.Parallel()
	valor := func(c, bx, _ int) int {
		if c == 1 {
			return 40 + 100*bx
		}
		return 128
	}
	j := jpegPrueba{
		ancho: 48, alto: 16, valor: valor, adobe: 0,
		comps: []compJPEGPrueba{{1, 2, 2}, {2, 1, 1}, {3, 1, 1}, {4, 2, 2}},
	}.codificar()
	if _, err := decodificarJPEGEstricto(j.datos); err != nil {
		t.Fatalf("Go no lo lee: la prueba no prueba nada: %v", err)
	}
	img, err := decodificarJPEG(j.datos)
	if err != nil {
		t.Fatal(err)
	}
	// Entre el bloque de 40 y el de 140, a 16 píxeles: 40, 65, 115, 140.
	for i, w := range []uint8{40, 65, 115, 140} {
		if g := 255 - img.(*image.CMYK).CMYKAt(14+i, 5).M; g != w {
			t.Errorf("columna %d: %d, quería %d", 14+i, g, w)
		}
	}
}
