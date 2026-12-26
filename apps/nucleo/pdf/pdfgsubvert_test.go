// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/binary"
	"image"
	"maps"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
)

// gsubVert arma una GSUB mínima: la característica `etiqueta` con una búsqueda
// de sustitución simple de «de» a «a», en el formato pedido (el 1 con su
// cobertura por rangos, el 2 por lista) y, si extension, dentro de una
// búsqueda de tipo 7.
func gsubVert(etiqueta string, formato int, extension bool, de, a uint16) []byte {
	u16 := func(b []byte, v ...uint16) []byte {
		for _, x := range v {
			b = binary.BigEndian.AppendUint16(b, x)
		}
		return b
	}
	var sub []byte
	if formato == 1 {
		sub = u16(nil, 1, 6, a-de, 2, 1, de, de, 0)
	} else {
		sub = u16(nil, 2, 8, 1, a, 1, 1, de)
	}
	tipo := uint16(1)
	if extension {
		sub = append(binary.BigEndian.AppendUint32(u16(nil, 1, 1), 8), sub...)
		tipo = 7
	}
	g := u16(nil, 1, 0, 10, 12, 26, 0, 1)
	g = append(g, etiqueta...)
	g = u16(g, 8, 0, 1, 0)
	g = u16(g, 1, 4, tipo, 0, 1, 8)
	return append(g, sub...)
}

func TestFormasVerticalesDeLaGSUB(t *testing.T) {
	quiero := map[sfnt.GlyphIndex]sfnt.GlyphIndex{5: 9}
	for _, c := range []struct {
		nombre     string
		gsub       []byte
		verticales bool
	}{
		{"vert, formato 1", gsubVert("vert", 1, false, 5, 9), true},
		{"vert, formato 2", gsubVert("vert", 2, false, 5, 9), true},
		{"vert dentro de una extensión", gsubVert("vert", 2, true, 5, 9), true},
		{"vrt2 sin vert", gsubVert("vrt2", 1, true, 5, 9), true},
		{"otra característica", gsubVert("liga", 2, false, 5, 9), false},
	} {
		got := formasVerticales(c.gsub)
		if c.verticales && !maps.Equal(got, quiero) || !c.verticales && got != nil {
			t.Errorf("%s: %v", c.nombre, got)
		}
		for n := range c.gsub {
			formasVerticales(c.gsub[:n]) // truncada por cualquier sitio, sin pánico
		}
	}
}

// Un texto vertical (CMap -V) con la fuente sin incrustar pinta la forma
// vertical que la letra CJK del sistema trae en su GSUB: ー es una raya
// vertical en la columna. Salía la horizontal, tumbada
// (vertical_rotated_fallback_glyphs.pdf y
// pattern_text_rotated_fallback_glyphs.pdf de pdf.js; PDFium la pinta de pie).
// En horizontal (-H) sigue siendo la horizontal.
func TestTextoVerticalConLaFormaVerticalDelSistema(t *testing.T) {
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	guion, barra := gidDe(t, cara, '-'), gidDe(t, cara, '|')
	ttf := letraQueDibuja(t, map[rune]rune{'ー': '-'})
	conVert := ensamblarSfnt(0x00010000, append(tablasDe(t, ttf),
		entradaTablaSfnt{tag: "GSUB", datos: gsubVert("vert", 2, false, uint16(guion), uint16(barra))}))
	ruta := ficheroTemporal(t, "vert.ttf", conVert)
	conRutasCJK(t, func(string) []string { return []string{ruta} })

	caja := func(cmap, td string) image.Rectangle {
		img, err := paginaCJK(t, "BT /F1 40 Tf "+td+" Td <30FC> Tj ET",
			fuenteCJKSinIncrustar("Ryumin-Light", cmap, "Japan1", "")).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		var r image.Rectangle
		for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
			for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
				if img.RGBAAt(x, y).R < 128 {
					r = r.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		return r
	}
	if r := caja("UniJIS-UTF16-V", "100 55"); r.Empty() || r.Dy() <= 2*r.Dx() {
		t.Errorf("en vertical ー ocupa %v: quería una raya de pie", r)
	}
	if r := caja("UniJIS-UTF16-H", "100 20"); r.Empty() || r.Dx() <= 2*r.Dy() {
		t.Errorf("en horizontal ー ocupa %v: quería una raya tumbada", r)
	}
}
