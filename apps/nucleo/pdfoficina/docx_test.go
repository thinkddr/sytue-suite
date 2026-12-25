// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

// nodo es un elemento de un XML.
type nodo struct {
	nombre string
	attrs  []xml.Attr
	hijos  []*nodo
	texto  string
}

func enNodos(t *testing.T, x string) *nodo {
	t.Helper()
	pila := []*nodo{{}}
	for dec := xml.NewDecoder(strings.NewReader(x)); ; {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return pila[0].hijos[0]
		}
		if err != nil {
			t.Fatalf("%v en\n%s", err, x)
		}
		padre := pila[len(pila)-1]
		switch e := tok.(type) {
		case xml.StartElement:
			n := &nodo{nombre: e.Name.Local, attrs: e.Attr}
			padre.hijos = append(padre.hijos, n)
			pila = append(pila, n)
		case xml.EndElement:
			pila = pila[:len(pila)-1]
		case xml.CharData:
			padre.texto += string(e)
		}
	}
}

// sobran son los envoltorios que no dicen nada: de ellos se escribe lo de dentro.
var sobran = []string{"AlternateContent", "Choice", "graphic", "graphicData", "wsp", "spPr", "txbx", "txbxContent", "pPr", "rPr", "tcPr", "trPr", "tblPr", "anchor", "inline", "drawing", "pic", "blipFill"}

// callan son los que van siempre igual.
var callan = []string{"simplePos", "effectExtent", "wrapNone", "docPr", "cNvGraphicFramePr", "cNvSpPr", "nvPicPr", "prstGeom", "tblLayout", "bCs", "iCs", "szCs", "stretch", "gutter"}

// enCorto escribe un XML de Word en una línea: «jc=center», «ind(left=100)».
func (n *nodo) enCorto() string {
	if slices.Contains(callan, n.nombre) {
		return ""
	}
	if n.nombre == "t" {
		return "«" + n.texto + "»"
	}
	if n.nombre == "xfrm" { // dónde está ya lo dice el ancla
		n.hijos = nil
	}
	var dentro []string
	val := ""
	for _, a := range n.attrs {
		switch {
		case a.Name.Local == "val":
			val = "=" + a.Value
		case a.Name.Space == "xmlns", a.Name.Local == "space" && (a.Value == "preserve" || a.Value == "0"), a.Name.Local == "color" && a.Value == "auto", slices.Contains([]string{"distT", "distB", "distL", "distR", "simplePos", "relativeHeight", "locked", "layoutInCell", "allowOverlap", "Requires", "uri", "gutter"}, a.Name.Local):
		default:
			dentro = append(dentro, a.Name.Local+"="+a.Value)
		}
	}
	for _, h := range n.hijos {
		if s := h.enCorto(); s != "" {
			dentro = append(dentro, s)
		}
	}
	if s := strings.TrimSpace(n.texto); s != "" {
		dentro = append(dentro, s)
	}
	todo := strings.Join(dentro, " ")
	if slices.Contains(sobran, n.nombre) {
		return todo
	}
	if todo != "" {
		todo = "(" + todo + ")"
	}
	return n.nombre + val + todo
}

// enWord escribe el documento y da sus partes. Las que son XML están bien formadas, y las relaciones
// llevan a algo.
func enWord(t *testing.T, d Documento, op Opciones) map[string]string {
	t.Helper()
	op.Formato = DOCX
	b, err := Escribir(d, op)
	if err != nil {
		t.Fatal(err)
	}
	return partesDe(t, b)
}

// cuerpoDe es una línea por cada párrafo, tabla o sección.
func cuerpoDe(t *testing.T, parte string) string {
	t.Helper()
	raiz := enNodos(t, parte)
	if raiz.nombre == "document" {
		raiz = raiz.hijos[0]
	}
	out := make([]string, len(raiz.hijos))
	for i, h := range raiz.hijos {
		out[i] = h.enCorto()
	}
	return strings.Join(out, "\n")
}

type casoDeWord struct {
	nombre string
	doc    Documento
	op     Opciones
	parte  string // si no, el documento
	quiero string
}

func pasarCasosDeWord(t *testing.T, casos []casoDeWord) {
	t.Helper()
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			hay := cuerpoDe(t, enWord(t, c.doc, c.op)["word/"+cual(c.parte, "document.xml")])
			if hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
			comoElDeWord(t, c.doc, c.op)
		})
	}
}

// parrafo es uno de varios renglones, de 50 a 550 y con la base del primero en y.
func parrafoDe(y float64, renglones int, texto string) Pieza {
	p := renglon(50, 550, y, texto)
	p.Renglones, p.Interlineado, p.Columna = renglones, 12, [2]float64{50, 550}
	p.Caja[3] += 12 * float64(renglones-1)
	return p
}

// linea es un renglón en esa misma columna.
func linea(x0, x1, y float64, texto string) Pieza {
	p := renglon(x0, x1, y, texto)
	p.Columna = [2]float64{50, 550}
	return p
}

func cambiada(p Pieza, f func(p *Pieza)) Pieza {
	p.Tramos = slices.Clone(p.Tramos)
	f(&p)
	return p
}

const prosaDeWord = "Esto llena la hoja."

// llena es una hoja con un párrafo arriba y otro abajo, y lo que se le dé en medio.
func llena(n int, ps ...Pieza) Hoja {
	return Hoja{Numero: n, Ancho: 600, Alto: 800, Piezas: slices.Concat([]Pieza{parrafoDe(60, 2, prosaDeWord)}, ps, []Pieza{parrafoDe(738, 2, prosaDeWord)})}
}

func TestWordLosParrafos(t *testing.T) {
	uno := func(f func(p *Pieza)) Documento { return hojaDe(cambiada(parrafoDe(60, 3, "Hola"), f)) }
	pasarCasosDeWord(t, []casoDeWord{
		{nombre: "seguido", doc: uno(func(*Pieza) {}), quiero: `p(spacing(line=240 lineRule=atLeast) r(«Hola»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "centrado", doc: uno(func(p *Pieza) { p.Alinear, p.Caja[0], p.Caja[2] = Centro, 200, 400 }), quiero: `p(spacing(line=240 lineRule=atLeast) jc=center r(«Hola»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "a la derecha, con sangria", doc: uno(func(p *Pieza) { p.Alinear, p.Caja[2] = Derecha, 530 }), quiero: `p(spacing(line=240 lineRule=atLeast) ind(left=0 right=400 firstLine=0) jc=right r(«Hola»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "justificado con la primera hacia dentro", doc: uno(func(p *Pieza) { p.Alinear, p.Primera = Justificado, 20 }), quiero: `p(spacing(line=240 lineRule=atLeast) ind(left=0 right=0 firstLine=400) jc=both r(«Hola»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "con la primera hacia fuera", doc: uno(func(p *Pieza) { p.Primera, p.Caja[0] = -15, 50 }), quiero: `p(spacing(line=240 lineRule=atLeast) ind(left=300 right=0 hanging=300) r(«Hola»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "de derecha a izquierda", doc: uno(func(p *Pieza) { p.Tramos[0].Texto, p.Alinear = "שלום עולם", Derecha }), quiero: `p(bidi spacing(line=240 lineRule=atLeast) r(rtl «שלום עולם»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "sobre un color", doc: uno(func(p *Pieza) { p.Relleno = "ffff00" }), quiero: `p(shd=clear(fill=ffff00) spacing(line=240 lineRule=atLeast) r(«Hola»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "claro sobre nada", doc: uno(func(p *Pieza) { p.Tramos[0].Letra.Color = "ffffff" }), quiero: `p(spacing(line=240 lineRule=atLeast) r(«Hola»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "titulos y lo que sigue", doc: hojaDe(cambiada(linea(50, 200, 60, "Uno"), func(p *Pieza) { p.Clase, p.Nivel, p.Tramos[0].Letra.Tam = Titulo, 1, 20 }), parrafoDe(100, 2, "Sigue."),
			cambiada(linea(50, 200, 160, "Dos"), func(p *Pieza) { p.Clase, p.Nivel = Titulo, 2 }), parrafoDe(180, 2, "Y acaba.")), quiero: `p(pStyle=Heading1 r(«Uno»))
p(spacing(before=560 line=240 lineRule=atLeast) r(«Sigue.»))
p(pStyle=Heading2 spacing(before=726) r(«Dos»))
p(spacing(before=160 line=240 lineRule=atLeast) r(«Y acaba.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "el nombre y su valor en un renglon", doc: hojaDe(linea(50, 90, 60, "Nombre"), linea(200, 260, 60, "Ana"), linea(500, 550, 60, "12"), parrafoDe(100, 3, "Fin.")), quiero: `p(tabs(tab=left(pos=3000) tab=right(pos=10000)) r(«Nombre» tab) r(«Ana» tab) r(«12»))
p(spacing(before=560 line=240 lineRule=atLeast) r(«Fin.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "lo del borde, en dos trozos", doc: hojaDe(linea(50, 90, 60, "Nombre"), linea(480, 512, 60, "Ana"), linea(515, 550, 60, "Sanz"), parrafoDe(100, 3, "Fin.")), quiero: `p(tabs(tab=right(pos=10000)) r(«Nombre» tab) r(«Ana ») r(«Sanz»))
p(spacing(before=560 line=240 lineRule=atLeast) r(«Fin.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
	})
}

func TestWordLaLetra(t *testing.T) {
	doc := func(ts ...Tramo) Documento {
		return hojaDe(cambiada(parrafoDe(60, 3, ""), func(p *Pieza) { p.Tramos = ts }))
	}
	de := func(texto string, f func(l *Letra)) Tramo {
		t := Tramo{Texto: texto, Letra: Letra{Familia: "Arial", Genero: SinRemate, Tam: 10}}
		f(&t.Letra)
		return t
	}
	liso := de("Lo que mas sale en este documento ", func(*Letra) {})
	pasarCasosDeWord(t, []casoDeWord{
		{nombre: "cada cosa", doc: doc(liso, de("n", func(l *Letra) { l.Negrita = true }), de("c", func(l *Letra) { l.Cursiva = true }), de("s", func(l *Letra) { l.Subrayada = true }),
			de("t", func(l *Letra) { l.Tachada = true }), de("2", func(l *Letra) { l.Sube = 1 }), de("3", func(l *Letra) { l.Sube = -1 }), de("r", func(l *Letra) { l.Resaltado = "ffff00" }),
			de("k", func(l *Letra) { l.Color, l.Tam = "ff0000", 12.4 }), de("m", func(l *Letra) { l.Familia, l.Genero = "Courier New", Fija })), quiero: `p(spacing(line=240 lineRule=atLeast) r(«Lo que mas sale en este documento ») r(b «n») r(i «c») r(u=single «s») r(strike «t») r(vertAlign=superscript «2») r(vertAlign=subscript «3») r(shd=clear(fill=ffff00) «r») r(color=ff0000 sz=25 «k») r(rFonts(ascii=Courier New hAnsi=Courier New eastAsia=Courier New cs=Courier New) «m»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "saltos, tabuladores y guiones", doc: doc(de("uno\ndos\ttres\u00ADcuatro <&>", func(*Letra) {})), quiero: `p(spacing(line=240 lineRule=atLeast) r(«uno» br «dos» tab «tres» softHyphen «cuatro <&>»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "enlaces", doc: doc(liso, Tramo{Texto: "web", Letra: liso.Letra, URL: "https://sytue.eu/a?b=1&c=2"}, Tramo{Texto: "malo", Letra: liso.Letra, URL: "javascript:alert(1)"}, Tramo{Texto: "aqui", Letra: liso.Letra, Pagina: 1}), quiero: `p(spacing(line=240 lineRule=atLeast) bookmarkStart(id=1 name=pagina1) bookmarkEnd(id=1) r(«Lo que mas sale en este documento ») hyperlink(id=rId1 r(«web»)) r(«malo») hyperlink(anchor=pagina1 history=1 r(«aqui»)))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
	})
}

func TestWordLasListas(t *testing.T) {
	elemento := func(y float64, nivel int, signo string) Pieza {
		return cambiada(linea(70+20*float64(nivel), 300, y, "Dice "+signo), func(p *Pieza) { p.Clase, p.Nivel, p.Signo, p.Primera = Elemento, nivel, signo, -14 })
	}
	lista := func(signos ...string) Documento {
		ps := make([]Pieza, len(signos))
		for i, s := range signos {
			nivel := len(s) - len(strings.TrimLeft(s, " "))
			ps[i] = elemento(60+14*float64(i), nivel, s[nivel:])
		}
		return hojaDe(ps...)
	}
	pasarCasosDeWord(t, []casoDeWord{
		{nombre: "numerada", doc: lista("1.", "2.", " a)", " b)", "3.", " a)", "•", "•", "4.", "7.", "8."), quiero: `p(pStyle=ListParagraph numPr(ilvl=0 numId=1) ind(left=680 right=0 hanging=280) r(«Dice 1.»))
p(pStyle=ListParagraph numPr(ilvl=0 numId=1) spacing(before=46) ind(left=680 right=0 hanging=280) r(«Dice 2.»))
p(pStyle=ListParagraph numPr(ilvl=1 numId=2) spacing(before=46) ind(left=1080 right=0 hanging=280) r(«Dice a)»))
p(pStyle=ListParagraph numPr(ilvl=1 numId=2) spacing(before=46) ind(left=1080 right=0 hanging=280) r(«Dice b)»))
p(pStyle=ListParagraph numPr(ilvl=0 numId=1) spacing(before=46) ind(left=680 right=0 hanging=280) r(«Dice 3.»))
p(pStyle=ListParagraph numPr(ilvl=1 numId=3) spacing(before=46) ind(left=1080 right=0 hanging=280) r(«Dice a)»))
p(pStyle=ListParagraph numPr(ilvl=0 numId=4) spacing(before=46) ind(left=680 right=0 hanging=280) r(«Dice •»))
p(pStyle=ListParagraph numPr(ilvl=0 numId=4) spacing(before=46) ind(left=680 right=0 hanging=280) r(«Dice •»))
p(pStyle=ListParagraph numPr(ilvl=0 numId=1) spacing(before=46) ind(left=680 right=0 hanging=280) r(«Dice 4.»))
p(pStyle=ListParagraph numPr(ilvl=0 numId=5) spacing(before=46) ind(left=680 right=0 hanging=280) r(«Dice 7.»))
p(pStyle=ListParagraph numPr(ilvl=0 numId=5) spacing(before=46) ind(left=680 right=0 hanging=280) r(«Dice 8.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1400 bottom=760 left=1400 header=720 footer=720))`},
		{nombre: "sus numeros", doc: lista("1.", "2.", " a)", " b)", "3.", " a)", "•", "•", "4.", "7.", "8."), parte: "numbering.xml", quiero: `abstractNum(abstractNumId=0 multiLevelType=hybridMultilevel lvl(ilvl=0 start=1 numFmt=decimal lvlText=%1. lvlJc=left ind(left=720 hanging=360)))
abstractNum(abstractNumId=1 multiLevelType=hybridMultilevel lvl(ilvl=1 start=1 numFmt=lowerLetter lvlText=%2) lvlJc=left ind(left=1440 hanging=360)))
abstractNum(abstractNumId=2 multiLevelType=hybridMultilevel lvl(ilvl=0 start=1 numFmt=bullet lvlText=• lvlJc=left ind(left=720 hanging=360)))
num(numId=1 abstractNumId=0 lvlOverride(ilvl=0 startOverride=1))
num(numId=2 abstractNumId=1 lvlOverride(ilvl=1 startOverride=1))
num(numId=3 abstractNumId=1 lvlOverride(ilvl=1 startOverride=1))
num(numId=4 abstractNumId=2)
num(numId=5 abstractNumId=0 lvlOverride(ilvl=0 startOverride=7))`},
		{nombre: "romanos y letras", doc: lista("(i)", "(ii)", "(iii)", "h)", "i)", "j)", "IV.", "V."), parte: "numbering.xml", quiero: `abstractNum(abstractNumId=0 multiLevelType=hybridMultilevel lvl(ilvl=0 start=1 numFmt=lowerRoman lvlText=(%1) lvlJc=left ind(left=720 hanging=360)))
abstractNum(abstractNumId=1 multiLevelType=hybridMultilevel lvl(ilvl=0 start=1 numFmt=lowerLetter lvlText=(%1) lvlJc=left ind(left=720 hanging=360)))
abstractNum(abstractNumId=2 multiLevelType=hybridMultilevel lvl(ilvl=0 start=1 numFmt=lowerLetter lvlText=%1) lvlJc=left ind(left=720 hanging=360)))
abstractNum(abstractNumId=3 multiLevelType=hybridMultilevel lvl(ilvl=0 start=1 numFmt=lowerRoman lvlText=%1) lvlJc=left ind(left=720 hanging=360)))
abstractNum(abstractNumId=4 multiLevelType=hybridMultilevel lvl(ilvl=0 start=1 numFmt=upperRoman lvlText=%1. lvlJc=left ind(left=720 hanging=360)))
abstractNum(abstractNumId=5 multiLevelType=hybridMultilevel lvl(ilvl=0 start=1 numFmt=upperLetter lvlText=%1. lvlJc=left ind(left=720 hanging=360)))
num(numId=1 abstractNumId=0 lvlOverride(ilvl=0 startOverride=1))
num(numId=2 abstractNumId=2 lvlOverride(ilvl=0 startOverride=8))
num(numId=3 abstractNumId=4 lvlOverride(ilvl=0 startOverride=4))`},
		{nombre: "los que Word no sabe", doc: lista("1.2.3", "Art."), quiero: `p(pStyle=ListParagraph ind(left=680 right=0 hanging=280) r(«1.2.3» tab) r(«Dice 1.2.3»))
p(pStyle=ListParagraph spacing(before=46) ind(left=680 right=0 hanging=280) r(«Art.» tab) r(«Dice Art.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1400 bottom=760 left=1400 header=720 footer=720))`},
	})
	for _, c := range []struct {
		signo string
		hay   []lecturaDeNumero
	}{
		{"12", []lecturaDeNumero{{"decimal", 12}}},
		{"012", nil},
		{"10000", nil},
		{"0", []lecturaDeNumero{{"decimal", 0}}},
		{"iv", []lecturaDeNumero{{"lowerRoman", 4}}},
		{"iiii", nil},
		{"i", []lecturaDeNumero{{"lowerRoman", 1}, {"lowerLetter", 9}}},
		{"C", []lecturaDeNumero{{"upperLetter", 3}, {"upperRoman", 100}}},
		{"z", []lecturaDeNumero{{"lowerLetter", 26}}},
		{"Xi", nil},
		{"MCMXCIV", []lecturaDeNumero{{"upperRoman", 1994}}},
	} {
		if hay := lecturasDe(c.signo); !slices.Equal(hay, c.hay) {
			t.Errorf("%s es %v, y no %v", c.signo, hay, c.hay)
		}
	}
}

func TestWordLasTablas(t *testing.T) {
	raya := Borde{Grosor: 0.5, Color: "ff0000"}
	tabla := func(x0 float64, filas ...Fila) Pieza {
		return Pieza{Clase: Tabla, Caja: Caja{x0, 100, x0 + 300, 160}, Columna: [2]float64{50, 550}, Anchos: []float64{100, 120, 80}, Filas: filas}
	}
	enCelda := func(x0, x1, y float64, s string) Celda {
		return Celda{Filas: 1, Columnas: 1, Caja: Caja{x0, y, x1, y + 20}, Piezas: []Pieza{cambiada(renglon(x0+5, x0+45, y+14, s), func(p *Pieza) { p.Columna = [2]float64{x0, x1} })}}
	}
	en := func(columna int, c Celda, f func(c *Celda)) Celda {
		c.Columna = columna
		f(&c)
		return c
	}
	igual := func(*Celda) {}
	fila := func(titulo bool, cs ...Celda) Fila { return Fila{Alto: 20, Titulo: titulo, Celdas: cs} }
	corriente := func(y float64, titulo bool, a, b, c string) Fila {
		return fila(titulo, en(0, enCelda(50, 150, y, a), igual), en(1, enCelda(150, 270, y, b), igual), en(2, enCelda(270, 350, y, c), igual))
	}
	prosa := parrafoDe(60, 2, prosaDeWord)
	pasarCasosDeWord(t, []casoDeWord{
		{nombre: "corriente", doc: hojaDe(prosa, tabla(50, corriente(100, true, "Que", "Cuanto", "Cual"), corriente(120, false, "Pan", "2", "A"))), quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=500 line=20 lineRule=exact))
tbl(tblW(w=6000 type=dxa) tblInd(w=0 type=dxa) tblCellMar(left(w=100 type=dxa) right(w=160 type=dxa)) tblGrid(gridCol(w=2000) gridCol(w=2400) gridCol(w=1600)) tr(trHeight=400(hRule=atLeast) tblHeader tc(tcW(w=2000 type=dxa) p(r(«Que»))) tc(tcW(w=2400 type=dxa) p(r(«Cuanto»))) tc(tcW(w=1600 type=dxa) p(r(«Cual»)))) tr(trHeight=400(hRule=atLeast) tc(tcW(w=2000 type=dxa) p(r(«Pan»))) tc(tcW(w=2400 type=dxa) p(r(«2»))) tc(tcW(w=1600 type=dxa) p(r(«A»)))))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "centrada, con bordes y fondo", doc: hojaDe(prosa, tabla(150, fila(false, en(0, enCelda(150, 250, 100, "Que"), func(c *Celda) {
			c.Bordes, c.Fondo, c.Vertical = [4]Borde{raya, {}, {Grosor: 20}, raya}, "eeeeee", Centro
			c.Piezas[0].Relleno = "eeeeee"
		}), en(1, enCelda(250, 370, 100, "Dos"), func(c *Celda) { c.Vertical, c.Piezas[0].Alinear = Derecha, Centro })))), quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=500 line=20 lineRule=exact))
tbl(tblW(w=6000 type=dxa) jc=center tblCellMar(left(w=100 type=dxa) right(w=160 type=dxa)) tblGrid(gridCol(w=2000) gridCol(w=2400) gridCol(w=1600)) tr(trHeight=400(hRule=atLeast) tc(tcW(w=2000 type=dxa) tcBorders(top=single(sz=4 color=ff0000) left=single(sz=4 color=ff0000) bottom=single(sz=96)) shd=clear(fill=eeeeee) vAlign=center p(r(«Que»))) tc(tcW(w=2400 type=dxa) vAlign=bottom p(ind(left=0 right=1340 firstLine=0) jc=center r(«Dos»))) tc(tcW(w=1600 type=dxa) p)))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "combinada", doc: hojaDe(prosa, tabla(50, fila(false, en(0, enCelda(50, 150, 100, "Alta"), func(c *Celda) { c.Filas = 2 }), en(1, enCelda(150, 350, 100, "Ancha"), func(c *Celda) { c.Columnas = 2 })),
			fila(false, en(2, enCelda(270, 350, 120, "Sola"), igual)))), quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=500 line=20 lineRule=exact))
tbl(tblW(w=6000 type=dxa) tblInd(w=0 type=dxa) tblCellMar(left(w=100 type=dxa) right(w=160 type=dxa)) tblGrid(gridCol(w=2000) gridCol(w=2400) gridCol(w=1600)) tr(trHeight=400(hRule=atLeast) tc(tcW(w=2000 type=dxa) vMerge=restart p(r(«Alta»))) tc(tcW(w=4000 type=dxa) gridSpan=2 p(r(«Ancha»)))) tr(trHeight=400(hRule=atLeast) tc(tcW(w=2000 type=dxa) vMerge p) tc(tcW(w=2400 type=dxa) p) tc(tcW(w=1600 type=dxa) p(r(«Sola»)))))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "en dos hojas, con su cabecera repetida", doc: Documento{Hojas: []Hoja{
			llenaHasta(tabla(50, corriente(700, true, "Que", "Cuanto", "Cual"), corriente(720, false, "Pan", "2", "A"))),
			{Numero: 2, Ancho: 600, Alto: 800, Piezas: []Pieza{tabla(50, corriente(50, true, "Que", "Cuanto", "Cual"), corriente(70, false, "Sal", "3", "B"))}},
		}}, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
tbl(tblW(w=6000 type=dxa) tblInd(w=0 type=dxa) tblCellMar(left(w=100 type=dxa) right(w=160 type=dxa)) tblGrid(gridCol(w=2000) gridCol(w=2400) gridCol(w=1600)) tr(trHeight=400(hRule=atLeast) tblHeader tc(tcW(w=2000 type=dxa) p(r(«Que»))) tc(tcW(w=2400 type=dxa) p(r(«Cuanto»))) tc(tcW(w=1600 type=dxa) p(r(«Cual»)))) tr(trHeight=400(hRule=atLeast) tc(tcW(w=2000 type=dxa) p(r(«Pan»))) tc(tcW(w=2400 type=dxa) p(r(«2»))) tc(tcW(w=1600 type=dxa) p(r(«A»)))) tr(trHeight=400(hRule=atLeast) tc(tcW(w=2000 type=dxa) p(r(«Sal»))) tc(tcW(w=2400 type=dxa) p(r(«3»))) tc(tcW(w=1600 type=dxa) p(r(«B»)))))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=920 left=1000 header=720 footer=720))`},
	})
}

// llenaHasta es la primera hoja, con esa pieza la última.
func llenaHasta(p Pieza) Hoja {
	p.Caja[1], p.Caja[3] = 700, 740
	return Hoja{Numero: 1, Ancho: 600, Alto: 800, Piezas: []Pieza{parrafoDe(60, 2, prosaDeWord), p}}
}

func TestWordLasSecciones(t *testing.T) {
	enColumna := func(x0, x1, y float64, renglones int, s string) Pieza {
		return cambiada(parrafoDe(y, renglones, s), func(p *Pieza) { p.Caja[0], p.Caja[2], p.Columna = x0, x1, [2]float64{x0, x1} })
	}
	hoja := func(n int, ps ...Pieza) Hoja { return Hoja{Numero: n, Ancho: 600, Alto: 800, Piezas: ps} }
	pasarCasosDeWord(t, []casoDeWord{
		{nombre: "un indice en su pagina", doc: Documento{Hojas: []Hoja{
			{Numero: 1, Ancho: 600, Alto: 800, Piezas: []Pieza{cambiada(linea(50, 550, 60, "Uno\t3"), func(p *Pieza) { p.Clase = Entrada })}},
			{Numero: 2, Ancho: 600, Alto: 800, Piezas: []Pieza{parrafoDe(60, 1, "Otra.")}},
		}}, quiero: `p(pStyle=TOC1 tabs(tab=right(leader=dot pos=10000)) r(«Uno» tab «3»))
p(spacing(line=20 lineRule=exact) sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720)))
p(spacing(line=240 lineRule=atLeast) r(«Otra.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "seguidas si van llenas", doc: Documento{Hojas: []Hoja{llena(1), llena(2)}}, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=720 footer=720))`},
		{nombre: "aparte si la primera acaba pronto", doc: Documento{Hojas: []Hoja{hoja(1, parrafoDe(60, 3, "Corta.")), llena(2)}}, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Corta.»))
p(spacing(line=20 lineRule=exact) sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=720 footer=720)))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=720 footer=720))`},
		{nombre: "una sola hoja a medias", doc: hojaDe(parrafoDe(60, 3, "Corta.")), quiero: `p(spacing(line=240 lineRule=atLeast) r(«Corta.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "de renglones sueltos, con el margen como al otro lado", doc: hojaDe(linea(50, 200, 60, "Hola."), linea(50, 250, 100, "Adios.")), quiero: `p(r(«Hola.»))
p(spacing(before=566) r(«Adios.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "de renglones sueltos, de derecha a izquierda", doc: Documento{Hojas: []Hoja{{Numero: 1, Ancho: 600, Alto: 800, RTL: true, Piezas: []Pieza{
			cambiada(renglon(400, 550, 60, "שלום"), func(p *Pieza) { p.Alinear, p.Columna = Derecha, [2]float64{400, 550} }),
		}}}}, quiero: `p(bidi r(rtl «שלום»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720) bidi)`},
		{nombre: "un renglon que pasa del parrafo", doc: hojaDe(cambiada(parrafoDe(60, 3, "Estrecho."), func(p *Pieza) { p.Caja[2], p.Columna = 300, [2]float64{50, 300} }), linea(50, 350, 200, "Suelto.")), quiero: `p(spacing(line=240 lineRule=atLeast) ind(left=0 right=5000 firstLine=0) r(«Estrecho.»))
p(spacing(before=2086) r(«Suelto.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "un renglon que pasa del parrafo, de derecha a izquierda", doc: Documento{Hojas: []Hoja{{Numero: 1, Ancho: 600, Alto: 800, RTL: true, Piezas: []Pieza{
			cambiada(parrafoDe(60, 3, "שלום"), func(p *Pieza) { p.Alinear, p.Caja[0], p.Columna = Derecha, 300, [2]float64{300, 550} }),
			cambiada(renglon(250, 550, 200, "שלום"), func(p *Pieza) { p.Alinear, p.Columna = Derecha, [2]float64{250, 550} }),
		}}}}, quiero: `p(bidi spacing(line=240 lineRule=atLeast) ind(left=0 right=5000 firstLine=0) r(rtl «שלום»))
p(bidi spacing(before=2086) r(rtl «שלום»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720) bidi)`},
		{nombre: "apaisada", doc: Documento{Hojas: []Hoja{llena(1), {Numero: 2, Ancho: 800, Alto: 600, Piezas: []Pieza{parrafoDe(60, 3, "Ancha.")}}}}, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=20 lineRule=exact) sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=720 footer=720)))
p(spacing(line=240 lineRule=atLeast) r(«Ancha.»))
sectPr(type=nextPage pgSz(w=16000 h=12000 orient=landscape) pgMar(top=1040 right=5000 bottom=760 left=1000 header=720 footer=720))`},
		{nombre: "a dos columnas bajo un titulo", doc: hojaDe(parrafoDe(60, 2, "A lo ancho."), enColumna(50, 290, 100, 50, "La primera."), enColumna(310, 550, 100, 50, "La segunda.")), quiero: `p(spacing(line=240 lineRule=atLeast) r(«A lo ancho.»))
p(spacing(line=20 lineRule=exact) sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720)))
p(spacing(line=240 lineRule=atLeast) r(«La primera.»))
p(spacing(line=240 lineRule=atLeast) r(«La segunda.»))
sectPr(type=continuous pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=760 left=1000 header=720 footer=720) cols(num=2 equalWidth=0 col(w=4800 space=400) col(w=4800)))`},
		{nombre: "a dos columnas a medias", doc: hojaDe(parrafoDe(60, 2, "A lo ancho."), enColumna(50, 290, 100, 5, "La primera."), enColumna(310, 550, 100, 5, "La segunda."), parrafoDe(738, 2, "Abajo.")), quiero: `p(spacing(line=240 lineRule=atLeast) r(«A lo ancho.»))
p(spacing(line=20 lineRule=exact) sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=720 footer=720)))
p(spacing(line=240 lineRule=atLeast) r(«La primera.»))
p(spacing(line=240 lineRule=atLeast) r(br(type=column)) r(«La segunda.»))
p(spacing(line=20 lineRule=exact) sectPr(type=continuous pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=720 footer=720) cols(num=2 equalWidth=0 col(w=4800 space=400) col(w=4800))))
p(spacing(line=240 lineRule=atLeast) r(«Abajo.»))
sectPr(type=continuous pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=720 footer=720))`},
		{nombre: "sin nada", doc: Documento{Hojas: []Hoja{{Numero: 1, Ancho: 600, Alto: 800}}}, quiero: "sectPr(type=nextPage pgSz(w=11900 h=16840) pgMar(top=1440 right=1440 bottom=1160 left=1440 header=720 footer=720))"},
		{nombre: "un parrafo que sigue en la otra hoja", doc: Documento{Hojas: []Hoja{hoja(1, parrafoDe(60, 57, "Empieza aqui y con-")), hoja(2, parrafoDe(50, 57, "tinua alla."))}}, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Empieza aqui y con») r(«tinua alla.»))
sectPr(type=nextPage pgSz(w=12000 h=16000) pgMar(top=840 right=1000 bottom=1040 left=1000 header=720 footer=720))`},
	})
}

func TestWordCabecerasYPies(t *testing.T) {
	de := func(papel Papel, y float64, s string) Pieza {
		return cambiada(linea(50, 150, y, s), func(p *Pieza) { p.Papel = papel })
	}
	banda := Pieza{Clase: Recuadro, Papel: Pie, Caja: Caja{0, 760, 600, 780}, Relleno: "ff0000"}
	logo := Pieza{Clase: Figura, Papel: Cabecera, Caja: Caja{50, 10, 100, 40}, Imagen: &Imagen{Datos: []byte("\x89PNG\r\n\x1a\n"), Tipo: "png", Ancho: 2, Alto: 2}}
	hojas := func(como ...func(h *Hoja)) Documento {
		var d Documento
		for i, f := range como {
			h := llena(i + 1)
			f(&h)
			d.Hojas = append(d.Hojas, h)
		}
		return d
	}
	dicen := func(arriba, abajo string) func(h *Hoja) {
		return func(h *Hoja) {
			if arriba != "" {
				h.Piezas = append(h.Piezas, de(Cabecera, 30, arriba))
			}
			if abajo != "" {
				h.Piezas = append(h.Piezas, de(Pie, 775, abajo))
			}
		}
	}
	numeradas := hojas(dicen("Informe", "Pagina 5 de 9"), dicen("Informe", "Pagina 6 de 9"), dicen("Informe", "Pagina 7 de 9"))
	deLibro := hojas(dicen("Un libro", "1"), dicen("Capitulo", "2"), dicen("Un libro", "3"), dicen("Capitulo", "4"))
	conInforme := dicen("Informe", "")
	conPortada := hojas(dicen("", ""), conInforme, dicen("Informe", ""))
	conLogo := hojas(func(h *Hoja) {
		dicen("", "Al pie")(h)
		h.Fondo = []Pieza{logo, banda}
		h.Piezas[len(h.Piezas)-1].Relleno = "ff0000"
	})
	otraPortada := hojas(func(h *Hoja) { h.Fondo = []Pieza{logo} }, conInforme, dicen("Informe", ""))
	pasarCasosDeWord(t, []casoDeWord{
		{nombre: "numeradas", doc: numeradas, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
sectPr(headerReference(type=default id=rId1) footerReference(type=default id=rId2) type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=440 footer=460) pgNumType(start=5))`},
		{nombre: "numeradas, la cabecera", doc: numeradas, parte: "header1.xml", quiero: "p(pStyle=Header r(«Informe»))"},
		{nombre: "numeradas, el pie", doc: numeradas, parte: "footer2.xml", quiero: "p(pStyle=Footer r(«Pagina ») fldSimple(instr= PAGE  r(«1»)) r(« de 9»))"},
		{nombre: "de libro", doc: deLibro, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
sectPr(headerReference(type=default id=rId1) footerReference(type=default id=rId2) headerReference(type=even id=rId3) footerReference(type=even id=rId4) type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=440 footer=460))`},
		{nombre: "de libro, la de las pares", doc: deLibro, parte: "header3.xml", quiero: "p(pStyle=Header r(«Capitulo»))"},
		{nombre: "con portada", doc: conPortada, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
sectPr(headerReference(type=default id=rId1) footerReference(type=default id=rId2) headerReference(type=first id=rId3) footerReference(type=first id=rId4) type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=440 footer=720) titlePg)`},
		{nombre: "con portada, la suya", doc: conPortada, parte: "header3.xml", quiero: "p(spacing(line=20 lineRule=exact))"},
		{nombre: "con logotipo", doc: conLogo, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
sectPr(headerReference(type=default id=rId1) footerReference(type=default id=rId2) type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=720 footer=460))`},
		{nombre: "con logotipo, la cabecera", doc: conLogo, parte: "header1.xml", quiero: "p(spacing(line=20 lineRule=exact) r(behindDoc=1 positionH(relativeFrom=page posOffset(635000)) positionV(relativeFrom=page posOffset(127000)) extent(cx=635000 cy=381000) blip(embed=rId1) xfrm))"},
		{nombre: "con logotipo, el pie", doc: conLogo, parte: "footer2.xml", quiero: "p(pStyle=Footer r(behindDoc=1 positionH(relativeFrom=page posOffset(0)) positionV(relativeFrom=page posOffset(9652000)) extent(cx=7620000 cy=254000) xfrm solidFill(srgbClr=ff0000) ln(noFill) bodyPr) r(«Al pie»))"},
		{nombre: "el logotipo solo en la primera", doc: otraPortada, quiero: `p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
p(spacing(before=9600 line=240 lineRule=atLeast) r(«Esto llena la hoja.»))
sectPr(headerReference(type=default id=rId1) footerReference(type=default id=rId2) headerReference(type=first id=rId3) footerReference(type=first id=rId4) type=nextPage pgSz(w=12000 h=16000) pgMar(top=1040 right=1000 bottom=680 left=1000 header=440 footer=720) titlePg)`},
		{nombre: "el logotipo solo en la primera, su cabecera", doc: otraPortada, parte: "header3.xml", quiero: "p(spacing(line=20 lineRule=exact) r(behindDoc=1 positionH(relativeFrom=page posOffset(635000)) positionV(relativeFrom=page posOffset(127000)) extent(cx=635000 cy=381000) blip(embed=rId1) xfrm))"},
	})
}

func TestWordComoLaHoja(t *testing.T) {
	op := Opciones{ComoLaHoja: true}
	foto := Pieza{Clase: Figura, Caja: Caja{100, 200, 200, 260}, Alt: "Una foto", Imagen: &Imagen{Datos: []byte("\x89PNG\r\n\x1a\n"), Tipo: "png", Ancho: 2, Alto: 2}}
	tabla := Pieza{Clase: Tabla, Caja: Caja{50, 300, 250, 320}, Anchos: []float64{200}, Filas: []Fila{{Alto: 20, Celdas: []Celda{{Filas: 1, Columnas: 1, Caja: Caja{50, 300, 250, 320}, Piezas: []Pieza{cambiada(renglon(55, 90, 314, "Si"), func(p *Pieza) { p.Columna = [2]float64{50, 250} })}}}}}}
	conFondo := hojaDe(parrafoDe(60, 2, "Encima."), foto, tabla)
	conFondo.Hojas[0].Fondo = []Pieza{{Clase: Recuadro, Caja: Caja{0, 0, 600, 100}, Relleno: "ddeeff"}, {Clase: Recuadro, Caja: Caja{50, 110, 60, 120}, Borde: Borde{Grosor: 2, Color: "00ff00"}}}
	pasarCasosDeWord(t, []casoDeWord{
		{nombre: "un cuadro por grupo", op: op, doc: hojaDe(parrafoDe(60, 2, "Uno."), parrafoDe(90, 1, "Dos, pegado."), parrafoDe(300, 1, "Tres, lejos.")), quiero: `p(spacing(line=20 lineRule=exact) r(behindDoc=0 positionH(relativeFrom=page posOffset(635000)) positionV(relativeFrom=page posOffset(640080)) extent(cx=6540500 cy=533400) xfrm noFill ln(noFill) p(spacing(line=240 lineRule=exact) r(«Uno.»)) p(spacing(before=120 line=240 lineRule=exact) r(«Dos, pegado.»)) bodyPr(vert=horz wrap=square lIns=0 tIns=0 rIns=0 bIns=0 anchor=t noAutofit) behindDoc=0 positionH(relativeFrom=page posOffset(635000)) positionV(relativeFrom=page posOffset(3688080)) extent(cx=6540500 cy=152400) xfrm noFill ln(noFill) p(spacing(line=240 lineRule=exact) r(«Tres, lejos.»)) bodyPr(vert=horz wrap=none lIns=0 tIns=0 rIns=0 bIns=0 anchor=t noAutofit)))
sectPr(pgSz(w=12000 h=16000) pgMar(top=720 right=720 bottom=720 left=720 header=0 footer=0))`},
		{nombre: "girados", op: op, doc: hojaDe(cambiada(renglon(100, 110, 200, "Sube"), func(p *Pieza) { p.Giro, p.Caja = -90, Caja{100, 200, 112, 260} }), cambiada(renglon(200, 210, 200, "Baja"), func(p *Pieza) { p.Giro, p.Caja = 90, Caja{200, 200, 212, 260} }),
			cambiada(renglon(300, 310, 200, "Torcido"), func(p *Pieza) { p.Giro, p.Caja = -30, Caja{300, 200, 360, 250} })), quiero: `p(spacing(line=20 lineRule=exact) r(behindDoc=0 positionH(relativeFrom=page posOffset(1270000)) positionV(relativeFrom=page posOffset(2540000)) extent(cx=152400 cy=762000) xfrm noFill ln(noFill) p(r(«Sube»)) bodyPr(vert=vert270 wrap=none lIns=0 tIns=0 rIns=0 bIns=0 anchor=t noAutofit) behindDoc=0 positionH(relativeFrom=page posOffset(2540000)) positionV(relativeFrom=page posOffset(2540000)) extent(cx=152400 cy=762000) xfrm noFill ln(noFill) p(r(«Baja»)) bodyPr(vert=vert wrap=none lIns=0 tIns=0 rIns=0 bIns=0 anchor=t noAutofit) behindDoc=1 positionH(relativeFrom=page posOffset(3848589)) positionV(relativeFrom=page posOffset(2688574)) extent(cx=684823 cy=337852) xfrm(rot=19800000) noFill ln(noFill) p(r(«Torcido»)) bodyPr(vert=horz wrap=none lIns=0 tIns=0 rIns=0 bIns=0 anchor=t noAutofit)))
sectPr(pgSz(w=12000 h=16000) pgMar(top=720 right=720 bottom=720 left=720 header=0 footer=0))`},
		{nombre: "fondo, foto y tabla", op: op, doc: conFondo, quiero: `tbl(tblpPr(leftFromText=0 rightFromText=0 vertAnchor=page horzAnchor=page tblpX=1000 tblpY=6000) tblOverlap=overlap tblW(w=4000 type=dxa) tblCellMar(left(w=100 type=dxa) right(w=160 type=dxa)) tblGrid(gridCol(w=4000)) tr(trHeight=400(hRule=atLeast) tc(tcW(w=4000 type=dxa) p(r(«Si»)))))
p(spacing(line=20 lineRule=exact))
p(spacing(line=20 lineRule=exact) r(behindDoc=1 positionH(relativeFrom=page posOffset(0)) positionV(relativeFrom=page posOffset(0)) extent(cx=7620000 cy=1270000) xfrm solidFill(srgbClr=ddeeff) ln(noFill) bodyPr behindDoc=1 positionH(relativeFrom=page posOffset(635000)) positionV(relativeFrom=page posOffset(1397000)) extent(cx=127000 cy=127000) xfrm noFill ln(w=25400 solidFill(srgbClr=00ff00)) bodyPr behindDoc=0 positionH(relativeFrom=page posOffset(1270000)) positionV(relativeFrom=page posOffset(2540000)) extent(cx=1270000 cy=762000) blip(embed=rId1) xfrm behindDoc=0 positionH(relativeFrom=page posOffset(635000)) positionV(relativeFrom=page posOffset(640080)) extent(cx=6540500 cy=304800) xfrm noFill ln(noFill) p(spacing(line=240 lineRule=exact) r(«Encima.»)) bodyPr(vert=horz wrap=square lIns=0 tIns=0 rIns=0 bIns=0 anchor=t noAutofit)))
sectPr(pgSz(w=12000 h=16000) pgMar(top=720 right=720 bottom=720 left=720 header=0 footer=0))`},
		{nombre: "dos hojas", op: op, doc: Documento{Hojas: []Hoja{{Numero: 1, Ancho: 600, Alto: 800, Piezas: []Pieza{linea(50, 90, 60, "Una")}}, {Numero: 2, Ancho: 200, Alto: 100, Piezas: []Pieza{renglon(50, 90, 60, "Otra")}}}}, quiero: `p(spacing(line=20 lineRule=exact) sectPr(pgSz(w=12000 h=16000) pgMar(top=720 right=720 bottom=720 left=720 header=0 footer=0)) r(behindDoc=0 positionH(relativeFrom=page posOffset(635000)) positionV(relativeFrom=page posOffset(643128)) extent(cx=523240 cy=148590) xfrm noFill ln(noFill) p(spacing(line=234 lineRule=exact) r(«Una»)) bodyPr(vert=horz wrap=none lIns=0 tIns=0 rIns=0 bIns=0 anchor=t noAutofit)))
p(spacing(line=20 lineRule=exact) r(behindDoc=0 positionH(relativeFrom=page posOffset(635000)) positionV(relativeFrom=page posOffset(643128)) extent(cx=523240 cy=148590) xfrm noFill ln(noFill) p(spacing(line=234 lineRule=exact) r(«Otra»)) bodyPr(vert=horz wrap=none lIns=0 tIns=0 rIns=0 bIns=0 anchor=t noAutofit)))
sectPr(pgSz(w=4000 h=2000 orient=landscape) pgMar(top=200 right=200 bottom=200 left=200 header=0 footer=0))`},
	})
}

// Lo claro sobre lo claro no se ve; sobre lo oscuro, se deja.
func TestLegible(t *testing.T) {
	for _, c := range []struct{ letra, resaltado, relleno, quiero string }{
		{"ffffff", "", "", ""},
		{"ffffff", "", "000080", "ffffff"},
		{"ffffff", "000000", "", "ffffff"},
		{"eeeeee", "", "ffffff", ""},
		{"777777", "", "", "777777"},
		{"", "", "000000", "ffffff"},
		{"000000", "", "101010", "ffffff"},
	} {
		p := parrafoDe(60, 1, "x")
		p.Relleno, p.Tramos[0].Letra.Color, p.Tramos[0].Letra.Resaltado = c.relleno, c.letra, c.resaltado
		de := hojaDe(p, Pieza{Clase: Tabla, Filas: []Fila{{Celdas: []Celda{{Fondo: c.relleno, Piezas: []Pieza{cambiada(p, func(p *Pieza) { p.Relleno = "" })}}}}}})
		hay := legible(de).Hojas[0].Piezas
		if color := hay[0].Tramos[0].Letra.Color; color != c.quiero {
			t.Errorf("%+v queda %q", c, color)
		}
		if color := hay[1].Filas[0].Celdas[0].Piezas[0].Tramos[0].Letra.Color; color != c.quiero {
			t.Errorf("en una celda, %+v queda %q", c, color)
		}
		if de.Hojas[0].Piezas[0].Tramos[0].Letra.Color != c.letra || de.Hojas[0].Piezas[1].Filas[0].Celdas[0].Piezas[0].Tramos[0].Letra.Color != c.letra {
			t.Errorf("%+v: ha cambiado lo que se le dio", c)
		}
	}
}

// El texto claro solo guarda su color donde va también el fondo de la hoja.
func TestLegibleSegunElFormato(t *testing.T) {
	de := hojaDe(cambiada(parrafoDe(60, 1, "Claro"), func(p *Pieza) { p.Tramos[0].Letra.Color = "fefefe" }))
	for _, c := range []struct {
		op    Opciones
		parte string
		sigue bool
	}{
		{Opciones{Formato: DOCX}, "word/document.xml", false},
		{Opciones{Formato: DOCX, ComoLaHoja: true}, "word/document.xml", true},
		{Opciones{Formato: PPTX}, "ppt/slides/slide1.xml", true},
		{Opciones{Formato: XLSX, ComoLaHoja: true}, "xl/styles.xml", false},
	} {
		datos, err := Escribir(de, c.op)
		if err != nil {
			t.Fatal(err)
		}
		if parte := strings.ToLower(partesDe(t, datos)[c.parte]); parte == "" || strings.Contains(parte, "fefefe") != c.sigue {
			t.Errorf("%+v: en %s, %v", c.op, c.parte, !c.sigue)
		}
	}
}
