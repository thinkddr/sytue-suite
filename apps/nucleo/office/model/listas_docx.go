// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Las listas numeradas y los marcadores de un .docx, en los dos sentidos.
//
// En el editor cada elemento lleva su número (el `value` del `<li>`) y en Word sale de contar
// los párrafos de la misma lista (w:abstractNum) por niveles. contadorListas es esa cuenta, y
// la usan los dos lados: al importar dice qué número enseña cada párrafo, y al exportar, si la
// lista en curso daría el que toca o hay que empezar otra con su comienzo (startOverride).

// numDocx es un w:num que añade la exportación (numId 3, 4…): de viñetas propias, o de una
// numeración con su estilo que empieza en `inicio` en el nivel `nivel` (0, donde toque).
type numDocx struct {
	vineta, estilo string
	nivel, inicio  int
}

// abstracto es la lista de la que cuelga: las que la comparten siguen la misma cuenta.
func (n numDocx) abstracto() string { return n.vineta + "\x00" + n.estilo }

// contadorListas lleva la cuenta de cada lista por niveles (§17.9.11 y §17.9.26).
type contadorListas struct {
	cuentas map[string]*[9]int // lista -> último número de cada nivel; 0 es sin empezar
	usados  map[string]bool    // comienzos (numId y nivel) que ya se han aplicado
}

// mirar dice el número que llevaría un párrafo, sin contarlo: el siguiente de su nivel o, si
// el nivel empieza ahora, el de `inicio`. El `salto` de un w:num solo vale la primera vez.
func (c *contadorListas) mirar(lista, num string, nivel, inicio, salto int) int {
	ultimo := 0
	if n := c.cuentas[lista]; n != nil {
		ultimo = n[nivel]
	}
	switch {
	case salto > 0 && (ultimo == 0 || !c.usados[num+"/"+strconv.Itoa(nivel)]):
		return salto
	case ultimo == 0:
		return max(inicio, 1)
	}
	return ultimo + 1
}

func (c *contadorListas) contar(lista, num string, nivel, inicio, salto int) int {
	n := c.mirar(lista, num, nivel, inicio, salto)
	if c.cuentas == nil {
		c.cuentas, c.usados = map[string]*[9]int{}, map[string]bool{}
	}
	niveles := c.cuentas[lista]
	if niveles == nil {
		niveles = &[9]int{}
		c.cuentas[lista] = niveles
	}
	niveles[nivel] = n
	for i := nivel + 1; i < len(niveles); i++ {
		niveles[i] = 0 // un nivel vuelve a empezar tras uno por encima
	}
	c.usados[num+"/"+strconv.Itoa(nivel)] = true
	return n
}

// numLista es el numId de un elemento de lista. El 1 y el 2 son las listas de siempre; las
// viñetas propias, los estilos de numeración y los comienzos añaden los suyos.
func (w *docxWriter) numLista(p xpara) string {
	if p.list != "number" {
		if p.vineta == "" {
			return "1"
		}
		return w.numPropio(numDocx{vineta: p.vineta})
	}
	nivel := min(max(p.level, 0), 8)
	clave := numDocx{estilo: p.numeracion}
	id := w.vigentes[p.numeracion]
	switch {
	case id != "":
	case p.numeracion == "":
		id = "2"
	default:
		id = w.numPropio(clave)
	}
	if p.numero > 0 && w.cuenta.mirar(clave.abstracto(), id, nivel, 1, w.saltoDe(id, nivel)) != p.numero {
		w.nums = append(w.nums, numDocx{estilo: p.numeracion, nivel: nivel, inicio: p.numero})
		id = strconv.Itoa(len(w.nums) + 2)
	}
	w.vigentes[p.numeracion] = id
	w.cuenta.contar(clave.abstracto(), id, nivel, 1, w.saltoDe(id, nivel))
	return id
}

func (w *docxWriter) numPropio(n numDocx) string {
	i := slices.Index(w.nums, n)
	if i < 0 {
		w.nums = append(w.nums, n)
		i = len(w.nums) - 1
	}
	return strconv.Itoa(i + 3)
}

// saltoDe es el comienzo que da ese w:num en ese nivel, o 0.
func (w *docxWriter) saltoDe(id string, nivel int) int {
	if i := atoiDefault(id, 0) - 3; i >= 0 && w.nums[i].nivel == nivel {
		return w.nums[i].inicio
	}
	return 0
}

// formatosDocx es el ST_NumberFormat de cada numeración.
var formatosDocx = map[string]string{
	"decimal": "decimal", "lower-alpha": "lowerLetter", "upper-alpha": "upperLetter", "lower-roman": "lowerRoman", "upper-roman": "upperRoman",
}

// numeracionDocx es numbering.xml con, además de las dos listas de siempre, una por cada viñeta
// propia (con ese carácter en sus nueve niveles: en CSS la heredan las anidadas) o estilo de
// numeración, y sus w:num (numId 3, 4…).
func numeracionDocx(propias []numDocx) string {
	if len(propias) == 0 {
		return docxNumbering
	}
	abstractos := map[string]string{numDocx{}.abstracto(): "1"} // la numerada de siempre
	var listas, nums strings.Builder
	for i, n := range propias {
		id, ya := abstractos[n.abstracto()]
		if !ya {
			id = strconv.Itoa(len(abstractos) + 1)
			abstractos[n.abstracto()] = id
			listas.WriteString(`<w:abstractNum w:abstractNumId="` + id + `">`)
			for lvl := range 9 {
				listas.WriteString(nivelDocx(n, lvl))
			}
			listas.WriteString(`</w:abstractNum>`)
		}
		nums.WriteString(`<w:num w:numId="` + strconv.Itoa(i+3) + `"><w:abstractNumId w:val="` + id + `"/>`)
		if n.inicio > 0 {
			nums.WriteString(`<w:lvlOverride w:ilvl="` + strconv.Itoa(n.nivel) + `"><w:startOverride w:val="` + strconv.Itoa(n.inicio) + `"/></w:lvlOverride>`)
		}
		nums.WriteString(`</w:num>`)
	}
	// Los abstractNum van todos antes que los num (CT_Numbering).
	xml := strings.Replace(docxNumbering, `<w:num w:numId="1">`, listas.String()+`<w:num w:numId="1">`, 1)
	return strings.Replace(xml, `</w:numbering>`, nums.String()+`</w:numbering>`, 1)
}

func nivelDocx(n numDocx, lvl int) string {
	formato, texto := "bullet", xmlEscape(n.vineta)
	if n.vineta == "" {
		base, par := strings.CutSuffix(n.estilo, "-par")
		formato, texto = formatosDocx[base], "%"+strconv.Itoa(lvl+1)+map[bool]string{false: ".", true: ")"}[par]
	}
	return `<w:lvl w:ilvl="` + strconv.Itoa(lvl) + `"><w:start w:val="1"/><w:numFmt w:val="` + formato + `"/>` +
		`<w:lvlText w:val="` + texto + `"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="` + strconv.Itoa(720*(lvl+1)) + `" w:hanging="360"/></w:pPr></w:lvl>`
}

// estiloDeNivel es la numeración del editor de un nivel de Word: su formato y si acaba en
// paréntesis. "" son las cifras de siempre, también para lo que el editor no tiene («1.1.»,
// números chinos).
func estiloDeNivel(formato, texto string) string {
	for id, f := range formatosDocx {
		if f != formato {
			continue
		}
		par := id + "-par"
		switch {
		case strings.HasSuffix(strings.TrimSpace(texto), ")") && numeracion.CSS(par) != "":
			return par
		case id != "decimal":
			return id
		}
	}
	return ""
}

// rotulo es lo que enseña un elemento de una lista numerada, para los formatos que lo escriben;
// "" si no se sabe su número.
func (p xpara) rotulo() string {
	if p.list != "number" || p.numero < 1 {
		return ""
	}
	return numeracion.Rotulo(p.numero, p.numeracion)
}

// estilosDeListaHTML son las numeraciones con paréntesis («a)») de un documento que las usa: son
// del editor (editor.css) y, sin ellas, un navegador contaría con cifras.
func estilosDeListaHTML(doc string) string {
	var b strings.Builder
	for _, e := range numeracion.Estilos {
		if base, par := strings.CutSuffix(e[0], "-par"); par && strings.Contains(doc, e[1]) {
			b.WriteString("@counter-style " + e[1] + "{system:extends " + base + ";suffix:\") \"}")
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return "<style>" + b.String() + "</style>"
}

// --- Marcadores ---

// marcador es el nombre del w:bookmarkStart de un ancla del documento. Word quiere una letra o
// un «_» y después letras, cifras y «_», hasta 40, y no distingue mayúsculas; los que empiezan
// por «_» no los enseña: así van las anclas que pone el editor (`h-3`, `cap-1`).
func (w *docxWriter) marcador(id string) string {
	if n, ya := w.marcadores[id]; ya {
		return n
	}
	nombre := []rune(reNoMarcador.ReplaceAllString(id, "_"))
	if reAnclaEditor.MatchString(id) || !reLetra.MatchString(string(nombre[:1])) && nombre[0] != '_' {
		nombre = append([]rune{'_'}, nombre...)
	}
	usado := func(n string) bool {
		for _, otro := range w.marcadores {
			if strings.EqualFold(otro, n) {
				return true
			}
		}
		return false
	}
	out := string(nombre[:min(len(nombre), 40)])
	for i := 2; usado(out); i++ {
		sufijo := "_" + strconv.Itoa(i)
		out = string(nombre[:min(len(nombre), 40-len(sufijo))]) + sufijo
	}
	w.marcadores[id] = out
	return out
}

// anclaDeHref es el id al que lleva un «#…», que el navegador escribe con sus «%C3%B1».
func anclaDeHref(ancla string) string {
	if d, err := url.PathUnescape(ancla); err == nil && d != "" {
		return d
	}
	return ancla
}

var (
	reNoMarcador   = expresion.Perezosa(`[^\p{L}\p{N}_]`)
	reLetra        = expresion.Perezosa(`^\p{L}`)
	reAnclaEditor  = expresion.Perezosa(`^(?:h|cap)-\d+$`)
	reMarcaEditor  = expresion.Perezosa(`^_(h|cap)_(\d+)$`)
	reAnclaDocx    = expresion.Perezosa(`<(?:\w+:)?hyperlink\b[^>]*\banchor="([^"]+)"`)
	reMarcadorDocx = expresion.Perezosa(`<(?:\w+:)?bookmarkStart\b[^>]*\bname="([^"]+)"`)
)

// anclasDocx son los marcadores del cuerpo de un .docx mientras se lee.
type anclasDocx struct {
	citadas map[string]bool   // los nombres a los que lleva algún enlace del documento
	hay     map[string]bool   // los nombres que tienen su marca
	puestas map[string]string // nombre -> id del bloque en el que ha quedado
	sueltas []string          // las que van entre párrafos: son del siguiente
}

func leerAnclas(doc []byte) *anclasDocx {
	nombres := func(re *expresion.Regexp) map[string]bool {
		out := map[string]bool{}
		for _, m := range re.FindAllSubmatch(doc, -1) {
			out[string(m[1])] = true
		}
		return out
	}
	return &anclasDocx{citadas: nombres(reAnclaDocx), hay: nombres(reMarcadorDocx), puestas: map[string]string{}}
}

// enlace es el destino de un w:hyperlink con w:anchor, o "" si no lleva a ninguna parte. Los del
// índice que genera Word («_Toc…») se quedan en texto, que es como los pinta él.
func (a *anclasDocx) enlace(ancla string) string {
	if a == nil || !a.hay[ancla] || strings.HasPrefix(ancla, "_Toc") {
		return ""
	}
	return "#" + ancla
}

// guardar aparta un marcador que va entre párrafos: es del siguiente, que se lo queda en
// ponerSueltas.
func (a *anclasDocx) guardar(nombre string) {
	if a != nil {
		a.sueltas = append(a.sueltas, nombre)
	}
}

func (a *anclasDocx) ponerSueltas(p *xpara) {
	if a == nil {
		return
	}
	for _, nombre := range a.sueltas {
		a.marcar(p, nombre)
	}
	a.sueltas = nil
}

// marcar deja el marcador en su párrafo, que solo tiene sitio para uno: los demás llevan al
// mismo. Los escondidos de Word («_GoBack») a los que nadie enlaza no se traen.
func (a *anclasDocx) marcar(p *xpara, nombre string) {
	if a == nil || nombre == "" || strings.HasPrefix(nombre, "_") && (!a.citadas[nombre] || strings.HasPrefix(nombre, "_Toc")) {
		return
	}
	if p.id == "" {
		p.id = nombre
		if m := reMarcaEditor.FindStringSubmatch(nombre); m != nil {
			p.id = m[1] + "-" + m[2]
		}
	}
	a.puestas[nombre] = p.id
}

// enlazar lleva cada enlace interno al bloque en el que ha quedado su marcador; el que apunta a
// uno que no ha entrado (el de un cuadro, el de una nota) se queda en texto.
func (a *anclasDocx) enlazar(blocks []xblock) {
	arreglar := func(p *xpara) {
		for i := range p.runs {
			if nombre, ok := strings.CutPrefix(p.runs[i].link, "#"); ok {
				p.runs[i].link = ""
				if id := a.puestas[nombre]; id != "" {
					p.runs[i].link = "#" + id
				}
			}
		}
	}
	for _, b := range blocks {
		if b.para != nil {
			arreglar(b.para)
		}
		if b.table == nil {
			continue
		}
		for _, fila := range b.table.rows {
			for c := range fila {
				for i := range fila[c].paras {
					arreglar(&fila[c].paras[i])
				}
			}
		}
	}
}
