// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// Las celdas con letra distinta en partes de su texto (formula.TramoCelda) y los ficheros: en
// OOXML, una cadena enriquecida (`<r>` con su `<rPr>`, ECMA-376 §18.4.4), cuya letra va entera; en
// ODF, un `text:span` con su estilo, que solo dice lo que cambia de la celda.

// maxTramosLibro acota los tramos que se guardan al leer un libro: los de más quedan en texto llano.
const maxTramosLibro = 100_000

// conTramos apunta los tramos de una celda de texto, sin el apóstrofo que lo fuerza a serlo.
func (c *cellVal) conTramos(cellHTML string) {
	if c.isNum || c.isForm || c.isBool {
		return
	}
	ts := formula.TramosDistintos(cellHTML)
	if len(ts) == 0 {
		return
	}
	if n := len(formula.TextoCelda(cellHTML)) - len(c.raw); n == 1 && strings.HasPrefix(ts[0].Texto, "'") {
		ts[0].Texto = ts[0].Texto[1:]
	}
	if textoDeTramos(ts) == c.raw {
		c.tramos = ts
	}
}

func textoDeTramos(ts []formula.TramoCelda) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.Texto)
	}
	return b.String()
}

// --- Escribir ---

// letraDeCelda es la de la celda entera.
func letraDeCelda(negrita, cursiva bool, st cellStyle) formula.LetraTramo {
	return formula.LetraTramo{
		Negrita: negrita, Cursiva: cursiva, Subraya: st.U, Tacha: st.S, Sup: st.Sup, Sub: st.Sub,
		Tinta: colorHex(st.Color), Fuente: st.Font, Tam: float64(st.Size),
	}
}

// cadenaXlsx es el contenido de una cadena de OOXML: su texto o, si los lleva, sus tramos.
func cadenaXlsx(c cellVal) string {
	texto := func(t string) string {
		return `<t xml:space="preserve">` + xmlEscape(conEscapesOOXML(t)) + `</t>`
	}
	if c.tramos == nil {
		return texto(c.raw)
	}
	var b strings.Builder
	for _, t := range c.tramos {
		x := c // la letra de la celda, con lo que dice el tramo
		x.negrita, x.cursiva = t.Negrita, t.Cursiva
		x.estilo.U, x.estilo.S = c.estilo.U || t.Subraya, c.estilo.S || t.Tacha
		if t.Sup || t.Sub {
			x.estilo.Sup, x.estilo.Sub = t.Sup, t.Sub
		}
		x.estilo.Color, x.estilo.Font = cmp.Or(t.Tinta, c.estilo.Color), cmp.Or(t.Fuente, c.estilo.Font)
		if t.Tam > 0 {
			x.estilo.Size = tamanoDeCelda(t.Tam)
		}
		letra := cmp.Or(fuenteXlsx(x), fuenteBase)
		b.WriteString(`<r>` + strings.NewReplacer("<font>", "<rPr>", "</font>", "</rPr>", "<name ", "<rFont ").Replace(letra) + texto(t.Texto) + `</r>`)
	}
	return b.String()
}

func tamanoDeCelda(pt float64) int { return min(96, max(6, int(math.Round(pt)))) }

// textoDeCelda son los párrafos de una celda de texto de ODF.
func (o *odsStyles) textoDeCelda(c cellVal) string {
	if c.tramos == nil {
		return parrafosODS(c.raw)
	}
	var b strings.Builder
	b.WriteString(`<text:p>`)
	for _, t := range c.tramos {
		nombre := o.estiloDeTramo(c, t.LetraTramo)
		for i, l := range strings.Split(t.Texto, "\n") {
			if i > 0 {
				b.WriteString(`</text:p><text:p>`)
			}
			switch {
			case l == "":
			case nombre == "":
				b.WriteString(espaciosODF(l))
			default:
				b.WriteString(`<text:span text:style-name="` + nombre + `">` + espaciosODF(l) + `</text:span>`)
			}
		}
	}
	b.WriteString(`</text:p>`)
	return b.String()
}

// estiloDeTramo es el estilo de texto de un tramo; "" si no cambia nada de su celda.
func (o *odsStyles) estiloDeTramo(c cellVal, t formula.LetraTramo) string {
	var p strings.Builder
	if t.Negrita != c.negrita {
		p.WriteString(` fo:font-weight="` + map[bool]string{true: "bold", false: "normal"}[t.Negrita] + `"`)
	}
	if t.Cursiva != c.cursiva {
		p.WriteString(` fo:font-style="` + map[bool]string{true: "italic", false: "normal"}[t.Cursiva] + `"`)
	}
	if t.Tinta != "" {
		p.WriteString(` fo:color="` + strings.ToLower(t.Tinta) + `"`)
	}
	if t.Fuente != "" {
		p.WriteString(` fo:font-family="` + xmlEscape(t.Fuente) + `" style:font-name="` + xmlEscape(t.Fuente) + `"`)
	}
	if t.Tam > 0 {
		p.WriteString(` fo:font-size="` + strconv.FormatFloat(t.Tam, 'f', -1, 64) + `pt"`)
	}
	p.WriteString(rayasODS(t.Subraya, t.Tacha, t.Sup, t.Sub))
	if p.Len() == 0 {
		return ""
	}
	if n, ok := o.seen["t:"+p.String()]; ok {
		return n
	}
	o.n++
	n := "T" + strconv.Itoa(o.n)
	o.seen["t:"+p.String()] = n
	o.defs.WriteString(`<style:style style:name="` + n + `" style:family="text"><style:text-properties` + p.String() + `/></style:style>`)
	return n
}

// rayasODS son el subrayado, el tachado y el índice de una letra de ODF.
func rayasODS(subraya, tacha, sup, sub bool) string {
	out := ""
	if subraya {
		out += ` style:text-underline-style="solid" style:text-underline-width="auto" style:text-underline-color="font-color"`
	}
	if tacha {
		out += ` style:text-line-through-style="solid"`
	}
	if sup {
		out += ` style:text-position="super 58%"`
	} else if sub {
		out += ` style:text-position="sub 58%"`
	}
	return out
}

// --- Leer ---

// runXlsx es un `<r>` de una cadena enriquecida. Sin `rPr` lleva la letra de su celda.
type runXlsx struct {
	T     string `xml:"t"`
	Letra *struct {
		fuenteDeXlsx
		RFont struct {
			Val string `xml:"val,attr"`
		} `xml:"rFont"`
	} `xml:"rPr"`
}

// cadenasXlsx es la tabla de cadenas del libro: el texto de cada una y, de las que tienen partes con
// otra letra, sus tramos.
type cadenasXlsx struct {
	textos []string
	ricas  map[int][]runXlsx
}

// apuntar guarda los tramos de la última cadena leída, si alguno dice su letra.
func (c *cadenasXlsx) apuntar(runs []runXlsx, cuantos *int) {
	if !conLetra(runs) || *cuantos+len(runs) > maxTramosLibro {
		return
	}
	if c.ricas == nil {
		c.ricas = map[int][]runXlsx{}
	}
	*cuantos += len(runs)
	c.ricas[len(c.textos)-1] = runs
}

func conLetra(runs []runXlsx) bool {
	return slices.ContainsFunc(runs, func(r runXlsx) bool { return r.Letra != nil })
}

// runsDe son los tramos de la cadena de una celda; nil si no los lleva.
func (c *cadenasXlsx) runsDe(cel celdaXlsx) []runXlsx {
	switch cel.Type {
	case "s":
		if i, err := strconv.Atoi(strings.TrimSpace(cel.V)); err == nil {
			return c.ricas[i]
		}
	case "inlineStr":
		if cel.Is.T == "" && conLetra(cel.Is.R) {
			return cel.Is.R
		}
	}
	return nil
}

// celdaConRuns es el HTML de una celda cuya cadena lleva tramos, y su estilo, del que sale lo que
// no llevan todos. falso si no se puede: vale el texto llano.
func (e *xlsxEstilos) celdaConRuns(runs []runXlsx, texto string, xf xlsxXf) (string, cellStyle, bool) {
	if len(runs) == 0 {
		return "", cellStyle{}, false
	}
	deCelda := letraDeCelda(xf.negrita, xf.cursiva, xf.estilo)
	tramos := make([]formula.TramoCelda, len(runs))
	for i, r := range runs {
		tramos[i] = formula.TramoCelda{Texto: saltosLlanos.Replace(sinEscapesOOXML(r.T)), LetraTramo: deCelda}
		if r.Letra != nil {
			f := r.Letra.fuenteDeXlsx
			f.Name.Val = r.Letra.RFont.Val
			neg, cur, st := e.letra(f)
			tramos[i].LetraTramo = letraDeCelda(neg, cur, st)
		}
	}
	return celdaConTramos(tramos, texto, xf.alinear, xf.estilo, e.tamBase())
}

// saltosLlanos deja los saltos de línea de una cadena como los de una celda.
var saltosLlanos = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// celdaConTramos reparte la letra entera de cada tramo entre el estilo de la celda —lo que llevan
// todos— y su HTML. tamSerie es el tamaño de una letra que no dice otro.
func celdaConTramos(tramos []formula.TramoCelda, texto, alinear string, st cellStyle, tamSerie float64) (string, cellStyle, bool) {
	if llano := textoDeTramos(tramos); texto == "'"+llano {
		tramos[0].Texto = "'" + tramos[0].Texto
	} else if texto != llano {
		return "", st, false
	}
	marca := func(de func(*formula.LetraTramo) *bool, enCelda *bool) {
		*enCelda = !slices.ContainsFunc(tramos, func(t formula.TramoCelda) bool { return !*de(&t.LetraTramo) })
		for i := range tramos {
			if x := de(&tramos[i].LetraTramo); *enCelda {
				*x = false
			}
		}
	}
	marca(func(l *formula.LetraTramo) *bool { return &l.Subraya }, &st.U)
	marca(func(l *formula.LetraTramo) *bool { return &l.Tacha }, &st.S)
	marca(func(l *formula.LetraTramo) *bool { return &l.Sup }, &st.Sup)
	marca(func(l *formula.LetraTramo) *bool { return &l.Sub }, &st.Sub)

	st.Color = repartir(tramos, func(l *formula.LetraTramo) *string { return &l.Tinta }, st.Color, "#000000")
	st.Font = repartir(tramos, func(l *formula.LetraTramo) *string { return &l.Fuente }, st.Font, fuentesDelEditor[0])
	st.Size = int(repartir(tramos, func(l *formula.LetraTramo) *float64 { return &l.Tam }, float64(st.Size), tamSerie))
	return formula.HTMLDeTramos(alinear, tramos), st, true
}

// repartir deja en la celda el valor que llevan todos los tramos, o el que ya tenía, y en cada tramo
// solo el que no es ese. `serie` es cómo se dice en un tramo el valor de serie, que es no decir nada.
func repartir[T comparable](tramos []formula.TramoCelda, de func(*formula.LetraTramo) *T, enCelda, serie T) T {
	var nada T
	if comun := *de(&tramos[0].LetraTramo); !slices.ContainsFunc(tramos, func(t formula.TramoCelda) bool { return *de(&t.LetraTramo) != comun }) {
		enCelda = comun
	}
	for i := range tramos {
		switch x := de(&tramos[i].LetraTramo); *x {
		case enCelda:
			*x = nada
		case nada:
			*x = serie
		}
	}
	return enCelda
}

// tramoODS es un trozo del texto de una celda de ODF y los estilos de los `text:span` que lo
// contienen, de fuera adentro.
type tramoODS struct {
	texto   string
	estilos []string
}

// tramosODS recoge el texto de una celda de ODF a la vez que sus tramos.
type tramosODS struct {
	texto    strings.Builder
	tramos   []tramoODS
	abiertos []string
	hay      bool
}

func (t *tramosODS) escribir(s string) {
	t.texto.WriteString(s)
	if n := len(t.tramos); n > 0 && slices.Equal(t.tramos[n-1].estilos, t.abiertos) {
		t.tramos[n-1].texto += s
		return
	}
	t.tramos = append(t.tramos, tramoODS{s, slices.Clone(t.abiertos)})
}

func (t *tramosODS) abrir(se xml.StartElement) {
	t.hay = true
	t.abiertos = append(t.abiertos, attrLocal(se, "style-name"))
}

func (t *tramosODS) cerrar() {
	if n := len(t.abiertos); n > 0 {
		t.abiertos = t.abiertos[:n-1]
	}
}

// deTexto son los tramos leídos, o nil si la celda no lleva ninguno con letra propia.
func (t *tramosODS) deTexto() []tramoODS {
	if !t.hay || len(t.tramos) > maxTramosLibro {
		return nil
	}
	return t.tramos
}

// celdaConSpans es celdaConRuns para ODF.
func (e *odsEstilos) celdaConSpans(spans []tramoODS, texto string, v odsVisual) (string, cellStyle, bool) {
	if e == nil || len(spans) == 0 {
		return "", cellStyle{}, false
	}
	base, _ := e.propiedades("Default", 0)
	tramos := make([]formula.TramoCelda, len(spans))
	for i, s := range spans {
		l := letraDeCelda(v.negrita, v.cursiva, v.estilo)
		for _, n := range s.estilos {
			letraDeODS(e.textos[n], base, &l)
		}
		tramos[i] = formula.TramoCelda{Texto: s.texto, LetraTramo: l}
	}
	return celdaConTramos(tramos, texto, v.alinear, v.estilo, float64(cmp.Or(longitudPt(base["font-size"]), 10)))
}

// letraDeODS pone en `l` lo que dicen de la letra las propiedades de un estilo de ODF; `base` son
// las del estilo de serie, cuya familia y cuerpo no se apuntan.
func letraDeODS(p, base map[string]string, l *formula.LetraTramo) {
	if w := p["font-weight"]; w != "" {
		l.Negrita = w == "bold" || atoiDefault(w, 0) >= 600
	}
	if s := p["font-style"]; s != "" {
		l.Cursiva = s == "italic" || s == "oblique"
	}
	if u := p["text-underline-style"]; u != "" {
		l.Subraya = u != "none"
	}
	if s := p["text-line-through-style"]; s != "" {
		l.Tacha = s != "none"
	}
	if c := colorHex(p["color"]); c != "" {
		if l.Tinta = c; c == "#000000" {
			l.Tinta = ""
		}
	}
	if pos := strings.Fields(p["text-position"]); len(pos) > 0 {
		alto, _ := strconv.ParseFloat(strings.TrimSuffix(pos[0], "%"), 64)
		l.Sup, l.Sub = pos[0] == "super" || alto > 0, pos[0] == "sub" || alto < 0
	}
	fuente := func(m map[string]string) string { return strings.Trim(cmp.Or(m["font-name"], m["font-family"]), `'"`) }
	if f := fuente(p); f != "" {
		l.Fuente = ""
		if !strings.EqualFold(f, fuente(base)) {
			l.Fuente = fuenteDelEditor(f)
		}
	}
	if t := longitudPt(p["font-size"]); t > 0 {
		if l.Tam = float64(tamanoDeCelda(float64(t))); t == longitudPt(base["font-size"]) {
			l.Tam = 0
		}
	}
}

// fuenteDelEditor es una familia como la escribe el editor; "" si no la sabe pintar.
func fuenteDelEditor(f string) string {
	for _, fam := range fuentesDelEditor {
		if strings.EqualFold(f, fam) {
			return fam
		}
	}
	return ""
}

// --- PDF ---

// tramosImpresos son los de una celda con letra distinta en partes de su texto, sobre la de la celda ya
// vestida; nil en las demás.
func tramosImpresos(html string, c *pdfdoc.CeldaRejilla, k float64) []pdfdoc.Fragmento {
	ts := formula.TramosVistos(html, c.Texto)
	if ts == nil {
		return nil
	}
	p := formula.LeerCelda(html)
	out := make([]pdfdoc.Fragmento, 0, len(ts))
	for _, t := range ts {
		f := c.Fragmento
		f.Texto = t.Texto
		// La negrita que la celda no pone es de la cabecera de su tabla o de un formato condicional.
		f.Negrita = t.Negrita || c.Negrita && !p.Negrita
		f.Cursiva = t.Cursiva || c.Cursiva && !p.Cursiva
		f.Subrayado, f.Tachado = f.Subrayado || t.Subraya, f.Tachado || t.Tacha
		if t.Tinta != "" {
			f.Color = sinAlmohadilla(t.Tinta)
		}
		if t.Fuente != "" {
			f.Familia = familiaPDF(t.Fuente, "")
		}
		if t.Tam > 0 {
			f.Tam = t.Tam * k
		}
		switch {
		case t.Sup:
			f.Indice = 1
		case t.Sub:
			f.Indice = -1
		}
		out = append(out, f)
	}
	return out
}
