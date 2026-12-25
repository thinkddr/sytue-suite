// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Los estilos de un XLSX: cada combinación de letra, fondo, borde, formato y alineación, una vez.

// lista son elementos numerados sin repetir.
type lista struct {
	de  map[string]int
	xml []string
}

func (l *lista) numero(xml string) int {
	n, ya := l.de[xml]
	if !ya {
		if l.de == nil {
			l.de = map[string]int{}
		}
		n = len(l.xml)
		l.de[xml], l.xml = n, append(l.xml, xml)
	}
	return n
}

func (l *lista) parte(nombre string) string {
	return `<` + nombre + ` count="` + strconv.Itoa(len(l.xml)) + `">` + strings.Join(l.xml, "") + `</` + nombre + `>`
}

type estilos struct{ formatos, letras, fondos, bordes, celdas lista }

// primerFormato es el número del primero que no trae Excel.
const primerFormato = 164

const (
	letraCorriente = `<font><sz val="11"/><name val="Calibri"/><family val="2"/></font>`
	sinBordes      = `<border><left/><right/><top/><bottom/><diagonal/></border>`
	celdaCorriente = `<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>`
)

func (e *estilos) iniciar() {
	if len(e.celdas.xml) > 0 {
		return
	}
	e.letras.numero(letraCorriente)
	// Los dos primeros son siempre estos, digan lo que digan.
	e.fondos.numero(`<fill><patternFill patternType="none"/></fill>`)
	e.fondos.numero(`<fill><patternFill patternType="gray125"/></fill>`)
	e.bordes.numero(sinBordes)
	e.celdas.numero(celdaCorriente)
}

func (e *estilos) parte() string {
	e.iniciar()
	formatos := ""
	if len(e.formatos.xml) > 0 {
		formatos = e.formatos.parte("numFmts")
	}
	return `<styleSheet xmlns="` + espacioXLSX + `">` + formatos +
		e.letras.parte("fonts") + e.fondos.parte("fills") + e.bordes.parte("borders") +
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` + e.celdas.parte("cellXfs") +
		`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`
}

func (e *estilos) formato(codigo string) int {
	switch codigo {
	case "":
		return 0
	case formatoTexto:
		return 49
	}
	n, ya := e.formatos.de[codigo]
	if !ya {
		n = len(e.formatos.xml)
		e.formatos.numero(`<numFmt numFmtId="` + strconv.Itoa(primerFormato+n) + `" formatCode="` + escapar(codigo) + `"/>`)
		e.formatos.de[codigo] = n
	}
	return primerFormato + n
}

func (e *estilos) fondo(color string) int {
	if !esColor(color) {
		return 0
	}
	return e.fondos.numero(`<fill><patternFill patternType="solid"><fgColor rgb="FF` + strings.ToUpper(color) + `"/><bgColor indexed="64"/></patternFill></fill>`)
}

// esColor: es «rrggbb».
func esColor(s string) bool {
	return len(s) == 6 && strings.Trim(s, "0123456789abcdefABCDEF") == ""
}

func (e *estilos) borde(b [4]Borde) int {
	lado := func(nombre string, b Borde) string {
		if b.Grosor <= 0 {
			return `<` + nombre + `/>`
		}
		grosor := "thin"
		switch {
		case b.Grosor > 2:
			grosor = "thick"
		case b.Grosor > 1:
			grosor = "medium"
		}
		color := "000000"
		if esColor(b.Color) {
			color = strings.ToUpper(b.Color)
		}
		return `<` + nombre + ` style="` + grosor + `"><color rgb="FF` + color + `"/></` + nombre + `>`
	}
	return e.bordes.numero(`<border>` + lado("left", b[3]) + lado("right", b[1]) + lado("top", b[0]) + lado("bottom", b[2]) + `<diagonal/></border>`)
}

// propiedadesDeLetra es una letra, con el elemento que lleva el nombre de la suya: «name» en un
// estilo y «rFont» dentro de un texto. fondo es el de la celda.
func propiedadesDeLetra(l Letra, elemento, fondo string) string {
	var b strings.Builder
	for _, p := range []struct {
		hay bool
		xml string
	}{{l.Negrita, `<b/>`}, {l.Cursiva, `<i/>`}, {l.Tachada, `<strike/>`}, {l.Subrayada, `<u/>`}, {l.Sube > 0, `<vertAlign val="superscript"/>`}, {l.Sube < 0, `<vertAlign val="subscript"/>`}} {
		if p.hay {
			b.WriteString(p.xml)
		}
	}
	tam := 11.0
	if l.Tam > 0 {
		tam = min(max(math.Round(l.Tam*2)/2, 1), 409)
	}
	b.WriteString(`<sz val="` + numero(tam) + `"/>`)
	// Una hoja de cálculo no resalta parte de una celda: la letra clara de lo resaltado no se vería.
	if esColor(l.Color) && seVe(l.Color, fondo) {
		b.WriteString(`<color rgb="FF` + strings.ToUpper(l.Color) + `"/>`)
	}
	familia := map[Genero]string{ConRemate: "1", Fija: "3"}[l.Genero]
	b.WriteString(`<` + elemento + ` val="` + escapar(recortar(cmp.Or(l.Familia, "Calibri"), 31)) + `"/><family val="` + cmp.Or(familia, "2") + `"/>`)
	return b.String()
}

// celda escribe lo que toca a un sitio de la celda que lo ocupa, si lo ocupa alguna.
func (l *libro) celda(x *celdaDeCalculo, s sitio, rtl bool) string {
	if x == nil {
		return ""
	}
	e := &l.estilos
	e.iniciar()
	abre := `<c r="` + s.String() + `" s="`
	tramos := conLoQueSeVe(x.tramos)
	letra := Letra{}
	if len(tramos) > 0 {
		letra = tramos[0].Letra
	}
	fondo := cmp.Or(x.fondo, letra.Resaltado)
	igual := !slices.ContainsFunc(tramos, func(t Tramo) bool { return t.Letra != letra })
	// Dentro de una combinada solo se ven los bordes de fuera.
	bordes := x.bordes
	for i, dentro := range [4]bool{s.f > x.f, s.c < x.c+x.columnas-1, s.f < x.f+x.filas-1, s.c > x.c} {
		if dentro {
			bordes[i] = Borde{}
		}
	}
	fuente := 0
	if len(tramos) > 0 {
		fuente = e.letras.numero(`<font>` + propiedadesDeLetra(letra, "name", fondo) + `</font>`)
	}
	abre += strconv.Itoa(e.celdas.numero(xf(e.formato(x.dato.formato), fuente, e.fondo(fondo), e.borde(bordes), alineacionXLSX(x, rtl)))) + `"`
	switch {
	case x.sitio != s || len(tramos) == 0:
		return abre + `/>`
	case x.dato.valor != "":
		return abre + `><v>` + x.dato.valor + `</v></c>`
	case igual:
		return abre + ` t="inlineStr"><is>` + textoDeCalculo(textoDe(tramos)) + `</is></c>`
	}
	var b strings.Builder
	b.WriteString(abre + ` t="inlineStr"><is>`)
	for _, t := range tramos {
		b.WriteString(`<r><rPr>` + propiedadesDeLetra(t.Letra, "rFont", fondo) + `</rPr>` + textoDeCalculo(t.Texto) + `</r>`)
	}
	return b.String() + `</is></c>`
}

func xf(formato, letra, fondo, borde int, alineacion string) string {
	s := `<xf numFmtId="` + strconv.Itoa(formato) + `" fontId="` + strconv.Itoa(letra) + `" fillId="` + strconv.Itoa(fondo) + `" borderId="` + strconv.Itoa(borde) + `" xfId="0"`
	for _, a := range []struct {
		hay    bool
		nombre string
	}{{formato > 0, "NumberFormat"}, {letra > 0, "Font"}, {fondo > 0, "Fill"}, {borde > 0, "Border"}, {alineacion != "", "Alignment"}} {
		if a.hay {
			s += ` apply` + a.nombre + `="1"`
		}
	}
	if alineacion == "" {
		return s + `/>`
	}
	return s + `>` + alineacion + `</xf>`
}

func alineacionXLSX(x *celdaDeCalculo, rtl bool) string {
	s := ""
	switch {
	case x.alinear == Centro:
		s = ` horizontal="center"`
	case x.alinear == Derecha:
		s = ` horizontal="right"`
	case x.alinear == Justificado && x.ajusta:
		s = ` horizontal="justify"`
	case x.dato.valor != "" && !rtl:
		s = ` horizontal="left"` // sin decir nada, los números van a la derecha
	}
	s += ` vertical="` + map[Alineacion]string{Izquierda: "top", Centro: "center", Derecha: "bottom"}[x.vertical] + `"`
	// Excel cuenta los grados al revés que las agujas del reloj; los demás van a partir de 90.
	switch g := math.Round(math.Remainder(x.giro, 360)); {
	case g < 0 && g >= -90:
		s += ` textRotation="` + numero(-g) + `"`
	case g > 0 && g <= 90:
		s += ` textRotation="` + numero(90+g) + `"`
	}
	if x.ajusta {
		s += ` wrapText="1"`
	}
	if rtl {
		s += ` readingOrder="2"`
	}
	return `<alignment` + s + `/>`
}

// conLoQueSeVe junta los tramos de la misma letra y quita los blancos de los lados, menos una sangría. Un espacio no se
// distingue por su letra. Pasado el tope de Excel, lo que sobra no cabe en la celda.
func conLoQueSeVe(ts []Tramo) []Tramo {
	out := make([]Tramo, 0, len(ts))
	quedan := maxTextoDeCelda
	for _, t := range ts {
		s := recortar(strings.ReplaceAll(t.Texto, "\t", "  "), quedan)
		quedan -= len(utf16.Encode([]rune(s)))
		k := len(out) - 1
		switch blanco := strings.TrimSpace(s) == ""; {
		case s == "" || blanco && k < 0:
			continue
		case k >= 0 && (blanco || t.Letra == out[k].Letra):
			out[k].Texto += s
			continue
		}
		if k < 0 {
			s = strings.TrimLeft(s, "\n")
		}
		out = append(out, Tramo{Texto: s, Letra: t.Letra})
	}
	if k := len(out) - 1; k >= 0 {
		out[k].Texto = strings.TrimRight(out[k].Texto, " \n")
	}
	return out
}
