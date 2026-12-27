// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image/png"
	"math"
	"testing"
)

// Al mover o borrar un texto que tiene signos sin avance pintados aparte sobre sus letras
// (diacríticos con ancho 0 en otro operador o desplazados), los signos viajan y se borran con él.
func TestMoverTextoArrastraSignosSinAvance(t *testing.T) {
	t.Parallel()
	// Fuente con ancho 0 para el signo 'A' (0x41 -> U+0301 combinante) y 'B' (0x42 -> '^' sin avance).
	fuenteCero := "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 65 /LastChar 66 /Widths [0 0] /ToUnicode 10 0 R >>"
	toUni := flujoPDF("", []byte("/CIDInit /ProcSet findresource begin 12 dict begin begincmap "+
		"/CMapName /Test def /CMapType 2 def 1 begincodespacerange <41> <42> endcodespacerange "+
		"2 beginbfchar <41> <0301> <42> <005E> endbfchar endcmap CMapName currentdict /CMap defineresource pop end end"))
	// El texto "Palabra larga" empieza en (50, 700); luego se pintan dos signos sin avance
	// sobre las primeras letras (x=56, y=700 y x=62, y=707), muy atrás del final del renglón.
	contenido := "BT /F1 12 Tf 50 700 Td (Palabra larga) Tj ET " +
		"BT /F5 12 Tf 56 700 Td (A) Tj ET " +
		"BT /F5 12 Tf 62 707 Td (B) Tj ET"
	d := hojaDeTexto(t, contenido, "", "", fuenteCero, toUni)
	antes := bloquesDe(t, d)
	if len(antes) != 1 {
		t.Fatalf("esperaba 1 bloque (signos sin avance colgados de él), hay %d: %+v", len(antes), antes)
	}

	// Mover el bloque (+100, -80): los dos operadores de signos sin avance deben ir con él.
	dMov := cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Mover: [2]float64{100, -80}})
	pMov, err := dMov.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	contMov, err := dMov.contenidoParaPintar(pMov)
	if err != nil {
		t.Fatal(err)
	}
	tsMov := dMov.textosDe(pMov, contMov, nil)
	if len(tsMov) < 3 {
		t.Fatalf("faltan los signos sin avance tras mover: quedan %d operadores", len(tsMov))
	}
	for _, x := range tsMov {
		if x.a < 140 || x.b > 640 {
			t.Errorf("un signo sin avance se quedó atrás al mover el texto: texto=%q en (%.1f, %.1f)", textoDeLetras(x.letras), x.a, x.b)
		}
	}
	despues := bloquesDe(t, dMov)
	if len(despues) != 1 || math.Abs(despues[0].Rect[0]-150) > 2 {
		t.Fatalf("tras mover queda %+v", despues)
	}

	// Borrar el bloque también debe retirar los signos sin avance.
	dBorrado := cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Quitar: true})
	pBor, _ := dBorrado.Pagina(0)
	contBor, _ := dBorrado.contenidoParaPintar(pBor)
	if quedan := dBorrado.textosDe(pBor, contBor, nil); len(quedan) != 0 {
		t.Errorf("al borrar el texto quedaron %d signos sin avance", len(quedan))
	}
}

// Los textos con emojis y letras árabes pintados con letra del visor se renderizan con tinta
// incluso sin fuentes de sistema para esas escrituras.
func TestRenderReservaEmojisYArabe(t *testing.T) {
	t.Parallel()
	// Construimos un PDF cuya fuente sin incrustar usa /ToUnicode con árabe y emojis.
	toUni := flujoPDF("", []byte("/CIDInit /ProcSet findresource begin 12 dict begin begincmap "+
		"/CMapName /Test def /CMapType 2 def 1 begincodespacerange <0001> <0008> endcodespacerange "+
		"8 beginbfchar "+
		"<0001> <0633> <0002> <0644> <0003> <0627> <0004> <0645> "+
		"<0005> <2705> <0006> <274C> <0007> <D83DDE00> <0008> <D83DDC4D> "+
		"endbfchar endcmap CMapName currentdict /CMap defineresource pop end end"))
	fuente := "<< /Type /Font /Subtype /Type0 /BaseFont /SinIncrustar /Encoding /Identity-H " +
		"/DescendantFonts [<< /Type /Font /Subtype /CIDFontType2 /BaseFont /SinIncrustar " +
		"/CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /DW 1000 >>] /ToUnicode 6 0 R >>"
	d := reabrir(t, pdfDe200(t, "0 0 0 rg BT /F1 24 Tf 10 120 Td <0001000200030004> Tj 0 -50 Td <0005000600070008> Tj ET",
		"/Font << /F1 5 0 R >>", "", fuente, toUni))

	img, err := png.Decode(bytes.NewReader(pngDeLaVista(t, d, 0)))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	esc := float64(b.Dx()) / 200
	tintaEn := func(x0, y0, x1, y1 float64) int {
		n := 0
		for y := int((200 - y1) * esc); y <= int((200-y0)*esc); y++ {
			if y < b.Min.Y || y >= b.Max.Y {
				continue
			}
			for x := int(x0 * esc); x <= int(x1*esc); x++ {
				if x < b.Min.X || x >= b.Max.X {
					continue
				}
				r, g, bl, _ := img.At(x, y).RGBA()
				if r < 0xE000 || g < 0xE000 || bl < 0xE000 {
					n++
				}
			}
		}
		return n
	}
	if n := tintaEn(8, 110, 120, 150); n < 30 {
		t.Errorf("el texto árabe sin fuente de sistema apenas pintó tinta (%d píxeles)", n)
	}
	if n := tintaEn(8, 60, 120, 100); n < 30 {
		t.Errorf("los emojis sin fuente de sistema apenas pintaron tinta (%d píxeles)", n)
	}
}
