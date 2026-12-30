// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package laminas son las formas, los gráficos y los diagramas de un documento de Docus: cada uno
// es un `<figure contenteditable="false">` con su configuración en `data-*`, que es la fuente de
// verdad, y dentro el SVG horneado (`editor/docblocks.ts` y `editor/smartart.ts`). Lo usan la app
// nativa, que las pinta y las hornea igual que la web, y los ficheros que salen y entran.
package laminas

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// Lamina es una figura del documento: una forma, un gráfico o un diagrama, uno de los tres.
type Lamina struct {
	Forma   *Forma
	Grafico *Grafico
	Smart   *SmartArt
}

// De es la de ese `<figure>`; false si no es ninguna. Su SVG no se lee.
func De(n *html.Node) (Lamina, bool) {
	if n.Type != html.ElementNode || n.DataAtom != atom.Figure || n.Namespace != "" {
		return Lamina{}, false
	}
	at := make(map[string]string, len(n.Attr))
	for _, a := range n.Attr {
		at[a.Key] = a.Val
	}
	if _, ok := at["data-shape"]; ok {
		f := SanearForma(at["data-shape-type"], at["data-w"], at["data-h"], at["data-fill"], at["data-stroke"], at["data-text"])
		return Lamina{Forma: &f}, true
	}
	if _, ok := at["data-smartart"]; ok {
		return Lamina{Smart: &SmartArt{Disposicion: SanearDisposicion(at["data-layout"]), Elementos: LeerElementos(at["data-items"])}}, true
	}
	if _, ok := at["data-chart"]; ok {
		g := leerGrafico(at)
		return Lamina{Grafico: &g}, true
	}
	return Lamina{}, false
}

// Forma es `DocShapeConfig`.
type Forma struct {
	Tipo           string
	W, H           int
	Relleno, Trazo string // Relleno puede ser 'transparent'
	Texto          string
}

// Grafico es el de una diapositiva (`DocChart`): el folio lo pinta con su misma escena.
type Grafico = figuras.Grafico

// Medidas de una forma, en px de maqueta.
const (
	AnchoForma = 320 // DEFAULT_SHAPE_W
	AltoForma  = 180 // DEFAULT_SHAPE_H
	MinForma   = 24
	MaxForma   = 1600
)

// Medidas del gráfico: el viewBox; la figura se pinta al 100 % de su ancho.
const (
	AnchoGrafico = 480
	AltoGrafico  = 300
	MaxFilasGraf = 60
	MaxColsGraf  = 12
)

// formasSueltas son las que no son del catálogo de `escena`.
var formasSueltas = []string{"rect", "ellipse", "line", "arrow", "triangle", "diamond", "pentagon", "hexagon", "star", "cylinder", "callout"}

// FormaNueva es una recién puesta, con la proporción que le toca.
func FormaNueva(tipo string) Forma {
	w, h := escena.CajaDeForma(tipo, AnchoForma, AltoForma)
	relleno := ""
	if escena.SoloLineas(tipo) {
		relleno = "transparent"
	}
	return SanearForma(tipo, strconv.FormatFloat(w, 'f', -1, 64), strconv.FormatFloat(h, 'f', -1, 64), relleno, "", "")
}

// SanearForma es `sanitizeShapeConfig` sobre los valores crudos de sus `data-*`.
func SanearForma(tipo, w, h, relleno, trazo, texto string) Forma {
	f := Forma{Tipo: "rect", W: sanearMedida(w, AnchoForma), H: sanearMedida(h, AltoForma), Relleno: "transparent", Trazo: figuras.Paleta[0], Texto: texto}
	if slices.Contains(formasSueltas, tipo) || escena.ConTrazado(tipo) {
		f.Tipo = tipo
	}
	if relleno == "transparent" || esColor(relleno) {
		f.Relleno = relleno
	}
	if d := escena.SanearDegradado(relleno); d != "" {
		f.Relleno = d
	}
	if esColor(trazo) {
		f.Trazo = trazo
	}
	return f
}

// esColor dice si es un «#RRGGBB»: los de la paleta y los que trae una forma de otro programa.
func esColor(c string) bool {
	_, ok := figuras.Contraste(c, c)
	return ok && c[0] == '#'
}

// Tinta es la del texto de la forma: la de siempre, si se lee sobre su relleno.
func (f Forma) Tinta() string { return figuras.TintaSobre(f.Relleno, figuras.Paleta[0]) }

// sanearMedida es `sanitizeSize`: entero acotado; lo que no es un número, el de por defecto.
func sanearMedida(crudo string, porDefecto int) int {
	n, err := strconv.ParseFloat(strings.TrimSpace(crudo), 64)
	if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
		return porDefecto
	}
	return int(figuras.Acotar(math.Round(n), MinForma, MaxForma))
}

// ConTexto dice si la forma lleva la capa de texto: la línea y la flecha, no.
func (f Forma) ConTexto() bool { return f.Tipo != "line" && f.Tipo != "arrow" }

// RejillaInicial es DEFAULT_CHART_GRID, con los rótulos que la web no traduce.
func RejillaInicial() [][]string {
	return [][]string{{"", "Serie 1"}, {"Ene", "10"}, {"Feb", "15"}, {"Mar", "7"}, {"Abr", "12"}}
}

// GraficoNuevo es uno recién puesto, de una de figuras.ClasesGrafico.
func GraficoNuevo(clase string) Grafico {
	g := Grafico{Tipo: "bar", Rejilla: RejillaInicial()}
	g.PonerClase(clase)
	return g
}

// leerGrafico es `leerGrafico` de la web: de lo que no conoce, lo de siempre.
func leerGrafico(at map[string]string) Grafico {
	g := SanearGrafico(at["data-chart-type"], at["data-chart-grid"])
	if v := at["data-chart-variant"]; figuras.VarianteDe[v] == g.Tipo {
		g.Variante = v
	}
	g.Titulo = at["data-chart-title"]
	g.Titulo = figuras.TituloDeGrafico(&g)
	if l := at["data-chart-legend"]; l == "bottom" || l == "right" {
		g.Leyenda = l
	}
	if _, ok := at["data-chart-labels"]; ok {
		g.Etiquetas = &ok
	}
	colores := strings.Split(at["data-chart-colors"], ",")
	colores = colores[:min(len(colores), MaxFilasGraf)]
	for i, c := range colores {
		if !esColor(c) {
			colores[i] = ""
		}
	}
	if conColor(colores) {
		g.Colores = colores
	}
	return g
}

func conColor(cs []string) bool {
	return slices.ContainsFunc(cs, func(c string) bool { return c != "" })
}

// SanearGrafico es el tipo y `parseChartGrid`: lo que no se lee cae a las barras y a la
// rejilla de arranque; la rejilla se rectangulariza y se acota.
func SanearGrafico(tipo, rejilla string) Grafico {
	g := Grafico{Tipo: "bar", Rejilla: RejillaInicial()}
	if tipo == "line" || tipo == "pie" {
		g.Tipo = tipo
	}
	var datos []any
	if err := json.Unmarshal([]byte(rejilla), &datos); err != nil || len(datos) == 0 {
		return g
	}
	filas := make([][]string, 0, min(len(datos), MaxFilasGraf))
	cols := 1
	for _, d := range datos[:min(len(datos), MaxFilasGraf)] {
		celdas, ok := d.([]any)
		if !ok {
			filas = append(filas, []string{""})
			continue
		}
		fila := make([]string, 0, min(len(celdas), MaxColsGraf))
		for _, c := range celdas[:min(len(celdas), MaxColsGraf)] {
			fila = append(fila, cadenaJS(c))
		}
		filas = append(filas, fila)
		cols = max(cols, len(fila))
	}
	for i, f := range filas {
		for len(f) < cols {
			f = append(f, "")
		}
		filas[i] = f
	}
	g.Rejilla = filas
	return g
}

// cadenaJS es `String(c ?? ”)` para lo que trae un JSON.
func cadenaJS(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	}
	return "[object Object]" // ponytail: un objeto o una lista dentro de una celda, como `String({})`
}

var escapar = html.EscapeString

// HTML es `shapeFigureHtml`: la figura con su configuración y el SVG horneado. `aria` es
// `shape.aria` ya traducido, con el nombre de la forma.
func (f Forma) HTML(aria string) string {
	return fmt.Sprintf(`<figure data-shape data-shape-type="%s" data-w="%d" data-h="%d" data-fill="%s" data-stroke="%s" data-text="%s" `+
		`contenteditable="false" style="display:block;margin:1em auto;width:%dpx;max-width:100%%">%s</figure>`,
		escapar(f.Tipo), f.W, f.H, escapar(f.Relleno), escapar(f.Trazo), escapar(f.Texto), f.W, f.svgWeb(aria))
}

// svgWeb es `shapeSvg`.
func (f Forma) svgWeb(aria string) string {
	w, h := figuras.N2(float64(f.W)), figuras.N2(float64(f.H))
	if t := strings.TrimSpace(f.Texto); t != "" {
		aria += " — " + t
	}
	texto := ""
	if f.ConTexto() && strings.TrimSpace(f.Texto) != "" {
		texto = fmt.Sprintf(`<foreignObject x="0" y="0" width="%s" height="%s"><div xmlns="http://www.w3.org/1999/xhtml" style="`+
			`box-sizing:border-box;width:100%%;height:100%%;display:flex;align-items:center;justify-content:center;text-align:center;`+
			`padding:6px 10px;font-family:var(--font-sans,Inter,sans-serif);font-size:%spx;font-weight:500;line-height:1.2;`+
			`color:%s;overflow:hidden;word-break:break-word">%s</div></foreignObject>`,
			w, h, figuras.N2(f.LetraTexto()), f.Tinta(), escapar(f.Texto))
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="100%%" preserveAspectRatio="none" `+
		`style="display:block;width:100%%;height:auto" role="img" aria-label="%s">%s%s</svg>`, w, h, escapar(aria), f.geometria(true), texto)
}

// LetraTexto es el `font-size` del texto de la forma.
func (f Forma) LetraTexto() float64 {
	return figuras.Acotar(min(float64(f.H)*0.16, float64(f.W)*0.1), 9, 28)
}

// SVG es la forma sola, sin el texto, para pintarla: `oksvg` no sabe de foreignObject.
func (f Forma) SVG() []byte {
	w, h := figuras.N2(float64(f.W)), figuras.N2(float64(f.H))
	return []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + w + " " + h + `" width="` + w + `" height="` + h + `">` +
		f.geometria(false) + `</svg>`)
}

// geometria es `shapeGeometrySvg`. Para pintarla, 'transparent' va como `none`: es lo
// mismo para el navegador y lo único que entiende `oksvg`.
func (f Forma) geometria(web bool) string {
	w, h := float64(f.W), float64(f.H)
	fill, stroke := escena.PinturaDe(f.Relleno), f.Trazo
	if fill == "transparent" && !web {
		fill = "none"
	}
	n2 := figuras.N2
	var b strings.Builder
	if f.ConTexto() {
		b.WriteString(escena.DefsDegradado(f.Relleno))
	}
	if pts := figuras.Vertices(f.Tipo, w, h); len(pts) > 0 {
		fmt.Fprintf(&b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="2" stroke-linejoin="round"/>`, figuras.PuntosSVG(pts), fill, stroke)
		return b.String()
	}
	if cuerpo, lineas, ok := escena.TrazadoDeForma(f.Tipo, w, h); ok {
		const trazo = `stroke="%s" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`
		if cuerpo != "" {
			fmt.Fprintf(&b, `<path d="%s" fill="%s" `+trazo, cuerpo, fill, stroke)
		}
		if lineas != "" {
			fmt.Fprintf(&b, `<path d="%s" fill="none" `+trazo, lineas, stroke)
		}
		return b.String()
	}
	switch f.Tipo {
	case "cylinder":
		d := figuras.MedidasCilindro(w, h)
		fmt.Fprintf(&b, `<path d="%s" fill="%s" stroke="%s" stroke-width="2" stroke-linejoin="round"/>`+
			`<path d="%s" fill="none" stroke="%s" stroke-width="2" stroke-linecap="round"/>`, d.Cuerpo(), fill, stroke, d.Costura(), stroke)
	case "ellipse":
		fmt.Fprintf(&b, `<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" stroke="%s" stroke-width="2"/>`,
			n2(w/2), n2(h/2), n2(max(1, w/2-1)), n2(max(1, h/2-1)), fill, stroke)
	case "line", "arrow":
		y := n2(h / 2)
		fmt.Fprintf(&b, `<line x1="2" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="3" stroke-linecap="round"/>`, y, n2(w-2), y, stroke)
		if f.Tipo == "arrow" {
			fmt.Fprintf(&b, `<path d="M%s %s L%s %s L%s %s" fill="none" stroke="%s" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>`,
				n2(w-14), n2(h/2-7), n2(w-2), y, n2(w-14), n2(h/2+7), stroke)
		}
	default:
		fmt.Fprintf(&b, `<rect x="1" y="1" width="%s" height="%s" rx="%s" fill="%s" stroke="%s" stroke-width="2"/>`,
			n2(max(1, w-2)), n2(max(1, h-2)), n2(figuras.Acotar(min(w, h)*0.04, 0, 8)), fill, stroke)
	}
	return b.String()
}

// TextosGrafico son los del gráfico que se hornea, ya traducidos: `slides.chart.aria` y
// `slides.chart.noData`. Vacíos, en español.
type TextosGrafico struct{ Aria, SinDatos string }

// HTMLDeGrafico es `chartFigureHtml`.
func HTMLDeGrafico(g *Grafico, t TextosGrafico) string {
	var rejilla bytes.Buffer
	enc := json.NewEncoder(&rejilla)
	enc.SetEscapeHTML(false)  // JSON.stringify no escapa `<`, `>` ni `&`
	_ = enc.Encode(g.Rejilla) //nolint:errcheck // una [][]string siempre se codifica
	var b strings.Builder
	atributo := func(nombre, valor string) { b.WriteString(" data-chart-" + nombre + `="` + escapar(valor) + `"`) }
	b.WriteString(`<figure data-chart`)
	atributo("type", g.Tipo)
	atributo("grid", strings.TrimSuffix(rejilla.String(), "\n"))
	if clase := figuras.ClaseGrafico(g); clase != g.Tipo {
		atributo("variant", clase)
	}
	titulo := figuras.TituloDeGrafico(g)
	if titulo != "" {
		atributo("title", titulo)
	}
	if g.Leyenda != "" {
		atributo("legend", g.Leyenda)
	}
	if g.ConEtiquetas() {
		atributo("labels", "")
	}
	if conColor(g.Colores) {
		atributo("colors", strings.Join(g.Colores, ","))
	}
	aria := cmp.Or(t.Aria, "Gráfico")
	if titulo != "" {
		aria += ": " + titulo
	}
	e := figuras.EscenaDeGrafico(g, AnchoGrafico, AltoGrafico)
	marcas := e.MarcasHTML()
	if e.Vacia {
		marcas = fmt.Sprintf(`<text x="%d" y="%d" text-anchor="middle" dominant-baseline="middle" fill="%s" font-family="var(--font-sans,Inter,sans-serif)" `+
			`font-size="14">%s</text>`, AnchoGrafico/2, AltoGrafico/2, figuras.Apagado, escapar(cmp.Or(t.SinDatos, avisoSinDatos)))
	}
	fmt.Fprintf(&b, ` contenteditable="false" style="display:block;margin:1em auto;width:480px;max-width:100%%">`+
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="100%%" style="display:block;width:100%%;height:auto" role="img" aria-label="%s">%s</svg></figure>`,
		AnchoGrafico, AltoGrafico, escapar(aria), marcas)
	return b.String()
}

const avisoSinDatos = "Sin datos numéricos: edita los datos del gráfico"

// PintarGrafico es el gráfico para pintarlo: las marcas en SVG y los rótulos aparte, que `oksvg`
// no pinta texto. El título y los valores van con `tinta`; sin datos, `sinDatos` en el centro.
func PintarGrafico(g *Grafico, tinta, sinDatos string) ([]byte, []figuras.Rotulo) {
	e := figuras.EscenaDeGrafico(g, AnchoGrafico, AltoGrafico)
	rotulos := e.Rotulos(tinta)
	if e.Vacia { // `dominant-baseline="middle"`: la línea base, a un tercio de la letra bajo el centro
		rotulos = []figuras.Rotulo{{
			Texto: cmp.Or(sinDatos, avisoSinDatos), X: AnchoGrafico / 2, Y: AltoGrafico/2 + 14*0.35,
			Tam: 14, Ancla: figuras.AnclaMedio, Color: figuras.Apagado,
		}}
	}
	return e.SVG(AnchoGrafico, AltoGrafico), rotulos
}
