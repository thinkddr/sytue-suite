// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/laminas"
)

// formasLibres son las que salen de combinar otras —una con curvas y otra con un hueco— y dos dibujadas a
// mano: una raya abierta y una con líneas por encima.
func formasLibres(t *testing.T) []string {
	t.Helper()
	caja, circulo := escena.ContornoDe("rect", 200, 120, 0), escena.ContornoDe("ellipse", 80, 80, 0)
	movido := escena.ConPuntos(circulo, func(p escena.Punto) string { return numeroXML(p.X+60) + " " + numeroXML(p.Y+20) })
	fs := []string{"|M 0 0.5 C 0.25 0 0.75 1 1 0.5", "M 0 0 L 1 0 L 0.5 1 Z|M 0.25 0.5 L 0.75 0.5", "", ""}
	for i, d := range []string{movido, circulo} {
		r := escena.Combinar("subtract", []string{caja, d})
		if len(r) != 1 {
			t.Fatal(r)
		}
		fs[2+i], _ = escena.FormaDeTrazado(r[0], 0)
	}
	return fs
}

func TestLasFormasLibresVanYVuelven(t *testing.T) {
	t.Parallel()
	libres := formasLibres(t)
	if n := strings.Count(libres[2], "M"); n != 2 {
		t.Fatalf("la del hueco tiene %d contornos", n)
	}
	diapo, contenido := vanYVuelven(t, libres)
	if n := strings.Count(diapo, "<a:custGeom>"); n != len(libres) {
		t.Errorf("salen %d formas libres en el .pptx", n)
	}
	if n := strings.Count(contenido, `draw:type="non-primitive"`); n != len(libres) {
		t.Errorf("salen %d formas libres en el .odp", n)
	}
	var html strings.Builder
	for _, f := range libres {
		html.WriteString(laminas.SanearForma(f, "200", "100", "#C00000", "#0A0A0A", "").HTML("Mancha"))
	}
	if strings.Count(html.String(), `data-shape-type="M`)+strings.Count(html.String(), `data-shape-type="|M`) != len(libres) {
		t.Fatalf("Docus no las guarda: %s", html.String())
	}
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		datos, _, ext, err := Export(KindDocument, "", stateWithContent(t, "doc:html", "<p>Antes</p>"+html.String()+"<p>Después</p>"), formato)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(r.Content, html.String()) {
			t.Errorf("%s:\n%s\ny era\n%s", ext, r.Content, html.String())
		}
	}
}

// TestLasFormasRetocadasVanYVuelven: con los mismos ajustes que en Office, y las que tienen los de fábrica
// vuelven sin decir nada.
func TestLasFormasRetocadasVanYVuelven(t *testing.T) {
	t.Parallel()
	retocadas := []string{
		"roundRect:40000", "triangle:20000", "rightArrow:30000,72000", "mathPlus:9000", "quadArrow:10000,20000,30000",
		"bracePair:20000", "star8:12345", "parallelogram:0",
	}
	diapo, contenido := vanYVuelven(t, retocadas)
	for _, x := range []string{
		`<a:prstGeom prst="roundRect"><a:avLst><a:gd name="adj" fmla="val 40000"/></a:avLst>`,
		`<a:prstGeom prst="triangle"><a:avLst><a:gd name="adj" fmla="val 20000"/></a:avLst>`,
		`prst="rightArrow"><a:avLst><a:gd name="adj1" fmla="val 30000"/><a:gd name="adj2" fmla="val 72000"/></a:avLst>`,
		`prst="mathPlus"><a:avLst><a:gd name="adj1" fmla="val 9000"/>`,
	} {
		if !strings.Contains(diapo, x) {
			t.Errorf("en el .pptx falta %s", x)
		}
	}
	if x := `draw:type="ooxml-quadArrow" draw:modifiers="10000 20000 30000" draw:enhanced-path="`; !strings.Contains(contenido, x) {
		t.Errorf("en el .odp falta %s", x)
	}
	html := laminas.SanearForma(retocadas[2], "200", "100", "#C00000", "#0A0A0A", "Sigue").HTML("Flecha")
	if !strings.Contains(html, `data-shape-type="rightArrow:30000,72000"`) {
		t.Fatalf("Docus no la guarda: %s", html)
	}
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		datos, _, ext, err := Export(KindDocument, "", stateWithContent(t, "doc:html", "<p>Antes</p>"+html), formato)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(r.Content, html) {
			t.Errorf("%s:\n%s\ny era\n%s", ext, r.Content, html)
		}
	}
	for quiere, x := range map[string]string{
		"roundRect":              `<prstGeom prst="roundRect"><avLst><gd name="adj" fmla="val 16667"/></avLst></prstGeom>`,
		"rightArrow:50000,25000": `<prstGeom prst="rightArrow"><avLst><gd name="adj2" fmla="val 25000"/></avLst></prstGeom>`,
		"roundRect:0":            `<prstGeom prst="roundRect"><avLst><gd name="adj" fmla="val -500"/></avLst></prstGeom>`,
		"star5":                  `<prstGeom prst="star5"><avLst><gd name="adj" fmla="val 9"/><gd name="hf" fmla="val 105146"/></avLst></prstGeom>`,
		"chevron":                `<prstGeom prst="chevron"><avLst><gd name="adj" fmla="*/ w 1 2"/></avLst></prstGeom>`,
	} {
		var g xnode
		if err := xml.Unmarshal([]byte(x), &g); err != nil {
			t.Fatal(err)
		}
		if p := prstAjustado(&g); p != quiere {
			t.Errorf("%s entra como %q", quiere, p)
		}
	}
	for quiere, ajustes := range map[string]string{"roundRect": "3600", "roundRect:50000": "10800"} {
		if s := odpShapeOf("round-rectangle", ajustes, "", ""); s != quiere {
			t.Errorf("el rectángulo redondeado de LibreOffice con %s entra como %q", ajustes, s)
		}
	}
}

func custGeom(t *testing.T, caminos string) string {
	t.Helper()
	var g xnode
	if err := xml.Unmarshal([]byte(`<custGeom><gdLst><gd name="x1" fmla="*/ w 1 2"/></gdLst><pathLst>`+caminos+`</pathLst></custGeom>`), &g); err != nil {
		t.Fatal(err)
	}
	return formaDeCustGeom(&g, 200, 100)
}

// TestLasFormasLibresDeOffice: las de PowerPoint, Word y Excel llevan números, arcos y guías de la caja.
func TestLasFormasLibresDeOffice(t *testing.T) {
	t.Parallel()
	pt := func(x, y string) string { return `<pt x="` + x + `" y="` + y + `"/>` }
	mover, linea := func(x, y string) string { return `<moveTo>` + pt(x, y) + `</moveTo>` }, func(x, y string) string { return `<lnTo>` + pt(x, y) + `</lnTo>` }
	for que, c := range map[string]struct{ caminos, quiere string }{
		"un triángulo": {
			`<path w="400" h="200">` + mover("0", "200") + linea("200", "0") + linea("400", "200") + `<close/></path>`, "M 0 1 L 0.5 0 L 1 1 Z",
		},
		"sin medidas, las de la forma": {`<path>` + mover("l", "t") + linea("r", "vc") + linea("hc", "b") + `<close/></path>`, "M 0 0 L 1 0.5 L 0.5 1 Z"},
		"una raya sin relleno": {
			`<path w="10" h="10" fill="none">` + mover("0", "0") + `<quadBezTo>` + pt("5", "15") + pt("10", "0") + `</quadBezTo></path>`,
			"|M 0 0 C 0.33333 1 0.66667 1 1 0",
		},
		"lo que ni se rellena ni se traza no está": {
			`<path w="10" h="10" fill="none" stroke="0">` + mover("0", "0") + linea("10", "10") + `</path><path w="10" h="10">` + mover("0", "0") + linea("10", "10") + linea("0", "10") + `<close/></path>`,
			"M 0 0 L 1 1 L 0 1 Z",
		},
		"con fórmulas no se sabe": {`<path w="10" h="10">` + mover("x1", "0") + linea("10", "10") + `</path>`, ""},
		"sin nada":                {``, ""},
	} {
		if f := custGeom(t, c.caminos); f != c.quiere {
			t.Errorf("%s: %q y quería %q", que, f, c.quiere)
		}
	}
	// Media elipse con dos arcos: pasa por arriba y acaba en el otro lado.
	arco := custGeom(t, `<path w="200" h="100">`+mover("0", "50")+`<arcTo wR="100" hR="50" stAng="cd2" swAng="cd4"/><arcTo wR="100" hR="50" stAng="3cd4" swAng="cd4"/><close/></path>`)
	if !strings.Contains(arco, " 0.5 0 C ") || !strings.HasSuffix(arco, " 1 0.5 Z") {
		t.Errorf("el arco sale %q", arco)
	}
	// Dos cuadros del mismo sentido, uno dentro de otro: el de dentro es un hueco, y en el editor tiene
	// que ir al revés para verse.
	cuadro := func(a, b string) string {
		return mover(a, a) + linea(b, a) + linea(b, b) + linea(a, b) + `<close/>`
	}
	marco := custGeom(t, `<path w="100" h="100">`+cuadro("0", "100")+cuadro("25", "75")+`</path>`)
	if strings.Count(marco, "M") != 2 {
		t.Fatalf("el marco entra como %q", marco)
	}
	if a, b := areaDeTrazado(marco); a*b >= 0 || math.Abs(a) < math.Abs(b) {
		t.Errorf("el hueco no se ve: %q (%v, %v)", marco, a, b)
	}
}

// areaDeTrazado es el área con signo de los dos primeros contornos rectos.
func areaDeTrazado(forma string) (a, b float64) {
	var areas [2]float64
	for i, c := range strings.SplitN(forma, "M ", 4)[1:3] {
		n := strings.Fields(strings.NewReplacer("L", "", "Z", "").Replace(c))
		for k := 0; k < len(n); k += 2 {
			p, q := cpt{numeroLibre(n[k]), numeroLibre(n[k+1])}, cpt{numeroLibre(n[(k+2)%len(n)]), numeroLibre(n[(k+3)%len(n)])}
			areas[i] += (p.x*q.y - q.x*p.y) / 2
		}
	}
	return areas[0], areas[1]
}

// TestLosTrazadosDeLibreOffice: un polígono, una línea a mano alzada con órdenes relativas y una forma
// personalizada sin fórmulas; con ellas, lo de siempre.
func TestLosTrazadosDeLibreOffice(t *testing.T) {
	t.Parallel()
	se := func(tag string, atributos ...string) xml.StartElement {
		e := xml.StartElement{Name: xml.Name{Local: tag}}
		for i := 0; i < len(atributos); i += 2 {
			e.Attr = append(e.Attr, xml.Attr{Name: xml.Name{Local: atributos[i]}, Value: atributos[i+1]})
		}
		return e
	}
	for quiere, e := range map[string]xml.StartElement{
		"M 0 0 L 1 0 L 0.5 1 Z": se("polygon", "viewBox", "0 0 400 200", "points", "0,0 400,0 200,200"),
		"|M 0 0 L 1 0 L 0.5 1":  se("polyline", "viewBox", "0 0 400 200", "points", "0,0 400,0 200,200"),
		"M 0 0 C 0.25 0 0.5 0.5 0.5 1 L 1 1 L 1 0 Z": se("path", "viewBox", "100 0 400 200",
			"d", "M100 0c100 0 200 100 200 200h200v-200z"),
		"": se("path", "viewBox", "0 0 10 10", "d", "M0 0a5 5 0 0 0 10 10z"),
	} {
		if f := formaDeODF(e); f != quiere {
			t.Errorf("%s: %q y quería %q", e.Name.Local, f, quiere)
		}
	}
	if s := odpShapeOf("non-primitive", "", "M 0 0 L 10 0 10 10 Z N F M 5 0 L 5 10 N", "0 0 10 10"); s != "M 0 0 L 1 0 L 1 1 Z|M 0.5 0 L 0.5 1" {
		t.Errorf("la forma personalizada entra como %q", s)
	}
	if s := odpShapeOf("ooxml-gear6", "", "M ?f0 0 L 10 0 Z N", "0 0 10 10"); s != "rect" {
		t.Errorf("con fórmulas entra como %q", s)
	}
}
