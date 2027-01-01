// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

const rutaVectoresHojas = "../../../frontend/packages/office/test/vectores/docus-secciones.json"

// vectoresHojas son los de las secciones con papel propio: los lee también la web.
type vectoresHojas struct {
	Nota  string `json:"nota"`
	Casos []struct {
		Nombre    string        `json:"nombre"`
		HTML      string        `json:"html"`
		Secciones []vectorDeUna `json:"secciones"`
	} `json:"casos"`
}

type vectorDeUna struct {
	Salto      *string        `json:"salto"`
	Papel      [2]float64     `json:"papel"`
	Margenes   [4]float64     `json:"margenes"`
	Desde      *int           `json:"desde"`
	Formato    string         `json:"formato"`
	Texto      string         `json:"texto"`
	Encabezado vectorDeRegion `json:"encabezado"`
	Pie        vectorDeRegion `json:"pie"`
}

type vectorDeRegion struct {
	Distinta bool    `json:"distinta"`
	Primera  *string `json:"primera"`
	Impar    *string `json:"impar"`
	Par      *string `json:"par"`
}

func leerVectoresHojas(t *testing.T) vectoresHojas {
	t.Helper()
	datos, err := os.ReadFile(rutaVectoresHojas)
	if err != nil {
		t.Fatal(err)
	}
	var v vectoresHojas
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("sin vectores: %v", err)
	}
	return v
}

// seccionesDeVector escribe las hojas de un documento como las escriben los vectores.
func seccionesDeVector(d xdoc) []vectorDeUna {
	out := make([]vectorDeUna, len(d.hojas))
	for k := range d.hojas {
		h := &d.hojas[k]
		v := vectorDeUna{Papel: [2]float64{h.papel().ancho, h.papel().alto}, Margenes: h.papel().margenes, Formato: d.numeroDe(k).Formato}
		if h.salto != "" {
			v.Salto = &h.salto
		}
		if h.desde >= 0 {
			v.Desde = &h.desde
		}
		for clase, r := range []*vectorDeRegion{clEncabezado: &v.Encabezado, clPie: &v.Pie} {
			texto := func(primera, par bool) *string {
				p := d.regionDe(k, clase, primera, par)
				if p == nil {
					return nil
				}
				s := p.plain()
				return &s
			}
			*r = vectorDeRegion{h.distinta[clase], texto(true, false), texto(false, false), texto(false, true)}
		}
		out[k] = v
	}
	k := 0
	for _, b := range d.blocks {
		switch {
		case b.hoja > 0:
			k = b.hoja
		case b.para != nil:
			out[k].Texto = strings.TrimSpace(out[k].Texto + " " + b.para.plain())
		}
	}
	return out
}

func TestLasHojasDeUnDocumento(t *testing.T) {
	t.Parallel()
	for _, c := range leerVectoresHojas(t).Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			if got := seccionesDeVector(parseHTMLDoc(c.HTML, true)); !reflect.DeepEqual(got, c.Secciones) {
				hay, _ := json.MarshalIndent(got, "", "  ")
				quiero, _ := json.MarshalIndent(c.Secciones, "", "  ")
				t.Errorf("sale %s\nquería %s", hay, quiero)
			}
		})
	}
}

// Quien no lee por páginas ve el texto con un encabezado y un pie, y ni rastro de las marcas.
func TestLasHojasEnLoQueNoVaPorPaginas(t *testing.T) {
	t.Parallel()
	h := `<div data-sytue-page data-width="794" data-height="1123" data-margins="96 96 96 96"></div>` +
		`<div data-doc-header data-first-page-different>Acta</div><div data-doc-header="first">Portada</div><div data-doc-header="even">Pares</div><div data-doc-footer>Pie</div>` +
		`<p>uno</p><div data-sytue-hoja="impar" data-width="1123" data-height="794" data-margins="96 96 96 96" data-desde="5" contenteditable="false"></div>` +
		`<div data-doc-header>Otra</div><div data-doc-footer>Otro pie</div><p>dos</p><section data-footnotes><ol><li id="fn-1">nota</li></ol></section>`
	s := stateWithContent(t, "doc:html", h)
	md, _, _, err := Export(KindDocument, "", s, FormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(strings.Fields(string(md)), " "); got != "Acta uno dos Pie nota" {
		t.Errorf("Markdown: %q", got)
	}
	web, _, _, err := Export(KindDocument, "", s, FormatHTML)
	if err != nil {
		t.Fatal(err)
	}
	if n, m := strings.Count(string(web), atrEncabezado), strings.Count(string(web), atrPie); n != 1 || m != 1 {
		t.Errorf("HTML con %d encabezados y %d pies: %s", n, m, web)
	}
	datos, _, _, err := Export(KindDocument, "", s, FormatPDF)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	if doc.NumPaginas() != 2 {
		t.Errorf("%d páginas, quería 2", doc.NumPaginas())
	}
	if got := htmlParaLeer(`<div data-doc-footer="">P</div><p>a</p><div data-sytue-hoja="par"></div><p>b</p>`); !strings.HasSuffix(got, `<p>b</p><div data-doc-footer="">P</div>`) {
		t.Errorf("sin notas, el pie va al final: %s", got)
	}
	// Un documento sin secciones sale como salía, al byte.
	uno := `<div data-doc-header>A</div><p>x &amp; y</p><div data-doc-footer>B</div><section data-footnotes></section>`
	if got := htmlParaLeer(uno); got != uno {
		t.Errorf("ha cambiado: %s", got)
	}
}

// Lo que no cabe se corta entre bloques, y nunca justo detrás de una marca ni de sus encabezados.
func TestNoSeCortaDetrasDeUnaMarca(t *testing.T) {
	t.Parallel()
	uno, marca := `<p>uno</p>`, hojaDePrueba(saltoPagina, "")
	encabezado, dos := regionHTML(clEncabezado, varPrimera, false, "E")+regionHTML(clPie, varNormal, false, "P"), `<p>dos</p>`
	todo := regionHTML(clPie, varNormal, false, "antes") + uno + marca + encabezado + dos
	cortes := cortesDeHTML(todo)
	got := make([]string, 0, len(cortes))
	for _, c := range cortes {
		got = append(got, todo[c.pos:])
	}
	if quiero := []string{marca + encabezado + dos, ""}; !reflect.DeepEqual(got, quiero) {
		t.Errorf("se corta dejando fuera %q\nquería %q", got, quiero)
	}
}

// El saneado deja pasar la marca, su numeración y las variantes de las regiones.
func TestElSaneadoDejaLasHojas(t *testing.T) {
	t.Parallel()
	for _, c := range leerVectoresHojas(t).Casos {
		if got := seccionesDeVector(parseHTMLDoc(SanearContenido("doc:html", c.HTML), true)); !reflect.DeepEqual(got, c.Secciones) {
			t.Errorf("%s: al sanearlo cambian sus secciones", c.Nombre)
		}
	}
}
