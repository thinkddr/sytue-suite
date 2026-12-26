// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"
)

// imagenDeUnBit, la de los faxes y escaneos en blanco y negro, da los mismos
// píxeles que leerlos de uno en uno con pintarMuestras: expandida, por At y
// reducida por bloques fila a fila contando bits, sin expandirla; en cada
// espacio de un componente y en una paleta, con /Decode al revés o a medias,
// con filas que no acaban en un byte entero o que traen bytes de más, con
// bloques de más de un byte o más anchos que la imagen y con el flujo cortado
// en cualquier sitio, que cuenta como cero.
func TestMuestrasDeUnBitComoUnaAUna(t *testing.T) {
	espacios := []string{
		`/DeviceGray`,
		`[/CalGray << /WhitePoint [0.9505 1 1.089] /Gamma 2.2 >>]`,
		`[/Indexed /DeviceRGB 1 <FF8000 0040C0>]`,
		`[/Separation /Tinta /DeviceCMYK 5 0 R]`,
		`[/Separation /Sin /DeviceCMYK]`,
	}
	objetos := append([]string{psTintaGuardada}, espacios...)
	d, err := LeerPDF(pdfConContenido(t, "", "", objetos...))
	if err != nil {
		t.Fatal(err)
	}
	l := &lienzo{d: d}
	decodes := [][]float64{nil, {1, 0}, {0.3, 0.7}}
	rnd := rand.New(rand.NewPCG(5100, 6600))
	for i, nombre := range espacios {
		ec := l.espacio(pdfRef{Num: 6 + i}, 0)
		if ec.componentes() != 1 && ec.clase != "Indexed" {
			t.Fatalf("%s: %d componentes", nombre, ec.componentes())
		}
		for caso := range 200 {
			decode := decodes[caso%len(decodes)]
			ancho, alto := 1+rnd.IntN(90), 1+rnd.IntN(4)
			porFila := (ancho + 7) / 8
			if caso%4 == 1 {
				porFila += 1 + rnd.IntN(3)
			}
			datos := make([]byte, porFila*alto)
			for k := range datos {
				datos[k] = byte(rnd.IntN(256))
			}
			if caso%3 == 0 {
				datos = datos[:rnd.IntN(len(datos)+1)]
			}
			u := nuevaImagenDeUnBit(datos, nuevosPixelesDeMuestras(ec, decode, 1, 1, ancho*alto), ancho, alto, porFila)
			b := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
			pintarMuestras(b, datos, nuevosPixelesDeMuestras(ec, decode, 1, 1, ancho*alto), false, 1, porFila, nil)
			if !bytes.Equal(u.expandida().Pix, b.Pix) {
				t.Fatalf("%s, /Decode %v, %d×%d con %d bytes: no da los píxeles de uno en uno", nombre, decode, ancho, alto, len(datos))
			}
			for y := -1; y <= alto; y++ {
				for x := -1; x <= ancho; x++ {
					if u.At(x, y) != b.At(x, y) {
						t.Fatalf("%s: At(%d, %d) = %v, se esperaba %v", nombre, x, y, u.At(x, y), b.At(x, y))
					}
				}
			}
			fx, fy := 2+rnd.IntN(5), 2+rnd.IntN(3)
			if caso%2 == 1 {
				fx = 2 + rnd.IntN(ancho+10)
			}
			sinExpandir := nuevaImagenDeUnBit(datos, nuevosPixelesDeMuestras(ec, decode, 1, 1, ancho*alto), ancho, alto, porFila)
			if !bytes.Equal(reducirPorBloques(sinExpandir, fx, fy).Pix, reducirPorBloques(b, fx, fy).Pix) || sinExpandir.nrgba != nil {
				t.Fatalf("%s, %d×%d en bloques de %d×%d: reducida sin expandir no da lo mismo", nombre, ancho, alto, fx, fy)
			}
		}
	}

	// Bloques de una muestra de ancho o de alto; de 2, 4 y 8, que se cuentan
	// byte a byte; enteros de más de 65 536 píxeles, que no caben en la tabla
	// de medias, y de más de 57 que empiezan en el último bit de un byte
	// (71 = 8·8 + 7), que es lo más que da una lectura de ocho bytes desplazada.
	const ancho, alto = 700, 300
	porFila := (ancho + 7) / 8
	datos := make([]byte, porFila*alto)
	for k := range datos {
		datos[k] = byte(rnd.IntN(256))
	}
	px := func() *pixelesDeMuestras {
		return nuevosPixelesDeMuestras(l.espacio(pdfRef{Num: 8}, 0), nil, 1, 1, ancho*alto)
	}
	b := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
	pintarMuestras(b, datos, px(), false, 1, porFila, nil)
	for _, f := range [][2]int{{300, 250}, {256, 256}, {1, 1}, {1, 7}, {2, 3}, {4, 4}, {8, 2}, {9, 1}, {64, 3}, {71, 5}} {
		u := nuevaImagenDeUnBit(datos, px(), ancho, alto, porFila)
		if !bytes.Equal(reducirPorBloques(u, f[0], f[1]).Pix, reducirPorBloques(b, f[0], f[1]).Pix) {
			t.Errorf("%d×%d en bloques de %d×%d: reducida sin expandir no da lo mismo", ancho, alto, f[0], f[1])
		}
	}
}

// estarcidoDeUnBit, una máscara de imagen de un color liso sin expandir, da los
// mismos píxeles que imagenDeEstarcido: expandida, por At, reducida por bloques
// y al decir si es opaca. Con la muestra que pinta en el cero o, con /Decode
// [1 0], en el uno; con filas que no acaban en un byte entero; con el flujo
// cortado en cualquier sitio, donde no pinta; y toda de tinta, que es opaca.
func TestEstarcidoDeUnBitComoExpandido(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1815, 476))
	for caso := range 600 {
		ancho, alto := 1+rnd.IntN(90), 1+rnd.IntN(5)
		invertir := caso%2 == 1
		datos := make([]byte, (ancho+7)/8*alto)
		for k := range datos {
			switch rnd.IntN(3) {
			case 0:
				datos[k] = byte(rnd.IntN(256))
			case 1:
				datos[k] = 0xff
			}
		}
		if caso%5 == 0 {
			// Toda de tinta.
			tinta := byte(0)
			if invertir {
				tinta = 0xff
			}
			for k := range datos {
				datos[k] = tinta
			}
		}
		if caso%3 == 0 {
			datos = datos[:rnd.IntN(len(datos)+1)]
		}
		c := color.NRGBA{R: byte(rnd.IntN(256)), G: byte(rnd.IntN(256)), B: byte(rnd.IntN(256)), A: 255}
		quiero := imagenDeEstarcido(datos, ancho, alto, invertir, c, nil, matriz{})
		nombre := fmt.Sprintf("caso %d, %d×%d con %d bytes, invertida %v", caso, ancho, alto, len(datos), invertir)

		if got := estarcidoDeUnBit(datos, ancho, alto, invertir, c).opaca(); got != quiero.Opaque() {
			t.Fatalf("%s: opaca() = %v, y la expandida dice %v", nombre, got, quiero.Opaque())
		}
		u := estarcidoDeUnBit(datos, ancho, alto, invertir, c)
		fx, fy := 1+rnd.IntN(5), 1+rnd.IntN(3)
		if caso%2 == 0 {
			fx = 1 + rnd.IntN(ancho+10)
		}
		if !bytes.Equal(reducirPorBloques(u, fx, fy).Pix, reducirPorBloques(quiero, fx, fy).Pix) || u.nrgba != nil {
			t.Fatalf("%s, en bloques de %d×%d: reducida sin expandir no da lo mismo", nombre, fx, fy)
		}
		if !bytes.Equal(u.expandida().Pix, quiero.Pix) {
			t.Fatalf("%s: expandida no da los píxeles de imagenDeEstarcido", nombre)
		}
		for y := -1; y <= alto; y++ {
			for x := -1; x <= ancho; x++ {
				if u.At(x, y) != quiero.At(x, y) {
					t.Fatalf("%s: At(%d, %d) = %v, se esperaba %v", nombre, x, y, u.At(x, y), quiero.At(x, y))
				}
			}
		}
	}

	// Con los dos colores transparentes no hay píxel opaco, sea cual sea el bit.
	for _, v := range []byte{0, 0xff} {
		if imagenDeUnBitEnColores([]byte{v}, [2]color.NRGBA{}, 8, 1, 1).opaca() {
			t.Errorf("con los dos colores transparentes y los bits a %#x, opaca() dice que sí", v)
		}
	}
}
