// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"testing"
)

// Las casillas de Acrobat marcan con ZapfDingbats sin incrustar: `(4) Tj` es ✔
// (a20) y `(8) Tj`, ✘ (a24); `(3)` y `(7)` son los finos ✓ y ✗. Antes los
// gruesos salían igual que los finos, y después los finos se dibujaban a mano
// sin el arranque de la izquierda. Los cuatro tienen que llevar la tinta que
// lleva PDFium a 100 pt (1138, 2006, 1463 y 2101 píxeles, con un 12 % de
// margen) y tinta en (0,10 em, 0,20 em), donde PDFium la pone en los cuatro.
func TestDingbatsDeLasCasillasComoPDFium(t *testing.T) {
	const fuente = "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /ZapfDingbats >> >> >>"
	for _, c := range []struct {
		codigo, simbolo string
		tinta           int
	}{
		{"3", "✓", 1138}, {"4", "✔", 2006}, {"7", "✗", 1463}, {"8", "✘", 2101},
	} {
		img := pintarPaginaRGBA(t, "BT /F1 100 Tf 0 10 Td ("+c.codigo+") Tj ET", fuente)
		n := 0
		for y := range 100 {
			for x := range 100 {
				if img.RGBAAt(x, y).R < 128 {
					n++
				}
			}
		}
		if n < c.tinta*88/100 || n > c.tinta*112/100 {
			t.Errorf("%s (%s) tiene %d píxeles de tinta; PDFium, %d", c.simbolo, c.codigo, n, c.tinta)
		}
		// (0,10 em, 0,20 em) de la letra: página (10, 30), fila 70.
		if img.RGBAAt(10, 70).R >= 128 {
			t.Errorf("%s (%s) no tiene tinta a la izquierda, donde la tiene en PDFium", c.simbolo, c.codigo)
		}
	}
}

// Los símbolos de ZapfDingbats que no se dibujan a mano salen de DejaVu y se
// estiran a la caja que tienen en PDFium. Antes, todo lo que no era un puñado
// de formas (✓, ✗, ■, flechas, palos…) era un cuadrado: las tijeras de a1, el
// lápiz de a12 o el ❨ de 0x80, que ni siquiera tenía letra.
func TestDingbatsEnLaCajaDePDFium(t *testing.T) {
	const fuente = "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /ZapfDingbats >> >> >>"
	for _, codigo := range []byte{0x21, 0x2C, 0x31, 0x4A, 0x6D, 0x80, 0xAC, 0xDD} {
		img := pintarPaginaRGBA(t, fmt.Sprintf("BT /F1 100 Tf 0 15 Td <%02X> Tj ET", codigo), fuente)
		x0, y0, x1, y1 := 100, 100, -1, -1
		for y := range 100 {
			for x := range 100 {
				if img.RGBAAt(x, y).R < 128 {
					x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
				}
			}
		}
		u0, u1 := x0*10, (x1+1)*10
		v0, v1 := (85-y1-1)*10, (85-y0)*10
		c := cajasDingbats[codigo]
		cerca := func(a int, b int16) bool { return a-int(b) <= 20 && int(b)-a <= 20 }
		if !cerca(u0, c[0]) || !cerca(v0, c[1]) || !cerca(u1, c[2]) || !cerca(v1, c[3]) {
			t.Errorf("0x%02X ocupa u %d–%d, v %d–%d; PDFium lo pinta en u %d–%d, v %d–%d",
				codigo, u0, u1, v0, v1, c[0], c[2], c[1], c[3])
		}
	}
}

// Los palos de la baraja de ZapfDingbats sin incrustar (a109 a a112, en
// issue15716.pdf de pdf.js) ocupan la caja que les da PDFium, medida en
// milésimas de em sobre su pintado: el diamante es alto y estrecho, no el rombo
// ancho que salía antes, y la pica y el trébol bajan casi hasta la línea base.
func TestPalosDeLaBarajaEnSuCaja(t *testing.T) {
	const fuente = "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /ZapfDingbats" +
		" /Encoding << /Differences [65 /a109 /a110 /a111 /a112] >> >> >> >>"
	casos := []struct {
		codigo, palo   string
		u0, v0, u1, v1 int
	}{
		{"A", "♠", 55, 4, 565, 743},
		{"B", "♥", 36, 0, 661, 708},
		{"C", "♦", 60, -10, 529, 740},
		{"D", "♣", 87, 4, 692, 701},
	}
	for _, c := range casos {
		// A 100 pt desde (0, 15): la u en milésimas es x×10 y la v, (85−y)×10.
		img := pintarPaginaRGBA(t, "BT /F1 100 Tf 0 15 Td ("+c.codigo+") Tj ET", fuente)
		x0, y0, x1, y1 := 100, 100, -1, -1
		for y := range 100 {
			for x := range 100 {
				if img.RGBAAt(x, y).R < 128 {
					x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
				}
			}
		}
		u0, u1 := x0*10, (x1+1)*10
		v0, v1 := (85-y1-1)*10, (85-y0)*10
		cerca := func(a, b int) bool { return a-b <= 20 && b-a <= 20 }
		if !cerca(u0, c.u0) || !cerca(u1, c.u1) || !cerca(v0, c.v0) || !cerca(v1, c.v1) {
			t.Errorf("%s ocupa u %d–%d, v %d–%d; PDFium lo pinta en u %d–%d, v %d–%d",
				c.palo, u0, u1, v0, v1, c.u0, c.u1, c.v0, c.v1)
		}
	}
}

// Los paréntesis de adorno de ZapfDingbats (0x80 a 0x8D en su AFM, de ❨ a ❵)
// no tenían letra: no salían al extraer el texto ni al pintar.
func TestDingbatsParentesisDeAdorno(t *testing.T) {
	frags := fragmentosDe(t, `BT /F1 12 Tf 10 50 Td <80818D> Tj ET`, helvetica,
		`<< /Type /Font /Subtype /Type1 /BaseFont /ZapfDingbats >>`)
	if len(frags) != 1 || frags[0].Texto != "❨❩❵" {
		t.Fatalf("fragmentos = %+v, quería «❨❩❵»", frags)
	}
}

// Las tijeras de ZapfDingbats (✁ ✂ ✃ ✄) tienen las asas a la derecha en PDFium
// y en Foxit, y las asas pesan más que las hojas: el centro de su tinta cae a la
// derecha de la caja (0,60 a 0,63 de su anchura a 500 pt). Las de DejaVu miran
// al otro lado y se voltean.
//
// VISTO EN ROJO (2026-12-21): sin dingbatEnEspejo, las cuatro tienen el centro
// en 0,43 a 0,46.
func TestTijerasDeDingbatsConLasAsasALaDerecha(t *testing.T) {
	t.Parallel()
	const fuente = "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /ZapfDingbats >> >> >>"
	for _, codigo := range []byte{0x21, 0x22, 0x23, 0x24} {
		img := pintarPaginaRGBA(t, fmt.Sprintf("BT /F1 100 Tf 0 15 Td <%02X> Tj ET", codigo), fuente)
		x0, x1, suma, n := 100, -1, 0, 0
		for y := range 100 {
			for x := range 100 {
				if img.RGBAAt(x, y).R < 128 {
					x0, x1 = min(x0, x), max(x1, x)
					suma += x
					n++
				}
			}
		}
		if n == 0 {
			t.Fatalf("<%02X> no pinta nada", codigo)
		}
		if c := (float64(suma)/float64(n) - float64(x0)) / float64(x1-x0); c <= 0.52 {
			t.Errorf("<%02X>: el centro de la tinta está en %.2f de la caja; con las asas a la derecha pasa de 0,52", codigo, c)
		}
	}
}
