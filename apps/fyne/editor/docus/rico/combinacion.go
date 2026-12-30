// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/papeleria"
)

// La COMBINACIÓN DE CORRESPONDENCIA de «Referencias» (`mailmerge.ts` y
// Correspondencia.tsx), con el mismo HTML: el origen de datos va en una capa vacía,
// `<div data-sytue-mailmerge='{"fields":…,"records":…}'>`, y cada campo es la ficha
// `<span data-mergefield="Campo" contenteditable="false">«Campo»</span>`, que no se edita.
// Antes el origen iba en un `<script type="application/json" data-sytue-mailmerge>`: se sigue
// leyendo, y al cambiarlo pasa a su capa.

// Origen es el de la combinación (`MergeSource`): los campos, en orden, y un registro por
// fila con TODOS los campos.
type Origen struct {
	Campos    []string            `json:"fields"`
	Registros []map[string]string `json:"records"`
}

// atributosOrigen son los de la capa del origen.
var atributosOrigen = []string{atributoOrigen, "contenteditable", "aria-hidden"}

const atributoOrigen = "data-sytue-mailmerge"

// esCapaOrigen dice si n es la capa del origen, y esScriptOrigen, si es la forma de antes.
func esCapaOrigen(n *xhtml.Node) bool {
	return n != nil && n.DataAtom == atom.Div && n.Namespace == "" && tieneAtributo(n, atributoOrigen)
}

func esScriptOrigen(n *xhtml.Node) bool {
	return n != nil && n.DataAtom == atom.Script && n.Namespace == "" && tieneAtributo(n, atributoOrigen) &&
		atributo(n, "type") == "application/json"
}

func esOrigen(n *xhtml.Node) bool { return esCapaOrigen(n) || esScriptOrigen(n) }

func esCampoCombinacion(n *xhtml.Node) bool {
	return n != nil && n.DataAtom == atom.Span && n.Namespace == "" && tieneAtributo(n, "data-mergefield")
}

// OrigenCombinacion es `leerOrigen`: el del documento, o nil si no hay o está roto. Lo que no sea
// texto, vacío.
func (d *Documento) OrigenCombinacion() *Origen {
	n := d.capa(esOrigen)
	if n == nil {
		return nil
	}
	crudo := atributo(n, atributoOrigen)
	if esScriptOrigen(n) {
		crudo = textoDe(n)
	}
	var leido struct {
		Campos    []any `json:"fields"`
		Registros []any `json:"records"`
	}
	if json.Unmarshal([]byte(crudo), &leido) != nil || leido.Campos == nil || leido.Registros == nil {
		return nil
	}
	o := &Origen{Campos: []string{}, Registros: make([]map[string]string, len(leido.Registros))}
	for _, c := range leido.Campos {
		if campo, ok := c.(string); ok {
			o.Campos = append(o.Campos, campo)
		}
	}
	for i, r := range leido.Registros {
		o.Registros[i] = make(map[string]string, len(o.Campos))
		registro, _ := r.(map[string]any)
		for _, campo := range o.Campos {
			o.Registros[i][campo], _ = registro[campo].(string)
		}
	}
	return o
}

// PonerOrigen es `escribirOrigen`: quita el que haya, también el de la forma de antes, y con uno
// nuevo pone su capa la primera.
func (d *Documento) PonerOrigen(o *Origen) {
	for n := d.capa(esOrigen); n != nil; n = d.capa(esOrigen) {
		d.raiz.RemoveChild(n)
	}
	if o != nil {
		d.ponerCapa(esCapaOrigen, elemento("div",
			xhtml.Attribute{Key: atributoOrigen, Val: jsonWeb(o)},
			xhtml.Attribute{Key: "contenteditable", Val: "false"}, xhtml.Attribute{Key: "aria-hidden", Val: "true"}))
	}
}

// jsonWeb es `JSON.stringify(x)`: sin el escape HTML de Go, que en un atributo no hace falta.
func jsonWeb(x any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(x)
	return strings.TrimSuffix(b.String(), "\n")
}

// delimitador es `detectDelimiter`: el tabulador si lo hay en la cabecera; si no, el que
// más salga entre coma y punto y coma, fuera de comillas.
func delimitador(cabecera string) rune {
	var tab, coma, punto int
	entre := false
	for _, r := range cabecera {
		switch {
		case r == '"':
			entre = !entre
		case entre:
		case r == '\t':
			tab++
		case r == ',':
			coma++
		case r == ';':
			punto++
		}
	}
	switch {
	case tab > 0:
		return '\t'
	case punto > coma:
		return ';'
	}
	return ','
}

// filasDelimitadas es `splitRows`: RFC 4180 básico, con comillas dobles y `""` dentro.
func filasDelimitadas(texto string, delim rune) [][]string {
	s := strings.ReplaceAll(strings.ReplaceAll(texto, "\r\n", "\n"), "\r", "\n")
	var filas [][]string
	var fila []string
	var campo strings.Builder
	entre := false
	runas := []rune(s)
	for i := 0; i < len(runas); i++ {
		r := runas[i]
		switch {
		case entre && r == '"' && i+1 < len(runas) && runas[i+1] == '"':
			campo.WriteRune('"')
			i++
		case entre && r == '"':
			entre = false
		case entre:
			campo.WriteRune(r)
		case r == '"':
			entre = true
		case r == delim:
			fila = append(fila, campo.String())
			campo.Reset()
		case r == '\n':
			filas = append(filas, append(fila, campo.String()))
			fila = nil
			campo.Reset()
		default:
			campo.WriteRune(r)
		}
	}
	if campo.Len() > 0 || len(fila) > 0 {
		filas = append(filas, append(fila, campo.String()))
	}
	return filas
}

// ParsearOrigen es `parseMergeSource`: la primera fila son los campos —uno sin nombre es
// «Campo N»— y las demás, los registros, sin las filas en blanco y con ” en lo que falte.
func ParsearOrigen(texto string) Origen {
	limpio := strings.TrimPrefix(texto, "\uFEFF")
	if strings.TrimSpace(limpio) == "" {
		return Origen{Campos: []string{}, Registros: []map[string]string{}}
	}
	primera, _, _ := strings.Cut(limpio, "\n")
	filas := filasDelimitadas(limpio, delimitador(primera))
	o := Origen{Campos: []string{}, Registros: []map[string]string{}}
	if len(filas) == 0 {
		return o
	}
	for i, h := range filas[0] {
		if h = strings.TrimSpace(h); h == "" {
			h = "Campo " + strconv.Itoa(i+1)
		}
		o.Campos = append(o.Campos, h)
	}
	for _, f := range filas[1:] {
		if !slices.ContainsFunc(f, func(c string) bool { return strings.TrimSpace(c) != "" }) {
			continue
		}
		reg := map[string]string{}
		for i, c := range o.Campos {
			reg[c] = ""
			if i < len(f) {
				reg[c] = f[i]
			}
		}
		o.Registros = append(o.Registros, reg)
	}
	return o
}

// InsertarCampoCombinacion es `insertMergeField`: la ficha del campo en pos, UNA runa.
func (e *Edicion) InsertarCampoCombinacion(pos int, campo string) {
	span := elemento("span", xhtml.Attribute{Key: "data-mergefield", Val: campo}, xhtml.Attribute{Key: "contenteditable", Val: "false"})
	span.AppendChild(&xhtml.Node{Type: xhtml.TextNode, Data: "«" + campo + "»"})
	e.insertarFicha(pos, span)
}

// insertarFicha mete en pos una pieza en línea que se edita entera: UNA runa.
func (e *Edicion) insertarFicha(pos int, span *xhtml.Node) {
	e.insertarObjeto(pos, span, func(p int) []*xhtml.Node { return fueraDeMarcador(e.hereda(p)) })
}

// reCampo es `MERGE_FIELD_RE`: el marcador entero, con su nombre (escapado) en el grupo.
var reCampo = expresion.Perezosa(`(?is)<span\b[^>]*\bdata-mergefield="([^"]*)"[^>]*>.*?</span>`)

var desescapar = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&apos;", "'")

// SustituirCampos es `substituteMergeFields`: cada marcador por el valor del registro,
// escapado; un campo que no está, por nada.
func SustituirCampos(html string, reg map[string]string) string {
	return reCampo.ReplaceAllStringFunc(html, func(m string) string {
		v, ok := reg[desescapar.Replace(reCampo.FindStringSubmatch(m)[1])]
		if !ok {
			return ""
		}
		return escaparWeb.Replace(v)
	})
}

// saltoCombinacion es el `PAGE_BREAK_HTML` de Correspondencia.tsx: sin el párrafo de detrás.
const saltoCombinacion = `<div data-page-break="" contenteditable="false" ` +
	`style="page-break-after:always;break-after:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"></div>`

// Combinado es `combinar`: una copia del documento —sin el origen— por registro, con los
// campos sustituidos, separadas por un salto de página. Con una hoja de etiquetas o un sobre, su
// misma tabla con uno por registro.
func (d *Documento) Combinado(o Origen) string {
	copia := Parse(d.cuerpoHTML())
	copia.PonerOrigen(nil)
	if tabla, p, ok := papeleria.En(copia.raiz); ok {
		papeleria.Combinar(tabla, p, o.Registros)
		return copia.cuerpoHTML()
	}
	cuerpo := copia.cuerpoHTML()
	partes := make([]string, len(o.Registros))
	for i, r := range o.Registros {
		partes[i] = SustituirCampos(cuerpo, r)
	}
	return strings.Join(partes, saltoCombinacion)
}
