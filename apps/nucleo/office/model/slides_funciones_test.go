// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func num(v float64) *float64 { return &v }

// presentacionConTodo lleva cada campo opcional de slides_estilo.go, slides_tabla.go y
// slides_grafico.go al menos una vez.
func presentacionConTodo() slidesModel {
	return slidesModel{Slides: []slideT{
		{ID: "s1", BgImage: onePxPNG, Transition: "fade", TransitionMS: 1200, Advance: 12.5, Boxes: []slideBox{
			{
				ID: "s1b1", X: 5, Y: 5, W: 40, H: 20, Kind: "text", Link: "https://sytue.eu/precios?a=1&b=2", VAlign: "middle", Pad: num(16),
				HTML:  `<p style="text-align:justify">E = mc<sup>2</sup> y H<sub>2</sub>O</p><p style="margin-left:40px">sangrado</p>`,
				Anims: []slideAnim{{Type: "fade", Order: 1, Dur: 900, Delay: 300}, {Type: "motion-right", Order: 2, Trigger: "after", Delay: 1000}},
			},
			// El alto de la caja de una flecha no se ve ni viaja: vuelve el de serie, que es el que lleva.
			{ID: "s1b2", X: 50, Y: 5, W: 20, H: 4.444, Kind: "shape", Shape: "arrow", Stroke: "#2563EB", StrokeWidth: 6, Dash: "dash", FlipH: true, Shadow: true, Opacity: num(0.4), HTML: "<p>forma</p>"},
			{ID: "s1b3", X: 50, Y: 50, W: 20, H: 20, Kind: "image", Src: onePxPNG, Link: "mailto:hola@sytue.eu", FlipV: true, Opacity: num(0.75), Crop: &slideCrop{T: 0.1, R: 0.2, B: 0.05, L: 0.25}},
			{ID: "s1b4", X: 5, Y: 60, W: 30, H: 20, Kind: "text", HTML: "<p>abajo</p>", VAlign: "bottom", Opacity: num(0.5), Shadow: true},
			{ID: "s1b5", X: 75, Y: 60, W: 20, H: 20, Kind: "shape", Shape: "rect", Fill: "#16A34A", Stroke: "#0A0A0A", StrokeWidth: 0.5, Dash: "dashDot", HTML: "<p></p>"},
		}, Connectors: []slideConnector{
			{ID: "s1c1", Kind: "straight", From: connectorEnd{X: num(10), Y: num(90)}, To: connectorEnd{X: num(60), Y: num(95)}, Stroke: "#7C3AED", StrokeWidth: 4, Dash: "dot"},
		}},
		{ID: "s2", Advance: 5, Boxes: []slideBox{
			{ID: "s2b1", X: 5, Y: 5, W: 40, H: 40, Kind: "chart", Chart: &slideChart{
				Type: "bar", Variant: "barh", Title: "Ventas & más", Legend: "bottom", Labels: true, Colors: []string{"", "#D97706"},
				Grid: [][]string{{"", "Norte", "Sur"}, {"T1", "3", "1,5"}, {"T2", "-2", "4"}},
			}},
			{ID: "s2b2", X: 50, Y: 5, W: 40, H: 40, Kind: "chart", Chart: &slideChart{
				Type: "pie", Variant: "doughnut", Legend: "right", Colors: []string{"#0A0A0A"}, Grid: [][]string{{"", "Cuota"}, {"A", "60"}, {"B", "40"}},
			}},
			{ID: "s2b3", X: 5, Y: 50, W: 40, H: 40, Kind: "chart", Chart: &slideChart{Type: "line", Variant: "area", Grid: [][]string{{"", "Uno"}, {"a", "1"}, {"b", "2"}}}},
			{ID: "s2b4", X: 50, Y: 50, W: 40, H: 40, Kind: "chart", Chart: &slideChart{Type: "line", Grid: [][]string{{"", "Uno"}, {"a", "1"}, {"b", "2"}}}},
		}},
	}}
}

func igualDiapositiva(t *testing.T, queda string, quiero, sale slideT) {
	t.Helper()
	aj := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	a, b := quiero, sale
	a.Boxes, b.Boxes, a.Connectors, b.Connectors = nil, nil, nil, nil
	if aj(a) != aj(b) {
		t.Errorf("%s: diapositiva\n quiero %s\n sale   %s", queda, aj(a), aj(b))
	}
	if !reflect.DeepEqual(quiero.Connectors, sale.Connectors) {
		t.Errorf("%s: conectores\n quiero %s\n sale   %s", queda, aj(quiero.Connectors), aj(sale.Connectors))
	}
	if len(quiero.Boxes) != len(sale.Boxes) {
		t.Fatalf("%s: %d cajas, quiero %d: %s", queda, len(sale.Boxes), len(quiero.Boxes), aj(sale.Boxes))
	}
	for i := range quiero.Boxes {
		if q, s := aj(quiero.Boxes[i]), aj(sale.Boxes[i]); q != s {
			t.Errorf("%s: caja %d\n quiero %s\n sale   %s", queda, i, q, s)
		}
	}
}

// Lo que tiene equivalente en PowerPoint va y vuelve entero: ni un campo se pierde ni aparece otro.
func TestDiaposFuncionesVanYVuelvenEnPptx(t *testing.T) {
	t.Parallel()
	quiero := presentacionConTodo()
	datos := exportarPptx(t, jsonDe(t, quiero))
	got := reimportar(t, "todo.pptx", datos)
	for i := range quiero.Slides {
		igualDiapositiva(t, "pptx", quiero.Slides[i], got.Slides[i])
	}
	paqueteEntero(t, datos)
}

// paqueteEntero comprueba que cada relación interna lleva a una parte que está, que cada parte
// tiene tipo de contenido y que el libro de un gráfico es un zip legible.
func paqueteEntero(t *testing.T, datos []byte) {
	t.Helper()
	partes := zipParts(t, datos)
	tipos := partes["[Content_Types].xml"]
	for nombre, x := range partes {
		if strings.HasSuffix(nombre, ".xlsx") {
			libro := zipParts(t, []byte(x))
			if !strings.Contains(libro["xl/worksheets/sheet1.xml"], "<sheetData><row") {
				t.Errorf("%s: el libro del gráfico no lleva sus datos", nombre)
			}
		}
		if nombre != "[Content_Types].xml" && !strings.HasSuffix(nombre, ".rels") {
			ext := nombre[strings.LastIndexByte(nombre, '.')+1:]
			if !strings.Contains(tipos, `PartName="/`+nombre+`"`) && !strings.Contains(tipos, `Extension="`+ext+`"`) {
				t.Errorf("%s no tiene tipo de contenido", nombre)
			}
		}
		if !strings.HasSuffix(nombre, ".rels") {
			continue
		}
		dir := strings.Replace(nombre[:strings.LastIndexByte(nombre, '/')], "/_rels", "", 1)
		for _, m := range regexp.MustCompile(`Target="([^"]+)"([^>]*)`).FindAllStringSubmatch(x, -1) {
			if strings.Contains(m[2], "External") {
				continue
			}
			destino := strings.Split(dir, "/")
			ruta := m[1]
			for strings.HasPrefix(ruta, "../") {
				ruta, destino = ruta[3:], destino[:len(destino)-1]
			}
			ruta = strings.TrimPrefix(strings.Join(destino, "/")+"/"+ruta, "/")
			ruta = strings.TrimPrefix(ruta, "_rels/")
			if _, ok := partes[ruta]; !ok {
				t.Errorf("%s apunta a %s, que no está", nombre, ruta)
			}
		}
	}
}

// En .odp vuelve lo mismo, salvo lo que ODF no sabe decir, que se enumera aquí.
func TestDiaposFuncionesVanYVuelvenEnOdp(t *testing.T) {
	t.Parallel()
	quiero := presentacionConTodo()
	got := reimportar(t, "todo.odp", exportarOdp(t, jsonDe(t, quiero)))
	redondas := func(m slidesModel) { // ODF va en milésimas de cm
		for _, sl := range m.Slides {
			for i := range sl.Boxes {
				b := &sl.Boxes[i]
				b.X, b.Y, b.W, b.H = redondeo(b.X, 1), redondeo(b.Y, 1), redondeo(b.W, 1), redondeo(b.H, 1)
			}
			for _, c := range sl.Connectors {
				for _, p := range []*float64{c.From.X, c.From.Y, c.To.X, c.To.Y} {
					*p = redondeo(*p, 1)
				}
			}
		}
	}
	redondas(got)
	quiero.Slides[0].Boxes[1].H = 4.4
	// En ODF una flecha no se voltea: va de un extremo al otro, que es lo mismo que girarla.
	quiero.Slides[0].Boxes[1].FlipH, quiero.Slides[0].Boxes[1].Rot = false, 180
	for i := range quiero.Slides {
		igualDiapositiva(t, "odp", quiero.Slides[i], got.Slides[i])
	}
}

// Una tabla sale como tabla de PowerPoint, con sus celdas combinadas, sus colores, su alineación y
// el ancho de sus columnas.
func TestDiaposTablaVaYVuelve(t *testing.T) {
	t.Parallel()
	html := `<table><tbody><tr><th style="width:30%;background-color:#2563EB">Concepto</th><th colspan="2" style="background-color:#2563EB">Importe</th></tr>` +
		`<tr><td rowspan="2" style="vertical-align:middle">Luz</td><td>1</td><td>2</td></tr><tr><td>3</td><td style="background-color:#FED7AA">4</td></tr></tbody></table>`
	m := slidesModel{Slides: []slideT{{ID: "s1", Boxes: []slideBox{{ID: "t", X: 10, Y: 10, W: 60, H: 40, Kind: "text", HTML: html, Link: "https://sytue.eu/"}}}}}
	datos := exportarPptx(t, jsonDe(t, m))
	paqueteEntero(t, datos)
	x := zipParts(t, datos)["ppt/slides/slide1.xml"]
	for _, s := range []string{`<a:tbl><a:tblPr firstRow="1"/>`, `gridSpan="2"`, `hMerge="1"`, `rowSpan="2"`, `vMerge="1"`, `anchor="ctr"`, `val="FED7AA"`} {
		mustContain(t, "slide1", x, s)
	}
	for _, f := range []struct {
		nombre string
		datos  []byte
		estilo []string
	}{
		{"t.pptx", datos, []string{"background:#2563EB", "background:#FED7AA", "vertical-align:middle", "width:30%"}},
		{"t.odp", exportarOdp(t, jsonDe(t, m)), []string{"background-color:#2563EB", "background-color:#FED7AA", "vertical-align:middle", "width:30%"}},
	} {
		got := reimportar(t, f.nombre, f.datos).Slides[0].Boxes
		if len(got) != 1 || got[0].Kind != "text" || got[0].Link != "https://sytue.eu/" {
			t.Fatalf("%s: %+v", f.nombre, got)
		}
		for _, s := range append([]string{"<table", `colspan="2"`, `rowspan="2"`, "Concepto", "Importe", ">4</"}, f.estilo...) {
			if !strings.Contains(got[0].HTML, s) {
				t.Errorf("%s: falta %q en %s", f.nombre, s, got[0].HTML)
			}
		}
	}
}

// Las columnas de una tabla de .odp miden lo que en el lienzo, también en el fichero, y la que viene con
// todas iguales no dice ancho.
func TestDiaposAnchosDeColumnaEnODP(t *testing.T) {
	t.Parallel()
	caja := func(primera, segunda string) string {
		return `<table><tbody><tr><td` + primera + `>a</td><td` + segunda + `>b</td><td>c</td></tr><tr><td>1</td><td>2</td><td>3</td></tr></tbody></table>`
	}
	for _, c := range []struct {
		html          string
		anchos        []string // en el fichero, en puntos: la caja mide 480
		vuelve, falta string
	}{
		{caja(` style="width:50%"`, ` style="width:20%"`), []string{"240pt", "96pt", "144pt"}, "width:50%", ""},
		{caja("", ""), []string{"160pt"}, "", "width:"},
	} {
		m := slidesModel{Slides: []slideT{{ID: "s1", Boxes: []slideBox{{ID: "t", X: 10, Y: 10, W: 50, H: 40, Kind: "text", HTML: c.html}}}}}
		datos := exportarOdp(t, jsonDe(t, m))
		x := zipParts(t, datos)["content.xml"]
		for _, a := range c.anchos {
			mustContain(t, "content.xml", x, `style:column-width="`+a+`"`)
		}
		got := reimportar(t, "t.odp", datos).Slides[0].Boxes[0].HTML
		if !strings.Contains(got, c.vuelve) || c.falta != "" && strings.Contains(got, c.falta) {
			t.Errorf("vuelve %s", got)
		}
	}
}

// Un enlace que no es una web ni un correo no sale en el fichero, y el de un fichero ajeno no
// entra.
func TestDiaposEnlaceHostilNoViaja(t *testing.T) {
	t.Parallel()
	malos := []string{"javascript:alert(1)", "file:///etc/passwd", "sytue://admin", "data:text/html,x", "//ejemplo.eu", "ftp://ejemplo.eu"}
	for _, malo := range malos {
		m := slidesModel{Slides: []slideT{{ID: "s1", Boxes: []slideBox{{ID: "a", X: 1, Y: 1, W: 20, H: 20, Kind: "text", HTML: "<p>x</p>", Link: malo}}}}}
		bueno := m
		bueno.Slides = []slideT{{ID: "s1", Boxes: []slideBox{{ID: "a", X: 1, Y: 1, W: 20, H: 20, Kind: "text", HTML: "<p>x</p>", Link: "https://cambiar.eu/"}}}}
		for _, f := range []struct {
			nombre, parte string
			exportar      func(*testing.T, string) []byte
		}{
			{"x.pptx", "ppt/slides/_rels/slide1.xml.rels", exportarPptx},
			{"x.odp", "content.xml", exportarOdp},
		} {
			for nombre, x := range zipParts(t, f.exportar(t, jsonDe(t, m))) {
				if strings.Contains(x, xmlEscape(malo)) && nombre != "docProps/core.xml" {
					t.Errorf("%s: %q sale en %s", f.nombre, malo, nombre)
				}
			}
			partes := zipParts(t, f.exportar(t, jsonDe(t, bueno)))
			if !strings.Contains(partes[f.parte], "https://cambiar.eu/") {
				t.Fatalf("%s: el enlace bueno no sale", f.nombre)
			}
			partes[f.parte] = strings.ReplaceAll(partes[f.parte], "https://cambiar.eu/", xmlEscape(malo))
			if b := reimportar(t, f.nombre, zipStore(t, partes)).Slides[0].Boxes[0]; b.Link != "" {
				t.Errorf("%s: entra %q como %q", f.nombre, malo, b.Link)
			}
		}
	}
}

// Lo que no dice nada nuevo se escribe igual que antes, byte a byte: ni un campo a su valor de
// serie ni uno que no vale cambia el fichero.
func TestDiaposSinNadaNuevoSaleIgual(t *testing.T) {
	t.Parallel()
	limpia := slidesModel{Slides: []slideT{{ID: "s1", Transition: "fade", Boxes: []slideBox{
		{ID: "a", X: 1, Y: 1, W: 20, H: 20, Kind: "text", HTML: "<p>x</p>", Anims: []slideAnim{{Type: "fade", Order: 1}}},
		{ID: "b", X: 30, Y: 1, W: 20, H: 20, Kind: "shape", Shape: "rect"},
		{ID: "c", X: 60, Y: 1, W: 20, H: 20, Kind: "image", Src: onePxPNG},
	}, Connectors: []slideConnector{{ID: "k", Kind: "straight", From: connectorEnd{BoxID: "a"}, To: connectorEnd{BoxID: "b"}}}}}}
	rara := slidesModel{}
	if err := json.Unmarshal([]byte(jsonDe(t, limpia)), &rara); err != nil {
		t.Fatal(err)
	}
	s := &rara.Slides[0]
	s.BgImage, s.TransitionMS, s.Advance = "https://ejemplo.eu/seguimiento.png", -3, -1
	s.Boxes[0].Opacity, s.Boxes[0].VAlign, s.Boxes[0].FlipH, s.Boxes[0].Link = num(1), "arriba", true, "javascript:x"
	s.Boxes[0].Anims[0].Dur, s.Boxes[0].Anims[0].Delay = -5, -1
	s.Boxes[1].StrokeWidth, s.Boxes[1].Dash = -2, "ondas"
	s.Boxes[2].Crop = &slideCrop{T: -1}
	s.Connectors[0].Dash = "x"
	for nombre, exportar := range map[string]func(*testing.T, string) []byte{"pptx": exportarPptx, "odp": exportarOdp} {
		if !bytes.Equal(exportar(t, jsonDe(t, limpia)), exportar(t, jsonDe(t, rara))) {
			t.Errorf("%s: un valor de serie o que no vale cambia el fichero", nombre)
		}
	}
	// Y el modelo tampoco gana claves.
	if j := jsonDe(t, limpia); regexp.MustCompile(`bgImage|advance|strokeWidth|opacity|crop|chart|valign|shadow|link|dur`).MatchString(j) {
		t.Errorf("claves nuevas en una presentación que no las usa: %s", j)
	}
}

// El gráfico de otro programa que el editor no sabe pintar entra como tabla, con todos sus datos.
func TestDiaposGraficoAjenoEntraSinPerderDatos(t *testing.T) {
	t.Parallel()
	m := presentacionConTodo()
	partes := zipParts(t, exportarPptx(t, jsonDe(t, m)))
	cambia := func(de, a string) slideBox {
		p := map[string]string{}
		for k, v := range partes {
			p[k] = v
		}
		p["ppt/charts/chart1.xml"] = strings.ReplaceAll(p["ppt/charts/chart1.xml"], de, a)
		return reimportar(t, "x.pptx", zipStore(t, p)).Slides[1].Boxes[0]
	}
	for _, c := range [][2]string{{"barChart>", "radarChart>"}, {"Norte", "2026"}} {
		if b := cambia(c[0], c[1]); b.Kind != "text" || !strings.Contains(b.HTML, "<table") || !strings.Contains(b.HTML, "1.5") && !strings.Contains(b.HTML, "1,5") {
			t.Errorf("%v: %+v", c, b)
		}
	}
	if b := cambia("", ""); b.Kind != "chart" {
		t.Errorf("sin tocar: %+v", b)
	}
}

// Lo nuevo de una diapositiva o de una caja bloqueada no lo cambia quien no puede, y en las demás
// se guarda sin estorbo.
func TestDiaposLoNuevoRespetaLaProteccion(t *testing.T) {
	t.Parallel()
	const extra = `,"theme":"carbon","master":{"boxes":[{"id":"m1","content":"logo"}]}`
	s := presentacionProtegida(t)
	conCampo := func(id, campo string) string {
		j := mod{protect: protegeTodo, extra: extra}.json()
		out := strings.Replace(j, `{"id":"`+id+`",`, `{"id":"`+id+`",`+campo+`,`, 1)
		if out == j {
			t.Fatalf("no está %s", id)
		}
		return out
	}
	deCaja := []string{
		`"link":"https://ejemplo.eu"`, `"opacity":0.5`, `"shadow":true`, `"flipH":true`, `"strokeWidth":4`, `"dash":"dot"`,
		`"valign":"middle"`, `"pad":0`, `"crop":{"t":0.1,"r":0,"b":0,"l":0}`, `"anims":[{"type":"fade","order":1,"dur":900,"delay":1}]`,
	}
	for _, c := range deCaja {
		s.clonar(t).niega(conCampo("b3", c), false, Proteccion{}, ErrProtegido)
		if _, err := s.clonar(t).escribe(conCampo("b4", c), false, Proteccion{}); err != nil {
			t.Errorf("%s en una caja libre: %v", c, err)
		}
	}
	for _, c := range []string{`"bgImage":"` + onePxPNG + `"`, `"transitionMs":900`, `"advance":5`} {
		s.clonar(t).niega(conCampo("s1", c), false, Proteccion{}, ErrProtegido)
		if _, err := s.clonar(t).escribe(conCampo("s2", c), false, Proteccion{}); err != nil {
			t.Errorf("%s en una diapositiva libre: %v", c, err)
		}
	}
}

// Cada transición del editor vuelve igual de los dos formatos, también con su duración propia.
func TestDiaposTransicionesIdaYVuelta(t *testing.T) {
	t.Parallel()
	quiero := append(slices.Sorted(maps.Keys(efectosPptx)), "morph")
	m := slidesModel{}
	for i, tr := range quiero {
		m.Slides = append(m.Slides, slideT{
			ID: "s" + strconv.Itoa(i), Transition: tr, TransitionMS: float64(100 * i * (i % 2)),
			Boxes: []slideBox{{ID: "b", X: 5, Y: 5, W: 90, H: 20, Kind: "text", HTML: "<p>x</p>"}},
		})
	}
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		data, _, _, err := Export(KindPresentation, "", stateWithContent(t, "doc:slides", jsonDe(t, m)), formato)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import(map[BlobFormat]string{FormatOOXML: "a.pptx", FormatODF: "a.odp"}[formato], data)
		if err != nil {
			t.Fatal(err)
		}
		var vuelta slidesModel
		if err := json.Unmarshal([]byte(res.Content), &vuelta); err != nil {
			t.Fatal(err)
		}
		for i, tr := range quiero {
			if got := vuelta.Slides[i]; got.Transition != tr || got.TransitionMS != m.Slides[i].TransitionMS {
				t.Errorf("%s: %q (%v ms) vuelve como %q (%v ms)", formato, tr, m.Slides[i].TransitionMS, got.Transition, got.TransitionMS)
			}
		}
	}
}

// Las ocultas salían a la vista de todos en PowerPoint, y las secciones no existían.
func TestDiaposOcultasYSeccionesIdaYVuelta(t *testing.T) {
	t.Parallel()
	caja := []slideBox{{ID: "b", X: 5, Y: 5, W: 90, H: 20, Kind: "text", HTML: "<p>x</p>"}}
	m := slidesModel{Slides: []slideT{
		{ID: "a", Boxes: caja, Section: `Inicio & "cierre"`},
		{ID: "b", Boxes: caja, Hidden: true},
		{ID: "c", Boxes: caja, Section: "Datos", HideMaster: true, Hidden: true},
		{ID: "d", Boxes: caja},
	}}
	for formato, nombre := range map[BlobFormat]string{FormatOOXML: "a.pptx", FormatODF: "a.odp"} {
		data, _, _, err := Export(KindPresentation, "", stateWithContent(t, "doc:slides", jsonDe(t, m)), formato)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import(nombre, data)
		if err != nil {
			t.Fatal(err)
		}
		var vuelta slidesModel
		if err := json.Unmarshal([]byte(res.Content), &vuelta); err != nil {
			t.Fatal(err)
		}
		for i, q := range m.Slides {
			if g := vuelta.Slides[i]; g.Hidden != q.Hidden || g.Section != q.Section || g.HideMaster != q.HideMaster {
				t.Errorf("%s, %d: oculta %v, sección %q, patrón oculto %v; quiero %v, %q, %v", nombre, i,
					g.Hidden, g.Section, g.HideMaster, q.Hidden, q.Section, q.HideMaster)
			}
		}
	}
	// Con las primeras sin sección, PowerPoint sigue teniendo todas repartidas.
	m.Slides[0].Section = ""
	if x := seccionesPptx(m.Slides); strings.Count(x, "<p14:section ") != 2 || strings.Count(x, "<p14:sldId ") != 4 || xml.Unmarshal([]byte(strings.ReplaceAll(x, "p:", "")), new(xnode)) != nil {
		t.Error(x)
	}
	if seccionesPptx([]slideT{{ID: "a"}, {ID: "b"}}) != "" {
		t.Error("sin secciones no se escribe la extensión")
	}
}
