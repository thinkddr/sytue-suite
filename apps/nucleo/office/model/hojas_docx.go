// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/xml"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Las hojas (hojas.go) en un .docx. Cada una es una sección de Word que empieza página (§17.6.22), y
// sus columnas, si las tiene, secciones continuas dentro de ella (docx_columnas.go): del papel, los
// encabezados y la numeración responde la primera. El w:sectPr va al FINAL de su sección, en el último
// párrafo.

// saltosDocx es el w:type de cada salto.
var saltosDocx = map[string]string{saltoPagina: "nextPage", saltoImpar: "oddPage", saltoPar: "evenPage"}

// hojaDocx es lo que llevan los w:sectPr de una hoja.
type hojaDocx struct {
	refs, tipo, pagina, formato, comienzo string
	lineas                                numeracion.Lineas
	titulo                                bool
	texto                                 float64 // el ancho del texto, en px
}

// seccionDocx escribe los w:sectPr según va saliendo el cuerpo.
type seccionDocx struct {
	hojas    []hojaDocx
	k        int  // la hoja que se está escribiendo
	escritas int  // las secciones de Word que ya lleva
	recien   bool // lo último del cuerpo es el párrafo que cierra una
}

// anchoTexto es el de la hoja que se está escribiendo, en px; 0, no se sabe.
func (s *seccionDocx) anchoTexto() float64 {
	if s.k >= len(s.hojas) {
		return 0
	}
	return s.hojas[s.k].texto
}

func (s *seccionDocx) xml(cols int) string {
	h := s.hojas[s.k]
	if s.escritas > 0 { // las continuas heredan los encabezados, y repetir el comienzo volvería a contar
		h.refs, h.tipo, h.comienzo, h.titulo = "", "continuous", "", false
		if h.lineas.Modo == numeracion.LineasPorSeccion {
			h.lineas.Modo = numeracion.LineasSeguidas
		}
	}
	s.escritas++
	s.recien = true
	var b strings.Builder
	b.WriteString(`<w:sectPr>` + h.refs)
	if h.tipo != "" {
		b.WriteString(`<w:type w:val="` + h.tipo + `"/>`)
	}
	b.WriteString(h.pagina + lineasDocx(h.lineas))
	if h.formato+h.comienzo != "" {
		b.WriteString(`<w:pgNumType` + h.formato + h.comienzo + `/>`)
	}
	if cols > 1 {
		b.WriteString(`<w:cols w:num="` + strconv.Itoa(cols) + `" w:space="480"/>`) // 2em de 12 pt
	}
	if h.titulo {
		b.WriteString(`<w:titlePg/>`)
	}
	b.WriteString(`</w:sectPr>`)
	return b.String()
}

// sectPr es el de la sección que acaba en el párrafo que se escribe; "" si no acaba ninguna.
func (w *docxWriter) sectPr() string {
	if w.finSeccion == 0 {
		return ""
	}
	cols := w.finSeccion
	w.finSeccion = 0
	return w.seccion.xml(cols)
}

// cerrarHoja acaba la hoja en curso y pasa a la siguiente. Un párrafo ya la ha cerrado; una tabla, unas
// columnas vacías o nada, no.
func (w *docxWriter) cerrarHoja() {
	if s := &w.seccion; s.escritas == 0 || !s.recien {
		w.finSeccion = 1
		w.para(xpara{})
	}
	w.seccion.k++
	w.seccion.escritas = 0
}

// cierreDocx son las columnas de la sección que acaba justo delante del bloque; 0 si no acaba ninguna.
func (b xblock) cierreDocx() int {
	if b.hoja > 0 {
		return 1
	}
	return b.cols
}

// regionVacia es la que Word pone donde una sección pide otra primera página y no dice cuál.
var regionVacia = &xpara{}

// regionesDocx escribe los encabezados y los pies como partes (header1.xml, footer1.xml…) y lleva la
// cuenta de los que hereda cada sección, para citar solo los que cambian (§17.10.5).
type regionesDocx struct {
	w      *docxWriter
	partes map[string]string
	tipos  strings.Builder
	ids    map[*xpara]string
	n      [2]int
	puesta [2][3]*xpara
}

var clasesDocx = [2]string{clEncabezado: "header", clPie: "footer"}

// hojasDocx escribe las partes de los encabezados y los pies, deja en w.seccion lo que las cita y
// devuelve las partes y sus tipos de contenido. Va ANTES del cuerpo: usa w.body como borrador y los rId
// de las partes salen de la misma cuenta que los del cuerpo.
func (w *docxWriter) hojasDocx(doc *xdoc) (partes map[string]string, tipos string) {
	r := &regionesDocx{w: w, partes: map[string]string{}, ids: map[*xpara]string{}}
	pares := doc.conPares()
	for k := range doc.hojas {
		h := &doc.hojas[k]
		s := hojaDocx{
			tipo: saltosDocx[h.salto], pagina: paginaSect(h.papel()),
			titulo: h.distinta[clEncabezado] || h.distinta[clPie],
			texto:  h.papel().anchoTexto(),
			lineas: h.papel().lineas,
		}
		n := doc.numeroDe(k)
		if n.Formato != "decimal" {
			s.formato = ` w:fmt="` + formatosDocx[n.Formato] + `"`
		}
		if desde := doc.comienzoDe(k); desde >= 0 {
			s.comienzo = ` w:start="` + strconv.Itoa(desde) + `"`
		}
		s.refs = r.refs(doc, k, s.titulo, pares)
		w.seccion.hojas = append(w.seccion.hojas, s)
	}
	return r.partes, r.tipos.String()
}

// refs son las referencias de la hoja k. Word tiene un solo interruptor de primera página y otro de
// páginas pares para el encabezado y el pie (y este, para todo el documento): la clase que no los usa
// lleva ahí la que le toca, repetida.
func (r *regionesDocx) refs(doc *xdoc, k int, titulo, pares bool) string {
	var b strings.Builder
	for clase, h := range doc.hojas[k].regiones {
		quiere := h
		if titulo {
			quiere[varPrimera] = doc.regionDe(k, clase, true, primeraPar(doc.hojas[k].salto, doc.comienzoDe(k)))
			if quiere[varPrimera] == nil && (doc.hojas[k].distinta[clase] || r.puesta[clase][varPrimera] != nil) {
				quiere[varPrimera] = regionVacia
			}
		}
		if pares {
			quiere[varPares] = doc.regionDe(k, clase, false, true)
		}
		for v, p := range quiere {
			if p == nil || p == r.puesta[clase][v] {
				continue
			}
			r.puesta[clase][v] = p
			tipo := "default"
			if v != varNormal {
				tipo = valorVariante[v]
			}
			b.WriteString(`<w:` + clasesDocx[clase] + `Reference w:type="` + tipo + `" r:id="` + r.id(clase, p) + `"/>`)
		}
	}
	return b.String()
}

// id es el rId de la parte de una región, que escribe la primera vez.
func (r *regionesDocx) id(clase int, p *xpara) string {
	if id := r.ids[p]; id != "" && p != regionVacia {
		return id
	}
	w, tipo := r.w, clasesDocx[clase]
	r.n[clase]++
	nombre := tipo + strconv.Itoa(r.n[clase]) + ".xml"
	w.body.Reset()
	w.para(*p)
	raiz := map[int]string{clEncabezado: "w:hdr", clPie: "w:ftr"}[clase]
	r.partes["word/"+nombre] = xmlHeader + `<` + raiz + ` xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` + w.body.String() + `</` + raiz + `>`
	w.body.Reset()
	id := "rId" + strconv.Itoa(w.nextRel)
	w.nextRel++
	w.relDefs = append(w.relDefs, `<Relationship Id="`+id+`" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/`+tipo+`" Target="`+nombre+`"/>`)
	r.tipos.WriteString(`<Override PartName="/word/` + nombre + `" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.` + tipo + `+xml"/>`)
	r.ids[p] = id
	return id
}

// anchoTexto es lo que hay entre los márgenes, en px.
func (p *xpagina) anchoTexto() float64 { return p.ancho - p.margenes[1] - p.margenes[3] }

// paginaSect son el pgSz y el pgMar de una sección.
func paginaSect(p *xpagina) string {
	tw := func(px float64) string { return strconv.Itoa(int(math.Round(px * 15))) }
	orient := ""
	if p.ancho > p.alto {
		orient = ` w:orient="landscape"`
	}
	m := p.margenes
	return `<w:pgSz w:w="` + tw(p.ancho) + `" w:h="` + tw(p.alto) + `"` + orient + `/>` +
		`<w:pgMar w:top="` + tw(m[0]) + `" w:right="` + tw(m[1]) + `" w:bottom="` + tw(m[2]) + `" w:left="` + tw(m[3]) +
		`" w:header="708" w:footer="708" w:gutter="0"/>`
}

// ---- importación ----

// docxSeccion es un w:sectPr. La importación necesita saberlos ANTES de leer el cuerpo: en Word van al
// final de su sección.
type docxSeccion struct {
	columnas    int
	tipo        string
	refs        [2][3]string // el rId de cada región; "" es la de la sección anterior
	titulo      bool         // titlePg
	ancho, alto float64      // pgSz, en twips; 0 es que no lo dice
	margenes    [4]float64   // pgMar: arriba, derecha, abajo e izquierda, en twips
	conMargenes bool
	formato     string // de la numeración; lo que el editor no tiene («1-A», letras) son cifras
	desde       int    // -1 es que sigue la de la anterior
	lineas      numeracion.Lineas
}

var reSeccion = expresion.Perezosa(`(?s)<(?:\w+:)?sectPr\b(?:[^>]*/>|.*?</(?:\w+:)?sectPr>)`)

// seccionesDocx lee las secciones de document.xml, en orden.
func seccionesDocx(doc []byte) []docxSeccion {
	todas := reSeccion.FindAll(doc, -1)
	out := make([]docxSeccion, 0, len(todas))
	for _, x := range todas {
		out = append(out, leerSeccionDocx(x))
	}
	return out
}

func leerSeccionDocx(x []byte) docxSeccion {
	s := docxSeccion{columnas: 1, formato: "decimal", desde: -1}
	dec := xml.NewDecoder(bytes.NewReader(x))
	for {
		tok, err := dec.Token()
		if err != nil {
			return s
		}
		t, ok := tok.(xml.StartElement)
		if !ok || t.Name.Local == "sectPr" {
			continue
		}
		switch t.Name.Local {
		case "headerReference":
			s.cita(clEncabezado, t)
		case "footerReference":
			s.cita(clPie, t)
		case "type":
			s.tipo = attrLocal(t, "val")
		case "titlePg":
			s.titulo = boolAttr(t)
		case "cols":
			s.columnas = min(maxColumnas, max(1, atoiDefault(attrLocal(t, "num"), 1)))
		case "pgSz":
			s.ancho, s.alto = twipsDe(t, "w"), twipsDe(t, "h")
		case "pgMar":
			s.conMargenes = true
			for i, lado := range []string{"top", "right", "bottom", "left"} {
				s.margenes[i] = math.Abs(twipsDe(t, lado)) // negativo: el texto no empuja el margen
			}
		case "lnNumType":
			s.lineas = lineasDeDocx(t)
		case "pgNumType":
			if v := attrLocal(t, "fmt"); v == "lowerRoman" || v == "upperRoman" {
				s.formato = strings.TrimSuffix(v, "Roman") + "-roman"
			}
			if n, err := strconv.Atoi(attrLocal(t, "start")); err == nil && n >= 0 && n <= maxDesde {
				s.desde = n
			}
		}
		_ = dec.Skip() // también w:sectPrChange, que lleva dentro la sección de antes del cambio
	}
}

func (s *docxSeccion) cita(clase int, t xml.StartElement) {
	switch attrLocal(t, "type") {
	case "default":
		s.refs[clase][varNormal] = attrLocal(t, "id")
	case "first":
		s.refs[clase][varPrimera] = attrLocal(t, "id")
	case "even":
		s.refs[clase][varPares] = attrLocal(t, "id")
	}
}

// docxGrupo es una hoja: una sección de Word que empieza página y las continuas que la siguen. Lleva la
// unión de todas, y manda la última que dice algo.
type docxGrupo struct {
	docxSeccion
	propia [2][3]bool
	hasta  int // la primera sección que ya no es suya
}

// gruposDocx junta las secciones en hojas. Word empieza página también en una continua que cambia de
// papel. Las referencias salen ya con lo que se hereda de la hoja anterior.
func gruposDocx(secciones []docxSeccion) []docxGrupo {
	var out []docxGrupo
	for i, s := range secciones {
		n := len(out)
		if n > 0 && (s.tipo == "continuous" || s.tipo == "nextColumn") && !otroPapel(&out[n-1].docxSeccion, &s) {
			out[n-1].unir(&s)
		} else {
			g := docxGrupo{docxSeccion: s}
			for clase := range s.refs {
				for v, id := range s.refs[clase] {
					g.propia[clase][v] = id != ""
					if id == "" && n > 0 {
						g.refs[clase][v] = out[n-1].refs[clase][v]
					}
				}
			}
			out = append(out, g)
		}
		out[len(out)-1].hasta = i + 1
	}
	return out
}

func otroPapel(a, b *docxSeccion) bool {
	return a.ancho > 0 && b.ancho > 0 && (math.Abs(a.ancho-b.ancho) > 15 || math.Abs(a.alto-b.alto) > 15)
}

// unir añade a la hoja una sección continua.
func (g *docxGrupo) unir(s *docxSeccion) {
	for clase := range s.refs {
		for v, id := range s.refs[clase] {
			if id != "" {
				g.refs[clase][v], g.propia[clase][v] = id, true
			}
		}
	}
	g.titulo = g.titulo || s.titulo
	if s.ancho > 0 {
		g.ancho, g.alto = s.ancho, s.alto
	}
	if s.conMargenes {
		g.margenes, g.conMargenes = s.margenes, true
	}
	g.formato = s.formato
	if g.lineas == (numeracion.Lineas{}) { // la primera: las demás son sus columnas
		g.lineas = s.lineas
	}
	if s.desde >= 0 {
		g.desde = s.desde
	}
}

// medidas son las del papel en px; lo que la sección no dice es lo del editor.
func (s *docxSeccion) medidas() string {
	p := paginaSerie()
	if s.ancho > 0 {
		p.ancho = s.ancho / 15
	}
	if s.alto > 0 {
		p.alto = s.alto / 15
	}
	if s.conMargenes {
		for i, tw := range s.margenes {
			p.margenes[i] = tw / 15
		}
	}
	p.lineas = s.lineas
	return p.medidas()
}

// salto es cómo empieza, para el editor.
func (s *docxSeccion) salto() string {
	switch s.tipo {
	case saltosDocx[saltoImpar]:
		return saltoImpar
	case saltosDocx[saltoPar]:
		return saltoPar
	}
	return saltoPagina
}

// entrarEnHoja deja en la hoja de estilos las medidas y la numeración de la que se empieza a leer: un
// cuadro anclado a la página se coloca desde sus márgenes.
func (d *docxDec) entrarEnHoja(k int) {
	d.enHoja = k
	h := d.h()
	h.margenIzq, h.margenArriba, h.altoPag, h.anchoTexto = 1440, 1440, 15840, 0
	h.pagina = numeracion.PaginaCorriente
	if k >= len(d.grupos) {
		return
	}
	g := &d.grupos[k]
	der := 1440.0
	if g.conMargenes {
		h.margenArriba, der, h.margenIzq = g.margenes[0], g.margenes[1], g.margenes[3]
	}
	if g.alto > 0 {
		h.altoPag = g.alto
	}
	if g.ancho > 0 {
		h.anchoTexto = g.ancho - h.margenIzq - der
	}
	h.pagina.Formato = g.formato
	if k == 0 && g.desde >= 0 {
		h.pagina.Desde = g.desde
	}
}

// cambiarDeHoja pone la marca de la hoja siguiente si la sección que acaba de cerrarse era la última de
// la suya.
func (d *docxDec) cambiarDeHoja(blocks []xblock) []xblock {
	if !d.acabaHoja(d.enSeccion) {
		return blocks
	}
	d.entrarEnHoja(d.enHoja + 1)
	return append(blocks, xblock{hoja: d.enHoja})
}

// acabaHoja dice si la hoja que se lee acaba en la sección n, que ya no es suya.
func (d *docxDec) acabaHoja(n int) bool {
	return d.enHoja+1 < len(d.grupos) && n >= d.grupos[d.enHoja].hasta
}

// sinCierreDeTabla quita el párrafo vacío que Word necesita tras una tabla para cerrar la sección.
func sinCierreDeTabla(blocks []xblock) []xblock {
	if n := len(blocks); n > 1 && blocks[n-1].para != nil && blocks[n-1].para.id == "" && blocks[n-2].table != nil && !bloqueConContenido(blocks[n-1]) {
		return blocks[:n-1]
	}
	return blocks
}

// conHojas pone las marcas de las hojas y sus encabezados y pies, con el HTML que el editor ya conoce.
func (d *docxDec) conHojas(blocks []xblock) []xblock {
	if len(d.grupos) == 0 {
		return blocks
	}
	pares := paresDocx(d.files["word/settings.xml"])
	type clave struct {
		id     string
		numero numeracion.Pagina
	}
	leidas := map[clave]string{}
	hojas := make([]hojaLeida, len(d.grupos))
	for k := range d.grupos {
		g := &d.grupos[k]
		hojas[k] = hojaLeida{
			salto: g.salto(), medidas: g.medidas(), desde: g.desde, titulo: g.titulo, pares: pares, propia: g.propia,
			texto: func(clase, variante, desde int) string {
				c := clave{g.refs[clase][variante], numeracion.Pagina{Formato: g.formato, Desde: desde}}
				if _, ok := leidas[c]; !ok {
					d.h().pagina = c.numero
					leidas[c] = d.regionHTML(c.id, map[int]string{clEncabezado: "hdr", clPie: "ftr"}[clase])
				}
				return leidas[c]
			},
		}
	}
	return ponerHojas(blocks, hojas, d.presupuesto)
}

var rePares = expresion.Perezosa(`<(?:\w+:)?evenAndOddHeaders(?:\s+(?:\w+:)?val="(?:1|true|on)")?\s*/>`)

// paresDocx dice si el documento usa los encabezados de las páginas pares (settings.xml).
func paresDocx(ajustes []byte) bool { return rePares.Match(ajustes) }
