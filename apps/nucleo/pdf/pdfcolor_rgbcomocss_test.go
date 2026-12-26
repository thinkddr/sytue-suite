// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"math/rand/v2"
	"testing"
)

// componentesDePrueba da n componentes al azar: casi siempre dentro de [0, 1],
// a veces justo en un punto de una rejilla, fuera de rango, NaN o infinitos.
func componentesDePrueba(rnd *rand.Rand, n int, escala float64) []float64 {
	c := make([]float64, n)
	for i := range c {
		switch rnd.IntN(10) {
		case 0:
			c[i] = float64(rnd.IntN(9)) / 8
		case 1:
			c[i] = float64(rnd.IntN(256)) / 255
		case 2:
			c[i] = []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.3, 1.4}[rnd.IntN(5)]
		default:
			c[i] = rnd.Float64()
		}
		c[i] *= escala
	}
	return c
}

// TestRGBComoCSSDaLosBytesDeCSS: los bytes sin cadena son los de la cadena CSS,
// en cada clase de espacio. Un perfil ICC trunca la entrada a 8 bits en css, y
// rgb, que es para imágenes, no: por eso rgbComoCSS no puede ser rgb.
func TestRGBComoCSSDaLosBytesDeCSS(t *testing.T) {
	espacios := []string{
		`/DeviceGray`, `/DeviceRGB`, `/DeviceCMYK`, `/Pattern`,
		`[/ICCBased 5 0 R]`, `[/ICCBased 6 0 R]`,
		`[/CalRGB << /WhitePoint [0.9505 1 1.089] /Gamma [1.8 2.2 2.4] >>]`,
		`[/CalGray << /WhitePoint [0.9505 1 1.089] /Gamma 2.2 >>]`,
		`[/Lab << /WhitePoint [0.9505 1 1.089] /Range [-128 127 -128 127] >>]`,
		`[/Indexed /DeviceRGB 2 <FF000000FF000000FF>]`,
		`[/Indexed [/ICCBased 6 0 R] 1 <00FF00FF00FF00FF>]`,
		`[/Separation /Tinta /DeviceCMYK 7 0 R]`,
		`[/Separation /Tinta [/ICCBased 6 0 R] 7 0 R]`,
		`[/Separation /Tinta [/ICCBased 5 0 R] << /FunctionType 2 /Domain [0 1] /C0 [1 1 1] /C1 [0 0.3 0.9] /N 1 >>]`,
		`[/DeviceN [/A /B] /DeviceRGB << /FunctionType 2 /Domain [0 1] /C0 [0 0 0] /C1 [1 0.5 0.2] /N 1 >>]`,
		`[/Separation /Sin /DeviceCMYK]`,
	}
	objetos := append([]string{
		flujoPDF("/N 3", rgbDePrueba(gammaDePrueba(1.8))),
		flujoPDF("/N 4", cmykDePrueba()),
		psTintaGuardada,
	}, espacios...)
	primero := 5 + len(objetos) - len(espacios)
	d, err := LeerPDF(pdfConContenido(t, "", "", objetos...))
	if err != nil {
		t.Fatal(err)
	}
	l := &lienzo{d: d}
	rnd := rand.New(rand.NewPCG(3, 11))
	clases := map[string]bool{}
	for i, nombre := range espacios {
		ec := l.espacio(pdfRef{Num: primero + i}, 0)
		clases[ec.clase] = true
		escala := 1.0
		switch ec.clase {
		case "Lab":
			escala = 100
		case "Indexed":
			escala = 3
		}
		for range 3000 {
			c := componentesDePrueba(rnd, max(ec.componentes(), 1)+rnd.IntN(2), escala)
			r, g, b := ec.rgbComoCSS(c)
			qr, qg, qb := desdeCSS(ec.css(c))
			if r != qr || g != qg || b != qb {
				t.Fatalf("%s con %v: rgbComoCSS (%d, %d, %d), css (%d, %d, %d)", nombre, c, r, g, b, qr, qg, qb)
			}
		}
	}
	for _, c := range []string{"Gray", "RGB", "CMYK", "ICC", "Cal", "Lab", "Indexed", "Sep", "Pattern"} {
		if !clases[c] {
			t.Errorf("ningún espacio de prueba es de la clase %s", c)
		}
	}
	var nulo *espacioColor
	for range 200 {
		c := componentesDePrueba(rnd, 1, 1)
		r, g, b := nulo.rgbComoCSS(c)
		if qr, qg, qb := desdeCSS(nulo.css(c)); r != qr || g != qg || b != qb {
			t.Fatalf("sin espacio, con %v: (%d, %d, %d) y css (%d, %d, %d)", c, r, g, b, qr, qg, qb)
		}
	}
}

// muestraBitABit es como se leía cada muestra antes de leer por bytes: es la
// referencia, también cuando la tabla se acaba a media muestra.
func muestraBitABit(f *funcionPDF, i int64) uint64 {
	bitIni := i * int64(f.bps)
	var v uint64
	for b := range f.bps {
		bit64 := bitIni + int64(b)
		idx := bit64 / 8
		if idx >= int64(len(f.muestras)) {
			return v << uint(f.bps-b)
		}
		v = v<<1 | uint64((f.muestras[idx]>>uint(7-bit64%8))&1)
	}
	return v
}

// TestMuestraPorBytesComoBitABit: leer por bytes da las mismas muestras que bit
// a bit, con cada /BitsPerSample, también la última de una tabla cortada.
func TestMuestraPorBytesComoBitABit(t *testing.T) {
	rnd := rand.New(rand.NewPCG(5, 8))
	for _, bps := range []int{1, 2, 4, 8, 12, 16, 24, 32} {
		for _, largo := range []int{0, 1, 3, 7, 64, 65} {
			f := &funcionPDF{bps: bps, muestras: make([]byte, largo)}
			for i := range f.muestras {
				f.muestras[i] = byte(rnd.IntN(256))
			}
			for i := range int64(largo*8/bps + 3) {
				if v, ref := f.muestra(i), muestraBitABit(f, i); v != ref {
					t.Fatalf("bps %d, %d bytes, muestra %d: %#x, bit a bit %#x", bps, largo, i, v, ref)
				}
			}
		}
	}
}

// interpolarRejilla4BitABit es la interpolación de antes de precalcular los
// saltos: la referencia, que tiene que dar los mismos bits.
func interpolarRejilla4BitABit(tabla []byte, lado int, c, m, y, k float64) (r, g, b float64) {
	var celda [4]int
	var f [4]float64
	for i, v := range [4]float64{c, m, y, k} {
		if math.IsNaN(v) {
			v = 0
		}
		p := acotar01(v) * float64(lado-1)
		n := min(int(p), lado-2)
		celda[i], f[i] = n, p-float64(n)
	}
	var v [16][3]float64
	for e := range v {
		o := 0
		for i := range 4 {
			o = o*lado + celda[i] + (e>>(3-i))&1
		}
		for j := range 3 {
			v[e][j] = float64(tabla[3*o+j])
		}
	}
	n := len(v)
	for _, t := range [4]float64{f[3], f[2], f[1], f[0]} {
		n /= 2
		for i := range n {
			for j := range 3 {
				v[i][j] = v[2*i][j] + (v[2*i+1][j]-v[2*i][j])*t
			}
		}
	}
	return v[0][0] / 255, v[0][1] / 255, v[0][2] / 255
}

// TestInterpolarRejilla4ComoAntes: con el negro plegado al leer las muestras,
// cada color CMYK sale con los mismos bits que antes, en la tabla de Foxit y en
// una rejilla de perfil ICC al azar.
func TestInterpolarRejilla4ComoAntes(t *testing.T) {
	rnd := rand.New(rand.NewPCG(9, 2))
	icc := make([]byte, 3*ladoRejillaICC*ladoRejillaICC*ladoRejillaICC*ladoRejillaICC)
	for i := range icc {
		icc[i] = byte(rnd.Uint32())
	}
	for _, rejilla := range []struct {
		tabla []byte
		lado  int
	}{{cmykSRGB, ladoCMYK}, {icc, ladoRejillaICC}} {
		tabla, lado := rejilla.tabla, rejilla.lado
		for range 100000 {
			c := componentesDePrueba(rnd, 4, 1)
			r, g, b := interpolarRejilla4(tabla, lado, c[0], c[1], c[2], c[3])
			qr, qg, qb := interpolarRejilla4BitABit(tabla, lado, c[0], c[1], c[2], c[3])
			if math.Float64bits(r) != math.Float64bits(qr) || math.Float64bits(g) != math.Float64bits(qg) ||
				math.Float64bits(b) != math.Float64bits(qb) {
				t.Fatalf("%v: (%v, %v, %v), antes (%v, %v, %v)", c, r, g, b, qr, qg, qb)
			}
		}
	}
}
