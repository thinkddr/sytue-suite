// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Un RTF (Rich Text Format 1.9.1) sale del DOCX que ya sabemos escribir: cada cosa de
// WordprocessingML tiene la suya, y así las secciones, las listas y las tablas se deciden una sola
// vez. Solo se traduce lo que [escribirDOCX] escribe.

// etiqueta es un elemento de XML. Su nombre lleva el prefijo: «w:p».
type etiqueta struct {
	nombre string
	attrs  map[string]string
	hijos  []*etiqueta
	texto  string
}

func leerNodos(datos []byte) (*etiqueta, error) {
	raiz := &etiqueta{}
	pila := []*etiqueta{raiz}
	d := xml.NewDecoder(bytes.NewReader(datos))
	for {
		x, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			return raiz, nil
		}
		if err != nil {
			return nil, err
		}
		arriba := pila[len(pila)-1]
		switch x := x.(type) {
		case xml.StartElement:
			n := &etiqueta{nombre: conPrefijo(x.Name), attrs: make(map[string]string, len(x.Attr))}
			for _, a := range x.Attr {
				n.attrs[conPrefijo(a.Name)] = a.Value
			}
			arriba.hijos = append(arriba.hijos, n)
			pila = append(pila, n)
		case xml.EndElement:
			pila = pila[:len(pila)-1]
		case xml.CharData:
			arriba.texto += string(x)
		}
	}
}

func conPrefijo(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}

// hijo es el primero que se encuentra bajando por esos nombres; vacío, no nulo, si no está.
func (n *etiqueta) hijo(nombres ...string) *etiqueta {
	for _, nombre := range nombres {
		var suyo *etiqueta
		for _, h := range n.hijos {
			if h.nombre == nombre {
				suyo = h
				break
			}
		}
		if suyo == nil {
			return &etiqueta{}
		}
		n = suyo
	}
	return n
}

// dentro es el primero con ese nombre, a la profundidad que sea.
func (n *etiqueta) dentro(nombre string) *etiqueta {
	for _, h := range n.hijos {
		if h.nombre == nombre {
			return h
		}
		if x := h.dentro(nombre); x != nil {
			return x
		}
	}
	return nil
}

func (n *etiqueta) val() string { return n.attrs["w:val"] }

// num es un atributo que es un número.
func (n *etiqueta) num(attr string) int {
	v, _ := strconv.Atoi(n.attrs[attr])
	return v
}

// veinte es uno en EMU, en veinteavos de punto.
func (n *etiqueta) veinte(attr string) int {
	return int(math.Round(float64(n.num(attr)) * veintePtos / emuPorPunto))
}

type escritorRTF struct {
	b       *strings.Builder
	d       Documento
	partes  map[string][]byte
	rels    map[string]string // las de la parte que se traduce
	fuentes []string
	colores []string
	cual    map[string]int // el número de cada fuente y cada color
	estilos map[string]*etiqueta
	listas  map[string]*listaRTF // por su w:numId
	pares   bool
	dibujos int
	hoja    bool // cada cosa en su sitio; si no, solo van en el suyo los dibujos de las cabeceras y los pies
}

func escribirRTF(d Documento, op Opciones) ([]byte, error) {
	docx, err := escribirDOCX(d, op)
	if err != nil {
		return nil, err
	}
	e := &escritorRTF{b: &strings.Builder{}, d: d, partes: map[string][]byte{}, cual: map[string]int{}, estilos: map[string]*etiqueta{}, listas: map[string]*listaRTF{}, hoja: op.ComoLaHoja}
	if err := e.abrir(docx); err != nil {
		return nil, err
	}
	estilos, err := leerNodos(e.partes["word/styles.xml"])
	if err != nil {
		return nil, err
	}
	for _, x := range estilos.hijo("w:styles").hijos {
		if x.nombre == "w:style" {
			e.estilos[x.attrs["w:styleId"]] = x
		}
	}
	e.estilos[""] = estilos.hijo("w:styles", "w:docDefaults", "w:rPrDefault")
	numeros, err := leerNodos(e.partes["word/numbering.xml"])
	if err != nil {
		return nil, err
	}
	tablaDeListas := e.leerListas(numeros.hijo("w:numbering"))
	e.pares = bytes.Contains(e.partes["word/settings.xml"], []byte("<w:evenAndOddHeaders/>"))
	if err := e.documento(); err != nil {
		return nil, err
	}
	cuerpo := e.b.String()
	e.b = &strings.Builder{}
	e.principio(tablaDeListas)
	out := make([]byte, 0, e.b.Len()+len(cuerpo)+2)
	out = append(out, e.b.String()...)
	out = append(out, cuerpo...)
	return append(out, "}\n"...), nil
}

// abrir lee las partes del DOCX.
func (e *escritorRTF) abrir(docx []byte) error {
	z, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		return err
	}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			return err
		}
		datos, err := io.ReadAll(r)
		if err := cmp.Or(err, r.Close()); err != nil {
			return err
		}
		e.partes[f.Name] = datos
	}
	return nil
}

// parte lee una, y deja a mano sus relaciones.
func (e *escritorRTF) parte(nombre string) (*etiqueta, error) {
	rels, err := leerNodos(e.partes["word/_rels/"+nombre+".rels"])
	if err != nil {
		return nil, err
	}
	e.rels = map[string]string{}
	for _, r := range rels.hijo("Relationships").hijos {
		e.rels[r.attrs["Id"]] = r.attrs["Target"]
	}
	return leerNodos(e.partes["word/"+nombre])
}

// --- El principio -------------------------------------------------------------------

// principio escribe lo que va delante del texto, que ya se sabe qué fuentes y colores usa.
func (e *escritorRTF) principio(listas string) {
	b := e.b
	b.WriteString(`{\rtf1\ansi\ansicpg1252\uc1\deff0`)
	if n := idiomasRTF[strings.ToLower(strings.SplitN(e.d.Idioma, "-", 2)[0])]; n > 0 {
		fmt.Fprintf(b, `\deflang%d`, n)
	}
	b.WriteString("\n{\\fonttbl")
	familias, _ := leerNodos(e.partes["word/fontTable.xml"])
	for i, f := range e.fuentes {
		clase, otra := "nil", ""
		for _, x := range familias.hijo("w:fonts").hijos {
			if x.attrs["w:name"] == f {
				clase = cual(x.hijo("w:family").val(), clase)
				if a := x.hijo("w:altName").val(); a != "" {
					otra = `{\*\falt ` + deRTF(a) + `}`
				}
			}
		}
		fmt.Fprintf(b, `{\f%d\f%s\fcharset0 %s%s;}`, i, clase, deRTF(f), otra)
	}
	b.WriteString("}\n{\\colortbl;")
	for _, c := range e.colores {
		n, _ := strconv.ParseUint(c, 16, 32)
		fmt.Fprintf(b, `\red%d\green%d\blue%d;`, n>>16&0xFF, n>>8&0xFF, n&0xFF)
	}
	b.WriteString("}\n{\\stylesheet")
	for i, id := range estilosRTF {
		nivel := ""
		if i >= 1 && i <= 6 {
			nivel = `\outlinelevel` + strconv.Itoa(i-1)
		}
		// Sin decirlo, LibreOffice les pone a los títulos aire de más.
		fmt.Fprintf(b, `{\s%d%s\sb0\sa0 %s;}`, i, nivel, e.estilos[id].hijo("w:name").val())
	}
	b.WriteString("}\n" + listas + `{\info{\title ` + deRTF(e.d.Titulo) + `}{\author ` + deRTF(e.d.Autor) + "}}\n")
	b.WriteString(`\viewkind1\deftab720\widowctrl`)
	if e.pares {
		b.WriteString(`\facingp`)
	}
}

// estilosRTF son los del DOCX; su número es su sitio, y el de un título, su nivel.
var estilosRTF = []string{"Normal", "Heading1", "Heading2", "Heading3", "Heading4", "Heading5", "Heading6", "ListParagraph", "TOC1", "Header", "Footer"}

// idiomasRTF es el código de cada idioma en Windows: es para el corrector.
var idiomasRTF = map[string]int{
	"ar": 1025, "bg": 1026, "ca": 1027, "zh": 2052, "cs": 1029, "da": 1030, "de": 1031, "el": 1032, "en": 1033, "es": 3082, "fi": 1035, "fr": 1036,
	"he": 1037, "hu": 1038, "is": 1039, "it": 1040, "ja": 1041, "ko": 1042, "nl": 1043, "nb": 1044, "no": 1044, "pl": 1045, "pt": 2070, "ro": 1048, "ru": 1049,
	"hr": 1050, "sk": 1051, "sv": 1053, "tr": 1055, "uk": 1058, "sl": 1060, "et": 1061, "lv": 1062, "lt": 1063, "eu": 1069, "mt": 1082, "ga": 2108, "gl": 1110,
}

func (e *escritorRTF) fuente(nombre string) int {
	n, ya := e.cual["f"+nombre]
	if !ya {
		n = len(e.fuentes)
		e.cual["f"+nombre] = n
		e.fuentes = append(e.fuentes, nombre)
	}
	return n
}

// color es su número en la tabla, desde uno: el cero es el de siempre.
func (e *escritorRTF) color(c string) int {
	if c == "auto" {
		return 0
	}
	n, ya := e.cual["c"+c]
	if !ya {
		e.colores = append(e.colores, c)
		n = len(e.colores)
		e.cual["c"+c] = n
	}
	return n
}

// deRTF deja un texto listo para ir en RTF.
func deRTF(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\\' || r == '{' || r == '}':
			b.WriteString(`\` + string(r))
		case r == '\u00A0':
			b.WriteString(`\~`)
		case r == '\u2011':
			b.WriteString(`\_`)
		case r < ' ':
		case r < 0x7F:
			b.WriteRune(r)
		default:
			for _, u := range utf16.Encode([]rune{r}) {
				b.WriteString(`\u` + strconv.Itoa(int(int16(u))) + `?`) //nolint:gosec // va con signo, como lo pide el formato
			}
		}
	}
	return b.String()
}

// --- Las listas ---------------------------------------------------------------------

// listaRTF es una de Word con el nivel que usa.
type listaRTF struct {
	n, nivel       int
	formato, texto string
	toca           int
}

var formatosRTF = map[string]int{"decimal": 0, "upperRoman": 1, "lowerRoman": 2, "upperLetter": 3, "lowerLetter": 4, "bullet": 23}

// leerListas da la tabla de las que hay.
func (e *escritorRTF) leerListas(numeros *etiqueta) string {
	formas := map[string]*etiqueta{}
	var tabla, usos strings.Builder
	for _, x := range numeros.hijos {
		if x.nombre == "w:abstractNum" {
			formas[x.attrs["w:abstractNumId"]] = x.hijo("w:lvl")
			continue
		}
		lvl := formas[x.hijo("w:abstractNumId").val()]
		l := &listaRTF{n: len(e.listas) + 1, nivel: lvl.num("w:ilvl"), formato: lvl.hijo("w:numFmt").val(), texto: lvl.hijo("w:lvlText").val(), toca: 1}
		if s := x.hijo("w:lvlOverride", "w:startOverride"); s.val() != "" {
			l.toca = s.num("w:val")
		}
		e.listas[x.attrs["w:numId"]] = l
		fmt.Fprintf(&tabla, `{\list\listtemplateid%d\listhybrid`, l.n)
		for i := range maxNiveles {
			if i == l.nivel {
				tabla.WriteString(l.enTabla(lvl.hijo("w:pPr", "w:ind")))
			} else {
				tabla.WriteString(`{\listlevel\levelnfc255\leveljc0\levelfollow0\levelstartat1{\leveltext\'00;}{\levelnumbers;}}`)
			}
		}
		fmt.Fprintf(&tabla, `{\listname ;}\listid%d}`, l.n)
		fmt.Fprintf(&usos, `{\listoverride\listid%d\listoverridecount0\ls%d}`, l.n, l.n)
	}
	if len(e.listas) == 0 {
		return ""
	}
	return `{\*\listtable` + tabla.String() + "}\n" + `{\*\listoverridetable` + usos.String() + "}\n"
}

func (l *listaRTF) enTabla(ind *etiqueta) string {
	antes, detras, conNumero := strings.Cut(l.texto, "%"+strconv.Itoa(l.nivel+1))
	texto, sitio, largo := deRTF(antes), "", len(utf16.Encode([]rune(antes+detras)))
	if conNumero {
		texto += fmt.Sprintf(`\'%02x`, l.nivel) + deRTF(detras)
		sitio = fmt.Sprintf(`\'%02x`, len(utf16.Encode([]rune(antes)))+1)
		largo++
	}
	return fmt.Sprintf(`{\listlevel\levelnfc%d\leveljc0\levelfollow0\levelstartat%d{\leveltext\'%02x%s;}{\levelnumbers%s;}\fi-%s\li%s}`,
		formatosRTF[l.formato], l.toca, largo, texto, sitio, ind.attrs["w:hanging"], ind.attrs["w:left"])
}

// siguiente es el signo que toca, para quien no sabe de listas.
func (l *listaRTF) siguiente() string {
	numero := strconv.Itoa(l.toca)
	switch {
	case strings.HasSuffix(l.formato, "Roman"):
		numero = enRomanos(l.toca)
	case strings.HasSuffix(l.formato, "Letter"):
		numero = string(rune('a' + (l.toca-1)%26))
	}
	if strings.HasPrefix(l.formato, "upper") {
		numero = strings.ToUpper(numero)
	}
	l.toca++
	return strings.Replace(l.texto, "%"+strconv.Itoa(l.nivel+1), numero, 1)
}

// --- Las secciones ------------------------------------------------------------------

func (e *escritorRTF) documento() error {
	raiz, err := e.parte("document.xml")
	if err != nil {
		return err
	}
	rels := e.rels
	bloques := raiz.hijo("w:document", "w:body").hijos
	for desde := 0; desde < len(bloques); {
		// La sección va delante de lo suyo; en el DOCX, detrás.
		hasta, sect := desde, &etiqueta{}
		for ; hasta < len(bloques); hasta++ {
			x := bloques[hasta]
			if x.nombre == "w:sectPr" {
				sect = x
				break
			}
			if s := x.hijo("w:pPr", "w:sectPr"); s.nombre != "" {
				sect = s
				break
			}
		}
		if err := e.seccion(sect, desde == 0); err != nil {
			return err
		}
		e.rels = rels
		if desde > 0 && bloques[desde].hijo("w:tblPr", "w:tblpPr").nombre != "" {
			// Lo mismo que abajo: tampoco una tabla con su sitio empieza página en LibreOffice.
			e.b.WriteString("\n" + `\pard\plain\s0\fs2\sl-20\slmult0\pagebb\par`)
		}
		ultima := hasta >= len(bloques) || bloques[hasta].nombre == "w:sectPr"
		fin := `\par`
		if !ultima {
			fin = `\sect`
			// Un párrafo que solo lleva dibujos no le basta a LibreOffice para que la sección tenga su página:
			// amontonaría las hojas en una.
			if bloques[hasta].dentro("wp:anchor") != nil {
				fin = `\par\sect`
			}
			hasta++
		}
		e.bloques(bloques[desde:hasta], 0, fin)
		desde = hasta
		if ultima {
			desde = len(bloques)
		}
	}
	return nil
}

// seccion escribe cómo es la hoja, y su cabecera y su pie.
func (e *escritorRTF) seccion(s *etiqueta, primera bool) error {
	b := e.b
	hoja, m := s.hijo("w:pgSz"), s.hijo("w:pgMar")
	if primera {
		fmt.Fprintf(b, `\paperw%s\paperh%s\margl%s\margr%s\margt%s\margb%s`, hoja.attrs["w:w"], hoja.attrs["w:h"], m.attrs["w:left"], m.attrs["w:right"], m.attrs["w:top"], m.attrs["w:bottom"])
		if hoja.attrs["w:orient"] != "" {
			b.WriteString(`\landscape`)
		}
	}
	b.WriteString("\n\\sectd")
	if s.hijo("w:type").val() == "continuous" {
		b.WriteString(`\sbknone`)
	} else {
		b.WriteString(`\sbkpage`)
	}
	fmt.Fprintf(b, `\pgwsxn%s\pghsxn%s\marglsxn%s\margrsxn%s\margtsxn%s\margbsxn%s\headery%s\footery%s`, hoja.attrs["w:w"], hoja.attrs["w:h"],
		m.attrs["w:left"], m.attrs["w:right"], m.attrs["w:top"], m.attrs["w:bottom"], m.attrs["w:header"], m.attrs["w:footer"])
	if hoja.attrs["w:orient"] != "" {
		b.WriteString(`\lndscpsxn`)
	}
	if n := s.hijo("w:pgNumType").attrs["w:start"]; n != "" {
		b.WriteString(`\pgnstarts` + n + `\pgnrestart`)
	}
	if cols := s.hijo("w:cols"); cols.nombre != "" {
		b.WriteString(`\cols` + cols.attrs["w:num"])
		for i, c := range cols.hijos {
			fmt.Fprintf(b, `\colno%d\colw%s`, i+1, c.attrs["w:w"])
			if x := c.attrs["w:space"]; x != "" {
				b.WriteString(`\colsr` + x)
			}
		}
	}
	if s.hijo("w:titlePg").nombre != "" {
		b.WriteString(`\titlepg`)
	}
	if s.hijo("w:bidi").nombre != "" {
		b.WriteString(`\rtlsect`)
	}
	rels := e.rels
	for _, x := range s.hijos {
		que, es := strings.CutSuffix(strings.TrimPrefix(x.nombre, "w:"), "Reference")
		if !es {
			continue
		}
		raiz, err := e.parte(rels[x.attrs["r:id"]])
		if err != nil {
			return err
		}
		lado := map[string]string{"first": "f", "even": "l"}[x.attrs["w:type"]]
		if lado == "" && e.pares {
			lado = "r"
		}
		b.WriteString("\n{\\" + que + lado + " ")
		e.bloques(raiz.hijos[0].hijos, 0, `\par`)
		b.WriteString("}")
	}
	return nil
}
