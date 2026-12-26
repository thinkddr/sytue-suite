// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// MODELAR EL ÁRABE AL EDITAR. Una letra árabe tiene hasta cuatro formas —aislada,
// final, inicial y media— según se una o no a sus vecinas, y lam seguida de alef es
// un solo signo (la ligadura «لا»). Escribir cada letra en su forma básica, de
// izquierda a derecha, es escribir otra cosa.
//
// En un PDF cada forma es un glifo distinto, pero los generadores (LibreOffice,
// Word, los navegadores) suelen dar en su /ToUnicode la letra base para las cuatro:
// el código de «ب» es ambiguo. Lo que sí es seguro es el texto que ya está en la
// página, que el generador modeló bien: en cada posición se sabe qué forma lleva
// cada letra, y con qué código. De ahí se aprende el glifo de cada forma
// (aprendizArabe), y con eso se escribe el texto nuevo: se calcula la forma de
// cada letra con la regla de unión de Unicode, se juntan las lam-alef y se pinta en
// orden visual. Si la /ToUnicode ya da formas de presentación (U+FExx), se usan.
//
// Lo que no: una forma que el documento no usa en ningún sitio ni declara. La
// fuente de sustitución no trae árabe, y se dice qué forma de qué letra falta.

const (
	formaAislada = iota
	formaFinal
	formaInicial
	formaMedia
)

var nombreForma = [4]string{"aislada", "final", "inicial", "media"}

// formasArabes son las formas de presentación de cada letra (Arabic Presentation
// Forms-A y -B), en el orden aislada, final, inicial y media; 0 si no la tiene.
// Generada de UnicodeData 15.1: los caracteres de U+FB50–U+FDFF y U+FE70–U+FEFF
// cuya descomposición es <isolated>, <final>, <initial> o <medial> de UNA letra
// del bloque árabe. TestFormasArabesSonLasDeUnicode lo comprueba con norm.
var formasArabes = map[rune][4]rune{
	0x0621: {0xFE80, 0, 0, 0},                // hamza
	0x0622: {0xFE81, 0xFE82, 0, 0},           // alef with madda above
	0x0623: {0xFE83, 0xFE84, 0, 0},           // alef with hamza above
	0x0624: {0xFE85, 0xFE86, 0, 0},           // waw with hamza above
	0x0625: {0xFE87, 0xFE88, 0, 0},           // alef with hamza below
	0x0626: {0xFE89, 0xFE8A, 0xFE8B, 0xFE8C}, // yeh with hamza above
	0x0627: {0xFE8D, 0xFE8E, 0, 0},           // alef
	0x0628: {0xFE8F, 0xFE90, 0xFE91, 0xFE92}, // beh
	0x0629: {0xFE93, 0xFE94, 0, 0},           // teh marbuta
	0x062A: {0xFE95, 0xFE96, 0xFE97, 0xFE98}, // teh
	0x062B: {0xFE99, 0xFE9A, 0xFE9B, 0xFE9C}, // theh
	0x062C: {0xFE9D, 0xFE9E, 0xFE9F, 0xFEA0}, // jeem
	0x062D: {0xFEA1, 0xFEA2, 0xFEA3, 0xFEA4}, // hah
	0x062E: {0xFEA5, 0xFEA6, 0xFEA7, 0xFEA8}, // khah
	0x062F: {0xFEA9, 0xFEAA, 0, 0},           // dal
	0x0630: {0xFEAB, 0xFEAC, 0, 0},           // thal
	0x0631: {0xFEAD, 0xFEAE, 0, 0},           // reh
	0x0632: {0xFEAF, 0xFEB0, 0, 0},           // zain
	0x0633: {0xFEB1, 0xFEB2, 0xFEB3, 0xFEB4}, // seen
	0x0634: {0xFEB5, 0xFEB6, 0xFEB7, 0xFEB8}, // sheen
	0x0635: {0xFEB9, 0xFEBA, 0xFEBB, 0xFEBC}, // sad
	0x0636: {0xFEBD, 0xFEBE, 0xFEBF, 0xFEC0}, // dad
	0x0637: {0xFEC1, 0xFEC2, 0xFEC3, 0xFEC4}, // tah
	0x0638: {0xFEC5, 0xFEC6, 0xFEC7, 0xFEC8}, // zah
	0x0639: {0xFEC9, 0xFECA, 0xFECB, 0xFECC}, // ain
	0x063A: {0xFECD, 0xFECE, 0xFECF, 0xFED0}, // ghain
	0x0641: {0xFED1, 0xFED2, 0xFED3, 0xFED4}, // feh
	0x0642: {0xFED5, 0xFED6, 0xFED7, 0xFED8}, // qaf
	0x0643: {0xFED9, 0xFEDA, 0xFEDB, 0xFEDC}, // kaf
	0x0644: {0xFEDD, 0xFEDE, 0xFEDF, 0xFEE0}, // lam
	0x0645: {0xFEE1, 0xFEE2, 0xFEE3, 0xFEE4}, // meem
	0x0646: {0xFEE5, 0xFEE6, 0xFEE7, 0xFEE8}, // noon
	0x0647: {0xFEE9, 0xFEEA, 0xFEEB, 0xFEEC}, // heh
	0x0648: {0xFEED, 0xFEEE, 0, 0},           // waw
	0x0649: {0xFEEF, 0xFEF0, 0xFBE8, 0xFBE9}, // alef maksura
	0x064A: {0xFEF1, 0xFEF2, 0xFEF3, 0xFEF4}, // yeh
	0x0671: {0xFB50, 0xFB51, 0, 0},           // alef wasla
	0x0677: {0xFBDD, 0, 0, 0},                // u with hamza above
	0x0679: {0xFB66, 0xFB67, 0xFB68, 0xFB69}, // tteh
	0x067A: {0xFB5E, 0xFB5F, 0xFB60, 0xFB61}, // tteheh
	0x067B: {0xFB52, 0xFB53, 0xFB54, 0xFB55}, // beeh
	0x067E: {0xFB56, 0xFB57, 0xFB58, 0xFB59}, // peh
	0x067F: {0xFB62, 0xFB63, 0xFB64, 0xFB65}, // teheh
	0x0680: {0xFB5A, 0xFB5B, 0xFB5C, 0xFB5D}, // beheh
	0x0683: {0xFB76, 0xFB77, 0xFB78, 0xFB79}, // nyeh
	0x0684: {0xFB72, 0xFB73, 0xFB74, 0xFB75}, // dyeh
	0x0686: {0xFB7A, 0xFB7B, 0xFB7C, 0xFB7D}, // tcheh
	0x0687: {0xFB7E, 0xFB7F, 0xFB80, 0xFB81}, // tcheheh
	0x0688: {0xFB88, 0xFB89, 0, 0},           // ddal
	0x068C: {0xFB84, 0xFB85, 0, 0},           // dahal
	0x068D: {0xFB82, 0xFB83, 0, 0},           // ddahal
	0x068E: {0xFB86, 0xFB87, 0, 0},           // dul
	0x0691: {0xFB8C, 0xFB8D, 0, 0},           // rreh
	0x0698: {0xFB8A, 0xFB8B, 0, 0},           // jeh
	0x06A4: {0xFB6A, 0xFB6B, 0xFB6C, 0xFB6D}, // veh
	0x06A6: {0xFB6E, 0xFB6F, 0xFB70, 0xFB71}, // peheh
	0x06A9: {0xFB8E, 0xFB8F, 0xFB90, 0xFB91}, // keheh
	0x06AD: {0xFBD3, 0xFBD4, 0xFBD5, 0xFBD6}, // ng
	0x06AF: {0xFB92, 0xFB93, 0xFB94, 0xFB95}, // gaf
	0x06B1: {0xFB9A, 0xFB9B, 0xFB9C, 0xFB9D}, // ngoeh
	0x06B3: {0xFB96, 0xFB97, 0xFB98, 0xFB99}, // gueh
	0x06BA: {0xFB9E, 0xFB9F, 0, 0},           // noon ghunna
	0x06BB: {0xFBA0, 0xFBA1, 0xFBA2, 0xFBA3}, // rnoon
	0x06BE: {0xFBAA, 0xFBAB, 0xFBAC, 0xFBAD}, // heh doachashmee
	0x06C0: {0xFBA4, 0xFBA5, 0, 0},           // heh with yeh above
	0x06C1: {0xFBA6, 0xFBA7, 0xFBA8, 0xFBA9}, // heh goal
	0x06C5: {0xFBE0, 0xFBE1, 0, 0},           // kirghiz oe
	0x06C6: {0xFBD9, 0xFBDA, 0, 0},           // oe
	0x06C7: {0xFBD7, 0xFBD8, 0, 0},           // u
	0x06C8: {0xFBDB, 0xFBDC, 0, 0},           // yu
	0x06C9: {0xFBE2, 0xFBE3, 0, 0},           // kirghiz yu
	0x06CB: {0xFBDE, 0xFBDF, 0, 0},           // ve
	0x06CC: {0xFBFC, 0xFBFD, 0xFBFE, 0xFBFF}, // farsi yeh
	0x06D0: {0xFBE4, 0xFBE5, 0xFBE6, 0xFBE7}, // e
	0x06D2: {0xFBAE, 0xFBAF, 0, 0},           // yeh barree
	0x06D3: {0xFBB0, 0xFBB1, 0, 0},           // yeh barree with hamza above
}

// lamAlef es la ligadura de lam con cada alef, [aislada, final]: obligatoria, y
// nunca se une a la letra que la sigue.
var lamAlef = map[rune][2]rune{
	0x0622: {0xFEF5, 0xFEF6},
	0x0623: {0xFEF7, 0xFEF8},
	0x0625: {0xFEF9, 0xFEFA},
	0x0627: {0xFEFB, 0xFEFC},
}

const (
	letraLam = 0x0644
	tatweel  = 0x0640
	zwj      = 0x200D
	zwnj     = 0x200C
)

// union es cómo se une un carácter a sus vecinos (Joining_Type de Unicode).
type union int

const (
	noUne             union = iota // U: espacios, cifras, latín, la hamza
	uneDerecha                     // R: solo con la anterior (alef, dal, ra, waw…)
	uneAmbas                       // D: con las dos
	causaUnion                     // C: el tatweel y el ZWJ, que unen sin ser letra
	marcaTransparente              // T: las marcas, que no cortan la unión
)

// unionDe dice cómo se une r; ok es false para una letra árabe de la que no se
// sabe (no tiene formas de presentación), que no se puede modelar.
func unionDe(r rune) (u union, ok bool) {
	switch {
	case esMarca(r):
		return marcaTransparente, true
	case r == tatweel || r == zwj:
		return causaUnion, true
	}
	f, hay := formasArabes[r]
	switch {
	case !hay:
		return noUne, !unicode.In(r, unicode.Arabic) || !unicode.IsLetter(r)
	case f[formaInicial] != 0 || f[formaMedia] != 0:
		return uneAmbas, true
	case f[formaFinal] != 0:
		return uneDerecha, true
	}
	return noUne, true
}

// unionDeUnidad es unionDe de lo que ocupa un glifo: una letra, una marca suelta
// o una ligadura, que se une por delante como su primera letra y por detrás como
// la última (la lam-alef, solo por delante: la alef no se une a la siguiente).
func unionDeUnidad(t string) union {
	rs := []rune(t)
	if len(rs) == 0 {
		return noUne
	}
	primera, _ := unionDe(rs[0])
	if len(rs) == 1 || primera != uneAmbas {
		return primera
	}
	for i := len(rs) - 1; i > 0; i-- {
		if u, _ := unionDe(rs[i]); u != marcaTransparente {
			if u == uneAmbas || u == causaUnion {
				return uneAmbas
			}
			return uneDerecha
		}
	}
	return primera
}

// esPresentacionArabe: un carácter de las formas de presentación árabes, que
// llevan la letra ya en una forma (U+FB50–FDFF y U+FE70–FEFF).
func esPresentacionArabe(r rune) bool {
	return (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF)
}

// letrasDePresentacion son las letras de un carácter de presentación —«ﻟ» es «ل»,
// «ﳋ» es lam con jah—, o el propio carácter si no se descompone solo en letras
// y marcas árabes (las de U+FC5E–FC63 llevan un espacio delante).
func letrasDePresentacion(r rune) string {
	if !esPresentacionArabe(r) {
		return string(r)
	}
	if k, ok := dePresentacion[r]; ok {
		return k.texto
	}
	d := norm.NFKC.String(string(r))
	for _, x := range d {
		if !unicode.In(x, unicode.Arabic) || (!unicode.IsLetter(x) && !esMarca(x)) {
			return string(r)
		}
	}
	return d
}

// deLaPresentacion pasa a letras un texto cuya /ToUnicode da formas de
// presentación, como la de FOP, PDFBox o el Word antiguo: «اﻟﻌﺮﺑﻴﺔ» se edita
// como «العربية», que es lo que se teclea.
func deLaPresentacion(t string) string {
	if !strings.ContainsFunc(t, esPresentacionArabe) {
		return t
	}
	var b strings.Builder
	for _, r := range t {
		b.WriteString(letrasDePresentacion(r))
	}
	return b.String()
}

// necesitaModelado: el texto lleva letras árabes que se unen, o de las que no se
// sabe cómo.
func necesitaModelado(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		u, ok := unionDe(r)
		return !ok || u == uneAmbas || u == uneDerecha
	})
}

// formasDe da la forma de cada unidad, en orden de lectura, o -1 si no es una letra
// que se une. Las marcas son transparentes: no cortan la unión de sus vecinas.
func formasDe(textos []string) []int {
	tipos := make([]union, len(textos))
	for i, t := range textos {
		tipos[i] = unionDeUnidad(t)
	}
	vecino := func(i, paso int) union {
		for j := i + paso; j >= 0 && j < len(tipos); j += paso {
			if tipos[j] != marcaTransparente {
				return tipos[j]
			}
		}
		return noUne
	}
	out := make([]int, len(textos))
	for i, u := range tipos {
		out[i] = -1
		if u != uneAmbas && u != uneDerecha {
			continue
		}
		antes, despues := vecino(i, -1), vecino(i, 1)
		out[i] = formaSegun(antes == uneAmbas || antes == causaUnion,
			u == uneAmbas && (despues == uneAmbas || despues == uneDerecha || despues == causaUnion))
	}
	return out
}

// formaDePresentacion es el carácter de presentación de una letra (o de la
// lam-alef) en una forma, 0 si no existe.
func formaDePresentacion(t string, forma int) rune {
	rs := []rune(t)
	if len(rs) == 2 && rs[0] == letraLam {
		if l, ok := lamAlef[rs[1]]; ok && forma <= formaFinal {
			return l[forma]
		}
		return 0
	}
	if len(rs) != 1 || forma < 0 {
		return 0
	}
	return formasArabes[rs[0]][forma]
}

// dePresentacion es lo contrario: la letra (o la lam-alef) y la forma de un
// carácter de presentación, para la /ToUnicode que da formas y no letras.
var dePresentacion = func() map[rune]claveForma {
	m := map[rune]claveForma{}
	for letra, fs := range formasArabes {
		for forma, r := range fs {
			if r != 0 {
				m[r] = claveForma{string(letra), forma}
			}
		}
	}
	for alef, fs := range lamAlef {
		for forma, r := range fs {
			m[r] = claveForma{string([]rune{letraLam, alef}), forma}
		}
	}
	return m
}()

// claveForma es una letra (o la lam-alef) en una de sus formas.
type claveForma struct {
	texto string
	forma int
}

// aprendizArabe recoge, de lo que ya pinta la página, qué código lleva cada letra
// en cada forma en cada fuente. Se cuentan los votos: si dos glifos dicen ser la
// misma forma (una palabra partida en dos operadores engaña a la regla de unión),
// gana el que más veces sale.
type aprendizArabe struct {
	votos map[*fuentePDF]map[claveForma]map[uint32]int
}

// aprender toma una cadena tal como se pinta (en orden visual si avanza hacia la
// derecha), la pasa a orden de lectura y anota la forma de cada letra.
func (a *aprendizArabe) aprender(f *fuentePDF, glifos []glifo, haciaLaDerecha bool) {
	textos := make([]string, len(glifos))
	conocidas := make([]int, len(glifos))
	hay := false
	for i, g := range glifos {
		textos[i], conocidas[i] = g.texto, -1
		if r := []rune(g.texto); len(r) == 1 && esPresentacionArabe(r[0]) {
			// La forma va en el carácter; la de una ligadura (U+FCxx) se calcula.
			if k, ok := dePresentacion[r[0]]; ok {
				textos[i], conocidas[i] = k.texto, k.forma
			} else {
				textos[i] = letrasDePresentacion(r[0])
			}
		}
		hay = hay || necesitaModelado(textos[i])
	}
	if !hay {
		return
	}
	orden := make([]int, len(glifos))
	for i := range orden {
		orden[i] = i
	}
	if haciaLaDerecha {
		clases := make([]rune, len(glifos))
		for i, t := range textos {
			clases[i] = primeraRunaDe(t)
		}
		if o, _ := ordenBidi(clases); o != nil {
			orden = o
		}
	}
	logicos := make([]string, len(orden))
	for k, i := range orden {
		logicos[k] = textos[i]
	}
	formas := formasDe(logicos)
	if a.votos == nil {
		a.votos = map[*fuentePDF]map[claveForma]map[uint32]int{}
	}
	porFuente := a.votos[f]
	if porFuente == nil {
		porFuente = map[claveForma]map[uint32]int{}
		a.votos[f] = porFuente
	}
	for k, i := range orden {
		forma := formas[k]
		if conocidas[i] >= 0 {
			forma = conocidas[i]
		}
		if forma < 0 {
			continue
		}
		clave := claveForma{logicos[k], forma}
		if porFuente[clave] == nil {
			porFuente[clave] = map[uint32]int{}
		}
		porFuente[clave][glifos[i].bruto]++
	}
}

// votosDe son los votos de una fuente; nil sin aprendiz.
func (a *aprendizArabe) votosDe(f *fuentePDF) map[claveForma]map[uint32]int {
	if a == nil {
		return nil
	}
	return a.votos[f]
}

// codigoAprendido es el código más votado para una letra en una forma.
func (a *aprendizArabe) codigoAprendido(f *fuentePDF, k claveForma) (uint32, bool) {
	mejor, votos := uint32(0), 0
	for c, n := range a.votosDe(f)[k] {
		if n > votos || (n == votos && c < mejor) {
			mejor, votos = c, n
		}
	}
	return mejor, votos > 0
}

func primeraRunaDe(t string) rune {
	for _, r := range t {
		return r
	}
	return ' '
}

// pieza es lo que ocupa un glifo al escribir: una letra con su forma, la lam-alef,
// o cualquier otro carácter, con las marcas que lleva encima detrás.
type pieza struct {
	texto  string
	forma  int // -1 si no es una letra que se une
	marcas []rune
}

// motivoForma: la fuente no tiene esa letra en la forma que le toca.
const motivoForma = "en la forma %s que le toca ahí, " + motivoDerechaUnida

// codificarArabe escribe en la codificación de la fuente un texto con árabe, en
// orden de lectura: lo modela, lo pone en orden visual (si la cadena avanza hacia
// la derecha, lo normal) y elige para cada letra el glifo de su forma, aprendido
// de la página o por su carácter de presentación.
//
// bordes dice si la primera letra se une a la anterior y la última a la
// siguiente, que están en otro fragmento (bordesDeUnion).
func codificarArabe(logico string, f *fuentePDF, aprendidas *aprendizArabe, visual bool, bordes [2]bool) (pdfString, error) {
	inversa := f.tablaInversa()
	out, err := codificarArabeCon(logico, f, inversa, aprendidas, visual, bordes)
	if err != nil && len(inversa) == 0 && len(aprendidas.votosDe(f)) == 0 {
		return nil, ErrLetrasDesconocidas
	}
	return out, err
}

func codificarArabeCon(logico string, f *fuentePDF, inversa map[rune]uint32, aprendidas *aprendizArabe, visual bool, bordes [2]bool) (pdfString, error) {
	piezas, err := piezasArabes(norm.NFC.String(logico), bordes)
	if err != nil {
		return nil, err
	}
	piezas = fundirLigaduras(piezas, f, aprendidas)

	// Los códigos se buscan en orden de lectura, para que la letra que falte sea la
	// primera que se lee; luego se pintan en orden visual.
	clases := make([]rune, len(piezas))
	for i, p := range piezas {
		clases[i] = primeraRunaDe(p.texto)
	}
	var orden []int
	var espejada []bool
	if visual {
		orden, espejada = ordenBidi(clases)
	}
	codigos := make([][]uint32, len(piezas))
	for i, p := range piezas {
		cs, err := codigosDePieza(p, i < len(espejada) && espejada[i], f, inversa, aprendidas)
		if err != nil {
			return nil, err
		}
		codigos[i] = cs
	}
	if orden == nil {
		orden = make([]int, len(piezas))
		for i := range orden {
			orden[i] = i
		}
	}
	var out pdfString
	for _, i := range orden {
		for _, c := range codigos[i] {
			out = f.anexarCodigo(out, c)
		}
	}
	return out, nil
}

// piezasArabes parte un texto en orden de lectura por letras, cada una con sus marcas y la
// forma que le toca.
func piezasArabes(logico string, bordes [2]bool) ([]pieza, error) {
	rs := []rune(logico)
	var piezas []pieza
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if r == '\u200b' {
			return nil, ErrLetrasDesconocidas // la letra que no se sabe cuál era (codificar)
		}
		if esMarca(r) && len(piezas) > 0 {
			piezas[len(piezas)-1].marcas = append(piezas[len(piezas)-1].marcas, r)
			continue
		}
		if _, ok := unionDe(r); !ok {
			return nil, &errorLetra{letra: r, motivo: motivoDerechaUnida}
		}
		if r == letraLam && i+1 < len(rs) {
			if _, ok := lamAlef[rs[i+1]]; ok {
				piezas = append(piezas, pieza{texto: string(rs[i : i+2])})
				i++
				continue
			}
		}
		piezas = append(piezas, pieza{texto: string(r)})
	}
	textos := make([]string, len(piezas))
	for i, p := range piezas {
		textos[i] = p.texto
	}
	for i, forma := range formasConBordes(textos, bordes) {
		piezas[i].forma = forma
	}
	return piezas, nil
}

// codigosDePieza: el glifo de la pieza y los de sus marcas.
func codigosDePieza(p pieza, espejada bool, f *fuentePDF, inversa map[rune]uint32, aprendidas *aprendizArabe) ([]uint32, error) {
	var out []uint32
	if p.forma >= 0 {
		k := claveForma{p.texto, p.forma}
		c, ok := aprendidas.codigoAprendido(f, k)
		if !ok {
			if pres := formaDePresentacion(p.texto, p.forma); pres != 0 {
				c, ok = f.codigoDeRuna(pres, inversa)
			}
		}
		if !ok {
			return nil, &errorLetra{letra: primeraRunaDe(p.texto), motivo: fmt.Sprintf(motivoForma, nombreForma[p.forma])}
		}
		out = append(out, c)
	} else {
		for _, r := range p.texto {
			if r == zwj || r == zwnj {
				continue // solo deciden la unión: no se pintan
			}
			if par, ok := espejo[r]; ok && espejada {
				r = par
			}
			c, ok := f.codigoDeRuna(r, inversa)
			if !ok {
				return nil, &errorLetra{letra: r, motivo: motivoDerechaUnida}
			}
			out = append(out, c)
		}
	}
	for _, m := range p.marcas {
		c, ok := f.codigoDeRuna(m, inversa)
		if !ok {
			return nil, &errorLetra{letra: m, motivo: motivoMarca}
		}
		out = append(out, c)
	}
	return out, nil
}

// aprenderFormas recorre la página como al extraer su texto y aprende de él los
// glifos del árabe. Comparte las fuentes con l: los votos van por fuente, y la
// que luego se reescribe tiene que ser la misma.
func (l *lienzo) aprenderFormas(contenido []byte, recursos pdfDict) *aprendizArabe {
	pre := &lienzo{
		d: l.d, fuentes: l.fuentes,
		soloRaster: true, recolectando: true, texto: &recolectorTexto{}, formas: &aprendizArabe{},
	}
	pre.ejecutar(contenido, recursos, estadoInicial(identidad))
	return pre.formas
}

// escribirUnida ajusta al hueco un texto de letras que se unen sin separarlas:
// el espaciado entre letras (`Tc`) que usa el resto rompe la unión, que en esas
// escrituras es parte de la letra. Si sobra sitio y el texto va de derecha a
// izquierda, se arrima a la derecha, donde empieza a leerse (el hueco va delante,
// en el `TJ`), y si no, el hueco va detrás; si falta, se estrecha con la escala horizontal (`Tz`), que estrecha
// las letras y sus uniones a la vez. Lo que siga en la línea queda donde estaba:
// la matriz de texto acaba en el mismo sitio que con el original.
func escribirUnida(b *strings.Builder, f FragmentoEditable, operando string, enTJ bool, glifos []glifo, anchoNuevo float64, st estadoG, aLaDerecha bool) {
	operador := f.operadorTexto
	if enTJ {
		operador = f.operadorTJ
	}
	holgura, medible := holguraDe(f, glifos, anchoNuevo, st)
	if !medible || anchoNuevo <= 0 {
		b.WriteString(operador(operando, 0) + "\n")
		return
	}
	objetivo, _ := f.anchoEnTexto(st)
	switch total := objetivo - holgura; {
	case holgura < 0 && total > 0:
		b.WriteString(numPDFDecimales(st.escalaH*100*objetivo/total, 5) + " Tz " + operador(operando, 0) + " " +
			numPDFDecimales(st.escalaH*100, 5) + " Tz\n")
	case holgura > 0 && aLaDerecha && st.tamano != 0:
		b.WriteString(operador(operando, -holgura*1000/st.tamano) + "\n")
	case holgura > 0 && st.tamano != 0:
		// De izquierda a derecha, el hueco va detrás.
		b.WriteString(f.operadorConCola(operando, enTJ, -holgura*1000/st.tamano) + "\n")
	default:
		b.WriteString(operador(operando, 0) + "\n")
	}
}

// aprenderDeTJ aprende de un TJ entero: un generador parte una palabra en varias
// cadenas para ajustar el kerning, y cadena a cadena la última letra de cada
// trozo parecía suelta (pdf.js issue16880: la «س» inicial de «سلام» sola en su
// `<09>`, que se aprendía como aislada). Un ajuste de los que separan palabras
// cuenta como un espacio, como al extraer el texto (emEspacio).
func (e *ejecucion) aprenderDeTJ(arr pdfArray) {
	f := e.estado.fuente
	if f == nil || f.vertical || e.l.opts.SinTexto || e.ocgOculto > 0 {
		return
	}
	var glifos []glifo
	avance := 0.0
	for _, el := range arr {
		switch v := el.(type) {
		case pdfString:
			for _, g := range f.decodificar(v) {
				a := g.ancho/1000*e.estado.tamano + e.estado.espCar
				if g.esEspacioSimple {
					a += e.estado.espPal
				}
				avance += a * e.estado.escalaH
				glifos = append(glifos, g)
			}
		case int64, float64:
			if -comoReal(v)/1000 > emEspacio && len(glifos) > 0 {
				glifos = append(glifos, glifo{texto: " "})
			}
		}
	}
	e.l.formas.aprender(f, glifos, avance >= 0)
}

// fundirLigaduras junta en un glifo las letras que la página ya pinta ligadas
// (lam con jah, lam con mim…) en la misma forma: es lo que haría quien escribió el
// documento, y reescribir un texto sin cambiarlo lo vuelve a pintar igual. Solo
// letras que se unen entre sí, y con marcas solo en la última.
func fundirLigaduras(piezas []pieza, f *fuentePDF, a *aprendizArabe) []pieza {
	largo := 0
	for k := range a.votosDe(f) {
		largo = max(largo, len([]rune(k.texto)))
	}
	if largo < 2 {
		return piezas
	}
	out := make([]pieza, 0, len(piezas))
	for i := 0; i < len(piezas); {
		j := i + 1
		for fin := min(len(piezas), i+largo); fin > i+1; fin-- {
			if p, ok := ligaduraAprendida(piezas[i:fin], f, a); ok {
				out = append(out, p)
				j = fin
				break
			}
		}
		if j == i+1 {
			out = append(out, piezas[i])
		}
		i = j
	}
	return out
}

// ligaduraAprendida es el tramo de piezas como un glifo, si la página lo pinta.
func ligaduraAprendida(tramo []pieza, f *fuentePDF, a *aprendizArabe) (pieza, bool) {
	var texto strings.Builder
	for k, p := range tramo {
		if p.forma < 0 || (k < len(tramo)-1 && (len(p.marcas) > 0 || !uneConSiguiente(p.forma))) {
			return pieza{}, false
		}
		texto.WriteString(p.texto)
	}
	ultima := tramo[len(tramo)-1]
	forma := formaSegun(uneConAnterior(tramo[0].forma), uneConSiguiente(ultima.forma))
	if _, ok := a.codigoAprendido(f, claveForma{texto.String(), forma}); !ok {
		return pieza{}, false
	}
	return pieza{texto: texto.String(), forma: forma, marcas: ultima.marcas}, true
}

func uneConAnterior(forma int) bool  { return forma == formaFinal || forma == formaMedia }
func uneConSiguiente(forma int) bool { return forma == formaInicial || forma == formaMedia }

// formaSegun es la forma de lo que se une a un lado, a otro, a los dos o a ninguno.
func formaSegun(conAnterior, conSiguiente bool) int {
	switch {
	case conAnterior && conSiguiente:
		return formaMedia
	case conAnterior:
		return formaFinal
	case conSiguiente:
		return formaInicial
	}
	return formaAislada
}

// formasConBordes es formasDe con una letra que une delante, detrás o a los dos
// lados: la del fragmento vecino a la que se unía el texto original.
func formasConBordes(textos []string, bordes [2]bool) []int {
	if !bordes[0] && !bordes[1] {
		return formasDe(textos)
	}
	con := make([]string, 0, len(textos)+2)
	con = append(con, " ")
	if bordes[0] {
		con[0] = string(rune(zwj))
	}
	con = append(con, textos...)
	con = append(con, " ")
	if bordes[1] {
		con[len(con)-1] = string(rune(zwj))
	}
	return formasDe(con)[1 : len(con)-1]
}

// bordesDeUnion dice si la primera letra del texto original (en orden de lectura)
// se unía a la anterior y la última a la siguiente. Si es así, esas vecinas están
// en otro fragmento: un generador que coloca cada trozo de la palabra por su
// cuenta (pdfbox-layout) la parte en varios operadores, y lo que se escriba en
// este tiene que seguir unido a ellas. La forma de cada glifo se sabe por su
// carácter de presentación o por lo aprendido de la página.
func bordesDeUnion(glifos []glifo, visual bool, f *fuentePDF, a *aprendizArabe) (bordes [2]bool) {
	if len(glifos) == 0 {
		return bordes
	}
	orden := make([]int, len(glifos))
	for i := range orden {
		orden[i] = i
	}
	if visual {
		clases := make([]rune, len(glifos))
		for i, g := range glifos {
			clases[i] = primeraRunaDe(letrasDeGlifo(g.texto))
		}
		if o, _ := ordenBidi(clases); o != nil {
			orden = o
		}
	}
	forma := func(g glifo) int {
		if r := []rune(g.texto); len(r) == 1 {
			if k, ok := dePresentacion[r[0]]; ok {
				return k.forma
			}
		}
		return a.formaDeCodigo(f, letrasDeGlifo(g.texto), g.bruto)
	}
	// La primera y la última unidad que no son marca: si son un espacio o algo que
	// no se une, ese borde no se une.
	for _, i := range orden {
		if u := unionDeUnidad(letrasDeGlifo(glifos[i].texto)); u != marcaTransparente {
			bordes[0] = uneConAnterior(forma(glifos[i]))
			break
		}
	}
	for _, i := range slices.Backward(orden) {
		if u := unionDeUnidad(letrasDeGlifo(glifos[i].texto)); u != marcaTransparente {
			bordes[1] = uneConSiguiente(forma(glifos[i]))
			break
		}
	}
	return bordes
}

// letrasDeGlifo es el texto de un glifo con su forma de presentación, si la trae,
// pasada a letras.
func letrasDeGlifo(t string) string {
	if r := []rune(t); len(r) == 1 {
		return letrasDePresentacion(r[0])
	}
	return t
}

// formaDeCodigo es la forma en que la página pinta una letra con ese código: la
// más votada; -1 si no se sabe.
func (a *aprendizArabe) formaDeCodigo(f *fuentePDF, texto string, codigo uint32) int {
	mejor, votos := -1, 0
	for forma := formaAislada; forma <= formaMedia; forma++ {
		if n := a.votosDe(f)[claveForma{texto, forma}][codigo]; n > votos {
			mejor, votos = forma, n
		}
	}
	return mejor
}

// aprenderDeCadena aprende de lo que pinta un Tj (un TJ ya se aprendió entero).
func (e *ejecucion) aprenderDeCadena(f *fuentePDF, glifos []glifo, avance float64) {
	if e.l.formas != nil && !e.enTJ {
		e.l.formas.aprender(f, glifos, avance >= 0)
	}
}

// codificarArabe es codificarArabe con lo que sabe el contexto de la página: lo
// aprendido de ella y si el fragmento se unía a sus vecinos. Sin contexto, solo
// los caracteres de presentación.
func (c *contextoFuente) codificarArabe(logico string, f FragmentoEditable, fuente *fuentePDF) (pdfString, error) {
	var formas *aprendizArabe
	if c != nil {
		formas = c.formas
	}
	return codificarArabe(logico, fuente, formas, f.ordenVisual, bordesDeUnion(f.originales, f.ordenVisual, fuente, formas))
}
