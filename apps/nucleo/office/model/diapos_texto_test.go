// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"
)

// El texto de una caja vuelve de los dos formatos con la letra y el espaciado que ofrece la cinta de
// Diapos. Lo que no se dice no vuelve dicho.
func TestElFormatoDelTextoDeDiaposVaYVuelve(t *testing.T) {
	t.Parallel()
	casos := []struct{ va, vuelve, odp string }{ // odp, si no es igual que en .pptx
		{va: `<p>a <span style="font-size:40px">grande</span> <span style="font-family:Georgia,serif">letra</span> <span style="background-color:#FFFF00">fondo</span></p>`},
		{
			va:     `<p><font face="Courier New" size="7">de antes</font></p>`,
			vuelve: `<p style="font-family:'Courier New','Liberation Mono',Cousine,monospace;font-size:48px">de antes</p>`,
			odp:    `<p style="font-family:'Courier New';font-size:48px">de antes</p>`,
		},
		{va: `<p style="line-height:2">a</p><p style="line-height:1.5;text-align:center">b</p><p>c</p>`},
		{va: `<ul><li style="line-height:2">a<ul><li>b</li></ul></li></ul>`},
		{va: `<p>a</p><p style="margin-top:12px;margin-bottom:30px">b</p>`},
		{va: `<p><span style="letter-spacing:2px">aire</span> <span style="text-transform:uppercase">may</span> <span style="font-variant:small-caps">ver</span></p>`},
		{va: `<h1 style="line-height:1">t</h1><h2><span style="font-weight:400">sin negrita</span></h2>`},
		{va: `<p><strong>a</strong> <em>b</em> <u>c</u> <s>d</s> x<sup>2</sup></p>`},
	}
	for _, c := range casos {
		for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
			quiero := cmpOr(c.vuelve, c.va)
			if f == FormatODF {
				quiero = cmpOr(c.odp, quiero)
			}
			html, _ := json.Marshal(c.va)
			modelo := `{"slides":[{"boxes":[{"x":10,"y":10,"w":50,"h":50,"html":` + string(html) + `}]}]}`
			data, _, ext, err := Export(KindPresentation, "x", stateWithContent(t, "doc:slides", modelo), f)
			if err != nil {
				t.Fatal(err)
			}
			if got := reimportar(t, "x."+ext, data).Slides[0].Boxes[0].HTML; got != quiero {
				t.Errorf("%s:\n va     %s\n vuelve %s\n quiero %s", ext, c.va, got, quiero)
			}
		}
	}
}

// Las medidas del editor son px de su escenario: en una diapositiva de 10 pulgadas son menos puntos.
func TestElEspaciadoDePptxSeEscalaConLaDiapositiva(t *testing.T) {
	t.Parallel()
	p := &pptxBuild{w: 720 * emuPorPunto}
	if got := p.espaciadoDML("margin-bottom:20px;line-height:1.2"); got !=
		`<a:lnSpc><a:spcPct val="100000"/></a:lnSpc><a:spcAft><a:spcPts val="1500"/></a:spcAft>` {
		t.Error(got)
	}
	if got := p.letraDML(xrun{espaciado: 1.5, mayus: true}); got != ` spc="150" cap="all"` {
		t.Error(got)
	}
}

// Una plantilla de PowerPoint da a su texto la negrita, la letra de los títulos, el interlineado y la
// separación; el primer párrafo de una caja no se separa de nada.
func TestElTextoDePptxHeredaDeSuPlantilla(t *testing.T) {
	t.Parallel()
	lista := `<a:lstStyle><a:lvl1pPr><a:lnSpc><a:spcPct val="90000"/></a:lnSpc><a:spcBef><a:spcPts val="1000"/></a:spcBef>` +
		`<a:defRPr sz="3600" b="1"><a:latin typeface="Georgia"/></a:defRPr></a:lvl1pPr></a:lstStyle>`
	parrafo := func(rpr, texto string) string {
		return `<a:p><a:r><a:rPr` + rpr + `/><a:t>` + texto + `</a:t></a:r></a:p>`
	}
	caja := `<p:sp><p:nvSpPr><p:cNvPr id="2" name="t"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm><a:off x="0" y="0"/>` +
		`<a:ext cx="6096000" cy="3048000"/></a:xfrm><a:prstGeom prst="rect"/></p:spPr><p:txBody><a:bodyPr/>` + lista +
		parrafo("", "uno") + parrafo(` b="0" i="1"`, "dos") + `</p:txBody></p:sp>`
	got := pptxDePrueba(t, nil, []string{caja})
	for _, quiero := range []string{
		`line-height:1.08;margin-bottom:0;font-family:Georgia,serif;font-size:36px\"\u003e\u003cstrong\u003euno`,
		`line-height:1.08;margin-top:10px;margin-bottom:0;font-family:Georgia,serif;font-size:36px\"\u003e\u003cem\u003edos`,
	} {
		if !strings.Contains(got, quiero) && !strings.Contains(got, strings.NewReplacer(`\u003c`, "<", `\u003e`, ">").Replace(quiero)) {
			t.Errorf("falta %s en %s", quiero, got)
		}
	}
}

// Y una de Impress, la suya: cada nivel de un esquema tiene su estilo, y la letra de sus viñetas no es la
// del texto.
func TestElTextoDeOdpHeredaDeSuPlantilla(t *testing.T) {
	t.Parallel()
	m := abrirDiapos(t, "diapos-avanzada.odp")
	if got, quiero := m.Slides[0].Boxes[0].HTML,
		`<p style="font-family:'Liberation Sans',sans-serif;font-size:53.2px;text-align:center">Plan de riego 2027</p>`; got != quiero {
		t.Errorf("el título = %s, quiero %s", got, quiero)
	}
	look := odpLook{otra: readOdpStyles([]byte(`<s xmlns:style="style" xmlns:fo="fo" xmlns:text="text">` +
		`<style:style style:name="D-outline1"><style:graphic-properties><text:list-style><style:text-properties fo:font-size="45%"/></text:list-style></style:graphic-properties>` +
		`<style:text-properties fo:font-size="32pt" fo:color="#ff0000" fo:font-weight="bold"/></style:style>` +
		`<style:style style:name="D-outline2" style:parent-style-name="D-outline1"><style:text-properties fo:font-size="28pt" style:use-window-font-color="true"/></style:style>` +
		`<style:style style:name="pr1" style:parent-style-name="D-outline1"/></s>`))}
	for nivel, quiero := range map[int]string{1: "32pt #ff0000 bold", 2: "28pt  bold"} {
		at := look.deNivel("pr1", nivel).texto
		if got := atributoODF(at, "font-size") + " " + atributoODF(at, "color") + " " + atributoODF(at, "font-weight"); got != quiero {
			t.Errorf("nivel %d = %q, quiero %q", nivel, got, quiero)
		}
	}
}
