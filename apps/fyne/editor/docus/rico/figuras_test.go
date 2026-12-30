// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/laminas"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// formaDeLaWeb es una forma como la deja el navegador en `innerHTML` tras `shapeFigureHtml`.
const formaDeLaWeb = `<p>Antes</p><figure data-shape="" data-shape-type="ellipse" data-w="300" data-h="160" data-fill="#2563EB" ` +
	`data-stroke="#0A0A0A" data-text="Etiqueta" contenteditable="false" style="display:block;margin:1em auto;width:300px;max-width:100%">` +
	`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 300 160" width="100%" preserveAspectRatio="none" ` +
	`style="display:block;width:100%;height:auto" role="img" aria-label="Forma elipse — Etiqueta">` +
	`<ellipse cx="150" cy="80" rx="149" ry="79" fill="#2563EB" stroke="#0A0A0A" stroke-width="2"></ellipse>` +
	`<foreignObject x="0" y="0" width="300" height="160"><div xmlns="http://www.w3.org/1999/xhtml" style="display:flex">Etiqueta</div>` +
	`</foreignObject></svg></figure><p><br></p>`

// TestLaFiguraDeLaWebVuelveTalCual: una forma escrita en la web se entiende, vuelve byte a
// byte sin leer su SVG y es UN bloque que no es de texto, con su configuración. Se vio en
// ROJO sin saltarse los hijos de la figura al entender: el `<svg>` la dejaba en solo lectura.
func TestLaFiguraDeLaWebVuelveTalCual(t *testing.T) {
	d := Parse(formaDeLaWeb)
	if !d.Editable() || d.HTML() != formaDeLaWeb || !d.Guardable() {
		t.Fatalf("no se entiende (%v) o no vuelve igual:\n%s", d.NoEntendido(), d.HTML())
	}
	bs := d.Bloques()
	if len(bs) != 3 || bs[1].Tipo != Figura || bs[1].Tipo.EsTexto() || bs[1].Ilustracion.Forma == nil {
		t.Fatalf("bloques: %+v", bs)
	}
	if got := *bs[1].Ilustracion.Forma; got != (laminas.Forma{Tipo: "ellipse", W: 300, H: 160, Relleno: "#2563EB", Trazo: "#0A0A0A", Texto: "Etiqueta"}) {
		t.Errorf("la forma leída: %+v", got)
	}
	if Parse(`<ul><li>` + strings.TrimPrefix(strings.TrimSuffix(formaDeLaWeb, `<p><br></p>`), `<p>Antes</p>`) + `</li></ul>`).Editable() {
		t.Error("una figura dentro de una lista no se entiende")
	}
	// Borrar hacia atrás desde el párrafo de detrás se la lleva, como una regla.
	if _, _, ok := d.Fundir(bs, 2); !ok || strings.Contains(d.HTML(), "<figure") {
		t.Errorf("Retroceso tras la figura: %s", d.HTML())
	}
}

// TestLasFormasSonLasDeLaWeb son los vectores de `docs-blocks.test.ts`: el saneado, el
// HTML con sus `data-*` y el SVG, sin capa de texto en la línea y la flecha, y escapado.
func TestLasFormasSonLasDeLaWeb(t *testing.T) {
	if f := laminas.SanearForma("inventada", "10", "99999", "#12345", "transparent", ""); f.Tipo != "rect" || f.W != 24 || f.H != 1600 ||
		f.Relleno != "transparent" || f.Trazo != "#0A0A0A" {
		t.Errorf("saneado: %+v", f)
	}
	for relleno, tinta := range map[string]string{
		"transparent": "#0A0A0A", "#FFFFFF": "#0A0A0A", "#2563EB": "#0A0A0A", "#475569": "#FFFFFF", "#0A0A0A": "#FFFFFF", "#123456": "#FFFFFF",
	} {
		f := laminas.SanearForma("rect", "", "", relleno, "", "Fase 1")
		if f.Relleno != relleno || f.Tinta() != tinta || !strings.Contains(f.HTML(""), ";color:"+tinta) {
			t.Errorf("%s: %+v, tinta %s", relleno, f, f.Tinta())
		}
	}
	if f := laminas.SanearForma("star", "abc", "240", "#2563EB", "#DC2626", "x"); f.W != laminas.AnchoForma || f.H != 240 || f.Relleno != "#2563EB" || f.Trazo != "#DC2626" {
		t.Errorf("saneado: %+v", f)
	}
	f := laminas.Forma{Tipo: "ellipse", W: 300, H: 160, Relleno: "#2563EB", Trazo: "#0A0A0A", Texto: "Etiqueta"}
	h := f.HTML("Forma elipse")
	for _, quiero := range []string{`data-shape-type="ellipse"`, `data-w="300"`, `data-h="160"`, `data-fill="#2563EB"`, `contenteditable="false"`, "<ellipse", "Etiqueta", "foreignObject"} {
		if !strings.Contains(h, quiero) {
			t.Errorf("el HTML no lleva %q: %s", quiero, h)
		}
	}
	for tipo, quiero := range map[string]string{"star": "<polygon", "triangle": "<polygon", "cylinder": "<path", "rect": "<rect", "arrow": "<line"} {
		f.Tipo = tipo
		if s := f.HTML(""); !strings.Contains(s, quiero) || (tipo == "arrow") == strings.Contains(s, "foreignObject") {
			t.Errorf("%s: %s", tipo, s)
		}
	}
	f.Tipo, f.Texto = "rect", `<script>alert(1)</script> & co`
	if s := f.HTML(""); strings.Contains(s, "<script>") || !strings.Contains(s, "&lt;script&gt;") || !strings.Contains(s, "&amp;") {
		t.Errorf("sin escapar: %s", s)
	}
	f.Relleno = "transparent"
	if s := string(f.SVG()); !strings.Contains(s, `fill="none"`) || strings.Contains(s, "foreignObject") {
		t.Errorf("el SVG para pintar: %s", s)
	}
}

// TestCadaFormaDeLaGaleriaEsLaDeLaWeb: recién puesta tiene su proporción y su dibujo, byte a byte.
func TestCadaFormaDeLaGaleriaEsLaDeLaWeb(t *testing.T) {
	var casos []struct{ Forma, Relleno, HTML string }
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-formas.json")), &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) < 62 {
		t.Fatalf("faltan formas: %d", len(casos))
	}
	for _, c := range casos {
		f := laminas.FormaNueva(c.Forma)
		f.Texto = "Fase 1"
		if c.Relleno != "" {
			f.Relleno = c.Relleno
		}
		if g := strings.Replace(f.HTML(""), ` aria-label=" — Fase 1"`, "", 1); g != c.HTML {
			t.Errorf("%s:\n sale   %s\n la web %s", c.Forma, g, c.HTML)
		}
	}
}

// TestElGraficoVuelve: el saneado de la rejilla, que va y vuelve por `data-chart-grid`. Que la
// figura es la de la web lo mira `laminas_test.go`.
func TestElGraficoVuelve(t *testing.T) {
	if g := laminas.SanearGrafico("scatter", "no es json"); g.Tipo != "bar" || !slices.EqualFunc(g.Rejilla, laminas.RejillaInicial(), slices.Equal) {
		t.Errorf("saneado: %+v", g)
	}
	if g := laminas.SanearGrafico("pie", `[["a",1],["b"],5]`); g.Tipo != "pie" || !slices.EqualFunc(g.Rejilla, [][]string{{"a", "1"}, {"b", ""}, {"", ""}}, slices.Equal) {
		t.Errorf("rectangularizada: %+v", g.Rejilla)
	}
	g := laminas.GraficoNuevo("doughnut")
	g.Rejilla[1][0], g.Titulo, g.Leyenda = `Ene <&>`, "Cuotas «2026»", "right"
	d := Parse(`<p>a</p>`)
	if _, ok := d.InsertarHTML(d.Bloques(), 0, 1, laminas.HTMLDeGrafico(&g, laminas.TextosGrafico{})+`<p><br></p>`); !ok || !d.Guardable() {
		t.Fatalf("no se inserta o no se guarda: %v", d.NoEntendido())
	}
	otra := Parse(d.HTML())
	bs := otra.Bloques()
	if !otra.Editable() || otra.HTML() != d.HTML() || len(bs) != 3 || bs[1].Ilustracion == nil || bs[1].Ilustracion.Grafico == nil {
		t.Fatalf("no vuelve: %s", d.HTML())
	}
	if got := *bs[1].Ilustracion.Grafico; !reflect.DeepEqual(got, g) {
		t.Errorf("releído: %+v", got)
	}
	svg, rotulos := laminas.PintarGrafico(&g, "#0A0A0A", "")
	if strings.Contains(string(svg), "<text") || len(rotulos) != 5 || rotulos[0].Color != "#0A0A0A" {
		t.Errorf("para pintar: %v", rotulos)
	}
	vacio := laminas.Grafico{Tipo: "pie", Rejilla: [][]string{{"", "S"}, {"a", "0"}}}
	if _, r := laminas.PintarGrafico(&vacio, "", "Nada"); len(r) != 1 || r[0].Texto != "Nada" {
		t.Errorf("una tarta sin positivos es el aviso: %v", r)
	}
}
