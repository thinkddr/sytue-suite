// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// ZapfDingbats sin incrustar. Es una de las catorce estándar y casi nadie la
// incrusta: PDFium y Foxit la pintan con una propia que sigue las métricas de
// ITC Zapf Dingbats, Acrobat con la de Adobe y Poppler con la del sistema.
// Aquí no hay ninguna de esas, así que los símbolos salen de un subconjunto de
// DejaVu Sans (pdffuente.Dingbats) y cada uno se estira a la caja de tinta que
// ocupa el mismo código en PDFium: el dibujo es el de DejaVu, pero el sitio y
// el tamaño son los de Foxit. Medido con los 201 códigos a 500 pt, la
// coincidencia de píxeles con PDFium es de 0,63 de media así; con una escala
// común y el glifo centrado en su anchura, de 0,44. Lo que queda es dibujo:
// ✧ o ✣ son huecos en DejaVu y macizos en ITC.
package pdf

import (
	"sync"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// cajasDingbats es, por código de ZapfDingbats, la caja de tinta (x0, y0, x1,
// y1, en milésimas de em desde el origen del glifo) del símbolo que pinta
// PDFium, medida a 1 px por milésima.
var cajasDingbats = [256][4]int16{
	0x21: {3, 132, 961, 583}, 0x22: {10, 99, 938, 570}, 0x23: {3, 97, 961, 548}, 0x24: {15, 99, 944, 571},
	0x25: {34, 59, 654, 652}, 0x26: {148, -63, 738, 696}, 0x27: {59, 36, 728, 667}, 0x28: {2, 143, 790, 593},
	0x29: {35, 138, 655, 553}, 0x2A: {19, 133, 929, 533}, 0x2B: {20, 131, 913, 536}, 0x2C: {78, -51, 466, 705},
	0x2D: {19, 14, 823, 643}, 0x2E: {104, 0, 768, 654}, 0x2F: {23, 248, 862, 419}, 0x30: {144, -68, 797, 596},
	0x31: {45, -93, 901, 741}, 0x32: {59, -80, 901, 741}, 0x33: {34, -13, 720, 705}, 0x34: {36, -14, 811, 705},
	0x35: {32, 4, 730, 687}, 0x36: {29, 5, 732, 698}, 0x37: {-1, -68, 571, 661}, 0x38: {36, -13, 642, 705},
	0x39: {49, -5, 714, 680}, 0x3A: {35, 0, 726, 692}, 0x3B: {35, 0, 725, 692}, 0x3C: {35, 0, 720, 692},
	0x3D: {35, 0, 460, 692}, 0x3E: {35, 0, 517, 692}, 0x3F: {35, 0, 503, 692}, 0x40: {35, 104, 542, 596},
	0x41: {35, -13, 657, 704}, 0x42: {16, -37, 770, 717}, 0x43: {75, 19, 713, 654}, 0x44: {74, 19, 715, 660},
	0x45: {56, 0, 734, 679}, 0x46: {38, -4, 754, 684}, 0x47: {39, -18, 755, 684}, 0x48: {36, -13, 781, 704},
	0x49: {36, -13, 786, 704}, 0x4A: {35, -14, 754, 705}, 0x4B: {36, -13, 806, 704}, 0x4C: {34, 19, 788, 737},
	0x4D: {39, 19, 793, 737}, 0x4E: {31, 19, 785, 737}, 0x4F: {36, -13, 795, 704}, 0x50: {36, -14, 887, 705},
	0x51: {52, -3, 692, 692}, 0x52: {36, -6, 687, 689}, 0x53: {40, 0, 709, 668}, 0x54: {55, -1, 735, 679},
	0x55: {37, -19, 755, 699}, 0x56: {37, -12, 660, 704}, 0x57: {35, -6, 741, 699}, 0x58: {36, -6, 733, 698},
	0x59: {37, -13, 755, 704}, 0x5A: {36, -4, 724, 684}, 0x5B: {25, 12, 681, 668}, 0x5C: {25, 14, 683, 672},
	0x5D: {35, -14, 647, 705}, 0x5E: {5, 10, 695, 670}, 0x5F: {68, 10, 758, 670}, 0x60: {63, 10, 753, 670},
	0x61: {46, -8, 742, 688}, 0x62: {39, -12, 750, 695}, 0x63: {21, 12, 685, 668}, 0x64: {17, -7, 671, 687},
	0x65: {23, -2, 673, 681}, 0x66: {19, -4, 669, 685}, 0x67: {44, -9, 742, 689}, 0x68: {44, -9, 742, 689},
	0x69: {35, -14, 678, 705}, 0x6A: {47, -9, 745, 689}, 0x6B: {36, -14, 751, 705}, 0x6C: {35, -14, 757, 705},
	0x6D: {35, -14, 838, 705}, 0x6E: {34, 0, 726, 692}, 0x6F: {35, 0, 727, 692}, 0x70: {35, 0, 727, 692},
	0x71: {35, 0, 725, 692}, 0x72: {35, 0, 725, 692}, 0x73: {35, 0, 858, 704}, 0x74: {35, -13, 858, 692},
	0x75: {35, -13, 753, 705}, 0x76: {36, -13, 749, 705}, 0x77: {35, -14, 403, 705}, 0x78: {34, 0, 104, 692},
	0x79: {34, 0, 242, 692}, 0x7A: {35, 0, 380, 692}, 0x7B: {37, 228, 353, 699}, 0x7C: {37, 228, 353, 699},
	0x7D: {37, 228, 639, 699}, 0x7E: {37, 228, 639, 699}, 0x80: {35, -14, 356, 705}, 0x81: {35, -14, 355, 705},
	0x82: {35, 0, 283, 692}, 0x83: {35, 0, 283, 692}, 0x84: {35, 0, 242, 692}, 0x85: {35, 0, 242, 692},
	0x86: {37, -52, 473, 730}, 0x87: {36, -52, 472, 730}, 0x88: {35, 0, 375, 692}, 0x89: {35, 0, 375, 692},
	0x8A: {35, -14, 198, 705}, 0x8B: {35, -14, 199, 705}, 0x8C: {37, 0, 299, 692}, 0x8D: {35, 0, 297, 692},
	0xA1: {156, -164, 576, 826}, 0xA2: {56, -14, 488, 706}, 0xA3: {34, -14, 508, 705}, 0xA4: {35, 41, 875, 651},
	0xA5: {35, -14, 633, 705}, 0xA6: {18, -10, 742, 659}, 0xA7: {11, 68, 743, 588}, 0xA8: {85, 0, 691, 700},
	0xA9: {64, -12, 530, 742}, 0xAA: {35, -12, 659, 705}, 0xAB: {58, 0, 568, 742}, 0xAC: {35, -14, 754, 705},
	0xAD: {35, -14, 754, 705}, 0xAE: {35, -14, 754, 705}, 0xAF: {35, -14, 754, 705}, 0xB0: {35, -14, 754, 705},
	0xB1: {35, -14, 754, 705}, 0xB2: {35, -14, 754, 705}, 0xB3: {35, -14, 754, 705}, 0xB4: {35, -14, 754, 705},
	0xB5: {35, -14, 754, 705}, 0xB6: {35, -14, 754, 705}, 0xB7: {35, -14, 754, 705}, 0xB8: {35, -14, 754, 705},
	0xB9: {35, -14, 754, 705}, 0xBA: {35, -14, 754, 705}, 0xBB: {35, -14, 754, 705}, 0xBC: {35, -14, 754, 705},
	0xBD: {35, -14, 754, 705}, 0xBE: {35, -14, 754, 705}, 0xBF: {35, -14, 754, 705}, 0xC0: {35, -14, 754, 705},
	0xC1: {35, -14, 754, 705}, 0xC2: {35, -14, 754, 705}, 0xC3: {35, -14, 754, 705}, 0xC4: {35, -14, 754, 705},
	0xC5: {35, -14, 754, 705}, 0xC6: {35, -14, 754, 705}, 0xC7: {35, -14, 754, 705}, 0xC8: {35, -14, 754, 705},
	0xC9: {35, -14, 754, 705}, 0xCA: {35, -14, 754, 705}, 0xCB: {35, -14, 754, 705}, 0xCC: {35, -14, 754, 705},
	0xCD: {35, -14, 754, 705}, 0xCE: {35, -14, 754, 705}, 0xCF: {35, -14, 754, 705}, 0xD0: {35, -14, 754, 705},
	0xD1: {35, -14, 754, 705}, 0xD2: {35, -14, 754, 705}, 0xD3: {35, -14, 754, 705}, 0xD4: {54, 3, 859, 677},
	0xD5: {35, 153, 802, 539}, 0xD6: {35, 153, 980, 539}, 0xD7: {36, -124, 421, 819}, 0xD8: {67, 77, 672, 575},
	0xD9: {56, 43, 880, 636}, 0xDA: {73, 28, 676, 526}, 0xDB: {18, 186, 902, 495}, 0xDC: {35, 32, 892, 660},
	0xDD: {35, 129, 891, 562}, 0xDE: {35, 128, 893, 563}, 0xDF: {35, 155, 799, 537}, 0xE0: {35, 93, 837, 599},
	0xE1: {35, 104, 791, 587}, 0xE2: {36, 98, 887, 594}, 0xE3: {36, 98, 887, 594}, 0xE4: {35, 0, 881, 691},
	0xE5: {35, 84, 895, 608}, 0xE6: {35, 84, 895, 608}, 0xE7: {35, -98, 429, 790}, 0xE8: {35, 71, 848, 623},
	0xE9: {35, 44, 802, 648}, 0xEA: {35, 44, 802, 648}, 0xEB: {58, 5, 793, 702}, 0xEC: {48, 4, 823, 702},
	0xED: {35, 44, 660, 648}, 0xEE: {35, 44, 660, 648}, 0xEF: {35, 77, 840, 618}, 0xF1: {35, 74, 840, 615},
	0xF2: {43, -4, 717, 683}, 0xF3: {40, 98, 910, 581}, 0xF4: {35, 37, 736, 655}, 0xF5: {35, 207, 829, 481},
	0xF6: {34, 38, 736, 655}, 0xF7: {34, -19, 853, 711}, 0xF8: {35, 125, 931, 567}, 0xF9: {34, -19, 853, 712},
	0xFA: {24, 98, 806, 584}, 0xFB: {29, 60, 843, 624}, 0xFC: {31, 203, 898, 477}, 0xFD: {30, 73, 898, 607},
	0xFE: {89, 6, 871, 674},
}

var (
	unaVezCodigosZapf sync.Once
	codigosZapf       map[rune]byte
)

// codigoZapf es el código de ZapfDingbats de un símbolo, el inverso de
// aplicarZapfDingbats: el texto de un glifo ya llega en Unicode, venga por
// código o por un nombre a1…a206 de /Differences.
func codigoZapf(uni rune) (byte, bool) {
	unaVezCodigosZapf.Do(func() {
		tabla := map[byte]string{}
		aplicarZapfDingbats(tabla)
		codigosZapf = make(map[rune]byte, len(tabla))
		for c, t := range tabla {
			if r := []rune(t); len(r) == 1 && c > ' ' {
				codigosZapf[r[0]] = c
			}
		}
	})
	c, ok := codigosZapf[uni]
	return c, ok
}

// contornoDingbatDejaVu es el símbolo de DejaVu estirado a la caja que ocupa en
// PDFium. Nil si el símbolo no es de ZapfDingbats.
func (r *rasterizador) contornoDingbatDejaVu(uni rune, trm matriz, dx, dy, tamano float64) [][]punto {
	codigo, ok := codigoZapf(uni)
	if !ok {
		return nil
	}
	return r.contornoEnCaja(glifoEnCaja{
		cara: pdffuente.Dingbats().SFNT(), uni: uni, caja: cajasDingbats[codigo], espejo: dingbatEnEspejo(codigo),
	}, trm, dx, dy, tamano)
}

// glifoEnCaja es un dibujo de otra fuente que se estira a la caja de tinta (x0, y0, x1, y1, en
// milésimas de em) que ocupa el suyo en PDFium, volteado o no.
type glifoEnCaja struct {
	cara   *sfnt.Font
	uni    rune
	caja   [4]int16
	espejo bool
}

// contornoEnCaja es el contorno del glifo ya estirado. Nil si la fuente no lo tiene o PDFium no
// pinta nada ahí.
func (r *rasterizador) contornoEnCaja(g glifoEnCaja, trm matriz, dx, dy, tamano float64) [][]punto {
	gid, err := g.cara.GlyphIndex(&r.buf, g.uni)
	if err != nil || gid == 0 || g.caja[2] <= g.caja[0] || g.caja[3] <= g.caja[1] {
		return nil
	}
	upem := g.cara.UnitsPerEm()
	segs, err := g.cara.LoadGlyph(&r.buf, gid, fixed.Int26_6(int32(upem)<<6), nil)
	if err != nil || len(segs) == 0 {
		return nil
	}
	x0, y0, x1, y1 := cajaDeSegmentos(segs)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	// La y de sfnt va hacia abajo: y0 es lo más alto del glifo.
	sx := float64(g.caja[2]-g.caja[0]) / (x1 - x0) * tamano / 1000
	sy := float64(g.caja[3]-g.caja[1]) / (y1 - y0) * tamano / 1000
	bx, by := float64(g.caja[0])*tamano/1000, float64(g.caja[1])*tamano/1000
	return r.contornoDeSegmentos(segs, trm, func(x, y fixed.Int26_6) (float64, float64) {
		u := float64(x) - x0
		if g.espejo {
			u = x1 - float64(x)
		}
		return dx + bx + u*sx, dy + by + (y1-float64(y))*sy
	})
}

// dingbatEnEspejo dice si el símbolo de DejaVu mira al otro lado que el de ITC
// Zapf Dingbats. Las cuatro tijeras (✁ ✂ ✃ ✄, de a1 a a4) llevan en DejaVu las
// asas a la izquierda, y en PDFium y Foxit, a la derecha: en una línea de
// «corte aquí» cortaban hacia el otro lado. Volteadas dentro de su caja, la
// tinta que coincide con la de PDFium a 500 pt pasa de 0,25 a 0,40 en las tres
// macizas y de 0,22 a 0,25 en la hueca. De los demás, solo ✍ y ➾ ganan más de
// 0,05 volteados, y no son el mismo dibujo al revés: ➾ apuntaría a la
// izquierda.
func dingbatEnEspejo(codigo byte) bool { return codigo >= 0x21 && codigo <= 0x24 }

// cajaDeSegmentos es la caja de los puntos de un glifo, de control incluidos,
// que es la que guarda la tabla glyf de un TrueType.
func cajaDeSegmentos(segs []sfnt.Segment) (x0, y0, x1, y1 float64) {
	primero := true
	for _, s := range segs {
		var n int
		switch s.Op {
		case sfnt.SegmentOpMoveTo, sfnt.SegmentOpLineTo:
			n = 1
		case sfnt.SegmentOpQuadTo:
			n = 2
		case sfnt.SegmentOpCubeTo:
			n = 3
		}
		for _, p := range s.Args[:n] {
			x, y := float64(p.X), float64(p.Y)
			if primero {
				x0, y0, x1, y1, primero = x, y, x, y, false
				continue
			}
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	return x0, y0, x1, y1
}
