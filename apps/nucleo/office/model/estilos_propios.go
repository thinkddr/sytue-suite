// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/text/unicode/norm"
)

// Los ESTILOS PROPIOS de un documento: los que crea quien escribe, con su nombre, además de los de
// siempre (Normal, Título 1…). La definición va en una capa vacía al principio del documento,
//
//	<div data-sytue-styles="[{"id":"clausula","name":"Cláusula","type":"p","based":"p",…}]" …></div>
//
// y cada párrafo (o cada tramo, si el estilo es de carácter) lleva cuál es el suyo y, escrito en su
// `style`, lo que ese estilo dice:
//
//	<p data-sytue-style="clausula" style="font-size: 14pt; color: #1A5276;">…</p>
//
// Así lo pinta cualquiera sin saber de estilos (el PDF, una versión anterior, un correo), y cambiar
// el estilo es reescribir esas declaraciones en todo lo que lo usa ([ReaplicarEstilos]): lo que el
// párrafo dice distinto de su estilo es formato directo y se queda.
//
// Este fichero y `estilosPropios.ts` hacen lo mismo, con los mismos vectores (`docus-estilos.json`).
const (
	AtributoEstilos = "data-sytue-styles"
	AtributoEstilo  = "data-sytue-style"
)

// Los dos tipos de [EstiloPropio].
const (
	DeParrafo  = "p"
	DeCaracter = "c"
)

// EstiloPropio es una definición. Base es el estilo en el que se basa: uno propio del mismo tipo o,
// en los de párrafo, uno de [EstilosBase]. Siguiente es el del párrafo que nace detrás al pulsar
// Intro al final; "" es el mismo. CSS son solo las declaraciones que cambian frente a la base.
//
// Con el ID de uno de [EstilosBase] es ese, cambiado en este documento: no se basa en ninguno (Base
// "") y su CSS es lo que cambia frente al que trae el editor. Los bloques que lo usan lo llevan
// escrito como los de un estilo propio ([VestirDeSiempre]).
type EstiloPropio struct {
	ID        string `json:"id"`
	Nombre    string `json:"name"`
	Tipo      string `json:"type"`
	Base      string `json:"based"`
	Siguiente string `json:"next"`
	CSS       string `json:"css"`
}

// EstilosPropios son los de un documento, en el orden en que se enseñan.
type EstilosPropios []EstiloPropio

// EstilosBase son los de párrafo que trae el editor, con el valor que tienen en la cinta.
var EstilosBase = []string{"p", "title", "subtitle", "h1", "h2", "h3", "h4", "h5", "h6", "blockquote"}

const (
	maxEstilos      = 200
	maxNombreEstilo = 80
	largoEstilos    = 256 << 10
)

var reIDEstilo = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// DeclaracionCSS es una propiedad y su valor.
type DeclaracionCSS = [2]string

// propEstilo dice qué valores admite cada propiedad de un estilo propio y si es de la letra: las de
// la letra valen en los dos tipos y las demás, solo en los de párrafo. Es la misma tabla que
// `PROPIEDADES` de estilosPropios.ts.
var propEstilo = func() map[string]struct {
	re    *regexp.Regexp
	letra bool
} {
	const (
		num   = `-?\d{1,4}(?:\.\d{1,4})?`
		color = `(?:#[0-9a-f]{3}|#[0-9a-f]{6}|rgb\(\d{1,3}, ?\d{1,3}, ?\d{1,3}\))`
		largo = `(?:0|` + num + `(?:px|pt|em|cm))`
		borde = `(?:none|` + num + `(?:px|pt) (?:solid|dashed|dotted|double) ` + color + `)`
	)
	out := map[string]struct {
		re    *regexp.Regexp
		letra bool
	}{}
	pon := func(letra bool, valor string, props ...string) {
		re := regexp.MustCompile(`^(?i:` + valor + `)$`)
		for _, p := range props {
			out[p] = struct {
				re    *regexp.Regexp
				letra bool
			}{re, letra}
		}
	}
	pon(true, `[\p{L}\p{N} ,'"._+-]{1,200}`, "font-family")
	pon(true, num+`(?:px|pt|em|%)|(?:xx?-)?small|medium|large|(?:xx?x?-)large`, "font-size")
	pon(true, `normal|bold|[1-9]00`, "font-weight")
	pon(true, `normal|italic`, "font-style")
	pon(true, `none|underline|line-through|underline line-through|line-through underline`, "text-decoration")
	pon(true, `normal|small-caps`, "font-variant")
	pon(true, `none|uppercase`, "text-transform")
	pon(true, `normal|`+largo, "letter-spacing")
	pon(true, color, "color")
	pon(true, `transparent|`+color, "background-color")
	pon(false, `left|center|right|justify|start|end`, "text-align")
	pon(false, `normal|`+num+`(?:px|pt|em|%)?`, "line-height")
	pon(false, largo, "margin-top", "margin-right", "margin-bottom", "margin-left", "text-indent")
	pon(false, largo+`(?: `+largo+`){0,3}`, "padding")
	pon(false, `auto|avoid`, "break-after", "break-inside")
	pon(false, `auto|page`, "break-before")
	pon(false, `[12]`, "orphans", "widows")
	pon(false, borde, "border", "border-top", "border-right", "border-bottom", "border-left")
	return out
}()

var (
	reRGBEnCSS = regexp.MustCompile(`(?i)rgb\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}\s*\)|#[0-9a-f]{3,6}\b`)
	reMedida   = regexp.MustCompile(`^(-?\d+(?:\.\d+)?)(px|pt|cm)$`)
)

// valorCanonico es un valor escrito siempre igual: en minúsculas (menos una fuente), con un blanco y
// los colores como #RRGGBB.
func valorCanonico(prop, v string) string {
	v = strings.Join(strings.Fields(v), " ")
	if prop == "font-family" {
		return v
	}
	return reRGBEnCSS.ReplaceAllStringFunc(strings.ToLower(v), func(c string) string {
		if n := normalizeColor(c); n != "" {
			return "#" + n
		}
		return c
	})
}

// claveCSS es lo que se compara de un valor: «14pt» y «18.67px» son lo mismo, y también «bold» y 700.
func claveCSS(prop, v string) string {
	switch prop {
	case "font-family":
		primera, _, _ := strings.Cut(v, ",")
		return strings.ToLower(strings.Trim(strings.TrimSpace(primera), `"'`))
	case "font-weight":
		switch strings.ToLower(v) {
		case "bold":
			return "700"
		case "normal":
			return "400"
		}
	case "text-decoration":
		if strings.EqualFold(v, "line-through underline") {
			return "underline line-through"
		}
	}
	partes := strings.Fields(valorCanonico(prop, v))
	for i, p := range partes {
		if p == "0" && prop != "line-height" {
			partes[i] = "0px"
		} else if m := reMedida.FindStringSubmatch(p); m != nil {
			n, _ := strconv.ParseFloat(m[1], 64)
			n *= map[string]float64{"px": 1, "pt": 96.0 / 72, "cm": 96 / 2.54}[m[2]]
			partes[i] = strconv.FormatFloat(math.Floor(float64(n*10)+0.5)/10, 'f', -1, 64) + "px"
		}
	}
	return strings.Join(partes, " ")
}

func mismoCSS(prop, a, b string) bool { return claveCSS(prop, a) == claveCSS(prop, b) }

// leerCSS parte un `style` en sus declaraciones: la última de cada propiedad, con `margin` repartido
// en sus cuatro lados y `text-decoration-line` como `text-decoration`.
func leerCSS(css string) []DeclaracionCSS {
	var out []DeclaracionCSS
	for _, d := range declaracionesCSS(css) {
		switch d[0] {
		case "text-decoration-line":
			out = ponerCSS(out, "text-decoration", d[1])
		case "margin":
			f := strings.Fields(d[1])
			if len(f) > 4 {
				continue
			}
			for i, lado := range []string{"margin-top", "margin-right", "margin-bottom", "margin-left"} {
				out = ponerCSS(out, lado, f[[][]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(f)-1][i]])
			}
		default:
			out = ponerCSS(out, d[0], d[1])
		}
	}
	return out
}

func valorCSS(ds []DeclaracionCSS, prop string) (string, bool) {
	i := slices.IndexFunc(ds, func(d DeclaracionCSS) bool { return d[0] == prop })
	if i < 0 {
		return "", false
	}
	return ds[i][1], true
}

func ponerCSS(ds []DeclaracionCSS, prop, v string) []DeclaracionCSS {
	if i := slices.IndexFunc(ds, func(d DeclaracionCSS) bool { return d[0] == prop }); i >= 0 {
		ds[i][1] = v
		return ds
	}
	return append(ds, DeclaracionCSS{prop, v})
}

// escribirCSS es la forma en que lo escribe un navegador: «prop: valor; prop: valor;».
func escribirCSS(ds []DeclaracionCSS) string {
	partes := make([]string, len(ds))
	for i, d := range ds {
		partes[i] = d[0] + ": " + d[1] + ";"
	}
	return strings.Join(partes, " ")
}

// CSSDeEstilo es lo que un estilo de ese tipo admite de unas declaraciones, en su forma canónica.
func CSSDeEstilo(css, tipo string) string {
	var out []DeclaracionCSS
	for _, d := range leerCSS(css) {
		v := valorCanonico(d[0], d[1])
		if p, ok := propEstilo[d[0]]; ok && (p.letra || tipo == DeParrafo) && p.re.MatchString(v) {
			out = ponerCSS(out, d[0], v)
		}
	}
	return escribirCSS(out)
}

// NombreDeEstilo es un nombre como se guarda: sin caracteres de control ni blancos de más.
func NombreDeEstilo(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	r := []rune(strings.Join(strings.Fields(s), " "))
	return strings.TrimSpace(string(r[:min(len(r), maxNombreEstilo)]))
}

// LeerEstilos lee la capa con cuidado: viene de un documento compartido. Lo que no vale se quita, y
// una base que no existe, que es de otro tipo o que cierra un ciclo pasa a ser la de siempre.
func LeerEstilos(s string) EstilosPropios {
	var crudos []json.RawMessage
	if len(s) > largoEstilos || json.Unmarshal([]byte(s), &crudos) != nil {
		return nil
	}
	var out EstilosPropios
	for _, c := range crudos {
		var e EstiloPropio
		if json.Unmarshal(c, &e) != nil || len(out) == maxEstilos {
			continue
		}
		e.Nombre = NombreDeEstilo(e.Nombre)
		if !reIDEstilo.MatchString(e.ID) || out.De(e.ID) != nil || e.Nombre == "" ||
			e.Tipo != DeParrafo && (e.Tipo != DeCaracter || EsDeSiempre(e.ID)) {
			continue
		}
		e.CSS = CSSDeEstilo(e.CSS, e.Tipo)
		out = append(out, e)
	}
	return out.enOrden()
}

// EsDeSiempre dice si un identificador es el de uno de [EstilosBase].
func EsDeSiempre(id string) bool { return slices.Contains(EstilosBase, id) }

// DeFabrica es el de siempre que se va a cambiar: el que ya hay en el documento o uno que aún no
// cambia nada.
func (es EstilosPropios) DeFabrica(id string) EstiloPropio {
	if e := es.De(id); e != nil {
		return *e
	}
	return EstiloPropio{ID: id, Nombre: id, Tipo: DeParrafo}
}

// SiguienteDe es el estilo del párrafo que nace detrás de uno de `e`: el que dice o, sin decirlo, el
// mismo; detrás de un título, uno normal.
func (e EstiloPropio) SiguienteDe() string {
	switch {
	case e.Siguiente != "":
		return e.Siguiente
	case EsDeSiempre(e.ID) && e.ID != "blockquote":
		return "p"
	}
	return e.ID
}

// enOrden repara las referencias entre estilos.
func (es EstilosPropios) enOrden() EstilosPropios {
	for i := range es {
		e := &es[i]
		if !es.valeDeBase(e) {
			e.Base = baseDeSiempre(e)
		}
		if e.Tipo == DeCaracter || !slices.Contains(EstilosBase, e.Siguiente) && !es.deParrafo(e.Siguiente) || e.Siguiente == e.ID {
			e.Siguiente = ""
		}
	}
	return es
}

func baseDeSiempre(e *EstiloPropio) string {
	if e.Tipo == DeCaracter || EsDeSiempre(e.ID) {
		return ""
	}
	return "p"
}

func (es EstilosPropios) deParrafo(id string) bool {
	e := es.De(id)
	return e != nil && e.Tipo == DeParrafo
}

// ValeDeBase dice si el estilo id se puede basar en el propio `base`: es de su tipo y no se basa en él.
func (es EstilosPropios) ValeDeBase(id, base string) bool {
	e, b := es.De(id), es.De(base)
	if e == nil || b == nil {
		return false
	}
	prueba := *e
	prueba.Base = base
	return es.valeDeBase(&prueba)
}

func (es EstilosPropios) valeDeBase(e *EstiloPropio) bool {
	if EsDeSiempre(e.ID) {
		return e.Base == ""
	}
	if e.Base == "" || slices.Contains(EstilosBase, e.Base) {
		return (e.Base == "") == (e.Tipo == DeCaracter)
	}
	b := es.De(e.Base)
	for pasos := 0; b != nil && pasos <= len(es); pasos++ {
		if b.Tipo != e.Tipo || b.ID == e.ID {
			return false
		}
		if b.Base == "" || slices.Contains(EstilosBase, b.Base) {
			return true
		}
		b = es.De(b.Base)
	}
	return false
}

// JSON es lo que se guarda en la capa.
func (es EstilosPropios) JSON() string {
	if len(es) == 0 {
		return "[]"
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(es)
	return strings.TrimSuffix(b.String(), "\n")
}

// De es el estilo con ese identificador, o nil.
func (es EstilosPropios) De(id string) *EstiloPropio {
	for i := range es {
		if es[i].ID == id {
			return &es[i]
		}
	}
	return nil
}

// Raiz es el estilo de siempre en el que acaba basándose id ("" en uno de carácter); el propio id si
// ya es uno de ellos.
func (es EstilosPropios) Raiz(id string) string {
	for range len(es) + 1 {
		e := es.De(id)
		if e == nil || EsDeSiempre(id) {
			break
		}
		id = e.Base
	}
	return id
}

// deDondeHereda son los demás estilos y, entre ellos, el que da a `e` lo que él no dice: el suyo o,
// en uno de siempre cambiado, el mismo como lo trae el editor.
func (es EstilosPropios) deDondeHereda(e *EstiloPropio) (otros EstilosPropios, base string) {
	if EsDeSiempre(e.ID) {
		return es.sinUno(e.ID), e.ID
	}
	return es.sinUno(e.ID), e.Base
}

// Declaraciones son todas las de un estilo, con las que hereda: las suyas mandan. De los de siempre,
// solo Título y Subtítulo del documento llevan las suyas escritas; los demás son su etiqueta.
func (es EstilosPropios) Declaraciones(id string) []DeclaracionCSS {
	e := es.De(id)
	if e == nil {
		for _, f := range firmas {
			if strings.EqualFold(f.estilo, id) {
				return leerCSS(f.css)
			}
		}
		return nil
	}
	otros, base := es.deDondeHereda(e)
	out := otros.Declaraciones(base)
	for _, d := range leerCSS(e.CSS) {
		out = ponerCSS(out, d[0], d[1])
	}
	return out
}

// CSS son las [EstilosPropios.Declaraciones] como se escriben en un `style`.
func (es EstilosPropios) CSS(id string) string { return escribirCSS(es.Declaraciones(id)) }

// implicito es lo que un estilo de siempre da sin decirlo en el `style`: es de su etiqueta en el folio.
func implicito(raiz, prop string) string {
	if raiz == "" {
		return "" // uno de carácter no dice nada de lo que no pone
	}
	titulo := len(raiz) == 2 && raiz[0] == 'h'
	switch prop {
	case "font-size":
		if titulo {
			return [...]string{"24pt", "18pt", "14.04pt", "12pt", "11.04pt", "10.2pt"}[raiz[1]-'1']
		}
		return "12pt"
	case "font-weight":
		switch {
		case raiz == "h1":
			return "700"
		case titulo:
			return "600"
		}
		return "400"
	case "font-style":
		if raiz == "blockquote" {
			return "italic"
		}
		return "normal"
	case "text-decoration":
		return "none"
	case "text-align":
		return "left"
	case "line-height":
		return "1.5"
	}
	return ""
}

// Valor es lo que vale una propiedad en un estilo, con lo que hereda y lo que le da su etiqueta; "" es
// que ninguno la dice.
func (es EstilosPropios) Valor(id, prop string) string {
	if v, ok := valorCSS(es.Declaraciones(id), prop); ok {
		return v
	}
	return implicito(es.Raiz(id), prop)
}

// ConValor es el CSS de un estilo con una propiedad cambiada; "" es dejarla como en su base. Lo que
// queda igual que en la base no se escribe: si cambia la base, cambia con ella.
func (es EstilosPropios) ConValor(id, prop, v string) string {
	e := es.De(id)
	if e == nil {
		return ""
	}
	ds := slices.DeleteFunc(leerCSS(e.CSS), func(d DeclaracionCSS) bool { return d[0] == prop })
	nuevo, vale := valorCSS(leerCSS(CSSDeEstilo(prop+":"+v, e.Tipo)), prop)
	otros, de := es.deDondeHereda(e)
	base := otros.Valor(de, prop)
	neutro := base == "" && slices.Contains([]string{"400", "normal", "none"}, nuevo)
	if vale && !neutro && (base == "" || !mismoCSS(prop, base, nuevo)) {
		ds = append(ds, DeclaracionCSS{prop, nuevo})
	}
	return escribirCSS(ds)
}

// sinUno son los demás: con ellos la herencia no puede dar vueltas.
func (es EstilosPropios) sinUno(id string) EstilosPropios {
	return slices.DeleteFunc(slices.Clone(es), func(e EstiloPropio) bool { return e.ID == id })
}

// NuevoID es un identificador libre para un estilo con ese nombre: el que tendrá también en Word.
func (es EstilosPropios) NuevoID(nombre string) string {
	id := strings.Map(func(r rune) rune {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			return r
		}
		return -1
	}, norm.NFD.String(nombre))
	id = id[:min(len(id), 40)]
	if id == "" || slices.Contains(EstilosBase, strings.ToLower(id)) || deWord[strings.ToLower(id)] {
		id = "Estilo" + id
	}
	libre := id
	for n := 2; es.De(libre) != nil; n++ {
		libre = id + strconv.Itoa(n)
	}
	return libre
}

// deWord son los identificadores que el .docx exportado ya usa (docxStyles).
var deWord = map[string]bool{
	"normal": true, "bodytext": true, "title": true, "subtitle": true, "quote": true, "listparagraph": true, "heading1": true, "heading2": true, "heading3": true,
	"heading4": true, "heading5": true, "heading6": true,
}

// Sin borra un estilo: los que se basaban en él pasan a su base y se quedan con lo que les daba, así
// que se ven igual.
func (es EstilosPropios) Sin(id string) EstilosPropios {
	fuera := es.De(id)
	if fuera == nil {
		return es
	}
	out := es.sinUno(id)
	if EsDeSiempre(id) { // vuelve a ser el que trae el editor
		return out
	}
	for i := range out {
		if e := &out[i]; e.Base == id {
			ds := leerCSS(fuera.CSS)
			for _, d := range leerCSS(e.CSS) {
				ds = ponerCSS(ds, d[0], d[1])
			}
			e.Base, e.CSS = fuera.Base, escribirCSS(ds)
		}
		if out[i].Siguiente == id {
			out[i].Siguiente = ""
		}
	}
	return out
}

// ---- en el documento ----

func esCapaEstilos(n *html.Node) bool {
	return n.Type == html.ElementNode && n.DataAtom == atom.Div && hasAttr(n, AtributoEstilos)
}

// EstilosDe son los del documento cuyo cuerpo es raiz.
func EstilosDe(raiz *html.Node) EstilosPropios {
	for n := raiz.FirstChild; n != nil; n = n.NextSibling {
		if esCapaEstilos(n) {
			return LeerEstilos(attr(n, AtributoEstilos))
		}
	}
	return nil
}

// CapaEstilos es el HTML de la capa; "" sin ningún estilo.
func CapaEstilos(es EstilosPropios) string {
	if len(es) == 0 {
		return ""
	}
	return `<div ` + AtributoEstilos + `="` + escaparAtributo.Replace(es.JSON()) + `" contenteditable="false" aria-hidden="true"></div>`
}

// PonerEstilos escribe la capa la primera del documento, o la quita si no hay estilos.
func PonerEstilos(raiz *html.Node, es EstilosPropios) {
	for n := raiz.FirstChild; n != nil; {
		sig := n.NextSibling
		if esCapaEstilos(n) {
			raiz.RemoveChild(n)
		}
		n = sig
	}
	if len(es) > 0 {
		raiz.InsertBefore(&html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div", Attr: []html.Attribute{
			{Key: AtributoEstilos, Val: es.JSON()},
			{Key: "contenteditable", Val: "false"},
			{Key: "aria-hidden", Val: "true"},
		}}, raiz.FirstChild)
	}
}

// DeSiempre dice qué estilo de los del editor es un bloque, sin mirar los propios: por su etiqueta
// y, Título y Subtítulo, por su letra.
func DeSiempre(n *html.Node) string {
	if esEtiquetaTitulo(n) || n.DataAtom == atom.Blockquote {
		return n.Data
	}
	if e, _ := estiloDeFirma(attr(n, "style")); e != "" && n.DataAtom == atom.P {
		return strings.ToLower(e)
	}
	return "p"
}

// EstiloDeBloque es el estilo de un bloque: el identificador del propio, si lo lleva y está definido,
// o el de siempre.
func (es EstilosPropios) EstiloDeBloque(n *html.Node) string {
	if id := attr(n, AtributoEstilo); es.deParrafo(id) {
		return id
	}
	return DeSiempre(n)
}

// sinEtiquetaPropia son los bloques que no cambian de etiqueta al ponerles un estilo.
func sinEtiquetaPropia(n *html.Node) bool {
	return n.DataAtom != atom.P && n.DataAtom != atom.Blockquote && !esEtiquetaTitulo(n)
}

func esEtiquetaTitulo(n *html.Node) bool {
	return len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6'
}

func ponerStyle(n *html.Node, ds []DeclaracionCSS) {
	if css := escribirCSS(ds); css != "" {
		setAttr(n, "style", css)
	} else {
		quitarAtributos(n, []string{"style"})
	}
}

// sinLoDe quita de ds lo que dice igual el estilo.
func sinLoDe(ds, estilo []DeclaracionCSS) []DeclaracionCSS {
	return slices.DeleteFunc(slices.Clone(ds), func(d DeclaracionCSS) bool {
		v, ok := valorCSS(estilo, d[0])
		return ok && mismoCSS(d[0], v, d[1])
	})
}

// PonerEstilo da a un bloque un estilo de párrafo, propio o de siempre. Se va lo que decía el que
// llevaba y llega lo del nuevo, que manda sobre el formato directo de lo mismo.
func (es EstilosPropios) PonerEstilo(n *html.Node, id string) {
	es.cambiarDeEstilo(n, es, id)
}

func (es EstilosPropios) cambiarDeEstilo(n *html.Node, nuevos EstilosPropios, id string) {
	if !nuevos.deParrafo(id) && !slices.Contains(EstilosBase, id) {
		return
	}
	ds := sinLoDe(leerCSS(attr(n, "style")), es.Declaraciones(es.EstiloDeBloque(n)))
	quitarAtributos(n, []string{AtributoEstilo})
	if nuevos.De(id) != nil {
		setAttr(n, AtributoEstilo, id)
	}
	ponerEtiqueta(n, nuevos.Raiz(id))
	for _, d := range nuevos.Declaraciones(id) {
		ds = ponerCSS(ds, d[0], d[1])
	}
	ponerStyle(n, ds)
}

func ponerEtiqueta(n *html.Node, raiz string) {
	if sinEtiquetaPropia(n) {
		return
	}
	if raiz == "title" || raiz == "subtitle" {
		raiz = "p"
	}
	n.Data, n.DataAtom = raiz, atom.Lookup([]byte(raiz))
}

// ReaplicarEstilos lleva a todo lo que usa un estilo el cambio de `antes` a `ahora`: lo que el estilo
// decía pasa a ser lo que dice, y el formato directo se queda. Lo que usaba uno que ya no está pasa
// al estilo en el que se basaba. `saltar` (o nil) deja como está lo que no se puede tocar.
func ReaplicarEstilos(raiz *html.Node, antes, ahora EstilosPropios, saltar func(*html.Node) bool) {
	for _, n := range conAtributo(raiz, AtributoEstilo) {
		id := attr(n, AtributoEstilo)
		viejo, nuevo := antes.De(id), ahora.De(id)
		switch {
		case viejo == nil || saltar != nil && saltar(n):
		case nuevo == nil && viejo.Tipo == DeCaracter:
			ponerStyle(n, sinLoDe(leerCSS(attr(n, "style")), antes.Declaraciones(id)))
			quitarAtributos(n, []string{AtributoEstilo})
			if len(n.Attr) == 0 && n.DataAtom == atom.Span {
				desenvolver(n)
			}
		case nuevo == nil:
			antes.cambiarDeEstilo(n, ahora, cmpOr(viejo.Base, id))
		default:
			reescribirEstilo(n, antes.Declaraciones(id), ahora.Declaraciones(id))
			if nuevo.Tipo == DeParrafo && antes.Raiz(id) != ahora.Raiz(id) {
				ponerEtiqueta(n, ahora.Raiz(id))
			}
		}
	}
	vestirDeSiempre(raiz, antes, ahora, saltar)
}

// VestirDeSiempre da a los bloques que son de un estilo de siempre cambiado en el documento, y que aún
// no lo llevan, lo que ese estilo dice ahora; su formato directo se queda.
func VestirDeSiempre(raiz *html.Node, es EstilosPropios, saltar func(*html.Node) bool) {
	vestirDeSiempre(raiz, es, es, saltar)
}

// vestirDeSiempre mira qué estilo lleva ya un bloque entre los que había (`antes`): uno pegado puede
// traer el de otro documento.
func vestirDeSiempre(raiz *html.Node, antes, es EstilosPropios, saltar func(*html.Node) bool) {
	if !slices.ContainsFunc(es, func(e EstiloPropio) bool { return EsDeSiempre(e.ID) }) {
		return
	}
	for n := range raiz.Descendants() {
		if n.Type != html.ElementNode || sinEtiquetaPropia(n) && n.DataAtom != atom.Li || antes.De(attr(n, AtributoEstilo)) != nil {
			continue
		}
		if id := DeSiempre(n); es.De(id) != nil && (saltar == nil || !saltar(n)) {
			setAttr(n, AtributoEstilo, id)
			reescribirEstilo(n, EstilosPropios(nil).Declaraciones(id), es.Declaraciones(id))
		}
	}
}

func reescribirEstilo(n *html.Node, viejas, nuevas []DeclaracionCSS) {
	if escribirCSS(viejas) == escribirCSS(nuevas) {
		return
	}
	ds := leerCSS(attr(n, "style"))
	out := sinLoDe(ds, viejas)
	for _, d := range nuevas {
		_, directo := valorCSS(out, d[0])
		_, tenia := valorCSS(ds, d[0])
		v, decia := valorCSS(viejas, d[0])
		if directo || !tenia && decia && mismoCSS(d[0], v, d[1]) {
			continue // formato directo, o quitado a mano de lo que no ha cambiado
		}
		out = append(out, d)
	}
	ponerStyle(n, out)
}

// conLosQueUsa son los estilos de un documento más los de otro que lleva ya algún trozo suyo y él no
// define, con aquellos en los que se basan. Los de siempre que cambia el otro no: aquí cambiarían lo
// que no ha venido de él.
func conLosQueUsa(raiz *html.Node, es, delOtro EstilosPropios) EstilosPropios {
	out := slices.Clone(es)
	for _, n := range conAtributo(raiz, AtributoEstilo) {
		for id := attr(n, AtributoEstilo); out.De(id) == nil && delOtro.De(id) != nil && !EsDeSiempre(id) && len(out) < maxEstilos; id = delOtro.De(id).Base {
			out = append(out, *delOtro.De(id))
		}
	}
	return out.enOrden()
}

// ---- crear un estilo con el formato de lo que hay ----

// decoraEstilo es lo que cada etiqueta de formato dice en CSS.
var decoraEstilo = map[atom.Atom]DeclaracionCSS{
	atom.B: {"font-weight", "700"}, atom.Strong: {"font-weight", "700"},
	atom.I: {"font-style", "italic"}, atom.Em: {"font-style", "italic"},
	atom.U: {"text-decoration", "underline"}, atom.S: {"text-decoration", "line-through"}, atom.Strike: {"text-decoration", "line-through"},
}

// letraDe suma a ds la letra que pone el elemento en línea n.
func letraDe(ds []DeclaracionCSS, n *html.Node) []DeclaracionCSS {
	ds = slices.Clone(ds)
	propias := leerCSS(attr(n, "style"))
	if d, ok := decoraEstilo[n.DataAtom]; ok {
		propias = append([]DeclaracionCSS{d}, propias...)
	}
	if c := attr(n, "color"); n.DataAtom == atom.Font && normalizeColor(c) != "" {
		propias = append([]DeclaracionCSS{{"color", c}}, propias...)
	}
	for _, d := range propias {
		if p, ok := propEstilo[d[0]]; !ok || !p.letra {
			continue
		}
		if v, hay := valorCSS(ds, d[0]); hay && d[0] == "text-decoration" && v != "none" && d[1] != "none" && v != d[1] {
			d[1] = "underline line-through" // la decoración de dentro se suma a la de fuera
		}
		ds = ponerCSS(ds, d[0], d[1])
	}
	return ds
}

// letrasDe es la letra de cada trozo de texto de un bloque, sin lo que no se edita ni los bloques que
// lleve dentro (la lista de un elemento de lista).
func letrasDe(n *html.Node, ds []DeclaracionCSS, prof int, ve func([]DeclaracionCSS)) {
	for h := n.FirstChild; h != nil && prof <= maxWalkDepth; h = h.NextSibling {
		switch {
		case h.Type == html.TextNode && strings.TrimSpace(h.Data) != "":
			ve(ds)
		case h.Type == html.ElementNode && !esBloqueHTML(h) && attr(h, "contenteditable") != "false":
			letrasDe(h, letraDe(ds, h), prof+1, ve)
		}
	}
}

// LetraComun es la que comparte todo el texto de un bloque, además de la del propio bloque.
func LetraComun(n *html.Node) []DeclaracionCSS {
	var letras [][]DeclaracionCSS
	letrasDe(n, nil, 0, func(ds []DeclaracionCSS) { letras = append(letras, ds) })
	return comun(letras)
}

func comun(letras [][]DeclaracionCSS) []DeclaracionCSS {
	if len(letras) == 0 {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(letras[0]), func(d DeclaracionCSS) bool {
		return slices.ContainsFunc(letras[1:], func(ds []DeclaracionCSS) bool {
			v, ok := valorCSS(ds, d[0])
			return !ok || !mismoCSS(d[0], v, d[1])
		})
	})
}

// LetraDeTramos es el CSS de la letra que comparten unos trozos de texto, cada uno por los elementos
// en línea que lo envuelven, de fuera adentro: de ella sale un estilo de carácter.
func LetraDeTramos(cadenas [][]*html.Node) string {
	letras := make([][]DeclaracionCSS, len(cadenas))
	for i, c := range cadenas {
		for _, n := range c {
			letras[i] = letraDe(letras[i], n)
		}
	}
	return CSSDeEstilo(escribirCSS(comun(letras)), DeCaracter)
}

// FormatoDeBloque es el CSS con el que se ve un bloque: el suyo y la letra que comparte su texto.
func FormatoDeBloque(n *html.Node) string {
	ds := leerCSS(attr(n, "style"))
	for _, d := range LetraComun(n) {
		ds = ponerCSS(ds, d[0], d[1])
	}
	return CSSDeEstilo(escribirCSS(ds), DeParrafo)
}

// Frente es lo que `css` dice distinto de un estilo: lo propio de otro que se base en él.
func (es EstilosPropios) Frente(css, base string) string {
	return escribirCSS(sinLoDe(leerCSS(css), es.Declaraciones(base)))
}

// Suyo es lo que `css` dice distinto de lo que hereda el estilo id.
func (es EstilosPropios) Suyo(css, id string) string {
	e := es.De(id)
	if e == nil {
		return ""
	}
	otros, base := es.deDondeHereda(e)
	return otros.Frente(css, base)
}

// AbsorberLetra quita del texto de un bloque la letra que comparte entero: pasa a ser la del estilo.
func AbsorberLetra(n *html.Node) {
	comun := LetraComun(n)
	if len(comun) == 0 {
		return
	}
	absorber(n, comun, 0)
}

func absorber(n *html.Node, comun []DeclaracionCSS, prof int) {
	for h := n.FirstChild; h != nil && prof <= maxWalkDepth; {
		sig := h.NextSibling
		if h.Type == html.ElementNode && !esBloqueHTML(h) && attr(h, "contenteditable") != "false" {
			absorber(h, comun, prof+1)
			sinComun(h, comun)
		}
		h = sig
	}
}

// sinComun quita de un elemento la letra común, y el elemento si no hacía otra cosa.
func sinComun(n *html.Node, comun []DeclaracionCSS) {
	esta := func(prop string) bool { _, ok := valorCSS(comun, prop); return ok }
	d, marca := decoraEstilo[n.DataAtom]
	switch {
	case marca && len(n.Attr) == 0 && esta(d[0]):
		desenvolver(n)
		return
	case n.DataAtom != atom.Span && n.DataAtom != atom.Font:
		return
	}
	if n.DataAtom == atom.Font && esta("color") {
		quitarAtributos(n, []string{"color"})
	}
	if hasAttr(n, "style") {
		ponerStyle(n, slices.DeleteFunc(leerCSS(attr(n, "style")), func(d DeclaracionCSS) bool { return esta(d[0]) }))
	}
	if len(n.Attr) == 0 {
		desenvolver(n)
	}
}
