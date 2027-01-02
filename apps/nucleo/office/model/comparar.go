// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

// COMPARAR dos documentos: el resultado es el documento nuevo con las marcas del control de cambios
// (marcas_html.go) de lo que lo separa del original. Aceptarlas todas da el nuevo y rechazarlas
// todas, el original.
//
// Va por bloques: se emparejan los que siguen siendo el mismo —párrafos por su texto, y dentro de
// una lista, una tabla o una sección, sus elementos, sus filas y sus celdas— y en cada pareja se
// busca qué palabras han cambiado. Lo que no tiene pareja está insertado o borrado entero.
//
// Vive aquí y no en la web: la necesitan el servicio, para la web, y la app nativa con los
// documentos privados del equipo, que el servicio no lee.
//
// El bloque que ha cambiado de sitio sin cambiar de texto sale borrado donde estaba e insertado donde
// está, y las dos marcas dicen que son la misma cosa (movido.go).

// OpcionesComparar son las de una comparación.
type OpcionesComparar struct {
	Autor AutorDeMarcas
	// Formato marca también los cambios de formato. Apagado, lo que no cambia de texto se queda
	// como está en el documento abierto.
	Formato bool
	// AbiertoEsOriginal dice cuál de los dos es el documento abierto: de él salen los comentarios,
	// la página y lo que no cambia.
	AbiertoEsOriginal bool
	// Dueno y Quien dicen qué secciones protegidas puede cambiar quien compara: las demás se quedan
	// como están en el documento abierto (proteccion_secciones.go).
	Dueno bool
	Quien Subject
}

// puedeEnSeccion dice si quien compara puede cambiar lo de dentro de esa sección.
func (o OpcionesComparar) puedeEnSeccion(n *html.Node) bool {
	return o.Dueno || seccion{Puede: fichas(n, atrPuede), Grupos: fichas(n, atrGrupos)}.permite(o.Quien)
}

// CompararHTML compara dos documentos y devuelve el HTML marcado y cuántos cambios lleva. Los
// cambios que los dos tuvieran pendientes se dan por aceptados.
func CompararHTML(original, nuevo string, o OpcionesComparar) (string, int) {
	c := &comparador{o: o}
	a, b := raizDe(original), raizDe(nuevo)
	abierto, otro := b, a
	if o.AbiertoEsOriginal {
		abierto, otro = a, b
	}
	estilos, delOtro := EstilosDe(abierto), EstilosDe(otro)
	plegarHojas(a)
	plegarHojas(b)
	delante, detras := sacarCapas(abierto)
	suyas, masSuyas := sacarCapas(otro)
	delante, suyas = c.regiones(delante, append(suyas, masSuyas...))
	detras, suyas = c.regiones(detras, suyas)
	for _, n := range c.traidas(suyas) {
		if hasAttr(n, atrPie) {
			detras = append(detras, n)
		} else {
			delante = append(delante, n)
		}
	}
	if len(conAtributo(a, atrHoja))+len(conAtributo(b, atrHoja)) > 0 { // detrás del texto serían de la última
		delante, detras = append(delante, detras...), nil
	}
	soltarSecciones(otro, abierto)

	raiz := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	for _, n := range delante {
		raiz.AppendChild(n)
	}
	c.hijos(raiz, a, b)
	for _, n := range detras {
		raiz.AppendChild(n)
	}
	desplegarHojas(raiz)
	enlazarMovidos(raiz)
	if traidos := conLosQueUsa(raiz, estilos, delOtro); len(traidos) > len(estilos) {
		PonerEstilos(raiz, traidos)
	}
	var out strings.Builder
	for n := raiz.FirstChild; n != nil; n = n.NextSibling {
		_ = html.Render(&out, n) // un strings.Builder no falla
	}
	return out.String(), len(Marcas(raiz))
}

type comparador struct{ o OpcionesComparar }

// abierto es, de una pareja, el del documento abierto.
func (c *comparador) abierto(a, b *html.Node) *html.Node {
	if c.o.AbiertoEsOriginal {
		return a
	}
	return b
}

// hijos compara lo que hay dentro de a con lo que hay dentro de b y lo deja en dst.
func (c *comparador) hijos(dst, a, b *html.Node) {
	ua, ub := unidades(a), unidades(b)
	parejas := emparejar(ua, ub)
	if a.DataAtom == atom.Tr { // las celdas van por su columna
		parejas = nil
		for i := range min(len(ua), len(ub)) {
			parejas = append(parejas, pareja{i, i})
		}
	}
	for _, p := range parejas {
		switch {
		case p.a < 0:
			c.entera(dst, ub[p.b], "ins")
		case p.b < 0:
			c.entera(dst, ua[p.a], "del")
		default:
			c.pareja(dst, ua[p.a], ub[p.b])
		}
	}
}

// entera es una unidad que solo está en un lado: insertada o borrada.
func (c *comparador) entera(dst *html.Node, u unidad, que string) {
	if u.n == nil {
		ops := make([]cambioDePalabra, 0, len(u.tira))
		for _, p := range palabrasEn(u.tira) {
			ops = append(ops, cambioDePalabra{p, que})
		}
		c.tejer(dst, ops)
		return
	}
	n := clonar(u.n)
	if c.o.Dueno || !hasAttr(n, atrSeccion) { // poner o quitar una sección es solo del dueño
		n.Attr = append(n.Attr, c.o.Autor.enNodo(AtributoTrackNodo, que)...)
	}
	if hasAttr(n, atrHoja) { // sus encabezados y sus pies van y vienen con ella
		for h := n.FirstChild; h != nil; h = h.NextSibling {
			h.Attr = append(h.Attr, c.o.Autor.enNodo(AtributoTrackNodo, que)...)
		}
	}
	dst.AppendChild(n)
}

// pareja compara una unidad que está en los dos lados.
func (c *comparador) pareja(dst *html.Node, a, b unidad) {
	switch {
	case a.n == nil:
		c.linea(dst, palabrasEn(a.tira), palabrasEn(b.tira))
	case a.n.DataAtom == atom.Nav: // el índice se rehace solo
		dst.AppendChild(clonar(c.abierto(a.n, b.n)))
	case hasAttr(a.n, atrSeccion):
		c.seccion(dst, a.n, b.n)
	case hasAttr(a.n, atrHoja):
		c.hoja(dst, a.n, b.n)
	case deUnaPieza(a.n):
		if a.clave != b.clave {
			c.entera(dst, a, "del")
			c.entera(dst, b, "ins")
			return
		}
		dst.AppendChild(clonar(c.abierto(a.n, b.n)))
	case deTexto(a.n) && deTexto(b.n):
		c.parrafo(dst, a, b)
	default:
		caja := c.caja(a.n, b.n)
		c.hijos(caja, a.n, b.n)
		dst.AppendChild(caja)
	}
}

// hoja compara los encabezados y los pies de una sección (plegarHojas). Su papel es el del documento abierto.
func (c *comparador) hoja(dst, a, b *html.Node) {
	abierta, otra := b, a
	if c.o.AbiertoEsOriginal {
		abierta, otra = a, b
	}
	caja := sinHijos(abierta)
	suyas, otras := c.regiones(nodosDe(abierta), nodosDe(otra))
	for _, n := range append(suyas, c.traidas(otras)...) {
		caja.AppendChild(n)
	}
	dst.AppendChild(caja)
}

func nodosDe(n *html.Node) []*html.Node { return slices.Collect(n.ChildNodes()) }

// regiones compara los encabezados y los pies que hay entre las capas de una hoja del documento abierto con
// los de la otra, y devuelve las que no han encontrado pareja en ella. La que solo está en el abierto va
// marcada entera: vacía no es lo mismo que no tenerla, que es llevar la de la sección de antes.
func (c *comparador) regiones(abiertas, otras []*html.Node) (salen, quedan []*html.Node) {
	quedan = otras
	for _, n := range abiertas {
		clase, variante, ok := regionDeNodo(n)
		if !ok {
			salen = append(salen, clonar(n))
			continue
		}
		i := slices.IndexFunc(quedan, func(q *html.Node) bool {
			cl, v, ok := regionDeNodo(q)
			return ok && cl == clase && v == variante
		})
		if i < 0 {
			salen = append(salen, c.soloEn(n, !c.o.AbiertoEsOriginal))
			continue
		}
		a, b := quedan[i], n
		if c.o.AbiertoEsOriginal {
			a, b = b, a
		}
		quedan = slices.Concat(quedan[:i], quedan[i+1:])
		caja := sinHijos(n)
		c.hijos(caja, a, b)
		salen = append(salen, caja)
	}
	return salen, quedan
}

// traidas son los encabezados y los pies que solo tiene el otro documento.
func (c *comparador) traidas(otras []*html.Node) []*html.Node {
	var out []*html.Node
	for _, n := range otras {
		if _, _, ok := regionDeNodo(n); ok && len(palabrasEn(nodosDe(n))) > 0 {
			out = append(out, c.soloEn(n, c.o.AbiertoEsOriginal))
		}
	}
	return out
}

// soloEn es una región que está en un solo lado, el nuevo o el original.
func (c *comparador) soloEn(n *html.Node, nuevo bool) *html.Node {
	n = clonar(n)
	if len(palabrasEn(nodosDe(n))) == 0 {
		return n // quitar o poner una vacía no se ve
	}
	que := "del"
	if nuevo {
		que = "ins"
	}
	n.Attr = append(n.Attr, c.o.Autor.enNodo(AtributoTrackNodo, que)...)
	return n
}

// seccion compara una sección protegida por dentro, si quien compara puede. Su marco es siempre el del
// documento abierto: cambiarlo es cambiar a quién deja pasar.
func (c *comparador) seccion(dst, a, b *html.Node) {
	abierta := c.abierto(a, b)
	if !c.o.puedeEnSeccion(abierta) {
		dst.AppendChild(clonar(abierta))
		return
	}
	caja := sinHijos(abierta)
	c.hijos(caja, a, b)
	dst.AppendChild(caja)
}

// maxAntes es cuánto puede ocupar el bloque de antes en el atributo de su marca de formato.
const maxAntes = 64 << 10

// caja es el bloque de una pareja, vacío. Si le ha cambiado el formato lleva el de antes en su marca,
// vacío también: lo de dentro lleva las suyas.
func (c *comparador) caja(a, b *html.Node) *html.Node {
	if !c.o.Formato || cascara(a) == cascara(b) {
		return sinHijos(c.abierto(a, b))
	}
	n := sinHijos(b)
	c.marcarFormato(n, sinHijos(a))
	return n
}

func (c *comparador) marcarFormato(n, antes *html.Node) {
	var b strings.Builder
	_ = html.Render(&b, antes) // un strings.Builder no falla
	n.Attr = append(n.Attr, c.o.Autor.enNodo(AtributoTrackAntes, b.String())...)
}

// parrafo compara dos bloques de texto.
func (c *comparador) parrafo(dst *html.Node, a, b unidad) {
	pa, pb := palabrasEn([]*html.Node{a.n}), palabrasEn([]*html.Node{b.n})
	igualTexto := slices.EqualFunc(pa, pb, func(x, y palabra) bool { return x.clave == y.clave })
	igualForma := !c.o.Formato || cascara(a.n) == cascara(b.n)
	if igualTexto && c.o.Formato {
		igualForma = igualForma && slices.EqualFunc(pa, pb, func(x, y palabra) bool { return x.forma == y.forma })
	}
	if igualTexto && !igualForma && tamanoHTML(a.n) > maxAntes {
		c.entera(dst, a, "del")
		c.entera(dst, b, "ins")
		return
	}
	if !igualTexto {
		caja := c.caja(a.n, b.n)
		c.linea(caja, pa, pb)
		dst.AppendChild(caja)
		return
	}
	n := clonar(b.n)
	if igualForma {
		n = clonar(c.abierto(a.n, b.n))
	} else {
		c.marcarFormato(n, a.n)
	}
	dst.AppendChild(n)
}

func tamanoHTML(n *html.Node) int {
	total := len(n.Data)
	for _, a := range n.Attr {
		total += len(a.Key) + len(a.Val) + 4
	}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		total += tamanoHTML(h)
	}
	return total
}

// cambioDePalabra es una palabra y qué le ha pasado: «» nada, «ins» o «del».
type cambioDePalabra struct {
	palabra
	que string
}

// linea compara dos tiradas de palabras y las deja en dst, con sus marcas.
func (c *comparador) linea(dst *html.Node, a, b []palabra) {
	var ops, quitadas, puestas []cambioDePalabra
	cerrar := func() {
		ops = append(append(ops, quitadas...), puestas...)
		quitadas, puestas = nil, nil
	}
	cambian := func(as, bs []palabra) {
		for _, p := range as {
			quitadas = append(quitadas, cambioDePalabra{p, "del"})
		}
		for _, p := range bs {
			puestas = append(puestas, cambioDePalabra{p, "ins"})
		}
	}
	parejas := palabrasComunes(a, b)
	pa, pb := 0, 0
	for i, p := range parejas {
		cambian(a[pa:p.a], b[pb:p.b])
		pa, pb = p.a+1, p.b+1
		if c.o.Formato && a[p.a].forma != b[p.b].forma || esIsla(a, b, parejas, i, len(quitadas) > 0 && len(puestas) > 0) {
			cambian(a[p.a:pa], b[p.b:pb])
			continue
		}
		cerrar()
		igual := b[p.b]
		if c.o.AbiertoEsOriginal {
			igual = a[p.a]
		}
		ops = append(ops, cambioDePalabra{igual, ""})
	}
	cambian(a[pa:], b[pb:])
	cerrar()
	c.tejer(dst, ops)
}

// palabrasComunes busca primero lo que no cambia ni de texto ni de formato y, en los huecos, lo que
// solo cambia de formato: de dos maneras igual de cortas de contar un cambio, gana la que toca menos.
func palabrasComunes(a, b []palabra) []pareja {
	texto := func(ps []palabra, forma bool) []string {
		out := make([]string, len(ps))
		for i, p := range ps {
			out[i] = p.clave
			if forma {
				out[i] += "\x00" + p.forma
			}
		}
		return out
	}
	ta, tb := texto(a, false), texto(b, false)
	var out []pareja
	pa, pb := 0, 0
	hueco := func(ha, hb int) {
		for _, p := range comunes(ta[pa:ha], tb[pb:hb]) {
			out = append(out, pareja{pa + p.a, pb + p.b})
		}
	}
	for _, p := range comunes(texto(a, true), texto(b, true)) {
		hueco(p.a, p.b)
		out = append(out, p)
		pa, pb = p.a+1, p.b+1
	}
	hueco(len(a), len(b))
	return out
}

// esIsla dice si lo común es un espacio o un signo suelto entre dos cambios: «la casa» por «un coche»
// se lee mejor de una vez que palabra a palabra con el espacio intacto en medio.
func esIsla(a, b []palabra, parejas []pareja, i int, trasCambio bool) bool {
	p := parejas[i]
	if !trasCambio || a[p.a].objeto != nil || a[p.a].esPalabra() {
		return false
	}
	sa, sb := len(a), len(b)
	if i+1 < len(parejas) {
		sa, sb = parejas[i+1].a, parejas[i+1].b
	}
	return sa > p.a+1 && sb > p.b+1
}

// tejer escribe palabras seguidas en dst: abre los elementos que las envuelven una vez, no por
// palabra, y mete lo cambiado en su marca, pegada al texto.
func (c *comparador) tejer(dst *html.Node, ops []cambioDePalabra) {
	type abierto struct{ de, n *html.Node }
	var pila []abierto
	for _, op := range ops {
		k := 0
		for k < len(pila) && k < len(op.cadena) && (pila[k].de == op.cadena[k] || cascara(pila[k].de) == cascara(op.cadena[k])) {
			k++
		}
		pila = pila[:k]
		en := dst
		if k > 0 {
			en = pila[k-1].n
		}
		for _, n := range op.cadena[k:] {
			hijo := sinHijos(n)
			en.AppendChild(hijo)
			pila = append(pila, abierto{n, hijo})
			en = hijo
		}
		if op.objeto != nil {
			n := clonar(op.objeto)
			if op.que != "" {
				n.Attr = append(n.Attr, c.o.Autor.enNodo(AtributoTrackNodo, op.que)...)
			}
			en.AppendChild(n)
			continue
		}
		if op.que != "" {
			ult := en.LastChild
			if ult == nil || ult.Data != op.que || !hasAttr(ult, AtributoTrack) {
				ult = &html.Node{Type: html.ElementNode, Data: op.que, DataAtom: atom.Lookup([]byte(op.que)), Attr: c.o.Autor.enTexto()}
				en.AppendChild(ult)
			}
			en = ult
		}
		if ult := en.LastChild; ult != nil && ult.Type == html.TextNode {
			ult.Data += op.texto
			continue
		}
		en.AppendChild(&html.Node{Type: html.TextNode, Data: op.texto})
	}
}

func sinHijos(n *html.Node) *html.Node {
	return &html.Node{Type: n.Type, DataAtom: n.DataAtom, Data: n.Data, Namespace: n.Namespace, Attr: slices.Clone(n.Attr)}
}

func clonar(n *html.Node) *html.Node {
	out := sinHijos(n)
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		out.AppendChild(clonar(h))
	}
	return out
}

// raizDe lee un documento sin sus cambios pendientes.
func raizDe(s string) *html.Node {
	raiz := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	nodos, err := html.ParseFragment(strings.NewReader(SanearHTML(s)), raiz)
	if err != nil {
		return raiz
	}
	for _, n := range nodos {
		if n.Type != html.CommentNode {
			raiz.AppendChild(n)
		}
	}
	for _, m := range Marcas(raiz) {
		ResolverMarca(m, true)
	}
	return raiz
}

// capasDePagina son lo del documento que no es su texto: el papel, los encabezados y pies, la marca
// de agua, el borde y los datos que lleva dentro.
var capasDePagina = []string{
	AtributoEstilos, "data-sytue-page", "data-sytue-page-border", "data-sytue-watermark", "data-sytue-sources", "data-sytue-mailmerge",
	"data-doc-header", "data-doc-footer",
}

// plegarHojas mete en cada marca de sección (hojas.go) sus encabezados y sus pies: así van con ella, y los
// que quedan fuera son los de la primera.
func plegarHojas(raiz *html.Node) {
	var marca *html.Node
	for n := raiz.FirstChild; n != nil; {
		sig := n.NextSibling
		if _, _, region := regionDeNodo(n); region && marca != nil {
			raiz.RemoveChild(n)
			marca.AppendChild(n)
		} else if hasAttr(n, atrHoja) {
			marca = n
		}
		n = sig
	}
}

// desplegarHojas los vuelve a poner detrás de su marca.
func desplegarHojas(raiz *html.Node) {
	for n := raiz.FirstChild; n != nil; n = n.NextSibling {
		if !hasAttr(n, atrHoja) {
			continue
		}
		for tras := n.NextSibling; n.FirstChild != nil; {
			h := n.FirstChild
			n.RemoveChild(h)
			raiz.InsertBefore(h, tras)
		}
	}
}

// sacarCapas quita las capas de página y las devuelve: las que van delante del texto y las de detrás.
func sacarCapas(raiz *html.Node) (delante, detras []*html.Node) {
	for n := raiz.FirstChild; n != nil; {
		sig := n.NextSibling
		if n.Type == html.ElementNode && slices.ContainsFunc(capasDePagina, func(k string) bool { return hasAttr(n, k) }) {
			raiz.RemoveChild(n)
			if primerBloque(raiz) == nil || primerBloque(raiz) == sig {
				delante = append(delante, n)
			} else {
				detras = append(detras, n)
			}
		}
		n = sig
	}
	return delante, detras
}

func primerBloque(raiz *html.Node) *html.Node {
	for n := raiz.FirstChild; n != nil; n = n.NextSibling {
		if n.Type == html.ElementNode {
			return n
		}
	}
	return nil
}

// soltarSecciones deshace en `otro` las secciones protegidas que el documento abierto no tiene: su
// texto cuenta, su protección no.
func soltarSecciones(otro, abierto *html.Node) {
	hay := map[string]bool{}
	for _, n := range conAtributo(abierto, atrSeccion) {
		hay[attr(n, atrSeccion)] = true
	}
	for _, n := range conAtributo(otro, atrSeccion) {
		if !hay[attr(n, atrSeccion)] {
			desenvolver(n)
		}
	}
}

func conAtributo(raiz *html.Node, clave string) []*html.Node {
	var out []*html.Node
	for n := range raiz.Descendants() {
		if n.Type == html.ElementNode && hasAttr(n, clave) {
			out = append(out, n)
		}
	}
	return out
}

// ---- unidades: lo que se empareja ----

// unidad es un bloque, o una tirada de texto suelto entre bloques (la de un `<li>` con una lista
// dentro, la de una celda sin párrafos).
type unidad struct {
	n     *html.Node // el bloque; nil si es una tirada
	tira  []*html.Node
	clase string // solo se emparejan las de la misma
	clave string // el texto y los objetos: dos iguales son la misma
	bolsa map[string]int
	total int
}

// enBloque son los elementos que no van en una línea de texto.
var enBloque = map[atom.Atom]bool{
	atom.P: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Blockquote: true, atom.Ul: true, atom.Ol: true, atom.Li: true, atom.Div: true, atom.Hr: true, atom.Table: true,
	atom.Tbody: true, atom.Thead: true, atom.Tfoot: true, atom.Tr: true, atom.Td: true, atom.Th: true, atom.Caption: true,
	atom.Colgroup: true, atom.Nav: true, atom.Section: true, atom.Figure: true, atom.Figcaption: true, atom.Pre: true,
	atom.Article: true, atom.Aside: true, atom.Header: true, atom.Footer: true, atom.Main: true, atom.Address: true,
	atom.Details: true, atom.Summary: true, atom.Dl: true, atom.Dt: true, atom.Dd: true, atom.Center: true,
}

func esBloqueHTML(n *html.Node) bool { return n.Type == html.ElementNode && enBloque[n.DataAtom] }

// deUnaPieza es el bloque que no se compara por dentro: una figura, una raya, el índice.
func deUnaPieza(n *html.Node) bool {
	return n.DataAtom == atom.Hr || n.DataAtom == atom.Figure || n.DataAtom == atom.Nav || n.DataAtom == atom.Colgroup ||
		attr(n, "contenteditable") == "false" || hasAttr(n, "data-page-break")
}

// deTexto es el bloque que solo lleva líneas de texto.
func deTexto(n *html.Node) bool {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if esBloqueHTML(h) {
			return false
		}
	}
	return !deUnaPieza(n)
}

func claseDe(n *html.Node) string {
	switch {
	case hasAttr(n, atrHoja):
		return "hoja"
	case deUnaPieza(n):
		return "pieza " + n.Data
	case hasAttr(n, atrSeccion):
		return "seccion " + attr(n, atrSeccion)
	case n.DataAtom == atom.Ul || n.DataAtom == atom.Ol:
		return "lista"
	case n.DataAtom == atom.Li || n.DataAtom == atom.Td || n.DataAtom == atom.Th:
		return n.Data // solo caben donde están
	case n.DataAtom == atom.Tr:
		return "tr " + strconv.Itoa(columnasDeFila(n))
	case n.DataAtom == atom.Table: // con otras columnas es otra tabla
		for f := range n.Descendants() {
			if f.DataAtom == atom.Tr {
				return "table " + strconv.Itoa(columnasDeFila(f))
			}
		}
	case deTexto(n):
		return "texto"
	}
	return n.Data
}

func columnasDeFila(tr *html.Node) int {
	n := 0
	for c := tr.FirstChild; c != nil; c = c.NextSibling {
		if c.DataAtom == atom.Td || c.DataAtom == atom.Th {
			n++
		}
	}
	return n
}

func unidades(padre *html.Node) []unidad {
	var out []unidad
	var tira []*html.Node
	cerrar := func() {
		if slices.ContainsFunc(tira, func(n *html.Node) bool { return n.Type != html.TextNode || strings.TrimSpace(n.Data) != "" }) {
			out = append(out, nuevaUnidad(unidad{tira: tira, clase: "tira"}))
		}
		tira = nil
	}
	for n := padre.FirstChild; n != nil; n = n.NextSibling {
		if esBloqueHTML(n) {
			cerrar()
			out = append(out, nuevaUnidad(unidad{n: n, clase: claseDe(n)}))
		} else if n.Type != html.CommentNode {
			tira = append(tira, n)
		}
	}
	cerrar()
	return out
}

func nuevaUnidad(u unidad) unidad {
	nodos := u.tira
	if u.n != nil {
		nodos = []*html.Node{u.n}
	}
	var clave strings.Builder
	u.bolsa = map[string]int{}
	if u.clase == "hoja" { // se busca primero la que no ha cambiado; y si no, por orden
		var b strings.Builder
		_ = html.Render(&b, u.n) // un strings.Builder no falla
		u.clave = u.clase + "\x00" + b.String()
		return u
	}
	for _, p := range palabrasEn(nodos) {
		clave.WriteString(p.clave)
		if p.objeto != nil || p.esPalabra() {
			u.bolsa[p.clave]++
			u.total++
		}
	}
	u.clave = u.clase + "\x00" + clave.String()
	return u
}

// parecido es la parte de las palabras que comparten dos unidades, de 0 a 1.
func parecido(a, b unidad) float64 {
	if a.clase != b.clase {
		return 0
	}
	if a.total+b.total == 0 || strings.HasPrefix(a.clase, "seccion ") {
		return 1
	}
	comunes := 0
	for k, n := range a.bolsa {
		comunes += min(n, b.bolsa[k])
	}
	return 2 * float64(comunes) / float64(a.total+b.total)
}

// bastante es desde dónde dos unidades son la misma, cambiada: un contenedor sigue siendo el mismo
// con menos, que dentro se compara por partes.
func bastante(u unidad) float64 {
	if u.clase == "texto" || u.clase == "tira" {
		return 0.5
	}
	return 0.3
}

// pareja son los índices de una unidad en cada lado; -1 donde no está.
type pareja struct{ a, b int }

// maxTablaParecido acota lo que se compara de todos con todos entre dos anclas.
const maxTablaParecido = 40_000

// emparejar ordena las dos listas en una: lo igual fija las anclas y, entre dos anclas, se busca lo
// más parecido sin cruzar parejas.
func emparejar(a, b []unidad) []pareja {
	var out []pareja
	hueco := func(a0, a1, b0, b1 int) { out = append(out, porParecido(a, b, a0, a1, b0, b1)...) }
	pa, pb := 0, 0
	for _, p := range comunes(clavesDe(a), clavesDe(b)) {
		hueco(pa, p.a, pb, p.b)
		out = append(out, p)
		pa, pb = p.a+1, p.b+1
	}
	hueco(pa, len(a), pb, len(b))
	return out
}

func clavesDe(us []unidad) []string {
	out := make([]string, len(us))
	for i, u := range us {
		out[i] = u.clave
	}
	return out
}

func porParecido(a, b []unidad, a0, a1, b0, b1 int) []pareja {
	n, m := a1-a0, b1-b0
	sueltas := func(out []pareja, i0, i1, j0, j1 int) []pareja {
		for i := i0; i < i1; i++ {
			out = append(out, pareja{i, -1})
		}
		for j := j0; j < j1; j++ {
			out = append(out, pareja{-1, j})
		}
		return out
	}
	if n == 0 || m == 0 || n*m > maxTablaParecido {
		return sueltas(nil, a0, a1, b0, b1)
	}
	mejor := make([][]float64, n+1)
	for i := range mejor {
		mejor[i] = make([]float64, m+1)
	}
	vale := func(i, j int) float64 {
		if s := parecido(a[a0+i], b[b0+j]); s >= bastante(a[a0+i]) {
			return s
		}
		return 0
	}
	par := make([][]float64, n)
	for i := n - 1; i >= 0; i-- {
		par[i] = make([]float64, m)
		for j := m - 1; j >= 0; j-- {
			par[i][j] = vale(i, j)
			mejor[i][j] = max(mejor[i+1][j], mejor[i][j+1])
			if par[i][j] > 0 {
				mejor[i][j] = max(mejor[i][j], mejor[i+1][j+1]+par[i][j])
			}
		}
	}
	var out []pareja
	i, j, i0, j0 := 0, 0, 0, 0
	for i < n && j < m {
		switch {
		case par[i][j] > 0 && mejor[i][j] == mejor[i+1][j+1]+par[i][j]: //nolint:floateq // es la misma cuenta que lo escribió
			out = append(sueltas(out, a0+i0, a0+i, b0+j0, b0+j), pareja{a0 + i, b0 + j})
			i, j = i+1, j+1
			i0, j0 = i, j
		case mejor[i+1][j] >= mejor[i][j+1]:
			i++
		default:
			j++
		}
	}
	return sueltas(out, a0+i0, a1, b0+j0, b1)
}

// maxDistancia es hasta cuántas diferencias se buscan los elementos comunes: pasadas, lo que queda
// en medio cuenta como cambiado entero.
const maxDistancia = 1500

// comunes son las parejas de la subsecuencia común más larga (Myers, 1986: O((N+M)·D)).
func comunes(a, b []string) []pareja {
	pre := 0
	for pre < min(len(a), len(b)) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for suf < min(len(a), len(b))-pre && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	out := make([]pareja, 0, pre+suf)
	for i := range pre {
		out = append(out, pareja{i, i})
	}
	out = append(out, myers(a[pre:len(a)-suf], b[pre:len(b)-suf], pre)...)
	for i := range suf {
		out = append(out, pareja{len(a) - suf + i, len(b) - suf + i})
	}
	return out
}

// myers guarda, por cada distancia d, hasta dónde se llega en cada diagonal k = x-y con d-1
// diferencias, y desanda el camino desde el final.
func myers(a, b []string, desde int) []pareja {
	n, m := len(a), len(b)
	if n == 0 || m == 0 {
		return nil
	}
	tope := min(n+m, maxDistancia)
	cero := tope + 1 // el sitio de la diagonal 0
	v := make([]int, 2*cero+1)
	baja := func(v []int, cero, k, d int) bool { return k == -d || k != d && v[cero+k-1] < v[cero+k+1] }
	var rastro [][]int
	for d := 0; d <= tope; d++ {
		rastro = append(rastro, slices.Clone(v[cero-d-1:cero+d+2]))
		for k := -d; k <= d; k += 2 {
			x := v[cero+k+1]
			if !baja(v, cero, k, d) {
				x = v[cero+k-1] + 1
			}
			for x < n && x-k < m && a[x] == b[x-k] {
				x++
			}
			v[cero+k] = x
			if x >= n && x-k >= m {
				return desandar(rastro, n, m, desde, baja)
			}
		}
	}
	return nil
}

func desandar(rastro [][]int, x, y, desde int, baja func([]int, int, int, int) bool) []pareja {
	var out []pareja
	for d, v := range slices.Backward(rastro) {
		cero, k := d+1, x-y
		ant := k - 1
		if baja(v, cero, k, d) {
			ant = k + 1
		}
		px := v[cero+ant]
		for x > px && y > px-ant {
			x, y = x-1, y-1
			out = append(out, pareja{desde + x, desde + y})
		}
		x, y = px, px-ant
	}
	slices.Reverse(out)
	return out
}

// ---- palabras: lo que se compara dentro de un bloque ----

// palabra es una palabra, un espacio, un signo o un objeto en línea (una imagen, un salto, una
// cita), con los elementos que la envuelven dentro del bloque.
type palabra struct {
	texto  string
	objeto *html.Node
	cadena []*html.Node
	clave  string // el texto, o la firma del objeto
	forma  string // el formato que le dan sus elementos
}

func (p palabra) esPalabra() bool {
	return strings.IndexFunc(p.texto, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0
}

// marcasDeObjeto son los atributos de lo que en una línea va de una pieza.
var marcasDeObjeto = []string{
	"data-citation", "data-mergefield", "data-formfield", "data-page-field", "data-footnote-ref", "data-endnote-ref",
	"data-endnote-back", "data-index-term", ecuacion.Atributo,
}

func esObjetoEnLinea(n *html.Node) bool {
	return n.DataAtom == atom.Br || n.DataAtom == atom.Img || n.DataAtom == atom.Svg ||
		attr(n, "contenteditable") == "false" || slices.ContainsFunc(marcasDeObjeto, func(k string) bool { return hasAttr(n, k) })
}

func palabrasEn(nodos []*html.Node) []palabra {
	var out []palabra
	var ir func(n *html.Node, cadena []*html.Node)
	ir = func(n *html.Node, cadena []*html.Node) {
		switch {
		case n.Type == html.TextNode:
			forma := formaDe(cadena)
			for _, t := range partirPalabras(n.Data) {
				clave := t
				if strings.TrimSpace(t) == "" {
					clave = " " // un espacio duro o el sangrado del HTML no son un cambio
				}
				out = append(out, palabra{texto: t, cadena: cadena, clave: clave, forma: forma})
			}
		case n.Type != html.ElementNode:
		case esObjetoEnLinea(n) || deUnaPieza(n) && esBloqueHTML(n):
			out = append(out, palabra{objeto: n, cadena: cadena, clave: "\x01" + firma(n), forma: formaDe(cadena)})
		default:
			if !esBloqueHTML(n) {
				cadena = append(slices.Clip(cadena), n)
			}
			for h := n.FirstChild; h != nil; h = h.NextSibling {
				ir(h, cadena)
			}
		}
	}
	for _, n := range nodos {
		ir(n, nil)
	}
	if n := len(out); n > 0 && out[n-1].objeto != nil && out[n-1].objeto.DataAtom == atom.Br {
		return out[:n-1] // el `<br>` con el que el editor da alto a una línea vacía
	}
	return out
}

// partirPalabras separa palabras, espacios y signos sueltos.
func partirPalabras(s string) []string {
	clase := func(r rune) int {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r):
			return 1
		case unicode.IsSpace(r):
			return 2
		}
		return 0
	}
	var out []string
	inicio, previa := 0, -1
	for i, r := range s {
		c := clase(r)
		if i > 0 && (c != previa || c == 0) {
			out = append(out, s[inicio:i])
			inicio = i
		}
		previa = c
	}
	if inicio < len(s) {
		out = append(out, s[inicio:])
	}
	return out
}

// sinPeso son los atributos que no dicen cómo se ve ni qué dice: los pone el editor.
var sinPeso = []string{
	"id", "contenteditable", "spellcheck", "tabindex", "role", "title", "data-level", "data-comment-id", "target", "rel",
}

// etiquetasDeFormato son las que solo dan formato, con lo que dicen.
var etiquetasDeFormato = map[atom.Atom][2]string{
	atom.B: {"font-weight", "bold"}, atom.Strong: {"font-weight", "bold"}, atom.I: {"font-style", "italic"},
	atom.Em: {"font-style", "italic"}, atom.U: {"underline", "1"}, atom.S: {"line-through", "1"}, atom.Strike: {"line-through", "1"},
	atom.Del: {"line-through", "1"}, atom.Ins: {"underline", "1"}, atom.Sup: {"vertical-align", "super"}, atom.Sub: {"vertical-align", "sub"},
}

// formaDe es el formato que da una cadena de elementos, escrito siempre igual: el orden en que se
// anidan y la etiqueta con la que se diga no cuentan. Un comentario no es formato.
func formaDe(cadena []*html.Node) string {
	f := map[string]string{}
	for _, n := range cadena {
		if n.DataAtom == atom.Mark && hasAttr(n, "data-comment-id") {
			continue
		}
		if p, ok := etiquetasDeFormato[n.DataAtom]; ok {
			f[p[0]] = p[1]
		} else if n.DataAtom != atom.Span && n.DataAtom != atom.Font {
			f["<"+n.Data] = "1"
		}
		for _, a := range n.Attr {
			switch {
			case a.Key == "style":
				maps.Copy(f, estiloNormal(a.Val))
			case !slices.Contains(sinPeso, a.Key):
				f["["+a.Key] = a.Val
			}
		}
	}
	return deMapa(f)
}

func deMapa(f map[string]string) string {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(f)) {
		b.WriteString(k + ":" + f[k] + ";")
	}
	return b.String()
}

// estiloNormal lee un `style` a sus propiedades, con los valores escritos siempre igual.
func estiloNormal(style string) map[string]string {
	out := map[string]string{}
	for d := range strings.SplitSeq(style, ";") {
		k, v, ok := strings.Cut(d, ":")
		k = strings.ToLower(strings.TrimSpace(k))
		if !ok || k == "" {
			continue
		}
		v = strings.ToLower(strings.Join(strings.Fields(strings.NewReplacer(`"`, "", "'", "", ", ", ",").Replace(v)), " "))
		if strings.HasPrefix(v, "#") || strings.HasPrefix(v, "rgb(") {
			v = cmp.Or(normalizeColor(v), v)
		}
		switch {
		case k == "text-decoration" || k == "text-decoration-line":
			for _, r := range []string{"underline", "line-through"} {
				if strings.Contains(v, r) {
					out[r] = "1"
				}
			}
		case k == "font-weight" && v == "700":
			out[k] = "bold"
		default:
			out[k] = v
		}
	}
	return out
}

// firma es un elemento escrito siempre igual, con lo de dentro.
func firma(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	b.WriteString(cascara(n) + "{")
	if hasAttr(n, "data-page-field") { // el número que enseñe es el de la página donde estaba
		return b.String() + "}"
	}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		b.WriteString(firma(h))
	}
	return b.String() + "}"
}

// cascara es un elemento sin lo de dentro: la etiqueta y sus atributos.
func cascara(n *html.Node) string { return "<" + n.Data + " " + formaDe([]*html.Node{n}) }
