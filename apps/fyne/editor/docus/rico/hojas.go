// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/folio"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Las SECCIONES de un documento: tramos con su papel, sus márgenes y sus encabezados. Es el gemelo
// de `canvas/secciones.ts` y `canvas/ordenesDeSeccion.ts`, con los mismos vectores
// (docus-secciones.json).
//
// Cada una empieza en una marca, `<div data-sytue-hoja>`, hija directa del folio y que no envuelve
// nada; lo de antes de la primera es la sección 0, cuyo papel está en la capa de la página. Un
// encabezado o un pie es de la sección en la que está. Los hay de tres: el normal, el de su primera
// página (`data-doc-header="first"`, si el normal lleva `data-first-page-different`) y el de las
// pares (`="even"`). El que una sección no tiene es el de la anterior.

// estiloMarcaDeHoja es el `style` de la marca: en un navegador sin el editor, un salto de página.
const estiloMarcaDeHoja = "page-break-before:always;break-before:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"

var atributosMarcaDeHoja = []string{
	"data-sytue-hoja", "data-width", "data-height", "data-margins", "data-lineas", "data-desde", "contenteditable", "style",
}

// tieneMarcaDeHoja dice si n lleva la de una sección; solo la abre si además cuelga del folio.
func tieneMarcaDeHoja(n *html.Node) bool {
	return n != nil && n.DataAtom == atom.Div && n.Namespace == "" && tieneAtributo(n, "data-sytue-hoja")
}

func esMarcaDeHoja(n *html.Node) bool {
	return tieneMarcaDeHoja(n) && n.Parent != nil && n.Parent.DataAtom == atom.Body
}

// cual es cuál de los tres encabezados (o pies) de una sección.
type cual int

const (
	corriente cual = iota
	dePrimera
	dePares
)

// valor es el del atributo `data-doc-header`.
func (c cual) valor() string { return [...]string{"", "first", "even"}[c] }

func cualDe(n *html.Node, clase string) cual {
	switch atributo(n, "data-doc-"+clase) {
	case "first":
		return dePrimera
	case "even":
		return dePares
	}
	return corriente
}

// clases son las dos regiones, en el orden de los índices de [SeccionDeHoja].
var clases = [2]string{Encabezado, Pie}

func indiceDeClase(clase string) int { return max(slices.Index(clases[:], clase), 0) }

// Region identifica un encabezado o un pie del documento: la de un bloque es la misma que la de su
// sección. La vacía, ninguno.
type Region struct{ nodo *html.Node }

// Hay dice si es alguno.
func (r Region) Hay() bool { return r.nodo != nil }

// Cual es de qué páginas de su sección: "first", de la primera; "even", de las pares; y "", de las demás.
func (r Region) Cual() string {
	if r.nodo == nil {
		return ""
	}
	return cualDe(r.nodo, regionDe(r.nodo)).valor()
}

// SeccionDeHoja es una sección con su papel.
type SeccionDeHoja struct {
	// Salto es dónde empieza; "" en la primera.
	Salto folio.Salto
	// Pagina es su papel; el color y el idioma son los del documento.
	Pagina PaginaDoc
	// Desde es el número con el que vuelve a empezar la cuenta; nil, sigue la de la anterior.
	Desde *int

	marca *html.Node
	// propias son las escritas en ella, y valen, las que usa: las suyas o las de la anterior.
	propias, valen [2][3]*html.Node
	distinta       [2]bool
}

// Region es el encabezado o el pie de una página de la sección, si lleva.
func (s *SeccionDeHoja) Region(clase string, primera, par bool) Region {
	c := indiceDeClase(clase)
	switch v := s.valen[c]; {
	case primera && s.distinta[c]:
		return Region{v[dePrimera]}
	case par && v[dePares] != nil:
		return Region{v[dePares]}
	default:
		return Region{v[corriente]}
	}
}

// Distinta dice si su primera página lleva los suyos, o ninguno.
func (s *SeccionDeHoja) Distinta() bool { return s.distinta[0] || s.distinta[1] }

// Pares dice si las páginas pares llevan otros.
func (s *SeccionDeHoja) Pares() bool { return s.valen[0][dePares] != nil || s.valen[1][dePares] != nil }

// Vinculada dice que no es la primera y usa los de la anterior.
func (s *SeccionDeHoja) Vinculada() bool { return s.marca != nil && s.propias == [2][3]*html.Node{} }

// Formato es el del número de página: el del primer campo de los encabezados y los pies que le valen.
func (s *SeccionDeHoja) Formato() string {
	if cs := s.campos(); len(cs) > 0 {
		return formatoDeCampo(cs[0])
	}
	return numeracion.PaginaCorriente.Formato
}

// ConNumero dice si alguno de ellos lleva el número de página.
func (s *SeccionDeHoja) ConNumero() bool { return len(s.campos()) > 0 }

func formatoDeCampo(n *html.Node) string {
	return LeerFormatoPagina(atributo(n, "data-page-field")).Formato
}

func (s *SeccionDeHoja) campos() []*html.Node {
	var out []*html.Node
	for c := range clases {
		for q, r := range s.valen[c] {
			if r != nil && (cual(q) != dePrimera || s.distinta[c]) {
				out = append(out, camposDe(r)...)
			}
		}
	}
	return out
}

// camposDe son los números de página que hay dentro de n.
func camposDe(n *html.Node) []*html.Node {
	return slices.DeleteFunc(elementosDe(n, atom.Span), func(x *html.Node) bool { return !esCampoPagina(x) })
}

func desdeDe(marca *html.Node) *int {
	v := atributo(marca, "data-desde")
	n, err := strconv.Atoi(v)
	if err != nil || len(v) > 4 || strings.TrimLeft(v, "0123456789") != "" {
		return nil
	}
	return &n
}

// SeccionesDeHoja son las del documento, en orden; siempre hay una.
func (d *Documento) SeccionesDeHoja() []SeccionDeHoja {
	base := PaginaDoc{Ancho: 794, Alto: 1123, Margenes: [4]float32{96, 96, 96, 96}}
	if p := d.PaginaDe(); p != nil {
		base = *p
	}
	out := []SeccionDeHoja{{Pagina: base}}
	for h := d.raiz.FirstChild; h != nil; h = h.NextSibling {
		if tieneMarcaDeHoja(h) {
			s := SeccionDeHoja{Salto: folio.EnPagina, Pagina: leerPaginaDoc(h), Desde: desdeDe(h), marca: h}
			if v := folio.Salto(atributo(h, "data-sytue-hoja")); v == folio.EnImpar || v == folio.EnPar {
				s.Salto = v
			}
			s.Pagina.Color, s.Pagina.Idioma, s.Pagina.Guiones = base.Color, base.Idioma, base.Guiones
			out = append(out, s)
			continue
		}
		// Dos iguales en una sección (se ha borrado la marca que las separaba): vale la primera.
		if r := regionDe(h); r != "" {
			if hueco := &out[len(out)-1].propias[indiceDeClase(r)][cualDe(h, r)]; *hueco == nil {
				*hueco = h
			}
		}
	}
	for i := range out {
		s := &out[i]
		if i > 0 {
			s.valen = out[i-1].valen
		}
		for c := range clases {
			for q, n := range s.propias[c] {
				if n != nil {
					s.valen[c][q] = n
				}
			}
			n := s.propias[c][corriente]
			s.distinta[c] = n != nil && tieneAtributo(n, "data-first-page-different")
		}
	}
	return out
}

// ---- lo que se hace con ellas ----

// clasesConRegion son las que tiene la sección; sin ninguna, el encabezado, que es lo que se va a
// escribir.
func (s *SeccionDeHoja) clasesConRegion() []int {
	var out []int
	for c := range clases {
		if s.valen[c][corriente] != nil {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return []int{0}
	}
	return out
}

func nuevaRegion(c int, q cual) *html.Node {
	estilo := EstiloEncabezado
	if clases[c] == Pie {
		estilo = EstiloPie
	}
	return elemento("div", html.Attribute{Key: "data-doc-" + clases[c], Val: q.valor()}, html.Attribute{Key: "style", Val: estilo})
}

// colocarRegion pone una en su sección: detrás de su marca, los encabezados antes que los pies.
func (d *Documento) colocarRegion(s *SeccionDeHoja, c int, q cual, n *html.Node) {
	if n.Parent != nil {
		n.Parent.RemoveChild(n)
	}
	antes := d.raiz.FirstChild
	switch {
	case clases[c] == Pie && len(d.SeccionesDeHoja()) == 1:
		antes = d.seccionNotas() // donde siempre: al final, antes de las notas
	default:
		ultima := s.marca
		for k := range c + 1 {
			for i, x := range s.propias[k] {
				if x != nil && x != n && x.Parent != nil && (k < c || cual(i) < q) {
					ultima = x
				}
			}
		}
		if ultima != nil {
			antes = ultima.NextSibling
		}
	}
	d.raiz.InsertBefore(n, antes)
	s.propias[c][q] = n
}

// propia es el encabezado o el pie corriente de esa sección, suyo: si es el de la anterior, una copia.
func (d *Documento) propia(s *SeccionDeHoja, c int) *html.Node {
	if n := s.propias[c][corriente]; n != nil {
		return n
	}
	n := nuevaRegion(c, corriente)
	if v := s.valen[c][corriente]; v != nil {
		n = clonar(v)
		quitarAtributo(n, "data-first-page-different")
	}
	d.colocarRegion(s, c, corriente, n)
	return n
}

// Region lleva al encabezado o al pie que le vale a la sección i, para escribir en él; si no hay, lo
// crea en la primera, y las demás lo heredan.
func (d *Documento) Region(clase string, i int) (Lugar, bool) {
	c := slices.Index(clases[:], clase)
	ss := d.SeccionesDeHoja()
	if c < 0 || i < 0 || i >= len(ss) {
		return Lugar{}, false
	}
	n := ss[i].valen[c][corriente]
	if n == nil {
		n = nuevaRegion(c, corriente)
		d.colocarRegion(&ss[0], c, corriente, n)
	}
	for _, b := range d.Bloques() {
		if b.DeRegion.nodo == n {
			return b.Lugar, true
		}
	}
	return Lugar{}, false
}

// AlternarPrimeraDistinta es «Primera página distinta»: la primera de la sección lleva los suyos,
// vacíos hasta que se escriben.
func (d *Documento) AlternarPrimeraDistinta(i int) bool {
	ss := d.SeccionesDeHoja()
	if i < 0 || i >= len(ss) {
		return false
	}
	s := &ss[i]
	quitar := s.Distinta()
	for _, c := range s.clasesConRegion() {
		if quitar {
			if n := s.propias[c][corriente]; n != nil {
				quitarAtributo(n, "data-first-page-different")
			}
			// Lo escrito se guarda, por si se vuelve a encender.
			if n := s.propias[c][dePrimera]; n != nil && regionVacia(n) {
				d.raiz.RemoveChild(n)
			}
			continue
		}
		ponerAtributo(d.propia(s, c), "data-first-page-different", "")
		if s.valen[c][dePrimera] == nil {
			d.colocarRegion(s, c, dePrimera, nuevaRegion(c, dePrimera))
		}
	}
	return true
}

func regionVacia(n *html.Node) bool {
	return strings.TrimSpace(textoDe(n)) == "" && len(elementosDe(n, atom.Img))+len(elementosDe(n, atom.Svg))+len(elementosDe(n, atom.Table)) == 0
}

// AlternarPares es «Páginas pares distintas», que es de todo el documento.
func (d *Documento) AlternarPares() {
	ss := d.SeccionesDeHoja()
	quitadas := false
	for i := range ss {
		for c := range clases {
			if n := ss[i].propias[c][dePares]; n != nil {
				d.raiz.RemoveChild(n)
				quitadas = true
			}
		}
	}
	if quitadas {
		return
	}
	for i := range ss {
		s := &ss[i]
		cs := s.clasesConRegion()
		if i > 0 {
			cs = slices.DeleteFunc([]int{0, 1}, func(c int) bool { return s.propias[c][corriente] == nil })
		}
		for _, c := range cs {
			d.propia(s, c)
			d.colocarRegion(s, c, dePares, nuevaRegion(c, dePares))
		}
	}
}

// AlternarVinculo es «Vincular al anterior»: quita los de la sección o, si ya usa los de la anterior,
// los hace suyos. En la primera no hay nada que vincular.
func (d *Documento) AlternarVinculo(i int) bool {
	ss := d.SeccionesDeHoja()
	if i < 1 || i >= len(ss) {
		return false
	}
	s := &ss[i]
	if s.Vinculada() {
		d.hacerSuyos(s)
		return true
	}
	for _, de := range s.propias {
		for _, n := range de {
			if n != nil {
				d.raiz.RemoveChild(n)
			}
		}
	}
	return true
}

// hacerSuyos copia en la sección los encabezados y los pies que usa de la anterior.
func (d *Documento) hacerSuyos(s *SeccionDeHoja) {
	for _, c := range s.clasesConRegion() {
		d.propia(s, c)
		if n := s.valen[c][dePares]; n != nil && s.propias[c][dePares] == nil {
			d.colocarRegion(s, c, dePares, clonar(n))
		}
	}
}

// Numerar es «Formato del número de página» en la sección i. El comienzo de una que no es la primera
// es de su marca (`sigue`: la cuenta de la anterior) y su formato, el del campo de sus encabezados: si
// son los de la anterior y se elige otro, pasa a tener los suyos.
func (d *Documento) Numerar(i int, valor string) bool {
	ss := d.SeccionesDeHoja()
	if i < 0 || i >= len(ss) {
		return false
	}
	valor, sigue := strings.CutSuffix(valor, " sigue")
	if sigue {
		valor += " 1"
	}
	f, s := LeerFormatoPagina(valor), &ss[i]
	if s.marca != nil {
		if sigue {
			quitarAtributo(s.marca, "data-desde")
		} else {
			ponerAtributo(s.marca, "data-desde", strconv.Itoa(f.Desde))
		}
		if slices.ContainsFunc(s.campos(), func(n *html.Node) bool { return formatoDeCampo(n) != f.Formato }) {
			d.hacerSuyos(s)
		}
		f.Desde = 1
	}
	hay, k := false, 0
	for h := d.raiz.FirstChild; h != nil; h = h.NextSibling {
		if tieneMarcaDeHoja(h) {
			k++
		}
		if k != i {
			continue
		}
		for _, c := range camposDe(h) {
			hay = true
			ponerAtributo(c, "data-page-field", f.Valor())
			if f.Valor() != "" {
				ponerTexto(c, f.Escrito(1))
			}
		}
	}
	return hay || s.marca != nil
}

// PartirSeccion es «Salto de sección»: lo de detrás del cursor empieza una, con el mismo papel. Lo que
// no es un párrafo ni un título no se parte: empieza detrás.
func (d *Documento) PartirSeccion(bloques []Bloque, i, pos int, salto folio.Salto) (Lugar, bool) {
	if i < 0 || i >= len(bloques) {
		return Lugar{}, false
	}
	ss := d.SeccionesDeHoja()
	s := &ss[bloques[i].Seccion]
	marca := nuevaMarcaDeHoja(salto, &s.Pagina)
	d.raiz.InsertBefore(marca, d.abrirHueco(&bloques[i], pos))
	// Los encabezados que quedaban detrás son de lo de delante, y lo de detrás los hereda.
	for h := marca.NextSibling; h != nil && !tieneMarcaDeHoja(h); {
		sig := h.NextSibling
		for c := range clases {
			if q := slices.Index(s.propias[c][:], h); q >= 0 {
				d.colocarRegion(s, c, cual(q), h)
			}
		}
		h = sig
	}
	sigue := marca.NextSibling
	if sigue == nil || tieneMarcaDeHoja(sigue) || esNotasAlPie(sigue) || regionDe(sigue) == Pie {
		sigue = elemento("p")
		sigue.AppendChild(elemento("br"))
		d.raiz.InsertBefore(sigue, marca.NextSibling)
	}
	return d.primeroDesde(sigue)
}

// saltoAntesDe es el salto de sección que tiene encima el bloque i, sin contar los encabezados y los pies
// de su sección, que van detrás de la marca; nil si encima hay otra cosa.
func saltoAntesDe(bloques []Bloque, i int) *Bloque {
	if bloques[i].Region != "" || bloques[i].Celda != nil {
		return nil
	}
	for i--; i >= 0; i-- {
		if bloques[i].Region == "" {
			return &bloques[i]
		}
	}
	return nil
}

// quitarSalto une la sección que empieza en ese bloque a la de delante, que manda: los encabezados y los
// pies que tuviera la que se va, se van con ella. Devuelve false si no es la marca de una sección.
func (d *Documento) quitarSalto(b *Bloque) bool {
	if b == nil || !esMarcaDeHoja(b.primero) {
		return false
	}
	for n := b.primero.NextSibling; n != nil && !tieneMarcaDeHoja(n); {
		sig := n.NextSibling
		if regionDe(n) != "" {
			d.raiz.RemoveChild(n)
		}
		n = sig
	}
	d.raiz.RemoveChild(b.primero)
	return true
}

// abrirHueco parte el folio en esa posición del bloque, si se puede, y dice qué queda detrás: nil, nada.
func (d *Documento) abrirHueco(b *Bloque, pos int) *html.Node {
	arriba := superiorDe(b.cont)
	if b.Celda != nil {
		arriba = superiorDe(b.Celda.Tabla.nodo)
	}
	e := b.Editar()
	switch {
	case b.cont == nil || b.cont.DataAtom == atom.Body:
		arriba = b.ultimo
	case regionDe(arriba) != "" || esNotasAlPie(arriba):
		arriba = d.ultimoTexto()
	case arriba == b.cont && e.cubre() && (e.Tipo() == Titulo || arriba.DataAtom == atom.P):
		algo := func(rs []rune) bool { return strings.TrimSpace(string(rs)) != "" }
		pos = max(0, min(pos, len(e.runas)))
		if !algo(e.runas[pos:]) {
			break
		}
		if !algo(e.runas[:pos]) {
			return arriba
		}
		if l, ok := e.Partir(pos); ok {
			return l.cont
		}
	}
	if arriba == nil {
		return nil
	}
	return arriba.NextSibling
}

func esNotasAlPie(n *html.Node) bool {
	return n != nil && n.DataAtom == atom.Section && tieneAtributo(n, "data-footnotes")
}

// ultimoTexto es lo último del folio que no es un encabezado, un pie ni las notas; nil, si no hay nada.
func (d *Documento) ultimoTexto() *html.Node {
	for h := d.raiz.LastChild; h != nil; h = h.PrevSibling {
		if h.Type == html.ElementNode && regionDe(h) == "" && !esNotasAlPie(h) && !invisibles[h.DataAtom] && !capaDecorativa(h) {
			return h
		}
	}
	return nil
}

func nuevaMarcaDeHoja(salto folio.Salto, p *PaginaDoc) *html.Node {
	if salto != folio.EnImpar && salto != folio.EnPar {
		salto = folio.EnPagina
	}
	attrs := append([]html.Attribute{{Key: "data-sytue-hoja", Val: string(salto)}}, papelDe(p)...)
	return elemento("div", append(attrs, html.Attribute{Key: "contenteditable", Val: "false"}, html.Attribute{Key: "style", Val: estiloMarcaDeHoja})...)
}

// PonerPapel cambia el papel de la sección i, que no es la primera.
func (d *Documento) PonerPapel(i int, p *PaginaDoc) {
	if ss := d.SeccionesDeHoja(); i > 0 && i < len(ss) {
		quitarAtributo(ss[i].marca, "data-lineas")
		for _, a := range papelDe(p) {
			ponerAtributo(ss[i].marca, a.Key, a.Val)
		}
	}
}
