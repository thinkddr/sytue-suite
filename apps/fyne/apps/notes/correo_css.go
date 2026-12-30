// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"errors"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// EL ESTILO DE UN CORREO: lo que el navegador calcula para cada elemento, con la hoja de
// serie de Chromium y la base que pone la web (`HtmlBody` de MessageReader.tsx: 15 px con
// interlínea 1,6). Las longitudes van en px de CSS; la maquetación las lleva a su escala.

// Los tamaños de la base de la web.
const (
	tamCorreo   float32 = 15
	lineaCorreo float32 = 1.6
	remCorreo   float32 = 16
)

// medidaCSS es una longitud: sin decir, en px, en tanto por ciento o `auto`.
type medidaCSS struct {
	v float32
	u unidadCSS
}

type unidadCSS uint8

const (
	sinMedida unidadCSS = iota
	enPx
	enCiento
	enAuto
)

func pxCSS(v float32) medidaCSS { return medidaCSS{v, enPx} }

// de es la medida sobre `base`; `auto` y sin decir, cero.
func (m medidaCSS) de(base, k float32) float32 {
	switch m.u {
	case enPx:
		return m.v * k
	case enCiento:
		return m.v * base / 100
	case sinMedida, enAuto:
	}
	return 0
}

// tintaCorreo es un color y de quién es: la tinta de la web para el correo, la de sus
// enlaces o la que trae el propio correo. Las dos primeras dependen del tema.
type tintaCorreo struct {
	c  color.NRGBA
	de origenTinta
}

type origenTinta uint8

const (
	tintaBase origenTinta = iota
	tintaEnlace
	tintaPropia
)

func propia(c color.NRGBA) tintaCorreo { return tintaCorreo{c, tintaPropia} }

type bordeCorreo struct {
	an   float32
	tipo string // solid, dashed, dotted…; vacío o none, no se pinta
	c    tintaCorreo
	hay  bool // el color está dicho; si no, el de la tinta
}

func (b bordeCorreo) visible() bool {
	return b.an > 0 && b.tipo != "" && b.tipo != "none" && b.tipo != "hidden"
}

// Los lados, en el orden de CSS.
const (
	ladoArriba = iota
	ladoDerecha
	ladoAbajo
	ladoIzquierda
)

var ladosCSS = [4]string{"top", "right", "bottom", "left"}

// estiloCorreo es el estilo calculado de un elemento.
type estiloCorreo struct {
	heredadoCorreo

	display, flota string
	fondo          color.NRGBA
	fondos         *fondosCorreo // los que llevan imagen (correo_fondo.go)
	margen         [4]medidaCSS
	relleno        [4]medidaCSS
	borde          [4]bordeCorreo
	radio          [4]float32 // desde arriba a la izquierda, como `border-radius`
	ancho, alto    medidaCSS
	maxAncho       medidaCSS
	minAncho       medidaCSS
	minAlto        medidaCSS
	cajaBorde      bool   // `box-sizing: border-box`
	vertical       string // `vertical-align` del elemento
	// De una tabla: `border-spacing` y `border-collapse`, y el relleno que da a sus celdas
	// su `cellpadding`.
	hueco    [2]float32
	junta    bool
	celdaPad medidaCSS
	celdaBor bool
	// Lo que dice de `flex` y `grid`, como contenedor y como pieza (correo_flex.go).
	flex  *contenedorFlex
	pieza *piezaFlex
}

// heredadoCorreo es lo que un elemento le pasa a los de dentro.
type heredadoCorreo struct {
	tinta     tintaCorreo
	tam       float32
	linea     float32 // sobre el tamaño de la letra o, con lineaPx, en px
	lineaPx   bool
	peso      ui.Peso
	cursiva   bool
	mono      bool
	subrayado bool
	tachado   bool
	alinear   string
	// alinearCajas es el `text-align: -webkit-center` de un `align="center"` o un `<center>`:
	// centra también las cajas de dentro, y el `text-align` corriente solo el texto.
	alinearCajas bool
	mayus        string
	blancos      string // `white-space`
	href         string
	lista        string // `list-style-type`
	bajar        float32
	// entreLetras y entrePalabras son `letter-spacing` y `word-spacing`, en px.
	entreLetras, entrePalabras float32

	luz *luzCorreo // quien no se deja dar la vuelta de noche; nil, nadie
}

// estiloBaseCorreo es el del `<body>` de la web.
func estiloBaseCorreo() estiloCorreo {
	return estiloCorreo{
		heredadoCorreo: heredadoCorreo{tam: tamCorreo, linea: lineaCorreo},
		display:        "block",
	}
}

// Lo que un elemento es sin decir nada.
var (
	bloquesCorreo = conjuntoDe("address", "article", "aside", "blockquote", "body", "center", "dd", "div", "dl",
		"dt", "fieldset", "figcaption", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header",
		"hr", "li", "main", "nav", "ol", "p", "pre", "section", "ul", "details", "summary")
	titulosCorreo = map[string][2]float32{ // tamaño y márgenes, en em
		"h1": {2, 0.67}, "h2": {1.5, 0.83}, "h3": {1.17, 1}, "h4": {1, 1.33}, "h5": {0.83, 1.67}, "h6": {0.67, 2.33},
	}
)

func conjuntoDe(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// hijo es el estilo de `n` dentro de un elemento de estilo `p`: lo que hereda, lo de la hoja
// del navegador, sus atributos y su `style`, en ese orden.
func (p estiloCorreo) hijo(n *html.Node) estiloCorreo {
	e := estiloCorreo{heredadoCorreo: p.heredadoCorreo, display: "inline"}
	if n.Data == "td" || n.Data == "th" || n.Data == "tr" || n.Data == "tbody" || n.Data == "thead" || n.Data == "tfoot" {
		e.vertical = p.vertical // la hoja de serie: `vertical-align: inherit`
		e.celdaPad, e.celdaBor = p.celdaPad, p.celdaBor
	}
	aire := e.deSerie(n, p)
	e.atributos(n)
	subrayado, tachado := e.subrayado, e.tachado
	e.subrayado, e.tachado = p.subrayado, p.tachado
	decls := declaraciones(atributo(n, "style"))
	for _, d := range decls { // el tamaño, lo primero: lo demás puede ir en `em`
		if d[0] == "font-size" {
			e.tam = tamanoCorreo(d[1], p.tam)
		}
	}
	if aire > 0 {
		// Los márgenes de serie van en `em` de la letra del propio elemento.
		e.margen[ladoArriba], e.margen[ladoAbajo] = pxCSS(aire*e.tam), pxCSS(aire*e.tam)
	}
	deco := decoracion{subrayado && !p.subrayado, tachado && !p.tachado}
	for _, d := range decls {
		e.declarar(d[0], d[1], p, &deco)
	}
	e.subrayado, e.tachado = p.subrayado || deco.subrayado, p.tachado || deco.tachado
	e.cerrarFondos()
	return e
}

// decoracion es la raya propia de un elemento: `text-decoration: none` quita la suya, no la
// de quien lo envuelve.
type decoracion struct{ subrayado, tachado bool }

// deSerie es la hoja de estilo de Chromium para `n`. Devuelve su margen de arriba y de abajo, en
// `em`.
//
//nolint:gocyclo // es la hoja del navegador: una rama por etiqueta.
func (e *estiloCorreo) deSerie(n *html.Node, p estiloCorreo) (aire float32) {
	if bloquesCorreo[n.Data] {
		e.display = "block"
	}
	switch n.Data {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		t := titulosCorreo[n.Data]
		e.tam, e.peso = p.tam*t[0], ui.Negrita
		aire = t[1]
	case "p", "dl":
		aire = 1
	case "blockquote", "figure":
		aire = 1
		e.margen[ladoIzquierda], e.margen[ladoDerecha] = pxCSS(40), pxCSS(40)
	case "dd":
		e.margen[ladoIzquierda] = pxCSS(40)
	case "ul", "ol":
		if !enLista(n) {
			aire = 1
		}
		e.relleno[ladoIzquierda] = pxCSS(40)
		e.lista = "decimal"
		if n.Data == "ul" {
			e.lista = [...]string{"disc", "circle", "square"}[min(hondoLista(n), 2)]
		}
	case "pre":
		aire = 1
		e.mono, e.blancos = true, "pre"
	case "hr":
		aire = 0.5
		e.margen[ladoIzquierda], e.margen[ladoDerecha] = medidaCSS{u: enAuto}, medidaCSS{u: enAuto}
		// `1px inset` en gris, tal como lo pinta Chromium.
		oscuro, claro := color.NRGBA{0x9a, 0x9a, 0x9a, 0xff}, color.NRGBA{0xee, 0xee, 0xee, 0xff}
		for i, c := range [4]color.NRGBA{oscuro, claro, claro, oscuro} {
			e.borde[i] = bordeCorreo{1, "solid", propia(c), true}
		}
	case "center":
		e.alinear, e.alinearCajas = "center", true
	case "b", "strong", "th":
		e.peso = ui.Negrita
	case "i", "em", "cite", "var", "dfn", "address":
		e.cursiva = true
	case "u", "ins":
		e.subrayado = true
	case "s", "strike", "del":
		e.tachado = true
	case "code", "tt", "kbd", "samp":
		e.mono = true
	case "small":
		e.tam = p.tam / 1.2
	case "big":
		e.tam = p.tam * 1.2
	case "mark":
		e.fondo, e.tinta = color.NRGBA{0xff, 0xff, 0, 0xff}, propia(color.NRGBA{A: 0xff})
	case "sub", "sup":
		// `font-size: smaller` y la base corrida un quinto o un tercio de la letra de fuera.
		e.tam = p.tam / 1.2
		if n.Data == "sub" {
			e.bajar = p.bajar + p.tam/5
		} else {
			e.bajar = p.bajar - p.tam/3
		}
	case "a":
		if e.href = atributo(n, "href"); e.href != "" {
			e.tinta, e.subrayado = tintaCorreo{de: tintaEnlace}, true
		}
	case "table":
		e.display, e.hueco, e.celdaPad, e.vertical = "table", [2]float32{2, 2}, pxCSS(1), "middle"
		if e.alinearCajas {
			// Una tabla no hereda el `align` de quien la lleva: la centra a ella, y su texto
			// vuelve a la izquierda. El `text-align` corriente, sí.
			e.alinear, e.alinearCajas = "", false
		}
	}
	if n.Data == "td" || n.Data == "th" {
		e.display = "table-cell"
	}
	if n.Data == "th" && p.alinear == "" {
		// `text-align: -internal-center`: centrada si nadie ha dicho otra cosa.
		e.alinear = "center"
	}
	return aire
}

func enLista(n *html.Node) bool { return hondoLista(n) > 0 }

// hondoLista es cuántas listas hay por encima de `n`.
func hondoLista(n *html.Node) int {
	h := 0
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Data == "ul" || p.Data == "ol" {
			h++
		}
	}
	return h
}

// atributos son los de presentación, que pierden contra cualquier `style`.
func (e *estiloCorreo) atributos(n *html.Node) {
	if v, ok := medidaAtributo(atributo(n, "width")); ok {
		e.ancho = v
	}
	if v, ok := medidaAtributo(atributo(n, "height")); ok {
		e.alto = v
	}
	if c, ok := tokens.ParseColor(atributo(n, "bgcolor")); ok {
		e.fondo = c
	}
	if v := strings.ToLower(atributo(n, "valign")); v != "" {
		e.vertical = v
	}
	if tiene(n, "nowrap") {
		e.blancos = "nowrap"
	}
	al := strings.ToLower(strings.TrimSpace(atributo(n, "align")))
	switch {
	case n.Data == "table":
		e.atributosTabla(n, al)
	case n.Data == "img" || n.Data == "hr":
		switch al {
		case "left", "right":
			if n.Data == "img" {
				e.flota = al
			}
		case "middle", "top":
			e.vertical = al
		}
	case al == "center" || al == "left" || al == "right" || al == "middle":
		if al == "middle" {
			al = "center"
		}
		e.alinear, e.alinearCajas = al, true
	}
	if n.Data == "td" || n.Data == "th" {
		e.relleno = [4]medidaCSS{e.celdaPad, e.celdaPad, e.celdaPad, e.celdaPad}
		if e.celdaBor {
			e.borde = bordeParejo(bordeCorreo{an: 1, tipo: "solid"})
		}
	}
}

func bordeParejo(b bordeCorreo) [4]bordeCorreo { return [4]bordeCorreo{b, b, b, b} }

// atributosTabla son los de `<table>`: el `align` coloca la tabla y no toca su texto.
func (e *estiloCorreo) atributosTabla(n *html.Node, al string) {
	switch al {
	case "center":
		e.margen[ladoIzquierda], e.margen[ladoDerecha] = medidaCSS{u: enAuto}, medidaCSS{u: enAuto}
	case "left", "right":
		e.flota = al
	}
	if v, ok := medidaAtributo(atributo(n, "cellspacing")); ok {
		e.hueco = [2]float32{v.v, v.v}
	}
	if v, ok := medidaAtributo(atributo(n, "cellpadding")); ok {
		e.celdaPad = pxCSS(v.v)
	}
	if tiene(n, "border") {
		v, ok := medidaAtributo(atributo(n, "border"))
		if !ok {
			v = pxCSS(1)
		}
		if e.celdaBor = v.v > 0; e.celdaBor {
			e.borde = bordeParejo(bordeCorreo{an: v.v, tipo: "solid"})
		}
	}
}

// medidaAtributo lee `600`, `600px` o `50%`.
func medidaAtributo(s string) (medidaCSS, bool) {
	s = strings.TrimSpace(s)
	n := strings.IndexFunc(s, func(r rune) bool { return (r < '0' || r > '9') && r != '.' })
	if n < 0 {
		n = len(s)
	}
	f, ok := numeroCSS(s[:n])
	if !ok {
		return medidaCSS{}, false
	}
	if strings.HasPrefix(s[n:], "%") {
		return medidaCSS{f, enCiento}, true
	}
	return pxCSS(f), true
}

// declaraciones parte un `style` en propiedad y valor, sin los `!important`: el saneador ya
// lo ha ordenado, y la última manda.
func declaraciones(estilo string) [][2]string {
	var out [][2]string
	for _, d := range PartirCSS(estilo, ';') {
		p, v, ok := strings.Cut(d, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if n := len(v) - len("!important"); n > 0 && strings.EqualFold(v[n:], "!important") {
			v = strings.TrimSpace(v[:n])
		}
		if v != "" {
			out = append(out, [2]string{strings.ToLower(strings.TrimSpace(p)), v})
		}
	}
	return out
}

// declarar aplica una declaración. Lo que no se entiende se deja como estaba, igual que hace
// el navegador.
//
//nolint:gocyclo // un caso por propiedad.
func (e *estiloCorreo) declarar(prop, valor string, p estiloCorreo, deco *decoracion) {
	v := strings.ToLower(valor)
	if v == "inherit" {
		e.heredar(prop, p)
		return
	}
	switch prop {
	case "display":
		e.display = v
	case "float":
		e.flota = ""
		if v == "left" || v == "right" {
			e.flota = v
		}
	case "color":
		if c, ok := tokens.ParseColor(valor); ok {
			e.tinta = propia(c)
		}
	case "background-color", "background", "background-image", "background-size", "background-position", "background-repeat",
		"background-clip", "-webkit-background-clip":
		e.declararFondo(prop, valor)
	case "font-family":
		e.mono = monoespaciada(v)
	case "font-weight":
		e.peso = pesoCorreo(v, p.peso)
	case "font-style":
		e.cursiva = v == "italic" || v == "oblique"
	case "line-height":
		e.interlinea(v)
	case "text-align":
		e.alinearA(v)
	case "letter-spacing":
		e.separar(&e.entreLetras, v)
	case "word-spacing":
		e.separar(&e.entrePalabras, v)
	case "text-decoration", "text-decoration-line":
		deco.subrayado, deco.tachado = strings.Contains(v, "underline"), strings.Contains(v, "line-through")
	case "text-transform":
		e.mayus = v
	case "white-space":
		e.blancos = v
	case "vertical-align":
		e.vertical = v
		e.correrBase(v, p)
	case "list-style", "list-style-type":
		e.marcaLista(v)
	case "box-sizing":
		e.cajaBorde = v == "border-box"
	case "border-collapse":
		e.junta = v == "collapse"
	case "border-spacing":
		e.separacion(v)
	default:
		if !e.declararFlex(prop, v) {
			e.declararCaja(prop, valor)
		}
	}
}

// heredar es el valor `inherit` de lo que no se hereda solo.
func (e *estiloCorreo) heredar(prop string, p estiloCorreo) {
	switch prop {
	case "color":
		e.tinta = p.tinta
	case "background-color":
		e.fondo = p.fondo
	case "font-weight":
		e.peso = p.peso
	case "text-align":
		e.alinear, e.alinearCajas = p.alinear, p.alinearCajas
	}
}

func (e *estiloCorreo) alinearA(v string) {
	v, cajas := strings.CutPrefix(v, "-webkit-")
	switch v {
	case "center", "left", "right":
		e.alinear, e.alinearCajas = v, cajas
	case "justify":
		e.alinear, e.alinearCajas = v, false
	case "start":
		e.alinear, e.alinearCajas = "left", false
	case "end":
		e.alinear, e.alinearCajas = "right", false
	}
}

// separar es el valor de `letter-spacing` o `word-spacing`. Lo disparatado se queda en un cuarto de
// letra hacia atrás, que ya las monta, y en diez hacia delante.
func (e *estiloCorreo) separar(donde *float32, v string) {
	if v == "normal" {
		*donde = 0
	} else if m, ok := medidaCSSDe(v, e.tam); ok && m.u == enPx {
		*donde = min(max(m.v, -0.25*e.tam), 10*e.tam)
	}
}

func (e *estiloCorreo) interlinea(v string) {
	if v == "normal" {
		e.linea, e.lineaPx = cajaLetra, false
		return
	}
	if f, ok := numeroCSS(v); ok {
		if f >= 0 {
			e.linea, e.lineaPx = f, false
		}
		return
	}
	switch m, ok := medidaCSSDe(v, e.tam); {
	case !ok:
	case m.u == enCiento:
		e.linea, e.lineaPx = m.v*e.tam/100, true
	case m.u == enPx:
		e.linea, e.lineaPx = m.v, true
	}
}

func (e *estiloCorreo) correrBase(v string, p estiloCorreo) {
	switch v {
	case "super":
		e.bajar = p.bajar - p.tam/3
	case "sub":
		e.bajar = p.bajar + p.tam/5
	case "baseline":
		e.bajar = p.bajar
	}
}

func (e *estiloCorreo) marcaLista(v string) {
	for tok := range strings.FieldsSeq(v) {
		switch tok {
		case "none", "disc", "circle", "square", "decimal", "lower-alpha", "lower-latin", "upper-alpha", "upper-latin", "lower-roman", "upper-roman":
			e.lista = tok
		}
	}
}

func (e *estiloCorreo) separacion(v string) {
	f := strings.Fields(v)
	for i := range e.hueco {
		if len(f) > 0 {
			if m, ok := medidaCSSDe(f[min(i, len(f)-1)], e.tam); ok && m.u == enPx {
				e.hueco[i] = m.v
			}
		}
	}
}

// declararCaja son las propiedades de la caja, con sus atajos.
func (e *estiloCorreo) declararCaja(prop, valor string) {
	uno := func(m *medidaCSS) {
		if v, ok := medidaCSSDe(valor, e.tam); ok {
			*m = v
		} else if strings.EqualFold(valor, "none") {
			*m = medidaCSS{}
		}
	}
	switch prop {
	case "width":
		uno(&e.ancho)
	case "height":
		uno(&e.alto)
	case "max-width":
		uno(&e.maxAncho)
	case "min-width":
		uno(&e.minAncho)
	case "min-height":
		uno(&e.minAlto)
	case "margin":
		cuatro(valor, e.tam, &e.margen)
	case "padding":
		cuatro(valor, e.tam, &e.relleno)
	case "border-radius":
		e.redondear(valor)
	default:
		if l, ok := strings.CutPrefix(prop, "margin-"); ok {
			if i := slices.Index(ladosCSS[:], l); i >= 0 {
				uno(&e.margen[i])
			}
			return
		}
		if l, ok := strings.CutPrefix(prop, "padding-"); ok {
			if i := slices.Index(ladosCSS[:], l); i >= 0 {
				uno(&e.relleno[i])
			}
			return
		}
		if strings.HasPrefix(prop, "border") {
			e.declararBorde(prop, valor)
		}
	}
}

// cuatro reparte uno, dos, tres o cuatro valores entre los lados.
func cuatro(valor string, em float32, lados *[4]medidaCSS) {
	f := strings.Fields(valor)
	if len(f) == 0 || len(f) > 4 {
		return
	}
	var ms [4]medidaCSS
	for i, x := range f {
		m, ok := medidaCSSDe(x, em)
		if !ok {
			return
		}
		ms[i] = m
	}
	for i := range lados {
		lados[i] = ms[ladoDe(i, len(f))]
	}
}

// ladoDe es cuál de los `n` valores de un atajo le toca al lado `i`.
func ladoDe(i, n int) int {
	return [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[n-1][i]
}

func (e *estiloCorreo) redondear(valor string) {
	valor, _, _ = strings.Cut(valor, "/")
	var ms [4]medidaCSS
	cuatro(valor, e.tam, &ms)
	for i, m := range ms {
		e.radio[i] = m.v
		if m.u == enCiento { // «50 %»: una píldora
			e.radio[i] = m.v * 100
		}
	}
}

// declararBorde lee `border`, `border-top`, `border-color`, `border-top-width` y las demás.
func (e *estiloCorreo) declararBorde(prop, valor string) {
	partes := strings.Split(prop, "-")[1:]
	lados := []int{0, 1, 2, 3}
	if len(partes) > 0 {
		if i := slices.Index(ladosCSS[:], partes[0]); i >= 0 {
			lados, partes = []int{i}, partes[1:]
		}
	}
	switch {
	case len(partes) == 0:
		b := bordeDe(valor, e.tam)
		for _, i := range lados {
			e.borde[i] = b
		}
	case len(partes) == 1:
		f := CamposCSS(valor)
		if len(f) == 0 || len(f) > 4 {
			return
		}
		for _, i := range lados {
			e.borde[i].poner(partes[0], f[ladoDe(i, len(f))], e.tam)
		}
	}
}

func (b *bordeCorreo) poner(que, v string, em float32) {
	switch que {
	case "width":
		if an, ok := anchoBorde(v, em); ok {
			b.an = an
		}
	case "style":
		if v = strings.ToLower(v); b.tipo == "" && b.an == 0 {
			b.an = 3 // `medium`, el ancho de quien solo dice el estilo
		}
		b.tipo = v
	case "color":
		if c, ok := tokens.ParseColor(v); ok {
			b.c, b.hay = propia(c), true
		}
	}
}

func bordeDe(valor string, em float32) bordeCorreo {
	b := bordeCorreo{an: 3}
	for _, tok := range CamposCSS(valor) {
		if an, ok := anchoBorde(tok, em); ok {
			b.an = an
			continue
		}
		switch v := strings.ToLower(tok); v {
		case "none", "hidden", "solid", "dashed", "dotted", "double", "groove", "ridge", "inset", "outset":
			b.tipo = v
		default:
			if c, ok := tokens.ParseColor(tok); ok {
				b.c, b.hay = propia(c), true
			}
		}
	}
	return b
}

func anchoBorde(v string, em float32) (float32, bool) {
	switch strings.ToLower(v) {
	case "thin":
		return 1, true
	case "medium":
		return 3, true
	case "thick":
		return 5, true
	}
	m, ok := medidaCSSDe(v, em)
	return m.v, ok && m.u == enPx
}

// PartirCSS parte un valor de CSS por `sep`, sin mirar dentro de los paréntesis ni de las
// comillas: el `;` de una `url(data:image/png;base64,…)` no acaba la declaración.
func PartirCSS(s string, sep byte) []string {
	var (
		out     []string
		comilla byte
		hondo   int
		desde   int
	)
	for i := range len(s) {
		switch c := s[i]; {
		case comilla != 0:
			if c == comilla {
				comilla = 0
			}
		case c == '"' || c == '\'':
			comilla = c
		case c == '(':
			hondo++
		case c == ')':
			hondo = max(hondo-1, 0)
		case c == sep && hondo == 0:
			out = append(out, s[desde:i])
			desde = i + 1
		}
	}
	return append(out, s[desde:])
}

// CamposCSS parte un valor por los blancos que no van dentro de un paréntesis: `rgb(0, 0, 0)`
// es uno.
func CamposCSS(v string) []string {
	v = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' || r == '\f' {
			return ' '
		}
		return r
	}, v)
	return slices.DeleteFunc(PartirCSS(v, ' '), func(s string) bool { return s == "" })
}

// medidaCSSDe lee una longitud, con `em` ya resuelto a px.
func medidaCSSDe(v string, em float32) (medidaCSS, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "auto":
		return medidaCSS{u: enAuto}, true
	case "0":
		return pxCSS(0), true
	}
	for _, u := range []struct {
		sufijo string
		por    float32
	}{{"%", 0}, {"rem", remCorreo}, {"px", 1}, {"pt", 4.0 / 3}, {"em", em}, {"ex", em / 2}, {"ch", em / 2}, {"in", 96}, {"cm", 96 / 2.54}, {"mm", 96 / 25.4}} {
		n, ok := strings.CutSuffix(v, u.sufijo)
		if !ok {
			continue
		}
		f, ok := numeroCSS(strings.TrimSpace(n))
		if !ok {
			return medidaCSS{}, false
		}
		if u.sufijo == "%" {
			return medidaCSS{f, enCiento}, true
		}
		return pxCSS(f * u.por), true
	}
	return medidaCSS{}, false
}

// numeroCSS lee un número. Go entiende además «NaN» e «Inf», que en CSS no son nada, y con uno
// disparatado las cuentas de la maqueta dejan de serlo.
func numeroCSS(s string) (float32, bool) {
	const tope = 1e7
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) || math.IsNaN(f) || strings.ContainsAny(s, "xXiI_") {
		return 0, false
	}
	return float32(min(max(f, -tope), tope)), true
}

// tamanoCorreo es un `font-size` sobre el del padre; lo que no se entiende no cambia nada.
func tamanoCorreo(v string, padre float32) float32 {
	v = strings.ToLower(strings.TrimSpace(v))
	palabras := map[string]float32{
		"xx-small": 9, "x-small": 10, "small": 13, "medium": 16, "large": 18, "x-large": 24,
		"xx-large": 32, "xxx-large": 48, "smaller": padre / 1.2, "larger": padre * 1.2,
	}
	if px, ok := palabras[v]; ok {
		return px
	}
	m, ok := medidaCSSDe(v, padre)
	switch {
	case !ok || m.v < 0:
	case m.u == enCiento:
		return m.v * padre / 100
	case m.u == enPx:
		return m.v
	}
	return padre
}

func pesoCorreo(v string, padre ui.Peso) ui.Peso {
	switch v {
	case "bold", "bolder":
		return ui.Negrita
	case "normal", "lighter":
		return ui.Normal
	}
	n, err := strconv.Atoi(v)
	switch {
	case err != nil:
		return padre
	case n >= 700:
		return ui.Negrita
	case n == 600:
		return ui.SemiNegrita
	case n == 500:
		return ui.Medio
	}
	return ui.Normal
}
