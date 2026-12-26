// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"math/rand"
	"testing"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// catmullRomGirado da los mismos bytes que draw.CatmullRom.Transform con
// cualquier matriz —girada, sesgada, volteada, reduciendo o ampliando, con
// un eje de cada— para cada tipo de imagen que lee lectorDeFilas (los
// escaneos de un bit, frente a x/image con ellos expandidos) y cada
// submuestreo de JPEG, bajo la máscara de un recorte que no cubre todo el
// destino, con un alfa constante o con los dos, sobre un destino que no
// empieza en el origen. Sin máscaras no pinta nada: ahí x/image tiene sus
// caminos propios, con otras cuentas.
func TestCatmullRomGiradoComoXImage(t *testing.T) {
	tipos := []struct {
		nombre string
		alfa   bool
	}{
		{"rgba", false},
		{"rgba", true},
		{"nrgba", false},
		{"nrgba", true},
		{"gris", false},
		{"444", false},
		{"422", false},
		{"420", false},
		{"420 recortado", false},
		{"440", false},
		{"411", false},
		{"410", false},
		{"un bit", false},
		{"un bit color", false},
		{"un bit color cortado", false},
		{"un bit liso", false},
		{"un bit color liso cortado", false},
		{"un bit estarcido", false},
		{"un bit estarcido liso cortado", false},
		{"un bit estarcido lleno", false},
	}
	rnd := rand.New(rand.NewSource(1906))
	for _, tipo := range tipos {
		for caso := range 40 {
			img := imagenCatmullRom(rnd, tipo.nombre, 3+rnd.Intn(30), 3+rnd.Intn(30), tipo.alfa)
			sr := img.Bounds()
			marco := image.Rect(-7, 5, 70, 66)
			fondo := image.NewRGBA(marco)
			for i := range fondo.Pix {
				fondo.Pix[i] = byte(rnd.Intn(256))
			}
			var dst *image.RGBA
			if caso%3 == 0 {
				dst = fondo.SubImage(image.Rect(2, 9, 61, 58)).(*image.RGBA)
			} else {
				dst = fondo
			}
			s2d := matrizAlAzar(rnd, sr, dst.Bounds())
			opc := &draw.Options{}
			switch caso % 4 {
			case 0, 1:
				opc.DstMask = mascaraAlAzar(rnd, image.Rect(0, 12, 55, 70))
			case 2:
				opc.SrcMask = image.NewUniform(color.Alpha{A: uint8(rnd.Intn(256))})
			case 3:
				opc.DstMask = mascaraAlAzar(rnd, image.Rect(-20, -3, 40, 50))
				opc.SrcMask = image.NewUniform(color.Alpha{A: uint8(rnd.Intn(256))})
			}

			a := clonarRGBA(dst)
			if !catmullRomGirado(a, s2d, img, sr, opc, nil) {
				t.Fatalf("%s %v, caso %d: no pinta con máscaras", tipo.nombre, tipo.alfa, caso)
			}
			b := clonarRGBA(dst)
			draw.CatmullRom.Transform(b, s2d, paraXImageEntera(img), sr, draw.Over, opc)
			if !bytes.Equal(a.Pix, b.Pix) {
				t.Fatalf("%s %v, caso %d (s2d %v, %v): no da los bytes de x/image", tipo.nombre, tipo.alfa, caso, s2d, sr)
			}

			sinMascaras := clonarRGBA(dst)
			if catmullRomGirado(sinMascaras, s2d, img, sr, &draw.Options{}, nil) || catmullRomGirado(sinMascaras, s2d, img, sr, nil, nil) ||
				!bytes.Equal(sinMascaras.Pix, dst.Pix) {
				t.Fatalf("%s %v, caso %d: sin máscaras tiene que dejárselo a x/image", tipo.nombre, tipo.alfa, caso)
			}
		}
	}
}

// TestCatmullRomGiradoConFilasGuardadas: con las filas de una pintada guardadas
// para la siguiente, cada pintada sigue dando los bytes de x/image, ya sea de la
// misma imagen con lo mismo (como en las celdas de un mosaico), con otro alfa de
// origen, sin él, con otro trozo de la imagen, o de otra imagen, también del
// mismo tamaño. Y la segunda pintada de lo mismo ya no convierte ninguna fila.
// VISTO EN ROJO: sin la imagen, sin el trozo o sin el alfa en lo que identifica
// las filas guardadas.
func TestCatmullRomGiradoConFilasGuardadas(t *testing.T) {
	rnd := rand.New(rand.NewSource(2412))
	var guardadas filasGiradas
	var img image.Image
	var sr image.Rectangle
	opc := &draw.Options{DstMask: mascaraAlAzar(rnd, image.Rect(-20, -3, 40, 50))}
	tipos := []string{"rgba", "nrgba", "420", "gris", "un bit color"}
	for caso := range 480 {
		switch caso % 6 {
		case 0: // otra imagen
			img = imagenCatmullRom(rnd, tipos[rnd.Intn(len(tipos))], 6+rnd.Intn(30), 6+rnd.Intn(30), rnd.Intn(2) == 0)
			sr = img.Bounds()
		case 5: // otra del mismo tamaño, con el mismo trozo
			img = imagenCatmullRom(rnd, tipos[rnd.Intn(len(tipos))], img.Bounds().Dx(), img.Bounds().Dy(), rnd.Intn(2) == 0)
		case 1: // otro alfa de origen
			opc = &draw.Options{DstMask: opc.DstMask, SrcMask: image.NewUniform(color.Alpha{A: uint8(rnd.Intn(255))})}
		case 2: // sin alfa de origen, solo el recorte
			opc = &draw.Options{DstMask: mascaraAlAzar(rnd, image.Rect(0, 12, 55, 70))}
		case 3: // otro trozo de la misma imagen
			b := img.Bounds()
			sr = image.Rect(b.Min.X+rnd.Intn(3), b.Min.Y+rnd.Intn(3), b.Max.X-rnd.Intn(3), b.Max.Y-rnd.Intn(3))
		case 4: // lo mismo otra vez, en otro sitio
		}
		if !sr.In(img.Bounds()) {
			t.Fatalf("caso %d: el trozo %v no cae en la imagen %v", caso, sr, img.Bounds())
		}
		dst := image.NewRGBA(image.Rect(-7, 5, 70, 66))
		for i := range dst.Pix {
			dst.Pix[i] = byte(rnd.Intn(256))
		}
		s2d := matrizAlAzar(rnd, sr, dst.Bounds())
		a := clonarRGBA(dst)
		if !catmullRomGirado(a, s2d, img, sr, opc, &guardadas) {
			t.Fatalf("caso %d: no pinta", caso)
		}
		b := clonarRGBA(dst)
		draw.CatmullRom.Transform(b, s2d, paraXImageEntera(img), sr, draw.Over, opc)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Fatalf("caso %d (%T, %v, %v): con las filas guardadas no da los bytes de x/image", caso, img, sr, opc.SrcMask)
		}
	}

	img = imagenCatmullRom(rnd, "420", 96, 96, false)
	dst := image.NewRGBA(image.Rect(0, 0, 90, 90))
	s2d := f64.Aff3{0.6, -0.2, 20, 0.2, 0.6, 5}
	opc = &draw.Options{DstMask: mascaraAlAzar(rnd, dst.Bounds())}
	catmullRomGirado(dst, s2d, img, img.Bounds(), opc, &guardadas)
	if n := testing.AllocsPerRun(3, func() { catmullRomGirado(dst, s2d, img, img.Bounds(), opc, &guardadas) }); n > 10 {
		t.Fatalf("%v reservas al pintar otra vez lo mismo: vuelve a convertir las filas", n)
	}
}

// Lo que ahorra: x/image reserva memoria por cada muestra bajo el núcleo, unas
// 50 por píxel al reducir una foto un tercio; aquí, una fila por cada fila de
// origen que se lee.
func TestCatmullRomGiradoNoReservaPorMuestra(t *testing.T) {
	rnd := rand.New(rand.NewSource(36))
	img := imagenCatmullRom(rnd, "420", 96, 96, false)
	dst := image.NewRGBA(image.Rect(0, 0, 90, 90))
	ang := 0.3
	s2d := f64.Aff3{64.0 / 96 * math.Cos(ang), -64.0 / 96 * math.Sin(ang), 20, 64.0 / 96 * math.Sin(ang), 64.0 / 96 * math.Cos(ang), 5}
	opc := &draw.Options{DstMask: mascaraAlAzar(rnd, dst.Bounds())}
	n := testing.AllocsPerRun(3, func() {
		if !catmullRomGirado(dst, s2d, img, img.Bounds(), opc, nil) {
			t.Fatal("no pinta")
		}
	})
	if n > 120 {
		t.Fatalf("%v reservas por pintada; se esperaban unas 100 (una por fila de origen)", n)
	}
}

// matrizAlAzar lleva sr a algún sitio del destino con giro, sesgo, simetría y
// escalas distintas en cada eje, entre reducir a una décima y ampliar cuatro
// veces.
func matrizAlAzar(rnd *rand.Rand, sr, d image.Rectangle) f64.Aff3 {
	escala := func() float64 { return math.Exp(rnd.Float64()*math.Log(40)) / 10 }
	ang := rnd.Float64() * 2 * math.Pi
	sx, sy, sesgo := escala(), escala(), (rnd.Float64()-0.5)*0.8
	if rnd.Intn(4) == 0 {
		sx = -sx
	}
	c, s := math.Cos(ang), math.Sin(ang)
	m := f64.Aff3{c * sx, (c*sesgo - s) * sy, 0, s * sx, (s*sesgo + c) * sy, 0}
	cx, cy := float64(sr.Min.X+sr.Max.X)/2, float64(sr.Min.Y+sr.Max.Y)/2
	tx := float64(d.Min.X) + rnd.Float64()*float64(d.Dx())
	ty := float64(d.Min.Y) + rnd.Float64()*float64(d.Dy())
	m[2] = tx - m[0]*cx - m[1]*cy
	m[5] = ty - m[3]*cx - m[4]*cy
	return m
}

func mascaraAlAzar(rnd *rand.Rand, r image.Rectangle) *image.Alpha {
	m := image.NewAlpha(r)
	for i := range m.Pix {
		switch rnd.Intn(3) {
		case 0:
		case 1:
			m.Pix[i] = 0xff
		default:
			m.Pix[i] = byte(rnd.Intn(256))
		}
	}
	return m
}
