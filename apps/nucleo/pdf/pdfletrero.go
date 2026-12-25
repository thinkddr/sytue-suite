// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// letrero escribe en una hoja nueva texto de cualquiera, un comentario por ejemplo, con la letra
// que haga falta en cada carácter: la Liberation, los signos de DejaVu (✓, ★) y, para el chino, el
// japonés y el coreano, las que el formato deja nombrar sin incrustarlas (§9.7.5.2), que las
// pone el lector.
type letrero struct {
	incrustadas [3]*letraAnot
	usadas      [len(colecciones)]bool
	// faltan: algo no se ha podido escribir, y en su sitio hay un «?».
	faltan bool
}

// Los índices de las letras: las incrustadas y, detrás, las de colecciones.
const (
	letraNormal = iota
	letraNegrita
	letraDeSignos
	primeraCJK
)

// colecciones son las letras de los juegos de caracteres de Adobe, con la tabla que va de
// Unicode a cada uno.
var colecciones = [...]struct{ coleccion, nombre, tabla string }{
	{"(GB1)/Supplement 5", "STSong-Light", "UniGB-UTF16-H"},
	{"(Japan1)/Supplement 6", "HeiseiKakuGo-W5", "UniJIS-UTF16-H"},
	{"(Korea1)/Supplement 2", "HYGoThic-Medium", "UniKS-UTF16-H"},
}

func nuevoLetrero() *letrero {
	negrita, signos := pdffuente.Pila(true, false)[1], pdffuente.Dingbats()
	return &letrero{incrustadas: [3]*letraAnot{
		nuevaLetraAnot(),
		{f: negrita, sub: negrita.NuevoSubconjunto()},
		{f: signos, sub: signos.NuevoSubconjunto()},
	}}
}

// rotulado es un texto con lo que hace falta para escribirlo.
type rotulado struct {
	texto   string
	tam     float64
	negrita bool
	// cjk es cuál de las colecciones escribe sus ideogramas: un mismo carácter se dibuja
	// distinto en chino y en japonés, y lo dice el resto del texto.
	cjk int
}

// cjkDe es la colección de un texto: con kana es japonés, y con hangul, coreano.
func cjkDe(texto string) int {
	for _, r := range texto {
		switch coleccionParaCJK(&fuentePDF{}, r) {
		case "Adobe-Japan1":
			return 1
		case "Adobe-Korea1":
			return 2
		}
	}
	return 0
}

// letraPara es la de un carácter, o -1 si ninguna lo tiene.
func (l *letrero) letraPara(r rune, t rotulado) int {
	de := letraNormal
	if t.negrita {
		de = letraNegrita
	}
	switch {
	case l.incrustadas[de].f.Glifo(r) != 0:
		return de
	case l.incrustadas[letraDeSignos].f.Glifo(r) != 0:
		return letraDeSignos
	}
	// La de su idioma y, si no lo tiene —un nombre chino en un texto japonés—, otra.
	for _, i := range []int{t.cjk, 0, 1, 2} {
		if enColeccion(colecciones[i].tabla, r) {
			return primeraCJK + i
		}
	}
	return -1
}

// lasQueFaltan son los caracteres de un texto que no se pueden escribir, y los que hay sin contar
// los espacios.
func (l *letrero) lasQueFaltan(texto string) (sin, letras int) {
	t := rotulado{cjk: cjkDe(texto)}
	for _, r := range texto {
		if unicode.IsSpace(r) || noSeEscribe(r) || unicode.Is(unicode.Variation_Selector, r) {
			continue
		}
		letras++
		if l.letraPara(r, t) < 0 {
			sin++
		}
	}
	return sin, letras
}

// enColeccion dice si esa tabla de Adobe tiene el carácter.
func enColeccion(tabla string, r rune) bool {
	codigo, bytes := uint32(r), 2 //nolint:gosec // G115: una runa no es negativa
	if r > 0xFFFF {
		a, b := utf16Par(r)
		codigo, bytes = uint32(a)<<16|uint32(b), 4
	}
	_, ok := tablaAdobe(tabla).buscar(codigo, bytes)
	return ok
}

// tramoDeLetra es un trozo de texto que va con la misma letra.
type tramoDeLetra struct {
	letra int
	texto string
}

// tramos parte el texto por letras.
func (l *letrero) tramos(texto string, t rotulado) []tramoDeLetra {
	var out []tramoDeLetra
	for _, r := range texto {
		if noSeEscribe(r) || unicode.Is(unicode.Variation_Selector, r) {
			continue
		}
		cual := l.letraPara(r, t)
		if cual < 0 {
			l.faltan = true
			cual, r = letraNormal, '?'
		}
		if n := len(out); n > 0 && out[n-1].letra == cual {
			out[n-1].texto += string(r)
		} else {
			out = append(out, tramoDeLetra{cual, string(r)})
		}
	}
	return out
}

// ancho es lo que ocupa el texto al tamaño de t.
func (l *letrero) ancho(texto string, t rotulado) float64 {
	ancho := 0.0
	for _, x := range l.tramos(texto, t) {
		if x.letra < primeraCJK {
			ancho += l.incrustadas[x.letra].ancho(x.texto, t.tam)
		} else {
			ancho += t.tam * float64(len([]rune(x.texto)))
		}
	}
	return ancho
}

// escribir son los operadores que escriben t con el pie en (x, y).
func (l *letrero) escribir(t rotulado, x, y, gris float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "BT %s g 1 0 0 1 %s %s Tm", numPDF(gris), numPDF(x), numPDF(y))
	// En el orden en que se ve, y antes de partirlo: en hebreo, el orden de los tramos
	// también cambia.
	for _, x := range l.tramos(ordenLogico(t.texto), t) {
		fmt.Fprintf(&b, " /L%d %s Tf ", x.letra, numPDF(t.tam))
		if x.letra < primeraCJK {
			b.WriteString(l.incrustadas[x.letra].glifos(x.texto))
		} else {
			l.usadas[x.letra-primeraCJK] = true
			b.WriteByte('<')
			for _, r := range x.texto {
				if a, c := utf16Par(r); r > 0xFFFF {
					fmt.Fprintf(&b, "%04X%04X", a, c)
				} else {
					fmt.Fprintf(&b, "%04X", r)
				}
			}
			b.WriteByte('>')
		}
		b.WriteString(" Tj")
	}
	b.WriteString(" ET\n")
	return b.String()
}

// fuentes escribe las letras usadas y devuelve su /Font: se llama con todo ya escrito.
func (l *letrero) fuentes(e *PDFEnsamblador) (pdfDict, error) {
	out := pdfDict{}
	for i, letra := range l.incrustadas {
		if letra.sub.Vacio() {
			continue
		}
		num, err := letra.sub.Escribir(escritorDeFuente{e})
		if err != nil {
			return nil, err
		}
		out[pdfName("L"+strconv.Itoa(i))] = pdfRef{Num: num}
	}
	for i, c := range colecciones {
		if !l.usadas[i] {
			continue
		}
		num := e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: objetoDeTexto("<</Type/FontDescriptor/FontName/" + c.nombre +
			"/Flags 4/FontBBox[0 -200 1000 900]/ItalicAngle 0/Ascent 880/Descent -120/CapHeight 700/StemV 80>>")}
		out[pdfName("L"+strconv.Itoa(primeraCJK+i))] = objetoDeTexto("<</Type/Font/Subtype/Type0/BaseFont/" + c.nombre +
			"/Encoding/" + c.tabla + "/DescendantFonts[<</Type/Font/Subtype/CIDFontType0/BaseFont/" + c.nombre +
			"/CIDSystemInfo<</Registry(Adobe)/Ordering" + c.coleccion + ">>/DW 1000/FontDescriptor " +
			strconv.Itoa(num) + " 0 R>>]>>")
	}
	return out, nil
}
