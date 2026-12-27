// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// EL CUERPO DE UNA NOTA COMO MARKDOWN, para «Copiar como Markdown». Es `htmlAMarkdown` de
// `client/a-markdown.ts`, con los mismos casos (`testdata/a_markdown.json`), y la vuelta de
// `markdownAHTML`. Se hace en el equipo porque la nota puede estar cifrada.
//
// Lo que Markdown no tiene pierde solo el adorno: un panel es una cita, una sección que se
// pliega su título en negrita y su contenido, una etiqueta de estado su texto. Una imagen de
// la nota no tiene dirección fuera de ella: queda su texto alternativo.

// mdDeBloque son los elementos que van en bloques propios; el resto es texto de una línea.
var mdDeBloque = map[string]bool{
	"p": true, "div": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"blockquote": true, "pre": true, "ul": true, "ol": true, "li": true, "table": true,
	"details": true, "summary": true, "hr": true,
}

var mdMarcaDe = map[string]string{
	"b": "**", "strong": "**", "i": "*", "em": "*", "s": "~~", "strike": "~~", "del": "~~",
}

var (
	reEsquemaMd    = expresion.Perezosa(`(?i)^(https?:|mailto:)`)
	reMarcaInicial = expresion.Perezosa(`^(#{1,6} |>|[-+] |-{3,}$)`)
	reBarras       = expresion.Perezosa(`\\*\|`)
	reNumeroInicio = expresion.Perezosa(`^(\d{1,9})([.)] )`)
	reSaltoConAire = expresion.Perezosa(` *\n *`)
	reBlancos      = expresion.Perezosa(`[\x{00a0}\s]+`)
	reSaltos       = expresion.Perezosa(`\n+`)
)

func hijosDe(n *html.Node) []*html.Node {
	var out []*html.Node
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		out = append(out, h)
	}
	return out
}

func esBloqueMd(n *html.Node) bool { return n.Type == html.ElementNode && mdDeBloque[n.Data] }

func hayBloqueMd(ns []*html.Node) bool {
	for _, n := range ns {
		if esBloqueMd(n) {
			return true
		}
	}
	return false
}

func esListaMd(n *html.Node) bool {
	return n.Type == html.ElementNode && (n.Data == "ul" || n.Data == "ol")
}

// escaparTextoMd pone la barra delante de lo que en Markdown se leería como una marca;
// «snake_case», no.
func escaparTextoMd(s string) string {
	rs := []rune(s)
	palabra := func(i int) bool { return i >= 0 && i < len(rs) && esPalabra(rs[i]) }
	var b strings.Builder
	for i, r := range rs {
		if strings.ContainsRune("\\`*[]<", r) || r == '_' && (!palabra(i-1) || !palabra(i+1)) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// llanoMd es el texto de un nodo con sus saltos (el de un bloque de código).
func llanoMd(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	if n.Data == "br" {
		return "\n"
	}
	var b strings.Builder
	for _, h := range hijosDe(n) {
		b.WriteString(llanoMd(h))
	}
	return b.String()
}

// envolverMd pone la marca alrededor dejando fuera los blancos: `** a**` no es negrita.
func envolverMd(marca, s string) string {
	dentro := strings.TrimSpace(s)
	if dentro == "" {
		return s
	}
	i := strings.Index(s, dentro)
	return s[:i] + marca + dentro + marca + s[i+len(dentro):]
}

func nodoEnLineaMd(n *html.Node) string {
	if n.Type == html.TextNode {
		return escaparTextoMd(reBlancos.ReplaceAllString(n.Data, " "))
	}
	if n.Type != html.ElementNode {
		return ""
	}
	switch n.Data {
	case "br":
		return "\n"
	case "input":
		return ""
	case "code":
		if t := llanoMd(n); t != "" {
			return "`" + t + "`"
		}
		return ""
	case "img":
		if alt := strings.TrimSpace(atributo(n, "alt")); alt != "" {
			return escaparTextoMd("[" + alt + "]")
		}
		return ""
	}
	dentro := nodosEnLineaMd(hijosDe(n))
	if n.Data == "a" {
		if href, t := atributo(n, "href"), strings.TrimSpace(dentro); t != "" && reEsquemaMd.MatchString(href) {
			return "[" + t + "](" + href + ")"
		}
		return dentro
	}
	if marca := mdMarcaDe[n.Data]; marca != "" {
		return envolverMd(marca, dentro)
	}
	return dentro
}

func nodosEnLineaMd(ns []*html.Node) string {
	var b strings.Builder
	for _, n := range ns {
		b.WriteString(nodoEnLineaMd(n))
	}
	return b.String()
}

// lineaMd es una línea de texto: sin blancos en las puntas ni alrededor de sus saltos.
func lineaMd(ns []*html.Node) string {
	return strings.TrimSpace(reSaltoConAire.ReplaceAllString(nodosEnLineaMd(ns), "\n"))
}

// porLineas aplica `f` a cada línea.
func porLineas(s string, f func(string) string) string {
	ls := strings.Split(s, "\n")
	for i, l := range ls {
		ls[i] = f(l)
	}
	return strings.Join(ls, "\n")
}

// sinMarcaInicialMd escapa lo que al principio de una línea sería un título, una lista o una
// cita.
func sinMarcaInicialMd(s string) string {
	return porLineas(s, func(l string) string {
		return reNumeroInicio.ReplaceAllString(reMarcaInicial.ReplaceAllString(l, `\${1}`), `${1}\${2}`)
	})
}

func sangrarMd(s, con string) string {
	return porLineas(s, func(l string) string {
		if l == "" {
			return l
		}
		return con + l
	})
}

func citarMd(s string) string {
	return porLineas(s, func(l string) string { return strings.TrimRight("> "+l, " ") })
}

// listaMd son las líneas de una lista: cada elemento con su marca y lo de dentro sangrado.
func listaMd(ul *html.Node) string {
	var out []string
	n := 0
	for _, h := range hijosDe(ul) {
		if esListaMd(h) {
			// Una sublista suelta entre elementos, que es como la anida el navegador.
			out = append(out, sangrarMd(listaMd(h), "  "))
			continue
		}
		if h.Data != "li" {
			continue
		}
		n++
		marca := "- "
		if ul.Data == "ol" {
			marca = fmt.Sprintf("%d. ", n)
		}
		aire := strings.Repeat(" ", len(marca))
		var propio, sublistas []*html.Node
		for _, x := range hijosDe(h) {
			if esListaMd(x) {
				sublistas = append(sublistas, x)
			} else {
				propio = append(propio, x)
			}
		}
		cuerpo := lineaMd(propio)
		if hayBloqueMd(propio) {
			cuerpo = strings.Join(bloquesMd(propio), "\n")
		}
		out = append(out, marca+strings.TrimLeft(sangrarMd(cuerpo, aire), " "))
		for _, x := range sublistas {
			out = append(out, sangrarMd(listaMd(x), aire))
		}
	}
	return strings.Join(out, "\n")
}

func filasMd(n *html.Node) []*html.Node {
	var out []*html.Node
	for _, h := range hijosDe(n) {
		switch {
		case h.Type != html.ElementNode || h.Data == "table":
		case h.Data == "tr":
			out = append(out, h)
		default:
			out = append(out, filasMd(h)...)
		}
	}
	return out
}

// barrasDeCelda escapa cada `|` de una celda. En código o en una dirección puede venir ya con
// una `\` suelta delante, que se comería la nuestra y partiría la celda: se dobla también.
func barrasDeCelda(s string) string {
	return reBarras.ReplaceAllStringFunc(s, func(m string) string {
		b := m[:len(m)-1]
		if len(b)%2 == 1 {
			b += `\`
		}
		return b + `\|`
	})
}

// tablaMd es una tabla con barras. La primera fila hace de cabecera: Markdown exige una.
func tablaMd(n *html.Node) string {
	trs := filasMd(n)
	filas := make([][]string, 0, len(trs))
	ancho := 0
	for _, f := range trs {
		var fila []string
		for _, c := range hijosDe(f) {
			if c.Data != "td" && c.Data != "th" {
				continue
			}
			texto := lineaMd(hijosDe(c))
			if hayBloqueMd(hijosDe(c)) {
				texto = strings.Join(bloquesMd(hijosDe(c)), "\n")
			}
			fila = append(fila, reSaltos.ReplaceAllString(barrasDeCelda(texto), " "))
		}
		filas, ancho = append(filas, fila), max(ancho, len(fila))
	}
	if ancho == 0 {
		return ""
	}
	var out []string
	for i, f := range filas {
		out = append(out, "| "+strings.Join(append(f, make([]string, ancho-len(f))...), " | ")+" |")
		if i == 0 {
			out = append(out, "|"+strings.Repeat(" --- |", ancho))
		}
	}
	return strings.Join(out, "\n")
}

// codigoMd es un bloque de código, con la valla más larga que lo que lleve dentro.
func codigoMd(pre *html.Node) string {
	lenguaje := ""
	for _, h := range hijosDe(pre) {
		if h.Type == html.ElementNode && h.Data == "code" {
			lenguaje = atributo(h, "data-lenguaje")
			break
		}
	}
	if lenguaje == "texto" {
		lenguaje = ""
	}
	texto, valla := strings.TrimSuffix(llanoMd(pre), "\n"), "```"
	for strings.Contains(texto, valla) {
		valla += "`"
	}
	return valla + lenguaje + "\n" + texto + "\n" + valla
}

func tareaMd(n *html.Node) string {
	marca := " "
	for _, h := range hijosDe(n) {
		if h.Type == html.ElementNode && h.Data == "input" && tiene(h, "checked") {
			marca = "x"
		}
	}
	return strings.TrimRight("- ["+marca+"] "+strings.ReplaceAll(lineaMd(hijosDe(n)), "\n", " "), " ")
}

func bloqueMd(n *html.Node) string {
	hijos := hijosDe(n)
	switch n.Data {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		t := strings.ReplaceAll(lineaMd(hijos), "\n", " ")
		if t == "" {
			return ""
		}
		return strings.Repeat("#", int(n.Data[1]-'0')) + " " + t
	case "hr":
		return "---"
	case "pre":
		return codigoMd(n)
	case "ul", "ol":
		return listaMd(n)
	case "table":
		return tablaMd(n)
	case "summary":
		return envolverMd("**", lineaMd(hijos))
	}
	if atributo(n, "class") == "task-row" {
		return tareaMd(n)
	}
	cuerpo := strings.Join(bloquesMd(hijos), "\n\n")
	if n.Data == "blockquote" || tiene(n, "data-panel") {
		return citarMd(cuerpo)
	}
	return cuerpo
}

// bloquesMd son los bloques de unos nodos: lo suelto entre dos bloques es un párrafo, y las
// tareas seguidas van en líneas, no en párrafos.
func bloquesMd(ns []*html.Node) []string {
	var out []string
	var suelto []*html.Node
	trasTarea := false
	poner := func(md string, tarea bool) {
		if md == "" {
			return
		}
		if tarea && trasTarea {
			out[len(out)-1] += "\n" + md
		} else {
			out = append(out, md)
		}
		trasTarea = tarea
	}
	for _, n := range ns {
		if !esBloqueMd(n) {
			suelto = append(suelto, n)
			continue
		}
		poner(sinMarcaInicialMd(lineaMd(suelto)), false)
		suelto = nil
		poner(bloqueMd(n), atributo(n, "class") == "task-row")
	}
	poner(sinMarcaInicialMd(lineaMd(suelto)), false)
	return out
}

// htmlAMarkdown es el HTML de una nota en Markdown.
func htmlAMarkdown(fuente string) string {
	nodos, err := fragmento(fuente)
	if err != nil {
		return ""
	}
	return strings.Join(bloquesMd(nodos), "\n\n")
}
