// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Symbol sin incrustar. Es otra de las catorce estándar, y con ella van el griego y las fórmulas
// de muchos documentos de los noventa. PDFium y Foxit la pintan con una propia de remates; aquí
// salían de la reserva de palo seco los que esta tiene —el griego, algún operador— y del resto,
// 56 de 188, no se pintaba nada: ∀ ∃ ⊂ ∈ ⇒ ↵ ℵ, las piezas de corchetes y llaves grandes…
// Ahora todos salen de pdffuente.Symbol, cada uno estirado a la caja de tinta que ocupa el mismo
// código en PDFium, como en ZapfDingbats (pdfdingbats.go).
package pdf

import (
	"strings"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// cajasSymbol es, por código de Symbol, la caja de tinta (x0, y0, x1, y1, en milésimas de em
// desde el origen del glifo) que pinta PDFium, medida a 1 px por milésima.
var cajasSymbol = [256][4]int16{
	0x21: {128, -17, 240, 672}, 0x22: {31, 0, 681, 705}, 0x23: {20, -16, 481, 673}, 0x24: {25, 0, 478, 707},
	0x25: {63, -36, 772, 655}, 0x26: {41, -18, 750, 661}, 0x27: {48, -17, 414, 500}, 0x28: {53, -191, 300, 673},
	0x29: {31, -191, 278, 673}, 0x2A: {65, 134, 427, 551}, 0x2B: {10, 0, 539, 533}, 0x2C: {56, -152, 194, 104},
	0x2D: {11, 232, 535, 288}, 0x2E: {69, -17, 181, 95}, 0x2F: {0, -18, 254, 646}, 0x30: {23, -17, 471, 685},
	0x31: {117, 0, 390, 673}, 0x32: {25, 0, 475, 686}, 0x33: {39, -17, 435, 685}, 0x34: {16, 0, 469, 685},
	0x35: {29, -17, 443, 685}, 0x36: {34, -14, 468, 685}, 0x37: {24, -16, 448, 673}, 0x38: {54, -18, 440, 685},
	0x39: {31, -18, 460, 685}, 0x3A: {81, -17, 193, 460}, 0x3B: {83, -152, 221, 460}, 0x3C: {26, 0, 523, 522},
	0x3D: {11, 141, 537, 390}, 0x3E: {26, 0, 523, 522}, 0x3F: {70, -17, 409, 686}, 0x40: {11, 0, 537, 475},
	0x41: {4, 0, 684, 673}, 0x42: {29, 0, 592, 673}, 0x43: {-9, 0, 704, 673}, 0x44: {6, 0, 608, 687},
	0x45: {32, 0, 611, 673}, 0x46: {26, 0, 741, 673}, 0x47: {24, 0, 609, 673}, 0x48: {39, 0, 729, 673},
	0x49: {32, 0, 316, 673}, 0x4A: {18, -18, 623, 681}, 0x4B: {35, 0, 722, 673}, 0x4C: {6, 0, 680, 678},
	0x4D: {28, 0, 887, 673}, 0x4E: {29, -8, 720, 673}, 0x4F: {41, -17, 715, 685}, 0x50: {25, 0, 745, 673},
	0x51: {41, -17, 715, 683}, 0x52: {28, 0, 543, 673}, 0x53: {5, 0, 589, 673}, 0x54: {33, 0, 607, 673},
	0x55: {-8, 0, 694, 673}, 0x56: {40, -233, 436, 500}, 0x57: {34, 0, 736, 688}, 0x58: {36, 0, 599, 673},
	0x59: {15, 0, 781, 684}, 0x5A: {44, 0, 636, 673}, 0x5B: {86, -155, 299, 674}, 0x5C: {163, 0, 701, 478},
	0x5D: {33, -155, 246, 674}, 0x5E: {15, 0, 652, 674}, 0x5F: {-2, -252, 502, -206}, 0x60: {480, 881, 1091, 917},
	0x61: {41, -18, 622, 500}, 0x62: {61, -223, 515, 741}, 0x63: {12, -231, 522, 499}, 0x64: {40, -19, 481, 740},
	0x65: {22, -19, 427, 502}, 0x66: {27, -224, 490, 671}, 0x67: {5, -225, 484, 499}, 0x68: {0, -202, 527, 514},
	0x69: {20, -17, 321, 503}, 0x6A: {36, -224, 587, 499}, 0x6B: {33, 0, 558, 501}, 0x6C: {24, -17, 548, 739},
	0x6D: {33, -223, 567, 500}, 0x6E: {-9, -16, 475, 507}, 0x6F: {35, -19, 501, 499}, 0x70: {10, -19, 530, 487},
	0x71: {43, -17, 485, 690}, 0x72: {50, -230, 490, 499}, 0x73: {30, -21, 588, 500}, 0x74: {10, -19, 418, 500},
	0x75: {7, -18, 535, 507}, 0x76: {12, -18, 671, 583}, 0x77: {42, -17, 684, 500}, 0x78: {27, -224, 469, 766},
	0x79: {12, -228, 701, 500}, 0x7A: {60, -225, 467, 756}, 0x7B: {58, -183, 397, 673}, 0x7C: {64, -177, 135, 674},
	0x7D: {79, -183, 418, 673}, 0x7E: {17, 203, 529, 307}, 0xA0: {20, -12, 714, 685}, 0xA1: {-2, 0, 610, 685},
	0xA2: {27, 459, 228, 735}, 0xA3: {29, 0, 526, 639}, 0xA4: {-180, -12, 340, 677}, 0xA5: {26, 124, 688, 404},
	0xA6: {2, -193, 494, 686}, 0xA7: {86, -26, 660, 533}, 0xA8: {142, -35, 600, 549}, 0xA9: {117, -32, 631, 532},
	0xAA: {113, -36, 629, 547}, 0xAB: {24, -15, 1023, 511}, 0xAC: {32, -14, 942, 510}, 0xAD: {45, 0, 571, 909},
	0xAE: {49, -14, 959, 510}, 0xAF: {45, -22, 571, 888}, 0xB0: {50, 385, 350, 685}, 0xB1: {10, 0, 539, 645},
	0xB2: {20, 459, 413, 737}, 0xB3: {29, 0, 526, 639}, 0xB4: {18, 9, 533, 523}, 0xB5: {27, 123, 638, 404},
	0xB6: {26, -20, 462, 746}, 0xB7: {50, 113, 410, 473}, 0xB8: {10, 71, 536, 456}, 0xB9: {15, -25, 540, 549},
	0xBA: {14, 82, 538, 443}, 0xBB: {14, 135, 528, 394}, 0xBC: {111, -17, 889, 95}, 0xBD: {280, -121, 336, 1010},
	0xBE: {-61, 220, 1050, 276}, 0xBF: {16, -16, 602, 629}, 0xC0: {175, -18, 661, 658}, 0xC1: {11, -53, 578, 740},
	0xC2: {26, -15, 759, 734}, 0xC3: {159, -211, 870, 573}, 0xC4: {43, -17, 733, 673}, 0xC5: {43, -15, 733, 675},
	0xC6: {39, -24, 781, 719}, 0xC7: {40, 0, 732, 509}, 0xC8: {40, -17, 732, 492}, 0xC9: {20, 0, 673, 470},
	0xCA: {20, -125, 673, 470}, 0xCB: {36, -70, 690, 540}, 0xCC: {39, 0, 690, 470}, 0xCD: {37, -125, 690, 470},
	0xCE: {45, 0, 505, 468}, 0xCF: {45, -58, 505, 555}, 0xD0: {26, 0, 738, 673}, 0xD1: {36, -18, 681, 718},
	0xD2: {50, -17, 740, 673}, 0xD3: {51, -15, 741, 675}, 0xD4: {18, 293, 855, 673}, 0xD5: {25, -101, 803, 751},
	0xD6: {10, -37, 515, 917}, 0xD7: {69, 210, 169, 310}, 0xD8: {35, 0, 660, 288}, 0xD9: {23, 0, 583, 453},
	0xDA: {30, 1, 578, 477}, 0xDB: {28, -20, 1023, 510}, 0xDC: {31, -15, 939, 513}, 0xDD: {40, 2, 566, 910},
	0xDE: {45, -20, 954, 508}, 0xDF: {44, -19, 572, 890}, 0xE0: {18, 0, 468, 745}, 0xE1: {25, -198, 306, 746},
	0xE2: {50, -20, 740, 670}, 0xE3: {49, -15, 739, 675}, 0xE4: {5, 293, 725, 673}, 0xE5: {14, -108, 695, 752},
	0xE6: {24, -293, 435, 926}, 0xE7: {24, -85, 108, 926}, 0xE8: {24, -293, 436, 926}, 0xE9: {0, -80, 349, 926},
	0xEA: {0, -80, 77, 925}, 0xEB: {0, -80, 340, 926}, 0xEC: {209, -85, 445, 925}, 0xED: {20, -85, 284, 935},
	0xEE: {209, -75, 445, 935}, 0xEF: {209, -85, 284, 936}, 0xF1: {21, -198, 302, 746}, 0xF2: {2, -107, 291, 916},
	0xF3: {332, -83, 715, 921}, 0xF4: {308, -88, 378, 975}, 0xF5: {39, -81, 415, 921}, 0xF6: {55, -293, 466, 926},
	0xF7: {382, -85, 466, 926}, 0xF8: {55, -293, 466, 926}, 0xF9: {22, -80, 371, 926}, 0xFA: {294, -80, 372, 925},
	0xFB: {22, -80, 371, 926}, 0xFC: {48, -85, 284, 925}, 0xFD: {209, -85, 473, 935}, 0xFE: {48, -75, 284, 935},
}

// Los nombres de los glifos de Symbol por su código, de 0x21 a 0x7E y de 0xA0 a 0xFE; el guion
// es el 0xF0, la manzana, que no es de ninguna letra.
const (
	nombresSymbolBajos = "exclam universal numbersign existential percent ampersand suchthat parenleft parenright " +
		"asteriskmath plus comma minus period slash zero one two three four five six seven eight nine " +
		"colon semicolon less equal greater question congruent Alpha Beta Chi Delta Epsilon Phi Gamma " +
		"Eta Iota theta1 Kappa Lambda Mu Nu Omicron Pi Theta Rho Sigma Tau Upsilon sigma1 Omega Xi Psi " +
		"Zeta bracketleft therefore bracketright perpendicular underscore radicalex alpha beta chi delta " +
		"epsilon phi gamma eta iota phi1 kappa lambda mu nu omicron pi theta rho sigma tau upsilon " +
		"omega1 omega xi psi zeta braceleft bar braceright similar"
	nombresSymbolAltos = "Euro Upsilon1 minute lessequal fraction infinity florin club diamond heart spade arrowboth " +
		"arrowleft arrowup arrowright arrowdown degree plusminus second greaterequal multiply " +
		"proportional partialdiff bullet divide notequal equivalence approxequal ellipsis arrowvertex " +
		"arrowhorizex carriagereturn aleph Ifraktur Rfraktur weierstrass circlemultiply circleplus " +
		"emptyset intersection union propersuperset reflexsuperset notsubset propersubset reflexsubset " +
		"element notelement angle gradient registerserif copyrightserif trademarkserif product radical " +
		"dotmath logicalnot logicaland logicalor arrowdblboth arrowdblleft arrowdblup arrowdblright " +
		"arrowdbldown lozenge angleleft registersans copyrightsans trademarksans summation parenlefttp " +
		"parenleftex parenleftbt bracketlefttp bracketleftex bracketleftbt bracelefttp braceleftmid " +
		"braceleftbt braceex - angleright integral integraltp integralex integralbt parenrighttp " +
		"parenrightex parenrightbt bracketrighttp bracketrightex bracketrightbt bracerighttp " +
		"bracerightmid bracerightbt"
)

// tablasSymbol es la codificación de Symbol del revés: de un nombre de /Differences o de un
// carácter, a su código. Un carácter que está dos veces (® © ™, con remates y sin ellos) va al
// primero.
type tablasSymbol struct {
	letra     map[byte]string
	porNombre map[string]byte
	porRuna   map[rune]byte
}

var symbolAlReves = sync.OnceValue(func() *tablasSymbol {
	t := &tablasSymbol{letra: map[byte]string{}, porNombre: map[string]byte{}, porRuna: map[rune]byte{}}
	aplicarSymbol(t.letra)
	for i, n := range strings.Fields(nombresSymbolBajos) {
		t.porNombre[n] = byte(0x21 + i)
	}
	for i, n := range strings.Fields(nombresSymbolAltos) {
		if n != "-" {
			t.porNombre[n] = byte(0xA0 + i)
		}
	}
	for c := 0xFF; c > ' '; c-- {
		if s := t.letra[byte(c)]; s != "" {
			t.porRuna[primeraRuna(s)] = byte(c)
		}
	}
	// El mismo signo con otro número de Unicode, que es el que dan sus nombres de Adobe o
	// una /ToUnicode.
	for otro, suya := range map[rune]rune{
		'\u2206': 'Δ', '\u2126': 'Ω', '\u00B5': 'μ', '\u2329': '⟨', '\u232A': '⟩', '〈': '⟨', '〉': '⟩',
		'·': '⋅', '-': '−', '*': '∗', '~': '∼',
	} {
		t.porRuna[otro] = t.porRuna[suya]
	}
	return t
})

// textoDeNombreSymbol es la letra de un nombre de glifo de Symbol que en la lista de Adobe no
// tiene una de Unicode (registerserif, parenlefttp, braceex…).
func textoDeNombreSymbol(nombre string) (string, bool) {
	t := symbolAlReves()
	c, ok := t.porNombre[nombre]
	return t.letra[c], ok
}

// esSymbolNombre dice si es la fuente estándar Symbol, con el estilo o el «MT» de Monotype que
// lleve. «Segoe UI Symbol» no lo es: es una de palo seco con símbolos de Unicode.
func esSymbolNombre(nombre string) bool { return claveSinEstilo(nombre) == "symbol" }

// codigoDeSymbol es el código de Symbol de lo que hay que dibujar: el del nombre que ponga
// /Differences, el propio si nadie lo cambia, o el que tiene su carácter.
func (f *fuentePDF) codigoDeSymbol(g glifo) (byte, bool) {
	t := symbolAlReves()
	uni := primeraRuna(g.texto)
	if !f.dosBytes {
		propio := byte(g.codigo & 0xFF)
		if c, ok := t.porNombre[f.nombresSimple[propio]]; ok {
			return c, true
		}
		if r := f.runaDeCodificacion(propio); r != 0 {
			if r == primeraRuna(t.letra[propio]) {
				return propio, true
			}
			uni = r
		}
	}
	if uni > 0xF020 && uni <= 0xF0FF {
		return byte(uni & 0xFF), true
	}
	c, ok := t.porRuna[uni]
	return c, ok
}

// contornoSymbol es el dibujo de un código de Symbol en la caja que ocupa en PDFium. Nil si
// Symbol no lo tiene.
func (r *rasterizador) contornoSymbol(codigo byte, trm matriz, dx, dy, tamano float64) [][]punto {
	return r.contornoEnCaja(glifoEnCaja{
		cara: pdffuente.Symbol(), uni: 0xF000 + rune(codigo), caja: cajasSymbol[codigo],
	}, trm, dx, dy, tamano)
}
