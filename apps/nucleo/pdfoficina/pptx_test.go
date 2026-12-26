// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// ordenDeEsquema es en qué orden pide ECMA-376 lo que lleva dentro cada elemento: con otro,
// PowerPoint dice que el fichero está dañado.
var ordenDeEsquema = map[string]string{
	"presentation": "sldMasterIdLst sldIdLst sldSz notesSz",
	"sldMaster":    "cSld clrMap sldLayoutIdLst txStyles",
	"sldLayout":    "cSld clrMapOvr",
	"sld":          "cSld clrMapOvr",
	"cSld":         "bg spTree",
	"sp":           "nvSpPr spPr txBody",
	"pic":          "nvPicPr blipFill spPr",
	"graphicFrame": "nvGraphicFramePr xfrm graphic",
	"spPr":         "xfrm prstGeom noFill solidFill ln",
	"txBody":       "bodyPr lstStyle p",
	"p":            "pPr r br endParaRPr",
	"pPr":          "lnSpc spcBef spcAft buFontTx buFont buNone buAutoNum buChar tabLst",
	"rPr":          "solidFill highlight latin ea cs hlinkClick",
	"tbl":          "tblPr tblGrid tr",
	"tc":           "txBody tcPr",
	"tcPr":         "lnL lnR lnT lnB solidFill",
	"theme":        "themeElements",
}

// enPartes escribe el documento, comprueba que cada parte es XML en su orden y que cada relación
// lleva a algo, y da las partes.
func enPartes(t *testing.T, d Documento, op Opciones) map[string]string {
	t.Helper()
	op.Formato = PPTX
	b, err := Escribir(d, op)
	if err != nil {
		t.Fatal(err)
	}
	partes := partesDe(t, b)
	for nombre, x := range partes {
		if strings.HasSuffix(nombre, ".xml") {
			enSuOrdenDeEsquema(t, nombre, x)
		}
	}
	return partes
}

// partesDe abre un fichero de Office y comprueba que cada relación lleva a algo.
func partesDe(t *testing.T, b []byte) map[string]string {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	partes := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		x, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		partes[f.Name] = string(x)
		if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") {
			if err := xml.Unmarshal(x, new(struct{ XMLName xml.Name })); err != nil {
				t.Errorf("%s: %v", f.Name, err)
			}
		}
	}
	for nombre, x := range partes {
		if strings.HasSuffix(nombre, ".rels") {
			for _, m := range regexp.MustCompile(`Target="([^"]*)"(/>| TargetMode)`).FindAllStringSubmatch(x, -1) {
				if a := path.Join(path.Dir(path.Dir(nombre)), m[1]); m[2] == "/>" && partes[a] == "" {
					t.Errorf("%s lleva a %s, que no está", nombre, a)
				}
			}
		}
	}
	return partes
}

func enSuOrdenDeEsquema(t *testing.T, nombre, x string) {
	t.Helper()
	type abierto struct {
		nombre string
		va     int
	}
	pila := []abierto{{}}
	for dec := xml.NewDecoder(strings.NewReader(x)); ; {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		switch e := tok.(type) {
		case xml.StartElement:
			padre := &pila[len(pila)-1]
			if orden := strings.Fields(ordenDeEsquema[padre.nombre]); len(orden) > 0 {
				en := slices.Index(orden, e.Name.Local)
				if padre.nombre == "p" && (e.Name.Local == "r" || e.Name.Local == "br") {
					en = 1
				}
				if en < padre.va {
					t.Errorf("%s: <%s> no va ahí en <%s>", nombre, e.Name.Local, padre.nombre)
				}
				padre.va = en
			}
			pila = append(pila, abierto{nombre: e.Name.Local})
		case xml.EndElement:
			pila = pila[:len(pila)-1]
		}
	}
}

func hojaDe(ps ...Pieza) Documento {
	return Documento{Hojas: []Hoja{{Numero: 1, Ancho: 600, Alto: 800, Piezas: ps}}}
}

// renglon es un texto de uno solo, con la base en y.
func renglon(x0, x1, y float64, texto string) Pieza {
	return Pieza{Clase: Parrafo, Caja: Caja{x0, y - 8, x1, y + 2}, Base: y, Renglones: 1, Tramos: []Tramo{{Texto: texto, Letra: Letra{Tam: 10}}}}
}

func formas(partes map[string]string, hoja string) []string {
	return regexp.MustCompile(`(?s)<p:(?:sp|pic|graphicFrame)>.*?</p:(?:sp|pic|graphicFrame)>`).FindAllString(partes["ppt/slides/slide"+hoja+".xml"], -1)
}

func lleva(t *testing.T, x string, quiere ...string) {
	t.Helper()
	for _, q := range quiere {
		if !strings.Contains(x, q) {
			t.Errorf("falta %s en\n%s", q, x)
		}
	}
}

func noLleva(t *testing.T, x string, sobra ...string) {
	t.Helper()
	for _, q := range sobra {
		if strings.Contains(x, q) {
			t.Errorf("sobra %s en\n%s", q, x)
		}
	}
}

func TestPPTXUnaDiapositivaPorHoja(t *testing.T) {
	titulo := renglon(60, 260, 100, "Informe")
	titulo.Clase, titulo.Nivel = Titulo, 2
	otro := renglon(60, 260, 60, "Antes, y más pequeño")
	otro.Clase, otro.Nivel = Titulo, 3
	d := Documento{Titulo: "A & B", Idioma: "es-ES", Hojas: []Hoja{
		{Numero: 1, Ancho: 600, Alto: 800, Piezas: []Pieza{otro, titulo}},
		{Numero: 2, Ancho: 800, Alto: 600, Piezas: []Pieza{renglon(80, 200, 100, "Apaisada")}},
		{Numero: 3, Ancho: 600, Alto: 1600, Piezas: []Pieza{renglon(80, 200, 100, "Alta")}},
	}}
	p := enPartes(t, d, Opciones{})
	lleva(t, p["ppt/presentation.xml"], `<p:sldSz cx="7620000" cy="10160000"/>`, `<p:sldId id="256" r:id="rId3"/><p:sldId id="257" r:id="rId4"/><p:sldId id="258" r:id="rId5"/>`)
	lleva(t, p["docProps/core.xml"], `<dc:title>A &amp; B</dc:title>`)

	// El título da nombre a la diapositiva: el de nivel más alto, no el primero.
	fs := formas(p, "1")
	noLleva(t, fs[0], `<p:ph`)
	lleva(t, fs[1], `<p:ph type="title"/>`, `lang="es-ES"`, `Informe`)
	lleva(t, p["ppt/slides/_rels/slide1.xml.rels"], "slideLayout2.xml")
	lleva(t, p["ppt/slides/_rels/slide2.xml.rels"], "slideLayout1.xml")

	// La segunda es más ancha: entra a tres cuartos, en el medio de lo alto (800-600*0,75)/2.
	lleva(t, formas(p, "2")[0], `<a:off x="762000" y="`+emu(175+0.75*(100-12+2.1))+`"/>`, `sz="750"`)
	lleva(t, formas(p, "3")[0], `<a:off x="`+emu(150+80/2)+`"`) // a la mitad, en el medio de lo ancho

	// Las medidas que PowerPoint no admite.
	p = enPartes(t, Documento{Hojas: []Hoja{{Numero: 1, Ancho: 30, Alto: 9000}}}, Opciones{})
	lleva(t, p["ppt/presentation.xml"], `<p:sldSz cx="914400" cy="51206400"/>`)
	// Sin hojas sigue siendo una presentación, y un idioma que no lo es no se pone.
	enPartes(t, Documento{}, Opciones{})
	for s, va := range map[string]bool{"es": true, "zh-Hans-CN": true, "": false, "Español": false, "e": false, "inglés": false, "en_US": false, "es-variante": true, "es-demasiadolargo": false} {
		if (idiomaValido(s) != "") != va {
			t.Errorf("idioma %q: %q", s, idiomaValido(s))
		}
	}
}

func TestPPTXCadaTextoEnSuSitio(t *testing.T) {
	con := func(cambia func(*Pieza)) Pieza {
		z := renglon(100, 200, 300, "Hola")
		cambia(&z)
		return z
	}
	for _, c := range []struct {
		que    string
		z      Pieza
		quiere []string
	}{
		// La base, a un interlineado del principio menos lo que baja la letra; el ancho, con lo
		// que necesita otra letra.
		{"un renglón", con(func(*Pieza) {}), []string{
			`<a:off x="1270000" y="` + emu(300-12+2.1) + `"/><a:ext cx="` + emu(125) + `" cy="` + emu(12) + `"/>`,
			`algn="l"`, `<a:lnSpc><a:spcPts val="1200"/>`, `<a:buNone/>`, `wrap="square" lIns="0" tIns="0" rIns="0" bIns="0"`, `<a:noAutofit/>`,
		}},
		{"tres", con(func(z *Pieza) { z.Renglones, z.Interlineado, z.Primera, z.Alinear = 3, 15, 20, Justificado }), []string{
			`y="` + emu(300-15+2.1) + `"/><a:ext cx="` + emu(101) + `" cy="` + emu(45) + `"/>`, `marL="0" indent="254000" algn="just"`, `<a:spcPts val="1500"/>`,
		}},
		{"sangría francesa", con(func(z *Pieza) { z.Renglones, z.Interlineado, z.Primera = 2, 15, -20 }), []string{`marL="254000" indent="-254000"`}},
		// El sitio de más crece por donde el texto no está pegado.
		{"centrado", con(func(z *Pieza) { z.Alinear = Centro }), []string{`x="` + emu(100-12.5) + `"`, `algn="ctr"`}},
		{"a la derecha", con(func(z *Pieza) { z.Alinear = Derecha }), []string{`x="` + emu(75) + `"`, `algn="r"`}},
		// Girado: la caja es la de lo que se ve, y el cuadro se gira por su centro.
		{"de arriba abajo", con(func(z *Pieza) { z.Giro, z.Base, z.Caja = 90, 0, Caja{100, 200, 112, 300} }), []string{
			`rot="5400000"`, `<a:off x="` + emu(106-62.5) + `" y="` + emu(250-6+12.5) + `"/><a:ext cx="` + emu(125) + `" cy="` + emu(12) + `"/>`,
		}},
		{"de abajo arriba", con(func(z *Pieza) { z.Giro, z.Base, z.Caja = -90, 0, Caja{100, 200, 112, 300} }), []string{
			`rot="16200000"`, `<a:off x="` + emu(106-62.5) + `" y="` + emu(250-6-12.5) + `"/>`,
		}},
		{"derecho a izquierda", con(func(z *Pieza) { z.Tramos[0].Texto, z.Alinear = "1. שלום", Derecha }), []string{`algn="r" rtl="1"`}},
		{"índice", con(func(z *Pieza) { z.Clase, z.Tramos[0].Texto = Entrada, "Uno\t12" }), []string{`<a:tabLst><a:tab pos="1270000" algn="r"/></a:tabLst>`, `Uno&#x9;12`}},
	} {
		t.Run(c.que, func(t *testing.T) { lleva(t, formas(enPartes(t, hojaDe(c.z), Opciones{}), "1")[0], c.quiere...) })
	}
	// LibreOffice no mira los tabuladores si se le dice que la sangría es cero.
	noLleva(t, formas(enPartes(t, hojaDe(renglon(100, 200, 300, "Hola")), Opciones{}), "1")[0], `marL=`, `rtl=`)
	if fs := formas(enPartes(t, hojaDe(renglon(100, 200, 300, " ")), Opciones{}), "1"); len(fs) > 0 {
		t.Errorf("un texto en blanco no va: %v", fs)
	}
}

func TestPPTXListas(t *testing.T) {
	elemento := func(signo string, primera float64) Pieza {
		z := renglon(100, 200, 300, "Hola")
		z.Clase, z.Signo, z.Primera, z.Nivel = Elemento, signo, primera, 1
		return z
	}
	p := formas(enPartes(t, hojaDe(elemento("•", -18), elemento("\uf0b7", -18), elemento("7.", -18), elemento("1.2.", -26), elemento("–", 0)), Opciones{}), "1")
	lleva(t, p[0], `marL="228600" indent="-228600" algn="l" lvl="1"`, `<a:buChar char="•"/>`)
	noLleva(t, p[0], `<a:t>•`)
	lleva(t, p[1], `<a:buChar char="•"/>`) // de una letra de símbolos
	lleva(t, p[2], `<a:buAutoNum type="arabicPeriod" startAt="7"/>`)
	lleva(t, p[3], `<a:buNone/>`, `<a:t>1.2.&#x9;</a:t>`, `marL="330200" indent="-330200"`)
	lleva(t, p[4], `<a:buChar char="–"/>`, `marL="190500" indent="-190500"`)
	p = formas(enPartes(t, hojaDe(elemento("h)", -18), elemento("i)", -18)), Opciones{}), "1")
	lleva(t, p[1], `type="alphaLcParenR" startAt="9"`)

	// La «i)» es un uno romano, menos detrás de la «h)».
	van := 0
	for _, c := range []struct {
		signo, tipo string
		n           int
	}{
		{"1.", "arabicPeriod", 1},
		{"12)", "arabicParenR", 12},
		{"(3)", "arabicParenBoth", 3},
		{"a)", "alphaLcParenR", 1},
		{"B.", "alphaUcPeriod", 2},
		{"h)", "alphaLcParenR", 8},
		{"i)", "alphaLcParenR", 9},
		{"j)", "alphaLcParenR", 10},
		{"i)", "romanLcParenR", 1},
		{"ii)", "romanLcParenR", 2},
		{"v)", "romanLcParenR", 5},
		{"XIV.", "romanUcPeriod", 14},
		{"(xl)", "romanLcParenBoth", 40},
		{"0.", "", 0},
		{"01.", "", 0},
		{"99999.", "", 0},
		{"Iv.", "", 0},
		{"ab)", "", 0},
		{"1", "", 0},
		{"(1", "", 0},
		{"(1.", "", 0},
		{"ñ)", "", 0},
		{")", "", 0},
	} {
		tipo, n := numeracion(c.signo, van)
		if tipo != c.tipo || n != c.n {
			t.Errorf("%s: %s %d, y es %s %d", c.signo, tipo, n, c.tipo, c.n)
		}
		van = n
	}
}

func TestPPTXLetraYEnlaces(t *testing.T) {
	z := renglon(100, 200, 300, "")
	z.Tramos = []Tramo{
		{Texto: "uno\ndos <&>", Letra: Letra{Familia: "Tahoma", Genero: SinRemate, Tam: 10.5, Negrita: true, Cursiva: true, Subrayada: true, Tachada: true, Color: "112233", Resaltado: "ffff00"}},
		{Texto: "2", Letra: Letra{Genero: ConRemate, Tam: 10, Sube: 1}},
		{Texto: "3", Letra: Letra{Genero: Fija, Tam: 10, Sube: -1}},
		{Texto: "web", URL: "HTTPS://a.eu/x y?b=1&c=2"},
		{Texto: "correo", URL: "mailto:a@b.eu?subject=Hola a todos"},
		{Texto: "hoja", Pagina: 7},
		{Texto: "fuera", Pagina: 1},
	}
	p := enPartes(t, Documento{Hojas: []Hoja{{Numero: 5, Ancho: 600, Alto: 800, Piezas: []Pieza{z}}, {Numero: 7, Ancho: 600, Alto: 800}}}, Opciones{})
	x := formas(p, "1")[0]
	lleva(t, x, `sz="1050" b="1" i="1" u="sng" strike="sngStrike"><a:solidFill><a:srgbClr val="112233"/></a:solidFill><a:highlight><a:srgbClr val="ffff00"/></a:highlight><a:latin typeface="Tahoma" pitchFamily="34"`,
		`<a:t>uno</a:t></a:r><a:br>`, `<a:t>dos &lt;&amp;&gt;</a:t>`, `baseline="30000"`, `typeface="Times New Roman" pitchFamily="18"`, `baseline="-25000"`, `typeface="Courier New" pitchFamily="49"`,
		`<a:srgbClr val="000000"/>`)
	if n := strings.Count(x, "<a:hlinkClick "); n != 3 {
		t.Errorf("%d enlaces: la página 1 no va en la presentación", n)
	}
	lleva(t, x, `action="ppaction://hlinksldjump"`)
	lleva(t, p["ppt/slides/_rels/slide1.xml.rels"], `Target="https://a.eu/x%20y?b=1&amp;c=2" TargetMode="External"`, `Target="mailto:a@b.eu?subject=Hola%20a%20todos"`, `Target="slide2.xml"`)
	for _, s := range []string{"", "javascript:alert(1)", "file:///etc/passwd", "a.html", "http://", "http://[::1", "mailto:a<b>@c", "ftp://a.eu"} {
		if u := direccionValida(s); u != "" {
			t.Errorf("%q no se enlaza: %q", s, u)
		}
	}
}

func TestPPTXImagenesYFondo(t *testing.T) {
	im := &Imagen{Datos: []byte("imagen"), Tipo: "png", Ancho: 4, Alto: 2}
	d := hojaDe(renglon(100, 200, 300, "Hola"), Pieza{Clase: Figura, Caja: Caja{10, 20, 30, 50}, Imagen: im, Alt: `Un "plano"`})
	d.Hojas[0].Fondo = []Pieza{
		{Clase: Recuadro, Caja: Caja{0, 0, 600, 40}, Relleno: "336699"},
		{Clase: Recuadro, Caja: Caja{0, 50, 600, 90}, Borde: Borde{Grosor: 2, Color: "ff0000"}},
		{Clase: Figura, Caja: Caja{0, 0, 600, 800}, Imagen: im},
	}
	p := enPartes(t, d, Opciones{})
	fs := formas(p, "1")
	if len(fs) != 5 {
		t.Fatalf("%d formas", len(fs))
	}
	lleva(t, fs[0], `<a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:solidFill><a:srgbClr val="336699"/></a:solidFill><a:ln><a:noFill/></a:ln>`, `adec:decorative`)
	lleva(t, fs[1], `<a:noFill/><a:ln w="25400"><a:solidFill><a:srgbClr val="ff0000"/></a:solidFill>`)
	lleva(t, fs[2], `<p:pic>`, `adec:decorative`)
	lleva(t, fs[3], `Hola`)
	lleva(t, fs[4], `descr="Un &#34;plano&#34;"`, `<a:off x="127000" y="254000"/><a:ext cx="254000" cy="381000"/>`)
	noLleva(t, fs[4], `decorative`)
	if p["ppt/media/imagen1.png"] != "imagen" || p["ppt/media/imagen2.png"] != "" {
		t.Error("la misma imagen dos veces va una")
	}
	ids := regexp.MustCompile(`<p:cNvPr id="(\d+)"`).FindAllString(p["ppt/slides/slide1.xml"], -1)
	slices.Sort(ids)
	if len(slices.Compact(slices.Clone(ids))) != 6 {
		t.Errorf("identificadores repetidos: %v", ids)
	}
	if fs := formas(enPartes(t, d, Opciones{SinImagenes: true}), "1"); len(fs) != 3 {
		t.Errorf("sin imágenes quedan %d formas", len(fs))
	}
}
