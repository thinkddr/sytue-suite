// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/color"
	"math/rand"
	"strings"
	"testing"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// catmullRomAlineado da los mismos bytes que draw.CatmullRom.Transform en todo
// lo que acepta: reducir y ampliar, imagen opaca o con transparencia, volteada
// en cualquiera de los dos ejes, a medio píxel, saliéndose del destino y sobre
// un trozo de él; RGBA, NRGBA opaca y con transparencia, gris, los JPEG (YCbCr)
// con cada submuestreo de croma, también recortados en una esquina impar, y los
// escaneos de un bit sin expandir, frente a x/image con ellos expandidos; y
// bajo la máscara de un recorte o con un alfa constante. Lo que no acepta (girada,
// sesgada, de otro tipo, con otras máscaras) lo devuelve sin tocar el destino.
// VISTO EN ROJO: sin recorrer las filas al revés con la imagen boca abajo, sin
// mezclar la transparencia, sin ensanchar el núcleo al reducir, pintando los
// píxeles cuyo centro cae fuera de la imagen, sin acotar el color al alfa, con
// la croma de 4:2:0 por columnas enteras, sin acotar lo convertido de YCbCr y
// con la croma de un recorte impar contada desde su esquina.
func TestCatmullRomAlineadoComoXImage(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	reducida := f64.Aff3{180.0 / 400, 0, 37, 0, 135.0 / 300, 21}
	casos := []struct {
		nombre string
		sw, sh int
		aff    f64.Aff3
		alfa   bool
		tipo   string
		sub    image.Rectangle
	}{
		{"foto reducida", 400, 300, reducida, false, "rgba", image.Rectangle{}},
		{"con transparencia", 400, 300, reducida, true, "rgba", image.Rectangle{}},
		{"ampliada a medio píxel", 30, 20, f64.Aff3{2.7, 0, 10.3, 0, 1.9, 5.6}, false, "rgba", image.Rectangle{}},
		{"saliéndose del destino", 64, 48, f64.Aff3{0.77, 0, -12, 0, 0.61, -7.5}, true, "rgba", image.Rectangle{}},
		{"boca abajo", 120, 90, f64.Aff3{0.6, 0, 20, 0, -0.55, 160}, false, "rgba", image.Rectangle{}},
		{"espejo", 120, 90, f64.Aff3{-0.6, 0, 150, 0, 0.55, 10}, true, "rgba", image.Rectangle{}},
		{"volteada en los dos", 120, 90, f64.Aff3{-1.3, 0, 190, 0, -1.1, 170}, false, "rgba", image.Rectangle{}},
		{"NRGBA opaca", 200, 150, f64.Aff3{0.41, 0, 3, 0, 0.39, 4}, false, "nrgba", image.Rectangle{}},
		{"sobre un trozo del destino", 200, 150, f64.Aff3{0.9, 0, 3, 0, 0.8, 4}, true, "rgba", image.Rect(40, 30, 150, 110)},
		{"un píxel", 1, 1, f64.Aff3{50, 0, 3, 0, 40, 4}, false, "rgba", image.Rectangle{}},
		{"gris", 160, 120, f64.Aff3{0.77, 0, 5, 0, -0.81, 150}, false, "gris", image.Rectangle{}},
		{"JPEG 4:2:0", 400, 300, reducida, false, "420", image.Rectangle{}},
		{"JPEG 4:2:0 recortado", 400, 300, reducida, false, "420 recortado", image.Rectangle{}},
		{"JPEG 4:4:4", 90, 70, f64.Aff3{1.7, 0, 3, 0, 1.3, 9}, false, "444", image.Rectangle{}},
		{"JPEG 4:2:2", 151, 97, f64.Aff3{-0.63, 0, 160, 0, 0.71, 2}, false, "422", image.Rectangle{}},
		{"JPEG 4:4:0", 151, 97, f64.Aff3{0.63, 0, 10, 0, -0.71, 90}, false, "440", image.Rectangle{}},
		{"JPEG 4:1:1", 133, 77, f64.Aff3{0.93, 0, 4, 0, 0.97, 6}, false, "411", image.Rectangle{}},
		{"JPEG 4:1:0", 133, 77, f64.Aff3{0.33, 0, 4, 0, 1.97, 6}, false, "410", image.Rectangle{}},
		{"opaca bajo un recorte", 400, 300, reducida, false, "rgba recorte", image.Rectangle{}},
		{"transparente bajo un recorte", 400, 300, reducida, true, "rgba recorte", image.Rectangle{}},
		{"JPEG bajo un recorte en un trozo", 151, 97, f64.Aff3{1.1, 0, 3, 0, -1.3, 150}, false, "420 recorte", image.Rect(30, 20, 170, 160)},
		{"opaca al 40 %", 200, 150, f64.Aff3{0.9, 0, 3, 0, 0.8, 4}, false, "rgba alfa", image.Rectangle{}},
		{"transparente al 40 %", 200, 150, f64.Aff3{0.9, 0, 3, 0, 0.8, 4}, true, "rgba alfa", image.Rectangle{}},
		{"JPEG al 40 % bajo un recorte", 400, 300, reducida, false, "420 recorte alfa", image.Rectangle{}},
		{"NRGBA transparente", 200, 150, f64.Aff3{0.41, 0, 3, 0, 0.39, 4}, true, "nrgba", image.Rectangle{}},
		{"NRGBA transparente ampliada", 30, 20, f64.Aff3{2.7, 0, 10.3, 0, -1.9, 50.6}, true, "nrgba", image.Rectangle{}},
		{"NRGBA transparente bajo un recorte", 400, 300, reducida, true, "nrgba recorte", image.Rectangle{}},
		{"NRGBA transparente al 40 %", 200, 150, f64.Aff3{0.9, 0, 3, 0, 0.8, 4}, true, "nrgba alfa", image.Rectangle{}},
		{
			"NRGBA opaca al 40 % bajo un recorte", 151, 97,
			f64.Aff3{-1.1, 0, 170, 0, 1.3, 3},
			false, "nrgba recorte alfa",
			image.Rect(30, 20, 170, 160),
		},
		// Un cuarto de vuelta, con y sin espejo: cada columna de destino sale de
		// una fila de origen.
		{"girada un cuarto", 400, 300, f64.Aff3{0, 0.45, 20, -0.42, 0, 175}, false, "rgba", image.Rectangle{}},
		{"girada tres cuartos", 120, 90, f64.Aff3{0, -0.6, 150, 0.55, 0, 10}, true, "nrgba", image.Rectangle{}},
		{"girada con espejo", 120, 90, f64.Aff3{0, 0.6, 20, 0.55, 0, 10}, true, "rgba", image.Rectangle{}},
		{"girada con el otro espejo", 120, 90, f64.Aff3{0, -0.6, 150, -0.55, 0, 90}, false, "nrgba", image.Rectangle{}},
		{"girada y ampliada", 30, 20, f64.Aff3{0, 2.7, 10.3, -1.9, 0, 120.6}, true, "nrgba", image.Rectangle{}},
		{"JPEG girado saliéndose", 151, 97, f64.Aff3{0, 1.1, 3, -1.3, 0, 190}, false, "420", image.Rectangle{}},
		{"JPEG girado bajo un recorte en un trozo", 151, 97, f64.Aff3{0, 1.1, 3, -1.3, 0, 190}, false, "420 recorte", image.Rect(30, 20, 170, 160)},
		{"gris girado al 40 %", 160, 120, f64.Aff3{0, -0.77, 150, 0.81, 0, 5}, false, "gris alfa", image.Rectangle{}},
		{"NRGBA transparente girada bajo un recorte", 400, 300, f64.Aff3{0, 0.45, 20, -0.42, 0, 175}, true, "nrgba recorte", image.Rectangle{}},
		// Filas grises y en color mezcladas en el anillo: las grises se suman
		// con un canal, y la fila de destino solo si todas las suyas lo son.
		{"gris a ratos", 400, 300, reducida, false, "rgba a ratos", image.Rectangle{}},
		{"gris a ratos ampliada", 30, 20, f64.Aff3{2.7, 0, 10.3, 0, 1.9, 5.6}, true, "rgba a ratos", image.Rectangle{}},
		{"NRGBA gris a ratos transparente", 200, 150, f64.Aff3{0.41, 0, 3, 0, 0.39, 4}, true, "nrgba a ratos", image.Rectangle{}},
		{"gris a ratos girada bajo un recorte", 400, 300, f64.Aff3{0, 0.45, 20, -0.42, 0, 175}, true, "rgba a ratos recorte", image.Rectangle{}},
		{"gris girado al 40 % boca abajo", 160, 120, f64.Aff3{0.77, 0, 5, 0, -0.81, 150}, false, "gris recorte alfa", image.Rectangle{}},
		// Un escaneo de un bit, que se lee sin expandir: en blanco y negro, en
		// dos colores, con bytes de más al final de cada fila y cortado.
		{"fax reducido", 400, 300, reducida, false, "un bit", image.Rectangle{}},
		{"fax en dos colores ampliado", 30, 20, f64.Aff3{2.7, 0, 10.3, 0, 1.9, 5.6}, false, "un bit color", image.Rectangle{}},
		{"fax cortado boca abajo", 151, 97, f64.Aff3{0.63, 0, 10, 0, -0.71, 90}, false, "un bit cortado", image.Rectangle{}},
		{"fax en dos colores bajo un recorte con alfa", 400, 300, reducida, false, "un bit color recorte alfa", image.Rectangle{}},
		// Con papel en blanco: filas y columnas enteras de un color, que se
		// suman una vez y se copian. Frente a la misma imagen expandida, no
		// frente a x/image: un píxel mitad blanco y mitad negro vale 32767,5,
		// justo entre dos niveles, y ahí el orden de la suma —dos pasadas
		// aquí, el núcleo entero allí— decide hacia dónde redondea.
		{"fax con papel", 400, 300, reducida, false, "un bit liso", image.Rectangle{}},
		{"fax con papel en dos colores ampliado", 30, 20, f64.Aff3{2.7, 0, 10.3, 0, 1.9, 5.6}, false, "un bit color liso", image.Rectangle{}},
		{"fax con papel cortado, boca abajo y en un trozo", 200, 150, f64.Aff3{0.9, 0, 3, 0, -0.8, 130}, false, "un bit liso cortado", image.Rect(40, 30, 150, 110)},
		{"fax con papel en dos colores bajo un recorte", 400, 300, reducida, false, "un bit color liso recorte", image.Rectangle{}},
		{"fax con papel en dos colores con alfa", 400, 300, reducida, false, "un bit color liso alfa", image.Rectangle{}},
		// Una máscara de imagen de un color liso: uno de los dos colores es el
		// transparente, y la imagen no es opaca salvo si es toda de tinta.
		{"máscara de imagen reducida", 400, 300, reducida, false, "un bit estarcido", image.Rectangle{}},
		{"máscara de imagen ampliada bajo un recorte", 30, 20, f64.Aff3{2.7, 0, 10.3, 0, 1.9, 5.6}, false, "un bit estarcido recorte", image.Rectangle{}},
		{"máscara de imagen cortada al 40 %", 151, 97, f64.Aff3{0.63, 0, 10, 0, -0.71, 90}, false, "un bit estarcido cortado alfa", image.Rectangle{}},
		{"máscara de imagen con huecos", 400, 300, reducida, false, "un bit estarcido liso", image.Rectangle{}},
		{"máscara de imagen con huecos bajo un recorte", 200, 150, f64.Aff3{0.9, 0, 3, 0, -0.8, 130}, false, "un bit estarcido liso recorte", image.Rect(40, 30, 150, 110)},
		{"máscara de imagen toda de tinta", 200, 150, f64.Aff3{0.41, 0, 3, 0, 0.39, 4}, false, "un bit estarcido lleno", image.Rectangle{}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			tipo, conRecorte := strings.CutSuffix(c.tipo, " alfa")
			opc := &draw.Options{}
			if conRecorte {
				opc.SrcMask = image.NewUniform(color.Alpha{A: 102})
			}
			if tipo, conRecorte = strings.CutSuffix(tipo, " recorte"); conRecorte {
				// Una máscara que no cubre todo el destino ni empieza en su esquina,
				// con huecos, bordes suaves y zonas enteras.
				m := image.NewAlpha(image.Rect(17, 11, 190, 170))
				for i := range m.Pix {
					switch rnd.Intn(3) {
					case 0:
						m.Pix[i] = 255
					case 1:
						m.Pix[i] = byte(rnd.Intn(256))
					}
				}
				opc.DstMask = m
			}
			src := imagenCatmullRom(rnd, tipo, c.sw, c.sh, c.alfa)
			r := src.Bounds()
			fondo := image.NewRGBA(image.Rect(0, 0, 200, 180))
			for i := range fondo.Pix {
				fondo.Pix[i] = byte(rnd.Intn(256))
			}
			quiero := image.NewRGBA(fondo.Rect)
			copy(quiero.Pix, fondo.Pix)
			got := image.NewRGBA(fondo.Rect)
			copy(got.Pix, fondo.Pix)
			dq, dg := draw.Image(quiero), got
			if !c.sub.Empty() {
				dq = quiero.SubImage(c.sub).(*image.RGBA)
				dg = got.SubImage(c.sub).(*image.RGBA)
			}
			if strings.Contains(tipo, "liso") {
				if !catmullRomAlineado(dq.(*image.RGBA), c.aff, paraXImageEntera(src), r, opc) {
					t.Fatal("no aceptó la imagen expandida")
				}
			} else {
				draw.CatmullRom.Transform(dq, c.aff, paraXImageEntera(src), r, draw.Over, opc)
			}
			if !catmullRomAlineado(dg, c.aff, src, r, opc) {
				t.Fatal("no lo aceptó")
			}
			if !bytes.Equal(got.Pix, quiero.Pix) {
				n := 0
				for i := range got.Pix {
					if got.Pix[i] != quiero.Pix[i] {
						n++
					}
				}
				t.Errorf("%d bytes distintos de los de x/image", n)
			}
		})
	}

	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	dst := image.NewRGBA(image.Rect(0, 0, 16, 16))
	recta := f64.Aff3{1, 0, 0, 0, 1, 0}
	for _, aff := range []f64.Aff3{{1, 0.2, 0, 0, 1, 0}, {1, 0, 0, 0.1, 1, 0}, {0, 0, 0, 0, 1, 0}, {0, 1, 0, 1, 0.1, 0}, {0, 1, 0, 0, 0, 0}} {
		if catmullRomAlineado(dst, aff, src, src.Rect, nil) {
			t.Errorf("aceptó la matriz %v, que gira, sesga o aplasta", aff)
		}
	}
	if catmullRomAlineado(dst, recta, image.NewRGBA64(src.Rect), src.Rect, nil) {
		t.Error("aceptó una imagen RGBA64, que no sabe leer")
	}
	for _, opc := range []*draw.Options{
		{DstMask: image.NewGray(dst.Rect)},
		{SrcMask: image.NewAlpha(src.Rect)},
		{DstMask: image.NewAlpha(dst.Rect), DstMaskP: image.Pt(1, 0)},
		{SrcMask: image.NewUniform(color.Alpha{A: 9}), SrcMaskP: image.Pt(0, 1)},
	} {
		if catmullRomAlineado(dst, recta, src, src.Rect, opc) {
			t.Errorf("aceptó las máscaras %+v, que no son las del rasterizador", opc)
		}
	}
}

// imagenCatmullRom es una imagen al azar del tipo pedido: "rgba", "nrgba",
// "gris", o un JPEG con su submuestreo ("420", "444"…); "420 recortado" es un
// trozo de una mayor que empieza en una columna y una fila impares.
func imagenCatmullRom(rnd *rand.Rand, tipo string, w, h int, alfa bool) image.Image {
	if resto, ok := strings.CutPrefix(tipo, "un bit"); ok {
		// Un escaneo de un bit, opaco: negro y blanco, o dos colores al azar.
		colores := [2]color.NRGBA{{A: 255}, {R: 255, G: 255, B: 255, A: 255}}
		if strings.Contains(resto, "color") {
			for v := range colores {
				colores[v] = color.NRGBA{R: byte(rnd.Intn(256)), G: byte(rnd.Intn(256)), B: byte(rnd.Intn(256)), A: 255}
			}
		}
		if strings.Contains(resto, "estarcido") {
			// Una máscara de imagen de un color liso: el otro es el
			// transparente, sea el de los ceros o el de los unos.
			c := color.NRGBA{R: byte(rnd.Intn(256)), G: byte(rnd.Intn(256)), B: byte(rnd.Intn(256)), A: 255}
			colores = [2]color.NRGBA{c, {}}
			if rnd.Intn(2) == 0 {
				colores = [2]color.NRGBA{{}, c}
			}
		}
		porFila := (w+7)/8 + rnd.Intn(3)
		datos := make([]byte, porFila*h)
		for i := range datos {
			datos[i] = byte(rnd.Intn(256))
		}
		if strings.Contains(resto, "liso") {
			// Como un fax: filas enteras de papel o de tinta, filas de un color
			// con una sola mota del otro y, en las demás, tramos largos de un
			// color con alguna mancha.
			for y := range h {
				modo := rnd.Intn(6)
				for i := y * porFila; i < (y+1)*porFila; i++ {
					switch {
					case modo == 0 || modo == 4 || modo == 3 && rnd.Intn(10) < 6:
						datos[i] = 0xff
					case modo == 1 || modo == 5 || modo == 3 && rnd.Intn(10) < 7:
						datos[i] = 0
					}
				}
				if modo >= 4 {
					x := rnd.Intn(w)
					datos[y*porFila+x/8] ^= 0x80 >> (x % 8)
				}
			}
		}
		if strings.Contains(resto, "lleno") {
			// Toda de tinta: opaca, aunque uno de sus colores no lo sea.
			tinta := byte(0)
			if colores[0].A == 0 {
				tinta = 0xff
			}
			for i := range datos {
				datos[i] = tinta
			}
		}
		if strings.Contains(resto, "cortado") {
			datos = datos[:len(datos)*2/3]
		}
		return imagenDeUnBitEnColores(datos, colores, w, h, porFila)
	}
	if base, ok := strings.CutSuffix(tipo, " a ratos"); ok {
		// Gris salvo una fila de cada tres, en color, y de esas, una de cada
		// dos con el verde igual al rojo y solo el azul distinto.
		img := imagenCatmullRom(rnd, base, w, h, alfa)
		var pix []byte
		switch m := img.(type) {
		case *image.RGBA:
			pix = m.Pix
		case *image.NRGBA:
			pix = m.Pix
		}
		for i := 0; i < len(pix); i += 4 {
			switch y := i / (4 * w); {
			case y%3 != 0:
				pix[i+1], pix[i+2] = pix[i], pix[i]
			case y%6 == 0:
				pix[i+1] = pix[i]
			}
		}
		return img
	}
	r := image.Rect(0, 0, w, h)
	submuestreo := map[string]image.YCbCrSubsampleRatio{
		"444": image.YCbCrSubsampleRatio444, "422": image.YCbCrSubsampleRatio422,
		"420": image.YCbCrSubsampleRatio420, "420 recortado": image.YCbCrSubsampleRatio420,
		"440": image.YCbCrSubsampleRatio440, "411": image.YCbCrSubsampleRatio411,
		"410": image.YCbCrSubsampleRatio410,
	}
	if ss, ok := submuestreo[tipo]; ok {
		y := image.NewYCbCr(image.Rect(0, 0, w+13, h+7), ss)
		for _, p := range [][]byte{y.Y, y.Cb, y.Cr} {
			for i := range p {
				p[i] = byte(rnd.Intn(256))
			}
		}
		if tipo == "420 recortado" {
			return y.SubImage(image.Rect(13, 7, w+13, h+7))
		}
		return y.SubImage(r)
	}
	if tipo == "gris" {
		g := image.NewGray(r)
		for i := range g.Pix {
			g.Pix[i] = byte(rnd.Intn(256))
		}
		return g
	}
	pix := make([]byte, w*h*4)
	for i := 0; i < len(pix); i += 4 {
		a := byte(255)
		if alfa {
			a = byte(rnd.Intn(256))
		}
		pix[i+3] = a
		for k := range 3 {
			// En NRGBA el color no está premultiplicado y puede pasar del alfa.
			if tipo == "nrgba" {
				pix[i+k] = byte(rnd.Intn(256))
			} else {
				pix[i+k] = byte(rnd.Intn(int(a) + 1))
			}
		}
	}
	if tipo == "nrgba" {
		return &image.NRGBA{Pix: pix, Stride: 4 * w, Rect: r}
	}
	return &image.RGBA{Pix: pix, Stride: 4 * w, Rect: r}
}

// paraXImageEntera es paraXImage con toda la imagen a la vista.
func paraXImageEntera(img image.Image) image.Image {
	e, _ := paraXImage(img, f64.Aff3{1, 0, 0, 0, 1, 0}, img.Bounds())
	return e
}
