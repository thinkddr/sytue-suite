// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// # Una celda con letra distinta en partes de su texto
//
// Quien edita una celda puede poner en negrita o en color solo una palabra, y Excel y Calc lo
// guardan igual. En el documento es el HTML de la celda («uno <b>dos</b>»); aquí se lee como
// tramos, que es lo que pintan el lienzo nativo y las descargas, y lo que escriben los importadores.

// LetraTramo es la letra de un tramo. La negrita y la cursiva son las que se ven, con las del
// envoltorio de la celda; lo demás, solo lo que el tramo dice («» o 0, lo de la celda).
type LetraTramo struct {
	Negrita, Cursiva, Subraya, Tacha, Sup, Sub bool
	Tinta                                      string  // «#RRGGBB»
	Fuente                                     string  // la familia
	Tam                                        float64 // en puntos
}

// TramoCelda es un trozo seguido del texto de una celda con la misma letra.
type TramoCelda struct {
	Texto string
	LetraTramo
}

var (
	rePartesEtiqueta = expresion.Perezosa(`^<(/?)([a-zA-Z][a-zA-Z0-9]*)([^>]*)>$`)
	reAtributo       = expresion.Perezosa(`([a-zA-Z-]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+))`)
	reColorRGB       = expresion.Perezosa(`(?i)^rgb\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*\)$`)
	reColorHex       = expresion.Perezosa(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
)

// LeerTramos son los tramos del texto de una celda, que juntos dan TextoCelda, y si se ha
// entendido todo su HTML: con una etiqueta, un atributo o una entidad que no son de aquí,
// reescribirla sería adivinar.
func LeerTramos(html string) (tramos []TramoCelda, entendida bool) {
	p := LeerCelda(html)
	l := lectorTramos{letra: LetraTramo{Negrita: p.Negrita, Cursiva: p.Cursiva}, entendida: true}
	resto := p.Dentro
	for resto != "" {
		m := reEtiqueta.FindStringIndex(resto)
		if m == nil {
			break
		}
		l.texto(resto[:m[0]])
		l.etiqueta(resto[m[0]:m[1]])
		resto = resto[m[1]:]
	}
	l.texto(resto)
	return l.tramos, l.entendida
}

type tramoAbierto struct {
	etiqueta string
	antes    LetraTramo
}

type lectorTramos struct {
	tramos    []TramoCelda
	letra     LetraTramo
	abiertos  []tramoAbierto
	entendida bool
}

func (l *lectorTramos) texto(html string) {
	if html == "" {
		return
	}
	l.entendida = l.entendida && entidadesPropias(html) && !strings.Contains(html, "<")
	l.poner(desescapador.Replace(html))
}

func (l *lectorTramos) poner(t string) {
	if n := len(l.tramos); n > 0 && l.tramos[n-1].LetraTramo == l.letra {
		l.tramos[n-1].Texto += t
		return
	}
	l.tramos = append(l.tramos, TramoCelda{Texto: t, LetraTramo: l.letra})
}

// entidadesPropias dice si un HTML solo lleva las cinco entidades de TextoCelda.
func entidadesPropias(html string) bool {
	for i := strings.IndexByte(html, '&'); i >= 0; i = strings.IndexByte(html, '&') {
		html = html[i:]
		k := slices.IndexFunc(entidades, func(e string) bool { return strings.HasPrefix(html, e) })
		if k < 0 {
			return false
		}
		html = html[len(entidades[k]):]
	}
	return true
}

var entidades = []string{"&amp;", "&lt;", "&gt;", "&quot;", "&nbsp;"}

func (l *lectorTramos) etiqueta(e string) {
	m := rePartesEtiqueta.FindStringSubmatch(e)
	if m == nil {
		l.entendida = false
		return
	}
	nombre := strings.ToLower(m[2])
	if nombre == "br" {
		l.poner("\n")
		return
	}
	if m[1] == "/" {
		for i, a := range slices.Backward(l.abiertos) {
			if a.etiqueta == nombre {
				l.letra, l.abiertos = a.antes, l.abiertos[:i]
				return
			}
		}
		l.entendida = false
		return
	}
	l.abiertos = append(l.abiertos, tramoAbierto{nombre, l.letra})
	l.abrir(nombre)
	for _, a := range reAtributo.FindAllStringSubmatch(m[3], -1) {
		l.atributo(nombre, strings.ToLower(a[1]), desescapador.Replace(a[2]+a[3]+a[4]))
	}
}

func (l *lectorTramos) abrir(nombre string) {
	switch nombre {
	case "b", "strong":
		l.letra.Negrita = true
	case "i", "em":
		l.letra.Cursiva = true
	case "u", "ins":
		l.letra.Subraya = true
	case "s", "strike", "del":
		l.letra.Tacha = true
	case "sup":
		l.letra.Sup, l.letra.Sub = true, false
	case "sub":
		l.letra.Sup, l.letra.Sub = false, true
	case "span", "font":
	default:
		l.entendida = false
	}
}

func (l *lectorTramos) atributo(etiqueta, nombre, valor string) {
	switch {
	case nombre == "style":
		for d := range strings.SplitSeq(valor, ";") {
			if k, v, hay := strings.Cut(d, ":"); hay {
				l.declaracion(strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v))
			}
		}
	case etiqueta == "font" && nombre == "color":
		l.declaracion("color", valor)
	case etiqueta == "font" && nombre == "face":
		l.declaracion("font-family", valor)
	default:
		l.entendida = false
	}
}

func (l *lectorTramos) declaracion(k, v string) {
	x, minuscula := &l.letra, strings.ToLower(v)
	switch k {
	case "color":
		if c := colorDeCSS(v); c != "" {
			x.Tinta = c
			return
		}
	case "font-weight":
		n, _ := strconv.Atoi(minuscula)
		x.Negrita = n >= 600 || minuscula == "bold" || minuscula == "bolder"
		return
	case "font-style":
		x.Cursiva = minuscula != "normal"
		return
	case "text-decoration", "text-decoration-line":
		// Lo que subraya quien lo contiene no lo quita un «none» de dentro.
		x.Subraya = x.Subraya || strings.Contains(minuscula, "underline")
		x.Tacha = x.Tacha || strings.Contains(minuscula, "line-through")
		return
	case "vertical-align":
		x.Sup, x.Sub = minuscula == "super", minuscula == "sub"
		return
	case "font-family":
		primera, _, _ := strings.Cut(v, ",")
		x.Fuente = strings.Trim(strings.TrimSpace(primera), `"'`)
		return
	case "font-size":
		if pt := puntosDeCSS(minuscula); pt > 0 {
			x.Tam = pt
			return
		}
	}
	l.entendida = false
}

// puntosDeCSS es un tamaño en puntos; 0 si no va en puntos ni en píxeles.
func puntosDeCSS(v string) float64 {
	por := 1.0
	n, ok := strings.CutSuffix(v, "pt")
	if !ok {
		if n, ok = strings.CutSuffix(v, "px"); !ok {
			return 0
		}
		por = 0.75
	}
	x, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
	if err != nil || math.IsNaN(x) || x <= 0 || x > 1000 {
		return 0
	}
	return math.Round(x*por*4) / 4
}

// colorDeCSS es un color de los que escribe un navegador como «#RRGGBB»; «» si no lo es.
func colorDeCSS(v string) string {
	if m := reColorRGB.FindStringSubmatch(v); m != nil {
		n := 0
		for _, c := range m[1:] {
			x, _ := strconv.Atoi(c)
			n = n<<8 | min(x, 255)
		}
		hex := strconv.FormatInt(int64(n), 16)
		return "#" + strings.ToUpper(strings.Repeat("0", 6-len(hex))+hex)
	}
	if !reColorHex.MatchString(v) {
		return ""
	}
	v = strings.ToUpper(v)
	if len(v) == 4 {
		v = string([]byte{'#', v[1], v[1], v[2], v[2], v[3], v[3]})
	}
	return v
}

// HTMLDeTramos es el HTML de una celda con esos tramos: lo inverso de LeerTramos. Lo que llevan
// todos en negrita o en cursiva es el envoltorio de la celda.
func HTMLDeTramos(alinear string, tramos []TramoCelda) string {
	p := PartesCelda{
		Alinear: alinear,
		Negrita: !slices.ContainsFunc(tramos, func(t TramoCelda) bool { return !t.Negrita }),
		Cursiva: !slices.ContainsFunc(tramos, func(t TramoCelda) bool { return !t.Cursiva }),
	}
	junta := lectorTramos{}
	for _, t := range tramos {
		if t.Texto != "" {
			junta.letra = t.LetraTramo
			junta.poner(t.Texto)
		}
	}
	var b strings.Builder
	for _, t := range junta.tramos {
		t.Negrita, t.Cursiva = t.Negrita && !p.Negrita, t.Cursiva && !p.Cursiva
		b.WriteString(t.html())
	}
	p.Dentro = b.String()
	return p.HTML()
}

func (t TramoCelda) html() string {
	out := EscaparHTML(t.Texto)
	var css []string
	if t.Tinta != "" {
		css = append(css, "color: "+t.Tinta)
	}
	if t.Fuente != "" {
		css = append(css, "font-family: "+strings.NewReplacer(`"`, "", "'", "", ";", "", "<", "", ">", "", "&", "").Replace(t.Fuente))
	}
	if t.Tam > 0 {
		css = append(css, "font-size: "+strconv.FormatFloat(t.Tam, 'f', -1, 64)+"pt")
	}
	if len(css) > 0 {
		out = `<span style="` + strings.Join(css, "; ") + `;">` + out + "</span>"
	}
	for _, e := range []struct {
		lleva    bool
		etiqueta string
	}{{t.Sub, "sub"}, {t.Sup, "sup"}, {t.Tacha, "s"}, {t.Subraya, "u"}, {t.Cursiva, "i"}, {t.Negrita, "b"}} {
		if e.lleva {
			out = "<" + e.etiqueta + ">" + out + "</" + e.etiqueta + ">"
		}
	}
	return out
}

// TramosDistintos son los tramos de una celda cuyo texto lleva más de una letra, o una que no
// cabe en su envoltorio; nil en las demás, que son casi todas.
func TramosDistintos(html string) []TramoCelda {
	if !strings.Contains(html, "<") || !strings.Contains(LeerCelda(html).Dentro, "<") {
		return nil
	}
	ts, _ := LeerTramos(html)
	if len(ts) == 1 && ts[0].LetraTramo == (LetraTramo{Negrita: ts[0].Negrita, Cursiva: ts[0].Cursiva}) {
		return nil
	}
	return ts
}

// TramosVistos son los TramosDistintos de una celda en la que se lee `texto`: sin el apóstrofo que la
// fuerza a ser texto, y nil si lo que se lee es otra cosa, como un número con su formato.
func TramosVistos(html, texto string) []TramoCelda {
	ts := TramosDistintos(html)
	junto := ""
	for _, t := range ts {
		junto += t.Texto
	}
	switch junto {
	case texto:
		return ts
	case "'" + texto:
		ts[0].Texto = strings.TrimPrefix(ts[0].Texto, "'")
		return ts
	}
	return nil
}

// ConTexto es la celda con otro texto y su formato: el de su envoltorio y, en lo que el texto no
// cambia, el de cada tramo. Lo escrito en medio lleva la letra de lo que tiene delante, como al
// teclear en la propia celda.
func ConTexto(html, texto string) string {
	p := LeerCelda(html)
	tramos := TramosDistintos(html)
	if tramos == nil || strings.HasPrefix(texto, "=") {
		p.Dentro = EscaparHTML(texto)
		return p.HTML()
	}
	antes, ahora := []rune(TextoCelda(html)), []rune(texto)
	letras := letrasDe(tramos)
	pre := 0
	for pre < min(len(antes), len(ahora)) && antes[pre] == ahora[pre] {
		pre++
	}
	suf := 0
	for suf < min(len(antes), len(ahora))-pre && antes[len(antes)-1-suf] == ahora[len(ahora)-1-suf] {
		suf++
	}
	de := func(i int) LetraTramo {
		switch {
		case i < pre:
			return letras[i]
		case i >= len(ahora)-suf:
			return letras[i-len(ahora)+len(antes)]
		case pre > 0:
			return letras[pre-1]
		}
		return letras[0]
	}
	return HTMLDeTramos(p.Alinear, tramosDe(ahora, de))
}

// LetraEn cambia la letra de los caracteres [desde, hasta) del texto de una celda.
func LetraEn(html string, desde, hasta int, cambiar func(*LetraTramo)) string {
	tramos, _ := LeerTramos(html)
	letras := letrasDe(tramos)
	for i := max(desde, 0); i < min(hasta, len(letras)); i++ {
		cambiar(&letras[i])
	}
	return HTMLDeTramos(LeerCelda(html).Alinear, tramosDe([]rune(TextoCelda(html)), func(i int) LetraTramo { return letras[i] }))
}

// letrasDe es la letra de cada carácter.
func letrasDe(tramos []TramoCelda) []LetraTramo {
	var out []LetraTramo
	for _, t := range tramos {
		for range []rune(t.Texto) {
			out = append(out, t.LetraTramo)
		}
	}
	return out
}

func tramosDe(texto []rune, letra func(int) LetraTramo) []TramoCelda {
	out := make([]TramoCelda, len(texto))
	for i, r := range texto {
		out[i] = TramoCelda{Texto: string(r), LetraTramo: letra(i)}
	}
	return out
}
