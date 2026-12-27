// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"cmp"
	"encoding/base64"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// estiloHTML es lo que no sale de cada pieza.
const estiloHTML = `:root{color-scheme:light}
body{max-width:50em;margin:2em auto;padding:0 1em;background:#fff;color:#000;font-family:sans-serif;line-height:1.4}
img{max-width:100%;height:auto}
table{border-collapse:collapse;margin:1em 0}
th,td{padding:.2em .5em;text-align:start;vertical-align:top}
td>p,th>p{margin:0}
.fila{display:flex;gap:.3em 2em}
.fila>.fin{margin-inline-start:auto}
.entrada{margin:.2em 0;column-gap:.3em}
.guia{flex:1;min-width:1em;border-bottom:1px dotted;margin-bottom:.3em}
`

// paginaWeb es un HTML que se va escribiendo.
type paginaWeb struct {
	b        strings.Builder
	op       Opciones
	clases   lista // cada estilo de una pieza, una vez
	hojas    map[int]bool
	abiertas []listaAbierta
}

// listaAbierta es una con su último elemento sin cerrar.
type listaAbierta struct {
	nivel int
	tipo  string
	van   int // el número del último
}

func escribirHTML(d Documento, op Opciones) ([]byte, error) {
	w := &paginaWeb{op: op, hojas: map[int]bool{}}
	titulo := d.Titulo
	for _, h := range d.Hojas {
		w.hojas[h.Numero] = true
		for _, p := range h.Piezas {
			if titulo == "" && p.Clase == Titulo {
				titulo = strings.Join(strings.Fields(p.Texto()), " ")
			}
		}
	}
	rtl := len(d.Hojas) > 0 && d.Hojas[0].RTL
	ps, giradas := seguidas(d)
	for i, suyas := range deCorrido(d, ps, giradas) {
		h := d.Hojas[i]
		w.b.WriteString(`<section id="pagina-` + strconv.Itoa(h.Numero) + `"`)
		if h.RTL != rtl {
			w.b.WriteString(sentido(h.RTL))
		}
		w.b.WriteString(">\n")
		for _, p := range suyas {
			w.pieza(p.Pieza, p.tabs, h.RTL)
		}
		w.cerrarListas(-1)
		w.b.WriteString("</section>\n")
	}
	var out strings.Builder
	out.WriteString(`<!DOCTYPE html>` + "\n" + `<html`)
	if d.Idioma != "" {
		out.WriteString(` lang="` + escapar(d.Idioma) + `"`)
	}
	if rtl {
		out.WriteString(sentido(rtl))
	}
	out.WriteString(">\n<head>\n" + `<meta charset="utf-8">` + "\n" + `<meta name="viewport" content="width=device-width, initial-scale=1">` + "\n" +
		`<title>` + escapar(cmp.Or(strings.TrimSpace(titulo), op.Nombres.Documento, "Documento")) + "</title>\n")
	if d.Autor != "" {
		out.WriteString(`<meta name="author" content="` + escapar(d.Autor) + `">` + "\n")
	}
	out.WriteString("<style>\n" + estiloHTML)
	for i, c := range w.clases.xml {
		out.WriteString(`.c` + strconv.Itoa(i+1) + `{` + c + "}\n")
	}
	out.WriteString("</style>\n</head>\n<body>\n" + w.b.String() + "</body>\n</html>\n")
	return []byte(out.String()), nil
}

func sentido(rtl bool) string {
	if rtl {
		return ` dir="rtl"`
	}
	return ` dir="ltr"`
}

// clase da el atributo con la de ese estilo, y con otras de fijas.
func (w *paginaWeb) clase(estilo string, fijas ...string) string {
	if estilo != "" {
		fijas = append(fijas, "c"+strconv.Itoa(w.clases.numero(estilo)+1))
	}
	if len(fijas) == 0 {
		return ""
	}
	return ` class="` + strings.Join(fijas, " ") + `"`
}

// pieza escribe una, dentro de una página o de una celda. tabs son los sitios a los que salta su
// texto.
func (w *paginaWeb) pieza(p Pieza, tabs []tabulador, rtl bool) {
	if p.Clase == Elemento {
		w.elemento(p)
		return
	}
	w.cerrarListas(-1)
	de, a := "", "\n"
	switch p.Papel {
	case Cabecera:
		de, a = "<header>", "</header>\n"
	case Pie:
		de, a = "<footer>", "</footer>\n"
	}
	switch {
	case p.Clase == Tabla:
		w.b.WriteString(de)
		w.tabla(enOrden(p, rtl), rtl)
		w.b.WriteString(a)
	case p.Clase == Figura:
		if s := w.imagen(p); s != "" {
			w.b.WriteString(de + `<p>` + s + `</p>` + a)
		}
	case strings.TrimSpace(p.Texto()) == "":
	default:
		etiqueta, estilo, clases := `p`, comoVa(p), []string{}
		if esColor(p.Relleno) { // sin margen: los que van seguidos son un mismo recuadro
			estilo += `background:#` + strings.ToLower(p.Relleno) + `;margin:0;padding:.5em;`
		}
		if p.Clase == Titulo {
			etiqueta = `h` + strconv.Itoa(min(max(p.Nivel, 1), 6))
		}
		if p.Clase == Entrada {
			clases = append(clases, "entrada")
			if p.Nivel > 0 {
				estilo += `margin-inline-start:` + numero(1.5*float64(p.Nivel)) + `em;`
			}
		}
		if strings.Contains(p.Texto(), "\t") {
			clases = append(clases, "fila")
		}
		w.b.WriteString(de + `<` + etiqueta + w.clase(estilo, clases...) + `>` + w.renglon(p, tabs) + `</` + etiqueta + `>` + a)
	}
}

// renglon es el texto de una pieza. El que salta de un sitio a otro, como un concepto con su importe
// o la entrada de un índice, va en trozos.
func (w *paginaWeb) renglon(p Pieza, tabs []tabulador) string {
	trozos := partir(p.Tramos, "\t")
	if len(trozos) == 1 {
		return w.texto(p.Tramos, p.Clase == Titulo)
	}
	var b strings.Builder
	for i, ts := range trozos {
		if i > 0 && p.Clase == Entrada {
			b.WriteString(`<span class="guia"></span>`)
		}
		if i > 0 && i <= len(tabs) && tabs[i-1].alinear == Derecha {
			b.WriteString(`<span class="fin">`)
		} else {
			b.WriteString(`<span>`)
		}
		b.WriteString(w.texto(ts, p.Clase == Titulo) + `</span>`)
	}
	return b.String()
}

// comoVa es el estilo de un texto: hacia dónde se alinea y si sus espacios cuentan, como en un listado.
func comoVa(p Pieza) string {
	estilo := alineacionHTML(p.Alinear)
	if t := p.Texto(); strings.Contains(t, "  ") || strings.Contains(t, "\n ") {
		estilo += `white-space:pre-wrap;`
	}
	return estilo
}

func alineacionHTML(a Alineacion) string {
	switch a {
	case Centro:
		return `text-align:center;`
	case Derecha:
		return `text-align:right;`
	case Justificado:
		return `text-align:justify;`
	default:
		return ""
	}
}

func (w *paginaWeb) imagen(p Pieza) string {
	if p.Imagen == nil || w.op.SinImagenes {
		return ""
	}
	tipo := "image/png"
	if p.Imagen.Tipo == "jpg" {
		tipo = "image/jpeg"
	}
	const porPunto = 96.0 / 72
	return `<img src="data:` + tipo + `;base64,` + base64.StdEncoding.EncodeToString(p.Imagen.Datos) + `" alt="` + escapar(p.Alt) +
		`" width="` + entero(p.Caja.Ancho()*porPunto) + `" height="` + entero(p.Caja.Alto()*porPunto) + `">`
}

// texto son unos tramos. fuerte: ya van en negrita, como en un título.
func (w *paginaWeb) texto(ts []Tramo, fuerte bool) string {
	var b strings.Builder
	for i := 0; i < len(ts); {
		destino, j := w.destino(ts[i]), i
		for ; j < len(ts) && w.destino(ts[j]) == destino; j++ {
		}
		if destino != "" {
			b.WriteString(`<a href="` + escapar(destino) + `">`)
		}
		for _, t := range ts[i:j] {
			b.WriteString(w.tramo(t, fuerte, destino != ""))
		}
		if destino != "" {
			b.WriteString(`</a>`)
		}
		i = j
	}
	return b.String()
}

// destino es a dónde lleva un tramo, si se puede abrir.
func (w *paginaWeb) destino(t Tramo) string {
	if t.Pagina > 0 && w.hojas[t.Pagina] {
		return `#pagina-` + strconv.Itoa(t.Pagina)
	}
	return direccionValida(t.URL)
}

func (w *paginaWeb) tramo(t Tramo, fuerte, enlace bool) string {
	s := strings.NewReplacer("&#xA;", "<br>", "&#x9;", " ").Replace(escapar(t.Texto))
	if strings.TrimSpace(t.Texto) == "" {
		return s
	}
	l, estilo := t.Letra, ""
	if esColor(l.Resaltado) {
		estilo += `background:#` + strings.ToLower(l.Resaltado) + `;`
	}
	if esColor(l.Color) && l.Color != "000000" {
		estilo += `color:#` + strings.ToLower(l.Color) + `;`
	}
	if l.Genero == Fija {
		estilo += `font-family:monospace;`
	}
	if estilo != "" {
		s = `<span` + w.clase(estilo) + `>` + s + `</span>`
	}
	for _, m := range []struct {
		hay      bool
		etiqueta string
	}{{l.Sube > 0, "sup"}, {l.Sube < 0, "sub"}, {l.Tachada, "s"}, {l.Subrayada && !enlace, "u"}, {l.Cursiva, "em"}, {l.Negrita && !fuerte, "strong"}} {
		if m.hay {
			s = `<` + m.etiqueta + `>` + s + `</` + m.etiqueta + `>`
		}
	}
	return s
}

// signos de una lista que ya pone el navegador.
const signosDeSiempre = "•●○◦▪■·∙*o"

var reNumerado = expresion.Perezosa(`^(\d{1,9})\.$`)

// elemento escribe uno de una lista, y abre o cierra las que hagan falta para su nivel.
func (w *paginaWeb) elemento(p Pieza) {
	signo := strings.TrimSpace(p.Signo)
	tipo, n := "ul", 0
	if m := reNumerado.FindStringSubmatch(signo); m != nil {
		n, _ = strconv.Atoi(m[1])
	}
	if signo != "o" && strings.ContainsFunc(signo, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) {
		tipo = "ol"
	}
	w.cerrarListas(p.Nivel)
	k := len(w.abiertas) - 1
	if k >= 0 && w.abiertas[k].nivel == p.Nivel && w.abiertas[k].tipo != tipo {
		w.cerrarListas(p.Nivel - 1)
		k = len(w.abiertas) - 1
	}
	if k >= 0 && w.abiertas[k].nivel == p.Nivel {
		w.b.WriteString("</li>\n")
	} else {
		w.b.WriteString(`<` + tipo + ">\n")
		w.abiertas = append(w.abiertas, listaAbierta{nivel: p.Nivel, tipo: tipo})
		k++
	}
	a := &w.abiertas[k]
	a.van++
	atributos := ""
	switch {
	case n > 0:
		if n != a.van {
			atributos, a.van = ` value="`+strconv.Itoa(n)+`"`, n
		}
	case signo == "":
		atributos = w.clase(`list-style-type:none;`)
	case !strings.Contains(signosDeSiempre, signo):
		atributos = w.clase(`list-style-type:"` + textoDeCSS(signo) + ` ";`)
	}
	w.b.WriteString(`<li` + atributos + `>` + w.texto(p.Tramos, false))
}

// textoDeCSS es uno entre comillas. Un «<» no puede ir tal cual: «</style>» acaba la hoja de estilos
// esté donde esté.
func textoDeCSS(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < ' ':
		case strings.ContainsRune(`\"<`, r):
			b.WriteString(`\` + strconv.FormatInt(int64(r), 16) + ` `)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// cerrarListas cierra las que están más adentro de ese nivel.
func (w *paginaWeb) cerrarListas(nivel int) {
	for k := len(w.abiertas) - 1; k >= 0 && w.abiertas[k].nivel > nivel; k-- {
		w.b.WriteString("</li>\n</" + w.abiertas[k].tipo + ">\n")
		w.abiertas = w.abiertas[:k]
	}
}

func (w *paginaWeb) tabla(t Pieza, rtl bool) {
	cabecera := 0
	for cabecera < len(t.Filas) && t.Filas[cabecera].Titulo {
		cabecera++
	}
	// Una celda no puede salir de la cabecera al cuerpo.
	for f, fila := range t.Filas[:cabecera] {
		if slices.ContainsFunc(fila.Celdas, func(c Celda) bool { return f+c.Filas > cabecera }) {
			cabecera = 0
			break
		}
	}
	w.b.WriteString("<table>\n")
	tapadas := make([]int, len(t.Anchos)) // de cada columna, la primera fila que dejan libre las de encima
	for f, fila := range t.Filas {
		if f == 0 && cabecera > 0 {
			w.b.WriteString("<thead>\n")
		}
		if f == cabecera {
			w.b.WriteString(map[bool]string{true: "</thead>\n"}[f > 0] + "<tbody>\n")
		}
		w.b.WriteString("<tr>")
		van := 0
		huecos := func(hasta int) {
			for ; van < min(hasta, len(tapadas)); van++ {
				if tapadas[van] <= f {
					w.b.WriteString("<td></td>")
				}
			}
		}
		for _, c := range fila.Celdas {
			huecos(c.Columna)
			c.Filas, c.Columnas = min(max(c.Filas, 1), len(t.Filas)-f), max(c.Columnas, 1)
			w.celda(c, fila.Titulo, f < cabecera, rtl)
			van = max(van, c.Columna+c.Columnas)
			for k := c.Columna; k < min(van, len(tapadas)); k++ {
				tapadas[k] = f + c.Filas
			}
		}
		huecos(len(tapadas))
		w.b.WriteString("</tr>\n")
	}
	if cabecera == len(t.Filas) {
		w.b.WriteString("</thead>\n</table>\n")
		return
	}
	w.b.WriteString("</tbody>\n</table>\n")
}

func (w *paginaWeb) celda(c Celda, titulo, deColumna, rtl bool) {
	etiqueta, estilo := "td", ""
	if titulo {
		etiqueta = "th"
	}
	w.b.WriteString(`<` + etiqueta)
	if deColumna {
		w.b.WriteString(` scope="` + map[bool]string{true: "col", false: "colgroup"}[c.Columnas == 1] + `"`)
	}
	if c.Columnas > 1 {
		w.b.WriteString(` colspan="` + strconv.Itoa(c.Columnas) + `"`)
	}
	if c.Filas > 1 {
		w.b.WriteString(` rowspan="` + strconv.Itoa(c.Filas) + `"`)
	}
	if fondo := c.color(); esColor(fondo) {
		estilo += `background:#` + strings.ToLower(fondo) + `;`
	}
	solo := len(c.Piezas) == 1 && c.Piezas[0].Clase == Parrafo
	if solo {
		estilo += comoVa(c.Piezas[0])
	}
	estilo += map[Alineacion]string{Centro: `vertical-align:middle;`, Derecha: `vertical-align:bottom;`}[c.Vertical] + bordesHTML(c.Bordes)
	w.b.WriteString(w.clase(estilo) + `>`)
	if solo {
		w.b.WriteString(w.texto(c.Piezas[0].Tramos, titulo))
	} else {
		for _, p := range c.Piezas {
			p.Relleno = distinto(p.Relleno, c.color())
			w.pieza(p, nil, rtl)
		}
		w.cerrarListas(-1)
	}
	w.b.WriteString(`</` + etiqueta + `>`)
}

func bordesHTML(bs [4]Borde) string {
	uno := func(b Borde) string {
		if b.Grosor <= 0 {
			return ""
		}
		color := "000"
		if esColor(b.Color) {
			color = strings.ToLower(b.Color)
		}
		return entero(max(1, b.Grosor*96/72)) + `px solid #` + color + `;`
	}
	if s := uno(bs[0]); s != "" && s == uno(bs[1]) && s == uno(bs[2]) && s == uno(bs[3]) {
		return `border:` + s
	}
	out := ""
	for i, lado := range []string{"top", "right", "bottom", "left"} {
		if s := uno(bs[i]); s != "" {
			out += `border-` + lado + `:` + s
		}
	}
	return out
}

// escribirTexto lo da en texto: los párrafos, separados por una línea en blanco; los elementos de una
// lista y las entradas de un índice, seguidos; las columnas de una tabla, por tabuladores, y las
// páginas, por un salto.
func escribirTexto(d Documento) []byte {
	var b strings.Builder
	ps, giradas := seguidas(d)
	for i, suyas := range deCorrido(d, ps, giradas) {
		if i > 0 {
			b.WriteString("\f")
		}
		antes := Clase("")
		for _, p := range suyas {
			s := textoDePieza(p.Pieza, d.Hojas[i].RTL)
			if strings.TrimSpace(s) == "" {
				continue
			}
			if antes != "" && (p.Clase != antes || p.Clase != Elemento && p.Clase != Entrada) {
				b.WriteString("\n")
			}
			b.WriteString(s + "\n")
			antes = p.Clase
		}
	}
	return []byte(b.String())
}

func textoDePieza(p Pieza, rtl bool) string {
	switch p.Clase {
	case Tabla:
		return textoDeTabla(enOrden(p, rtl))
	case Elemento, Entrada:
		return strings.Repeat("  ", max(p.Nivel, 0)) + textoDe(tramosDe(p))
	default:
		return p.Texto()
	}
}

func textoDeTabla(t Pieza) string {
	filas := make([]string, len(t.Filas))
	for f, fila := range t.Filas {
		columnas := make([]string, len(t.Anchos))
		for _, c := range fila.Celdas {
			if c.Columna < len(columnas) {
				columnas[c.Columna] = strings.Join(strings.Fields(textoDeCelda(c)), " ")
			}
		}
		filas[f] = strings.TrimRight(strings.Join(columnas, "\t"), "\t")
	}
	return strings.Join(filas, "\n")
}
