// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Escrituras de sílabas al editar: devanagari, bengalí, tamil y las demás de la
// India y del sudeste asiático que juntan consonantes.
//
// Ahí lo que se escribe no es lo que se pinta. «कि» se dibuja con la vocal
// delante de la consonante; «क्ष» es un glifo que no es ni «क» ni «ष»; la «र» de
// «र्म» sube a ser un trazo encima de la «म». Quien lo pinta bien es un motor de
// modelado (HarfBuzz), con las tablas de la fuente que el subconjunto ya no trae,
// y aquí no lo hay. Escribir esas letras una detrás de otra dibujaba otra cosa
// sin decir nada: la vocal detrás, el virama a la vista en vez de la conjunta.
//
// Así que se escribe lo que se puede escribir bien:
//
//   - Una sílaba que la página ya dibuja se reutiliza tal cual: los mismos
//     glifos y los mismos desplazamientos. Se aprenden de las marcas con
//     /ActualText de un solo operador, que dicen el texto exacto de lo que
//     pintan (pdfeditmarcas.go); la /ToUnicode de LibreOffice no sirve, porque da
//     a cada glifo el texto de la primera sílaba en que salió.
//   - Una sílaba que se pinta letra a letra en orden (una consonante, una vocal
//     detrás o encima) se escribe con la /ToUnicode, como cualquier texto.
//   - Las demás (vocal delante, conjunta, virama en medio) sin aprender se
//     niegan diciendo cuál: la página no tiene con qué dibujarlas.
//
// El tailandés y el lao no entran: se escriben en el orden en que se ven y no
// juntan consonantes, y su edición sigue como estaba.

// escriturasDeSilabas son las escrituras que juntan consonantes o reordenan.
var escriturasDeSilabas = []*unicode.RangeTable{
	unicode.Devanagari, unicode.Bengali, unicode.Gurmukhi, unicode.Gujarati, unicode.Oriya,
	unicode.Tamil, unicode.Telugu, unicode.Kannada, unicode.Malayalam, unicode.Sinhala,
	unicode.Tibetan, unicode.Myanmar, unicode.Khmer, unicode.Balinese, unicode.Javanese,
	unicode.Tai_Tham, unicode.Sundanese,
}

// conTablas son las de escriturasDeSilabas cuyas vocales delanteras están en
// delanteras: en las demás, toda sílaba de más de un carácter se aprende o se
// niega.
var conTablas = []*unicode.RangeTable{
	unicode.Devanagari, unicode.Bengali, unicode.Gurmukhi, unicode.Gujarati, unicode.Oriya,
	unicode.Tamil, unicode.Telugu, unicode.Kannada, unicode.Malayalam, unicode.Sinhala,
}

// delanteras son los signos de vocal que se pintan DELANTE de la consonante a la
// que siguen (Indic_Positional_Category Left) o a los dos lados (Left_And_Right).
var delanteras = map[rune]bool{
	0x093F: true, 0x094E: true, // devanagari
	0x09BF: true, 0x09C7: true, 0x09C8: true, 0x09CB: true, 0x09CC: true, // bengalí
	0x0A3F: true,                                           // gurmukhi
	0x0ABF: true,                                           // gujarati
	0x0B47: true, 0x0B48: true, 0x0B4B: true, 0x0B4C: true, // oriya
	0x0BC6: true, 0x0BC7: true, 0x0BC8: true, 0x0BCA: true, 0x0BCB: true, 0x0BCC: true, // tamil
	0x0D46: true, 0x0D47: true, 0x0D48: true, 0x0D4A: true, 0x0D4B: true, 0x0D4C: true, // malayalam
	0x0DD9: true, 0x0DDA: true, 0x0DDB: true, 0x0DDC: true, 0x0DDD: true, 0x0DDE: true, // cingalés
}

const pulliTamil, ssaTamil = 0x0BCD, 0x0BB7

func necesitaSilabas(s string) bool {
	for _, r := range s {
		if unicode.In(r, escriturasDeSilabas...) {
			return true
		}
	}
	return false
}

// esVirama: el signo que quita la vocal a una consonante y, delante de otra, las
// junta (clase combinatoria 9).
func esVirama(r rune) bool {
	return norm.NFD.PropertiesString(string(r)).CCC() == 9
}

// iniciosDeSilaba marca dónde empieza cada sílaba: delante de todo lo que no sea
// un signo que se apoya en lo anterior, un ZWJ/ZWNJ o la consonante que sigue a
// un virama (la conjunta). En tamil el virama (pulli) no junta, salvo en «க்ஷ».
// El último elemento marca el final del texto.
func iniciosDeSilaba(rs []rune) []bool {
	inicios := make([]bool, len(rs)+1)
	inicios[len(rs)] = true
	for i := range rs {
		if i == 0 {
			inicios[i] = true
			continue
		}
		a, b := rs[i-1], rs[i]
		switch {
		case b == zwj || b == zwnj || unicode.In(b, unicode.Mn, unicode.Mc, unicode.Me):
		case a == zwj || a == zwnj:
			inicios[i] = !unicode.IsLetter(b)
		case esVirama(a) && unicode.IsLetter(b):
			inicios[i] = a == pulliTamil && b != ssaTamil
		default:
			inicios[i] = true
		}
	}
	return inicios
}

// silabaSegura: se pinta bien glifo a glifo, en el orden en que se escribe.
func silabaSegura(s []rune) bool {
	if len(s) == 1 {
		return true
	}
	if !unicode.In(s[0], conTablas...) {
		return false
	}
	for k, r := range s {
		if r == zwj || r == zwnj || delanteras[r] || (esVirama(r) && k < len(s)-1) {
			return false
		}
	}
	return true
}

// errorSilaba: una sílaba que la fuente no puede dibujar con lo que hay.
type errorSilaba struct{ silaba string }

func (e *errorSilaba) Error() string {
	return fmt.Sprintf("pdf: la fuente de ese texto no puede dibujar la sílaba «%s»: esa escritura junta varias letras en un mismo signo, "+
		"y solo se pueden escribir las sílabas que la página ya dibuja o las que se pintan letra a letra", e.silaba)
}

func (e *errorSilaba) Is(objetivo error) bool { return objetivo == ErrLetraSinSustituto }

// pasoTJ es un código de la cadena y el desplazamiento del TJ que va detrás de
// él, en milésimas como allí.
type pasoTJ struct {
	codigo uint32
	tras   float64
}

// silabasAprendidas: por fuente, el texto de cada marca de un operador con la
// secuencia que la pinta, y cuántas veces sale cada una.
type silabasAprendidas struct {
	votos      map[*fuentePDF]map[string]map[string]int
	secuencias map[string][]pasoTJ
	largo      int // en caracteres, el del texto aprendido más largo
}

func aprenderSilabas(previos []FragmentoEditable) *silabasAprendidas {
	a := &silabasAprendidas{votos: map[*fuentePDF]map[string]map[string]int{}, secuencias: map[string][]pasoTJ{}}
	for _, f := range previos {
		if len(f.secuencia) == 0 || f.fuente == nil {
			continue
		}
		switch {
		case f.deLaMarca && len(f.companeros) == 0:
			a.aprender(f.fuente, norm.NFC.String(f.actual), f.secuencia)
		case f.marca == 0:
			// Fuera de las marcas, un glifo cuya /ToUnicode es una sílaba entera
			// la dibuja él solo: LibreOffice solo pone la marca cuando la sílaba
			// lleva varios glifos («क्ष» va sin ella).
			textos := make([]string, len(f.secuencia))
			for k, p := range f.secuencia {
				if g := f.fuente.decodificar(f.fuente.anexarCodigo(nil, p.codigo)); len(g) == 1 {
					textos[k] = norm.NFC.String(g[0].texto)
				}
			}
			for k, t := range textos {
				if rs := []rune(t); len(rs) > 1 && necesitaSilabas(t) && esUnaSilaba(rs) &&
					(k == len(textos)-1 || empiezaSilaba(textos[k+1])) {
					a.aprender(f.fuente, t, []pasoTJ{{codigo: f.secuencia[k].codigo}})
				}
			}
		}
	}
	return a
}

func (a *silabasAprendidas) aprender(f *fuentePDF, texto string, secuencia []pasoTJ) {
	if texto == "" || len(secuencia) == 0 {
		return
	}
	clave := claveSecuencia(secuencia)
	a.secuencias[clave] = secuencia
	if a.votos[f] == nil {
		a.votos[f] = map[string]map[string]int{}
	}
	if a.votos[f][texto] == nil {
		a.votos[f][texto] = map[string]int{}
	}
	a.votos[f][texto][clave]++
	a.largo = max(a.largo, len([]rune(texto)))
}

func esUnaSilaba(rs []rune) bool {
	return !slices.Contains(iniciosDeSilaba(rs)[1:len(rs)], true)
}

// empiezaSilaba: el texto de un glifo con el que empieza otra sílaba, y no el
// resto (sin texto, o una marca) de la del glifo anterior.
func empiezaSilaba(t string) bool {
	r, _ := utf8.DecodeRuneInString(t)
	return t != "" && r >= 0x20 && r != '\u200b' && r != zwj && r != zwnj &&
		!unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me) && !esVirama(r)
}

func claveSecuencia(s []pasoTJ) string {
	var b strings.Builder
	for _, p := range s {
		b.WriteString(strconv.FormatUint(uint64(p.codigo), 16) + ":" + strconv.FormatFloat(p.tras, 'g', -1, 64) + " ")
	}
	return b.String()
}

// secuenciaDe es la secuencia más vista para ese texto con esa fuente.
func (a *silabasAprendidas) secuenciaDe(f *fuentePDF, texto string) ([]pasoTJ, bool) {
	if a == nil {
		return nil, false
	}
	mejor, votos := "", 0
	for clave, n := range a.votos[f][texto] {
		if n > votos || (n == votos && clave < mejor) {
			mejor, votos = clave, n
		}
	}
	return a.secuencias[mejor], votos > 0
}

// codificarSilabas escribe el texto con las sílabas aprendidas, de la más larga
// a la más corta, y las seguras letra a letra. Devuelve el contenido de un TJ
// (`<0102> 57 <03>`), sus glifos y lo que mide, en el espacio del texto.
func codificarSilabas(logico string, f *fuentePDF, aprendidas *silabasAprendidas, tamano float64) (string, []glifo, float64, error) {
	rs := []rune(norm.NFC.String(logico))
	inicios := iniciosDeSilaba(rs)
	inversa := f.tablaInversa()
	var pasos []pasoTJ
	largo := 0
	if aprendidas != nil {
		largo = aprendidas.largo
	}
	for i := 0; i < len(rs); {
		hecho := false
		for n := min(largo, len(rs)-i); n >= 1 && !hecho; n-- {
			if !inicios[i+n] {
				continue
			}
			if s, ok := aprendidas.secuenciaDe(f, string(rs[i:i+n])); ok {
				pasos = append(pasos, s...)
				i += n
				hecho = true
			}
		}
		if hecho {
			continue
		}
		j := i + 1
		for !inicios[j] {
			j++
		}
		silaba := rs[i:j]
		if !silabaSegura(silaba) {
			return "", nil, 0, &errorSilaba{silaba: string(silaba)}
		}
		for _, r := range silaba {
			if r == '\u200b' {
				return "", nil, 0, ErrLetrasDesconocidas
			}
			c, ok := f.codigoDeRuna(r, inversa)
			if !ok {
				return "", nil, 0, &errorLetra{letra: r, motivo: motivoGrupos}
			}
			pasos = append(pasos, pasoTJ{codigo: c})
		}
		i = j
	}
	contenido, glifos, ancho := contenidoTJ(pasos, f, tamano)
	return contenido, glifos, ancho, nil
}

// contenidoTJ escribe los pasos como el interior de un TJ y mide lo que avanza.
func contenidoTJ(pasos []pasoTJ, f *fuentePDF, tamano float64) (string, []glifo, float64) {
	var b strings.Builder
	var tramo pdfString
	var glifos []glifo
	ancho := 0.0
	volcar := func() {
		if len(tramo) > 0 {
			b.WriteString("<" + hex.EncodeToString(tramo) + ">")
			tramo = nil
		}
	}
	for _, p := range pasos {
		cadena := f.anexarCodigo(nil, p.codigo)
		tramo = append(tramo, cadena...)
		for _, g := range f.decodificar(cadena) {
			glifos = append(glifos, g)
			ancho += g.ancho / 1000 * tamano
		}
		if p.tras != 0 {
			volcar()
			b.WriteString(" " + numPDFDecimales(p.tras, 5) + " ")
			ancho -= p.tras / 1000 * tamano
		}
	}
	volcar()
	return strings.TrimSpace(b.String()), glifos, ancho
}

// silabasSinRiesgo: todo el texto se pinta bien letra a letra, sin aprender nada.
// Ese texto puede seguir el camino de siempre, que además amplía la fuente si le
// falta una letra (pdfeditfuente.go).
func silabasSinRiesgo(logico string) bool {
	rs := []rune(norm.NFC.String(logico))
	inicios := iniciosDeSilaba(rs)
	for i := 0; i < len(rs); {
		j := i + 1
		for !inicios[j] {
			j++
		}
		if !silabaSegura(rs[i:j]) {
			return false
		}
		i = j
	}
	return true
}

// codificarSilabas con lo aprendido de la página, si hay contexto.
func (c *contextoFuente) codificarSilabas(logico string, fuente *fuentePDF, tamano float64) (string, []glifo, float64, error) {
	var aprendidas *silabasAprendidas
	if c != nil {
		aprendidas = c.silabas
	}
	contenido, glifos, ancho, err := codificarSilabas(logico, fuente, aprendidas, tamano)
	if err != nil && !errors.Is(err, ErrLetrasDesconocidas) && len(fuente.tablaInversa()) == 0 && (aprendidas == nil || len(aprendidas.votos[fuente]) == 0) {
		return "", nil, 0, ErrLetrasDesconocidas
	}
	return contenido, glifos, ancho, err
}

// escribirSilabas escribe un texto de sílabas con las que la página ya dibuja, y
// sin `Tc`, que separaría sus signos. No escribe nada ni falla si el texto no
// es de sílabas (o lleva árabe, que se modela aparte), ni si solo falta una
// letra de un texto que se pinta letra a letra: el camino de siempre aún puede
// ampliar la fuente (sustitucionDeTexto).
func (c *contextoFuente) escribirSilabas(b *strings.Builder, logico string, f FragmentoEditable, st estadoG, fuente *fuentePDF) (bool, error) {
	if !necesitaSilabas(logico) || necesitaModelado(logico) {
		return false, nil
	}
	contenido, glifos, anchoNuevo, err := c.codificarSilabas(logico, fuente, st.tamano)
	switch {
	case err == nil:
		escribirUnida(b, f, contenido, true, glifos, anchoNuevo, st, false)
		return true, nil
	case !silabasSinRiesgo(logico) || errors.Is(err, ErrLetrasDesconocidas):
		return false, err
	}
	return false, nil
}
