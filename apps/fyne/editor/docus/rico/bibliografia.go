// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"unicode"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Las CITAS y la BIBLIOGRAFÍA de «Referencias» (`bibliography.ts` y Bibliografia.tsx), con
// el mismo HTML: las fuentes y el estilo van EMBEBIDOS en el folio, en el valor de
// `<section data-bibliography='{"estilo":…,"fuentes":[…]}'>`; una cita es la ficha
// `<span data-citation="id" contenteditable="false">(Autor, año)</span>`, que no se edita; y
// la bibliografía, los párrafos de esa sección, con las fuentes citadas en el estilo elegido y
// sangría francesa. Antes las fuentes iban en un `<script data-sytue-sources>`, que el saneador
// quita: se sigue leyendo y se retira al escribir (`fuentes.ts`).

// Fuente es una fuente bibliográfica (`Source`): libro, artículo o web. Editorial es la
// editorial, la revista o el sitio, según el tipo; URL, solo de una web.
type Fuente struct {
	ID        string `json:"id"`
	Tipo      string `json:"type"`
	Autor     string `json:"author"`
	Titulo    string `json:"title"`
	Anio      string `json:"year"`
	Editorial string `json:"publisher"`
	URL       string `json:"url,omitempty"`
}

// TiposFuente son los de la web, en su orden.
var TiposFuente = []string{"libro", "articulo", "web"}

// estiloEntradaBib es `ENTRY_STYLE`: la sangría francesa de 2 em.
const estiloEntradaBib = "margin:.35em 0;padding-left:2em;text-indent:-2em"

func esFuentes(n *xhtml.Node) bool {
	return n != nil && n.DataAtom == atom.Script && n.Namespace == "" && tieneAtributo(n, "data-sytue-sources") &&
		atributo(n, "type") == "application/json"
}

func esCita(n *xhtml.Node) bool {
	return n != nil && n.DataAtom == atom.Span && n.Namespace == "" && tieneAtributo(n, "data-citation")
}

func esEntradaBib(n *xhtml.Node) bool {
	return n != nil && n.DataAtom == atom.P && n.Namespace == "" && tieneAtributo(n, "data-bib-entry")
}

func esSeccionBib(n *xhtml.Node) bool {
	return n != nil && n.DataAtom == atom.Section && tieneAtributo(n, "data-bibliography")
}

func (d *Documento) scriptFuentes() *xhtml.Node {
	for h := d.raiz.FirstChild; h != nil; h = h.NextSibling {
		if esFuentes(h) {
			return h
		}
	}
	return nil
}

// Los estilos de cita, en el orden del selector, y su nombre propio, que no se traduce.
var (
	EstilosCita       = []string{"apa", "mla", "chicago", "iso690", "ieee"}
	NombresEstiloCita = map[string]string{"apa": "APA", "mla": "MLA", "chicago": "Chicago", "iso690": "ISO 690", "ieee": "IEEE"}
)

const citaAPA = "apa"

func (d *Documento) seccionBib() *xhtml.Node {
	for h := d.raiz.FirstChild; h != nil; h = h.NextSibling {
		if esSeccionBib(h) {
			return h
		}
	}
	return nil
}

// Bibliografia son las fuentes embebidas en el folio y el estilo de cita (`leerFuentes`), ya
// saneadas: un tipo que no es de los tres es un libro, y las que no tienen id no cuentan. Con
// el JSON roto, ninguna y APA.
func (d *Documento) Bibliografia() ([]Fuente, string) {
	if s := d.seccionBib(); s != nil {
		if fs, estilo, ok := leerFuentes(atributo(s, "data-bibliography")); ok {
			return fs, estilo
		}
	}
	if s := d.scriptFuentes(); s != nil {
		if fs, estilo, ok := leerFuentes(textoDe(s)); ok {
			return fs, estilo
		}
	}
	return nil, citaAPA
}

// Fuentes son las del folio.
func (d *Documento) Fuentes() []Fuente {
	fs, _ := d.Bibliografia()
	return fs
}

func leerFuentes(texto string) (fs []Fuente, estilo string, ok bool) {
	var datos struct {
		Estilo  any `json:"estilo"`
		Fuentes any `json:"fuentes"`
	}
	var crudas []any
	if texto == "" {
		return nil, "", false
	}
	if json.Unmarshal([]byte(texto), &crudas) != nil { // la lista a secas es la forma antigua
		if json.Unmarshal([]byte(texto), &datos) != nil {
			return nil, "", false
		}
		if crudas, ok = datos.Fuentes.([]any); !ok {
			return nil, "", false
		}
	}
	if estilo, _ = datos.Estilo.(string); !slices.Contains(EstilosCita, estilo) {
		estilo = citaAPA
	}
	for _, c := range crudas {
		m, _ := c.(map[string]any)
		campo := func(k string) string { v, _ := m[k].(string); return v }
		f := Fuente{
			ID: campo("id"), Tipo: campo("type"), Autor: campo("author"), Titulo: campo("title"),
			Anio: campo("year"), Editorial: campo("publisher"), URL: strings.TrimSpace(campo("url")),
		}
		if !slices.Contains(TiposFuente, f.Tipo) {
			f.Tipo = "libro"
		}
		if f.ID != "" {
			fs = append(fs, f)
		}
	}
	return fs, estilo, true
}

// PonerBibliografia es `escribirFuentes`: guarda las fuentes y el estilo en la sección, que
// crea si hace falta. Sin nada que recordar, la sección vacía sobra; la generada se queda.
func (d *Documento) PonerBibliografia(fs []Fuente, estilo string) {
	if s := d.scriptFuentes(); s != nil {
		s.Parent.RemoveChild(s)
	}
	if len(fs) == 0 && estilo == citaAPA {
		if s := d.seccionBib(); s != nil && s.FirstChild == nil {
			s.Parent.RemoveChild(s)
		} else if s != nil {
			ponerAtributo(s, "data-bibliography", "")
		}
		return
	}
	var b strings.Builder
	j := json.NewEncoder(&b)
	j.SetEscapeHTML(false) // en un atributo no cierra nada, y así sale lo mismo que en la web
	_ = j.Encode(struct {
		Estilo  string   `json:"estilo"`
		Fuentes []Fuente `json:"fuentes"`
	}{estilo, append([]Fuente{}, fs...)})
	ponerAtributo(d.asegurarBib(), "data-bibliography", strings.TrimSpace(b.String()))
}

// asegurarBib es la sección de la bibliografía, creada delante de las notas al pie si no la hay.
func (d *Documento) asegurarBib() *xhtml.Node {
	s := d.seccionBib()
	if s == nil {
		s = elemento("section", xhtml.Attribute{Key: "data-bibliography"})
		d.raiz.InsertBefore(s, d.seccionNotas())
	}
	return s
}

// PonerFuentes guarda las fuentes, con el estilo que hubiera.
func (d *Documento) PonerFuentes(fs []Fuente) {
	_, estilo := d.Bibliografia()
	d.PonerBibliografia(fs, estilo)
}

var reIDFuente = expresion.Perezosa(`^src-(\d+)$`)

// SiguienteFuente es `nextSourceId`: «src-N», uno más que el mayor.
func SiguienteFuente(fs []Fuente) string {
	n := 0
	for _, f := range fs {
		if m := reIDFuente.FindStringSubmatch(f.ID); m != nil {
			v, _ := strconv.Atoi(m[1])
			n = max(n, v)
		}
	}
	return "src-" + strconv.Itoa(n+1)
}

// Apellido es `authorSurname`: lo de antes de la primera coma, o el autor entero.
func Apellido(autor string) string {
	a := strings.TrimSpace(autor)
	antes, _, _ := strings.Cut(a, ",")
	return strings.TrimSpace(antes)
}

// TextoCita es `citationText`: «(Autor, año)» en APA e ISO 690, «(Autor año)» en Chicago,
// «(Autor)» en MLA y «[n]» en IEEE, con n el orden en que se citó por primera vez. Sin autor,
// el título; sin nada, «Anónimo»; sin año, «s.f.».
func TextoCita(f Fuente, estilo string, n int) string {
	quien := Apellido(f.Autor)
	if quien == "" {
		quien = strings.TrimSpace(f.Titulo)
	}
	if quien == "" {
		quien = "Anónimo"
	}
	anio := strings.TrimSpace(f.Anio)
	if anio == "" {
		anio = "s.f."
	}
	switch estilo {
	case "ieee":
		return "[" + strconv.Itoa(n) + "]"
	case "mla":
		return "(" + quien + ")"
	case "chicago":
		return "(" + quien + " " + anio + ")"
	}
	return "(" + quien + ", " + anio + ")"
}

// autorIEEE es «N. Apellido», como firma IEEE; una entidad se queda como está.
func autorIEEE(autor string) string {
	apellido, resto, _ := strings.Cut(autor, ",")
	nombre, _, _ := strings.Cut(resto, ",")
	var ini []string
	for _, x := range strings.FieldsFunc(nombre, func(r rune) bool { return r == '.' || unicode.IsSpace(r) }) {
		ini = append(ini, strings.ToUpper(string([]rune(x)[:1]))+".")
	}
	return strings.TrimSpace(strings.Join(append(ini, strings.TrimSpace(apellido)), " "))
}

// autorISO es «APELLIDO, Nombre», como lo pide ISO 690.
func autorISO(autor string) string {
	if apellido, resto, ok := strings.Cut(autor, ","); ok {
		return strings.ToUpper(apellido) + "," + resto
	}
	return autor
}

var reCerrada = expresion.Perezosa(`[.!?]”?$`)

// Entrada es `entryHtml`: la entrada de una fuente en un estilo, con los campos escapados y sin
// los segmentos vacíos. n es su número en IEEE.
func Entrada(f Fuente, estilo string, n int) string {
	if estilo == citaAPA {
		return entradaAPA(f)
	}
	e := func(v string) string { return escaparWeb.Replace(strings.TrimSpace(v)) }
	y, t, p, u := e(f.Anio), e(f.Titulo), e(f.Editorial), e(f.URL)
	if y == "" {
		y = "s.f."
	}
	cursiva := func(v string) string {
		if v == "" {
			return ""
		}
		return "<i>" + v + "</i>"
	}
	comillas := func(v, signo string) string { // dentro de otra obra, el título va entre comillas
		if v == "" {
			return ""
		}
		return "“" + v + signo + "”"
	}
	frase := func(vs ...string) string { // lo que no está vacío, con comas y punto final
		s := unir(", ", vs...)
		if s == "" || reCerrada.MatchString(s) {
			return s
		}
		return s + "."
	}
	titulo, obra := comillas(t, "."), cursiva(p)
	if f.Tipo == "libro" {
		titulo, obra = frase(cursiva(t)), p
	}
	switch estilo {
	case "mla":
		return unir(" ", frase(e(f.Autor)), titulo, frase(obra, y, u))
	case "chicago":
		return unir(" ", frase(e(f.Autor)), frase(y), titulo, frase(obra), u)
	case "iso690":
		titulo, obra = cursiva(t), p
		if f.Tipo == "articulo" {
			titulo, obra = t, cursiva(p)
		}
		return unir(" ", frase(e(autorISO(f.Autor)), y), frase(titulo), frase(obra), u)
	}
	quien := e(autorIEEE(f.Autor))
	if f.Tipo == "libro" {
		titulo = frase(quien, cursiva(t))
	} else {
		if quien != "" {
			quien = strings.TrimSuffix(quien, ".") + ","
		}
		titulo = unir(" ", quien, comillas(t, ","))
	}
	return unir(" ", "["+strconv.Itoa(n)+"]", titulo, frase(obra, y), u)
}

func unir(sep string, vs ...string) string {
	return strings.Join(slices.DeleteFunc(vs, func(v string) bool { return v == "" }), sep)
}

// NumerosDeCita es el de cada fuente citada, por orden de primera cita (1, 2…).
func NumerosDeCita(fs []Fuente, citadas []string) map[string]int {
	out := map[string]int{}
	for _, id := range citadas {
		if out[id] == 0 && slices.ContainsFunc(fs, func(f Fuente) bool { return f.ID == id }) {
			out[id] = len(out) + 1
		}
	}
	return out
}

// entradaAPA es `apaEntry`: «Autor (Año). Título. Fuente. URL», con el título en cursiva en
// un libro o una web y la revista en cursiva en un artículo; lo vacío no sale.
func entradaAPA(f Fuente) string {
	e := escaparWeb.Replace
	a, y, t, p, u := e(strings.TrimSpace(f.Autor)), strings.TrimSpace(f.Anio), e(strings.TrimSpace(f.Titulo)),
		e(strings.TrimSpace(f.Editorial)), e(strings.TrimSpace(f.URL))
	if y == "" {
		y = "s.f."
	}
	y = e(y)
	var segs []string
	if a != "" {
		segs = append(segs, a+" ("+y+").")
	} else {
		segs = append(segs, "("+y+").")
	}
	articulo := f.Tipo == "articulo"
	switch {
	case t != "" && !articulo:
		segs = append(segs, "<i>"+t+"</i>.")
	case t != "":
		segs = append(segs, t+".")
	}
	switch {
	case p != "" && articulo:
		segs = append(segs, "<i>"+p+"</i>.")
	case p != "":
		segs = append(segs, p+".")
	}
	if u != "" {
		segs = append(segs, u)
	}
	return strings.Join(segs, " ")
}

// ListaBibliografia es `buildBibliographyList`: las citadas, por apellido y luego por título
// —en IEEE, por orden de cita—, cada una en su párrafo con sangría francesa.
func ListaBibliografia(fs []Fuente, citadas []string, estilo string) string {
	num := NumerosDeCita(fs, citadas)
	sel := slices.DeleteFunc(slices.Clone(fs), func(f Fuente) bool { return num[f.ID] == 0 })
	slices.SortStableFunc(sel, func(a, b Fuente) int {
		if estilo == "ieee" {
			return num[a.ID] - num[b.ID]
		}
		if c := ordenIndice.CompareString(Apellido(a.Autor), Apellido(b.Autor)); c != 0 {
			return c
		}
		return ordenIndice.CompareString(a.Titulo, b.Titulo)
	})
	var b strings.Builder
	for _, f := range sel {
		b.WriteString(`<p data-bib-entry style="` + estiloEntradaBib + `">` + Entrada(f, estilo, num[f.ID]) + `</p>`)
	}
	return b.String()
}

// InsertarCita es `insertCitation`: la ficha de la cita en pos, que es UNA runa. `texto` es el
// de [Documento.TextoDeCita].
func (e *Edicion) InsertarCita(pos int, f Fuente, texto string) {
	cita := elemento("span", xhtml.Attribute{Key: "data-citation", Val: f.ID}, xhtml.Attribute{Key: "contenteditable", Val: "false"})
	cita.AppendChild(&xhtml.Node{Type: xhtml.TextNode, Data: texto})
	pos = max(0, min(pos, len(e.runas)))
	cadena := append(slices.Clip(fueraDeMarcador(e.hereda(pos))), cita)
	e.runas = slices.Insert(e.runas, pos, ObjetoRuna)
	e.cadenas = slices.Insert(e.cadenas, pos, cadena)
	e.hayPendiente = false
	e.reescribir()
}

func (d *Documento) citas() []*xhtml.Node {
	return slices.DeleteFunc(elementosDe(d.raiz, atom.Span), func(s *xhtml.Node) bool { return !esCita(s) })
}

func (d *Documento) citadas() []string {
	citas := d.citas()
	out := make([]string, len(citas))
	for i, c := range citas {
		out[i] = atributo(c, "data-citation")
	}
	return out
}

// TextoDeCita es cómo se cita la fuente en este documento: en IEEE, con el número que ya tenga
// o el siguiente.
func (d *Documento) TextoDeCita(f Fuente) string {
	fs, estilo := d.Bibliografia()
	return TextoCita(f, estilo, max(1, NumerosDeCita(fs, append(d.citadas(), f.ID))[f.ID]))
}

// RefrescarCitas reescribe las citas que ya estén, por si cambió su fuente o el estilo.
func (d *Documento) RefrescarCitas() {
	fs, estilo := d.Bibliografia()
	num := NumerosDeCita(fs, d.citadas())
	for _, c := range d.citas() {
		id := atributo(c, "data-citation")
		if i := slices.IndexFunc(fs, func(f Fuente) bool { return f.ID == id }); i >= 0 {
			ponerTexto(c, TextoCita(fs[i], estilo, num[id]))
		}
	}
}

// HayBibliografia dice si la lista está generada.
func (d *Documento) HayBibliografia() bool {
	return slices.ContainsFunc(elementosDe(d.raiz, atom.P), esEntradaBib)
}

// GenerarBibliografia es `rebuildBibliography`: pone al día el texto de cada cita con su
// fuente y rehace la sección en su sitio o, nueva, antes de las notas al pie (o al final).
// `titulo` y `vacio` son `bib.heading` y `bib.empty`, traducidos. Devuelve cuántas
// entradas lista.
func (d *Documento) GenerarBibliografia(titulo, vacio string) int {
	d.RefrescarCitas()
	fs, estilo := d.Bibliografia()
	lista := ListaBibliografia(fs, d.citadas(), estilo)
	n := strings.Count(lista, "<p data-bib-entry")
	if lista == "" {
		lista = `<p style="color:#64748b"><i>` + escaparWeb.Replace(vacio) + `</i></p>`
	}
	nodos, err := xhtml.ParseFragment(strings.NewReader(`<p><b>`+escaparWeb.Replace(titulo)+`</b></p>`+lista), cuerpo())
	if err != nil {
		return 0
	}
	seccion := d.asegurarBib()
	vaciar(seccion)
	for _, h := range nodos {
		seccion.AppendChild(h)
	}
	return n
}
