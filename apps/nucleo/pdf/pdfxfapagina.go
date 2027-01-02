// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// El REPARTO en páginas de un formulario XFA dinámico, y el documento que lo
// enseña. Lo que fluye se corta en piezas que no se parten —un campo, una fila
// de tabla, una línea de un «lr-tb»— y se van poniendo en las áreas de contenido
// de cada página; al llenarse una se sigue en la siguiente. El borde de un
// subformulario que se parte se pinta en cada página alrededor de su trozo.
//
// LA VISTA. Las páginas maquetadas se entregan como un PDFDoc en memoria con
// páginas de PDF corrientes (fuentes estándar, imágenes, la Liberation para lo
// que WinAnsi no tiene), así que pintarlas en SVG o PNG, sacar su texto y hacer
// la miniatura van por el mismo camino que cualquier otra página. El documento
// del fichero no se toca: escribir, firmar y rellenar siguen trabajando con él, y
// guardar no cambia ni un byte por haberlo pintado.
package pdf

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// --- Flujo -------------------------------------------------------------------

// piezaXFA es lo que se reparte por las páginas: una fila que no se parte, un
// hueco (márgenes de un contenedor) o un salto.
type piezaXFA struct {
	x, w, h float64
	c       []byte
	marcos  []*marcoXFA
	salto   *saltoXFA
	// elastica es lo que falta para el minH de un subformulario partido: llena
	// lo que quede del área y no empuja nada a la página siguiente.
	elastica bool
}

// saltoXFA es un <breakBefore>/<breakAfter> (o un <break> de XFA 2).
type saltoXFA struct {
	pagina  bool   // si no, al área de contenido siguiente
	destino string // id o nombre del <pageArea>, o ""
	nueva   bool   // startNew: aunque ya se esté en esa página
}

// marcoXFA es el borde de un subformulario que se parte entre áreas.
type marcoXFA struct {
	x, w  float64
	borde bordeXFA
	prof  int
}

type flujoXFA struct {
	m      *maquetadorXFA
	piezas []piezaXFA
	// altoArea es el de la área de contenido más alta: lo que no cabe ni ahí
	// se parte aunque pida ir entero.
	altoArea float64
}

func (f *flujoXFA) pieza(x float64, c cajaXFA, marcos []*marcoXFA) {
	if c.h <= 0 && len(c.c) == 0 {
		return
	}
	f.piezas = append(f.piezas, piezaXFA{x: x, w: c.w, h: c.h, c: c.c, marcos: marcos})
}

func (f *flujoXFA) hueco(x, h float64, marcos []*marcoXFA, elastica bool) {
	if h > 0 {
		f.piezas = append(f.piezas, piezaXFA{x: x, h: h, marcos: marcos, elastica: elastica})
	}
}

func (f *flujoXFA) saltar(s *saltoXFA) {
	if s != nil {
		f.piezas = append(f.piezas, piezaXFA{salto: s})
	}
}

func objetivoXFA(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), " ")
	return strings.TrimPrefix(s, "#")
}

// saltoDe lee el salto de antes (o de después) de un subformulario.
func (m *maquetadorXFA) saltoDe(t *nodoXML, antes bool) *saltoXFA {
	propio, viejo, destino := "breakAfter", "after", "afterTarget"
	if antes {
		propio, viejo, destino = "breakBefore", "before", "beforeTarget"
	}
	if b := m.prop(t, propio); b != nil {
		s := &saltoXFA{destino: objetivoXFA(b.attr("target")), nueva: b.attr("startNew") == "1"}
		switch b.attr("targetType") {
		case "pageArea":
			s.pagina = true
			return s
		case "contentArea":
			return s
		}
		return nil
	}
	if b := m.prop(t, "break"); b != nil {
		s := &saltoXFA{destino: objetivoXFA(b.attr(destino)), nueva: b.attr("startNew") == "1"}
		switch b.attr(viejo) {
		case "pageArea", "pageEven", "pageOdd":
			s.pagina = true
			return s
		case "contentArea":
			return s
		}
	}
	return nil
}

// partibleXFA: un subformulario que fluye y no tiene alto fijo se puede repartir
// entre áreas. Si además pide «keep intact», va entero mientras quepa.
func (m *maquetadorXFA) partibleXFA(t *nodoXML) (partible, intacto bool) {
	if t.local() != "subform" || rotacionXFA(t) != 0 || invisibleXFA(t) {
		return false, false
	}
	switch disposicion(t) {
	case "tb", "table", "lr-tb", "rl-tb":
	default:
		return false, false
	}
	if _, fijo := t.medida("h"); fijo {
		return false, false
	}
	if k := m.prop(t, "keep"); k != nil {
		switch k.attr("intact") {
		case "contentArea", "pageArea":
			return true, true
		}
	}
	return true, false
}

// entero dice si un objeto va en una caja sin partir, y la hace. Lo que pide
// «keep intact» va entero salvo que no quepa ni en el área más alta: entero, se
// cortaría por abajo, así que se parte igual.
func (f *flujoXFA) entero(n *nodoFormaXFA, ancho float64, prof int) (cajaXFA, bool) {
	partible, intacto := f.m.partibleXFA(n.t)
	if partible && !intacto {
		return cajaXFA{}, false
	}
	c, _, _ := girarXFA(f.m.caja(n, ancho, 0, 0, prof+1), rotacionXFA(n.t), 0, 0)
	if partible && c.h > f.altoArea+0.01 {
		return cajaXFA{}, false
	}
	return c, true
}

// poner mete en el flujo un objeto que ocupa su propia fila: partido si se
// puede, entero si no.
func (f *flujoXFA) poner(n *nodoFormaXFA, x, ancho float64, marcos []*marcoXFA, prof int) {
	if c, ok := f.entero(n, ancho, prof); ok {
		f.pieza(x, c, marcos)
		return
	}
	f.fluir(n, x, ancho, marcos, prof+1)
}

// fluir corta en piezas un subformulario partible que empieza en `x` y tiene
// `ancho` para lo de dentro.
func (f *flujoXFA) fluir(n *nodoFormaXFA, x, ancho float64, marcos []*marcoXFA, prof int) {
	m := f.m
	if prof > maxFondoXFA || !m.gastar() {
		return
	}
	t := n.t
	d := dimDe(t, 0, 0)
	mg := margenDe(t)
	if d.hayW {
		ancho = d.w
	}
	var propio *marcoXFA
	if b, ok := m.bordeDe(m.prop(t, "border")); ok {
		propio = &marcoXFA{x: x, w: ancho, borde: b, prof: prof}
		marcos = append(slices.Clip(marcos), propio)
	}
	inicio := len(f.piezas)
	f.hueco(x, mg.arr, marcos, false)
	interior := max(0, ancho-mg.izq-mg.der)
	ix := x + mg.izq
	switch disposicion(t) {
	case "tb":
		for _, h := range n.hijos {
			f.saltar(m.saltoDe(h.t, true))
			f.poner(h, ix, interior, marcos, prof)
			f.saltar(m.saltoDe(h.t, false))
		}
	case "lr-tb", "rl-tb":
		f.enLinea(n, ix, interior, marcos, prof)
	default:
		for _, fila := range m.filas(n, interior, prof) {
			f.pieza(ix+fila.x, fila.c, marcos)
		}
	}
	var alto, derecha float64
	for _, p := range f.piezas[inicio:] {
		alto += p.h
		if p.salto == nil {
			derecha = max(derecha, p.x+p.w)
		}
	}
	f.hueco(x, d.minH-(alto+mg.abj), marcos, true)
	f.hueco(x, mg.abj, marcos, false)
	if propio != nil && !d.hayW {
		propio.w = min(ancho, max(derecha-x+mg.der, d.minW))
	}
}

// enLinea reparte un «lr-tb» (o «rl-tb»): lo que cabe a lo ancho va en la misma
// línea, y cada línea es una pieza. Un subformulario partible que ocupa todo el
// ancho se parte como en un «tb»: así vienen las secciones de muchos
// formularios, y entero no cabría en la página.
func (f *flujoXFA) enLinea(n *nodoFormaXFA, x, interior float64, marcos []*marcoXFA, prof int) {
	m := f.m
	r := renglonXFA{interior: interior, derecha: disposicion(n.t) == "rl-tb"}
	cerrar := func() {
		if fila, ok := r.cerrar(); ok {
			f.pieza(x, fila.c, marcos)
		}
	}
	for _, h := range n.hijos {
		if s := m.saltoDe(h.t, true); s != nil {
			cerrar()
			f.saltar(s)
		}
		if f.aLoAncho(h.t, interior) {
			cerrar()
			f.poner(h, x, interior, marcos, prof)
		} else {
			c, _, _ := girarXFA(m.caja(h, interior, 0, 0, prof+1), rotacionXFA(h.t), 0, 0)
			if fila, ok := r.poner(c); ok {
				f.pieza(x, fila.c, marcos)
			}
		}
		if s := m.saltoDe(h.t, false); s != nil {
			cerrar()
			f.saltar(s)
		}
	}
	cerrar()
}

// aLoAncho: un subformulario partible que declara todo el ancho de la línea.
func (f *flujoXFA) aLoAncho(t *nodoXML, interior float64) bool {
	partible, _ := f.m.partibleXFA(t)
	w, ok := t.medida("w")
	return partible && ok && w >= interior-1
}

// --- Páginas -----------------------------------------------------------------

// plantillaPaginaXFA es un <pageArea>: el tamaño del papel, sus áreas de
// contenido y lo que lleva fijo (cabeceras, pies).
type plantillaPaginaXFA struct {
	nodo        *nodoXML
	nombre, id  string
	ancho, alto float64
	areas       []rectXFA
	max, usos   int // max < 0: sin tope
	posicion    string
	fijo        []byte
	hecho       bool
}

func (p *plantillaPaginaXFA) es(destino string) bool {
	return destino != "" && (p.id == destino || p.nombre == destino)
}

func (m *maquetadorXFA) plantillas(ps *nodoXML, out []*plantillaPaginaXFA, prof int) []*plantillaPaginaXFA {
	if ps == nil || prof > 8 {
		return out
	}
	for _, h := range ps.elementos("") {
		if len(out) >= 64 {
			break
		}
		switch h = m.res(h); h.local() {
		case "pageArea":
			if !ocultoXFA(h) {
				out = append(out, m.plantilla(h))
			}
		case "pageSet":
			out = m.plantillas(h, out, prof+1)
		}
	}
	return out
}

func (m *maquetadorXFA) plantilla(pa *nodoXML) *plantillaPaginaXFA {
	p := &plantillaPaginaXFA{
		nodo: pa, nombre: pa.attr("name"), id: pa.attr("id"), ancho: 612, alto: 792, max: -1,
		posicion: pa.attr("pagePosition"),
	}
	if md := m.prop(pa, "medium"); md != nil {
		corto, ok1 := md.medida("short")
		largo, ok2 := md.medida("long")
		if ok1 && ok2 && corto >= 1 && largo >= 1 {
			p.ancho, p.alto = corto, largo
			if md.attr("orientation") == "landscape" {
				p.ancho, p.alto = largo, corto
			}
		}
	}
	for _, ca := range pa.elementos("contentArea") {
		ca = m.res(ca)
		r := rectXFA{ca.medidaO("x", 0), ca.medidaO("y", 0), ca.medidaO("w", 0), ca.medidaO("h", 0)}
		if r.w > 0 && r.h > 0 && len(p.areas) < 16 && !ocultoXFA(ca) {
			p.areas = append(p.areas, r)
		}
	}
	if oc := m.prop(pa, "occur"); oc != nil {
		if v, err := strconv.Atoi(strings.TrimSpace(oc.attr("max"))); err == nil && v >= 0 {
			p.max = v
		}
	}
	return p
}

// fijoDe es lo que una plantilla de página lleva en todas sus páginas.
func (m *maquetadorXFA) fijoDe(p *plantillaPaginaXFA, datos *nodoXML) []byte {
	if !p.hecho {
		p.hecho = true
		var l lapizXFA
		m.posicionar(&l, m.fusionarHijos(p.nodo, nuevoAmbito(datos), 1), p.ancho, 1)
		p.fijo = l.b.Bytes()
	}
	return p.fijo
}

// paginaXFA es una página mientras se llena.
type paginaXFA struct {
	plant   *plantillaPaginaXFA
	area    int
	y       float64
	ocupada bool // el área en curso tiene algo
	algo    bool // la página tiene algo
	puestas []piezaPuestaXFA
}

type piezaPuestaXFA struct {
	p       *piezaXFA
	x, y, h float64
}

func (pg *paginaXFA) areaActual() rectXFA {
	if len(pg.plant.areas) == 0 {
		return rectXFA{0, 0, pg.plant.ancho, pg.plant.alto}
	}
	return pg.plant.areas[min(pg.area, len(pg.plant.areas)-1)]
}

type paginadorXFA struct {
	plantillas []*plantillaPaginaXFA
	paginas    []*paginaXFA
	siguiente  int
	porLugar   bool // simplexPaginated/duplexPaginated: manda pagePosition
}

// elegir es la plantilla de la página siguiente: la pedida, o la que toque por
// orden (cada una hasta su <occur max>, y la última sin tope).
func (p *paginadorXFA) elegir(destino string) *plantillaPaginaXFA {
	for _, pl := range p.plantillas {
		if pl.es(destino) {
			return pl
		}
	}
	if p.porLugar {
		quiere := "rest"
		if len(p.paginas) == 0 {
			quiere = "first"
		}
		for _, pl := range p.plantillas {
			if pl.posicion == quiere || pl.posicion == "any" || (quiere == "first" && pl.posicion == "only") {
				return pl
			}
		}
	}
	for p.siguiente < len(p.plantillas) {
		pl := p.plantillas[p.siguiente]
		if pl.max < 0 || pl.usos < pl.max {
			return pl
		}
		p.siguiente++
	}
	return p.plantillas[len(p.plantillas)-1]
}

func (p *paginadorXFA) nueva(destino string) bool {
	if len(p.paginas) >= maxPaginasXFA {
		return false
	}
	pl := p.elegir(destino)
	pl.usos++
	p.paginas = append(p.paginas, &paginaXFA{plant: pl})
	return true
}

func (p *paginadorXFA) actual() *paginaXFA { return p.paginas[len(p.paginas)-1] }

// altoMaximo es el de la área de contenido más alta de todas las plantillas.
func (p *paginadorXFA) altoMaximo() float64 {
	var h float64
	for _, pl := range p.plantillas {
		if len(pl.areas) == 0 {
			h = max(h, pl.alto)
		}
		for _, a := range pl.areas {
			h = max(h, a.h)
		}
	}
	return h
}

func (p *paginadorXFA) avanzar() bool {
	pg := p.actual()
	if pg.area+1 < len(pg.plant.areas) {
		pg.area, pg.y, pg.ocupada = pg.area+1, 0, false
		return true
	}
	return p.nueva("")
}

func (p *paginadorXFA) saltar(s *saltoXFA) bool {
	pg := p.actual()
	if !s.pagina {
		if pg.ocupada || s.nueva {
			return p.avanzar()
		}
		return true
	}
	if pg.plant.es(s.destino) && !s.nueva {
		return true // ya está en esa página
	}
	if !pg.algo {
		if s.destino != "" {
			pl := p.elegir(s.destino)
			pg.plant.usos--
			pl.usos++
			pg.plant, pg.area, pg.y = pl, 0, 0
		}
		return true
	}
	return p.nueva(s.destino)
}

// colocar pone la pieza en el área en curso, o en la siguiente si no cabe. Una
// pieza más alta que un área vacía se pone igual: no cabe en ninguna. La
// elástica se queda en la que está, con lo que le quede.
func (p *paginadorXFA) colocar(pz *piezaXFA) bool {
	if pz.salto != nil {
		return p.saltar(pz.salto)
	}
	pg := p.actual()
	area := pg.areaActual()
	h := pz.h
	switch {
	case pz.elastica:
		h = min(h, max(0, area.h-pg.y))
	case pg.ocupada && pg.y+h > area.h+0.01:
		if !p.avanzar() {
			return false
		}
		pg = p.actual()
		area = pg.areaActual()
	}
	pg.puestas = append(pg.puestas, piezaPuestaXFA{p: pz, x: area.x + pz.x, y: area.y + pg.y, h: h})
	pg.y += h
	pg.ocupada, pg.algo = true, true
	return true
}

// marcos pinta, debajo de todo, el borde de cada subformulario partido
// alrededor de lo suyo que ha caído en esta página.
func marcosDePagina(l *lapizXFA, pg *paginaXFA) {
	type tramo struct{ x, y0, y1 float64 }
	tramos := map[*marcoXFA]*tramo{}
	var orden []*marcoXFA
	for _, pp := range pg.puestas {
		for _, mc := range pp.p.marcos {
			if t, ok := tramos[mc]; ok {
				t.y0, t.y1 = min(t.y0, pp.y), max(t.y1, pp.y+pp.h)
				continue
			}
			tramos[mc] = &tramo{x: pp.x - pp.p.x + mc.x, y0: pp.y, y1: pp.y + pp.h}
			orden = append(orden, mc)
		}
	}
	slices.SortStableFunc(orden, func(a, b *marcoXFA) int { return a.prof - b.prof })
	for _, mc := range orden {
		t := tramos[mc]
		mc.borde.dibujar(l, t.x, t.y0, mc.w, t.y1-t.y0)
	}
}

// --- La maqueta entera ---------------------------------------------------------

// paginaHechaXFA es una página ya maquetada: su tamaño y su flujo de contenido.
type paginaHechaXFA struct {
	ancho, alto float64
	contenido   []byte
}

// maquetaXFA es el resultado: las páginas y lo que necesitan para pintarse.
type maquetaXFA struct {
	paginas []paginaHechaXFA
	m       *maquetadorXFA
}

// recursosXFA es lo que la maquetación toma del documento y no de la
// plantilla: las imágenes guardadas aparte y los anchos de sus fuentes.
type recursosXFA struct {
	porHref func(string) []byte
	fuentes *fuentesDocXFA
}

// maquetarXFA genera las páginas de la plantilla con sus datos. Devuelve nil si
// no hay nada que maquetar.
func maquetarXFA(plantilla, datasets *nodoXML, rec recursosXFA) *maquetaXFA {
	if plantilla == nil {
		return nil
	}
	m := nuevoMaquetadorXFA()
	m.porHref = rec.porHref
	m.fuentesDoc = rec.fuentes
	indexarIDs(plantilla, m.ids, 0)
	raiz := m.res(plantilla.primero("subform"))
	if raiz == nil {
		return nil
	}
	if datasets != nil {
		m.raizDatos = datasets.primero("data")
	}
	m.vacio = m.raizDatos == nil || len(m.raizDatos.elementos("")) == 0
	var datos *nodoXML
	if m.raizDatos != nil {
		if datos = m.raizDatos.primero(raiz.attr("name")); datos == nil && raiz.attr("name") == "" {
			datos = m.raizDatos
		}
	}
	forma := &nodoFormaXFA{t: raiz, hijos: m.fusionarHijos(raiz, nuevoAmbito(datos), 0)}

	pag := &paginadorXFA{}
	if ps := m.prop(raiz, "pageSet"); ps != nil {
		pag.plantillas = m.plantillas(ps, nil, 0)
		r := ps.attr("relation")
		pag.porLugar = r == "simplexPaginated" || r == "duplexPaginated"
	}
	if len(pag.plantillas) == 0 {
		pag.plantillas = []*plantillaPaginaXFA{{ancho: 612, alto: 792, max: -1, areas: []rectXFA{{18, 18, 576, 756}}}}
	}
	pag.nueva("")
	f := &flujoXFA{m: m, altoArea: pag.altoMaximo()}
	f.poner(forma, 0, pag.actual().areaActual().w, nil, -1)
	for i := range f.piezas {
		if !pag.colocar(&f.piezas[i]) {
			break
		}
	}
	return m.componer(pag, datos)
}

// componer escribe el flujo de contenido de cada página: lo fijo de su
// plantilla, los bordes de lo partido y las piezas. Para si se pasa del tope.
func (m *maquetadorXFA) componer(pag *paginadorXFA, datos *nodoXML) *maquetaXFA {
	mq := &maquetaXFA{m: m}
	for _, pg := range pag.paginas {
		var l lapizXFA
		l.op("q")
		l.nums(1, 0, 0, -1, 0, pg.plant.alto)
		l.op("cm")
		if pg.plant.nodo != nil {
			l.incrustar(m.fijoDe(pg.plant, datos), 0, 0)
		}
		marcosDePagina(&l, pg)
		for _, pp := range pg.puestas {
			l.incrustar(pp.p.c, pp.x, pp.y)
		}
		l.op("Q")
		if m.bytes += l.b.Len(); m.bytes > maxBytesMaquetaXFA {
			break
		}
		mq.paginas = append(mq.paginas, paginaHechaXFA{ancho: pg.plant.ancho, alto: pg.plant.alto, contenido: l.b.Bytes()})
	}
	return mq
}

// --- La vista ----------------------------------------------------------------

// Vista es el documento tal como se ve. Es él mismo, salvo en un formulario XFA
// dinámico: ahí es un documento en memoria con las páginas que genera su
// plantilla con sus datos, en lugar de la hoja de «espere» que trae el fichero.
// Pintar, sacar el texto y contar las páginas que se enseñan van por aquí;
// escribir, firmar y rellenar, nunca: la vista no se guarda.
//
// Se calcula una vez por documento. Si la plantilla no da ninguna página, la
// vista es el propio documento, con su hoja de reserva.
func (d *PDFDoc) Vista() *PDFDoc {
	d.vistaUnaVez.Do(func() { d.vista = d.vistaXFA() })
	if d.vista != nil {
		return d.vista
	}
	return d
}

func (d *PDFDoc) vistaXFA() *PDFDoc {
	if d.FormularioXFA() != XFADinamico {
		return nil
	}
	p, ok := d.paquetesXFA()
	if !ok {
		return nil
	}
	mq := maquetarXFA(p.plantilla, p.datos, recursosXFA{porHref: d.imagenXFA, fuentes: d.fuentesXFA()})
	if mq == nil || len(mq.paginas) == 0 {
		return nil
	}
	return mq.documento(d)
}

// imagenXFA devuelve el fichero de la imagen que un <image> pide por `href` y
// no trae dentro: Designer guarda esas en el árbol de nombres /XFAImages del
// catálogo, con la ruta del fichero original como clave (`E:\fotos\a.jpg`), y
// de ahí las sacan PDFium y Acrobat. Nil si no está.
func (d *PDFDoc) imagenXFA(href string) []byte {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	nombres, _ := d.resolver(raiz["Names"]).(pdfDict)
	arbol, _ := d.resolver(nombres["XFAImages"]).(pdfDict)
	if arbol == nil || href == "" {
		return nil
	}
	hojas, _ := d.hojasDelArbolDeNombres(arbol, 0)
	for _, h := range hojas {
		if h.clave != href {
			continue
		}
		st, ok := d.resolver(h.valor).(*pdfStream)
		if !ok {
			return nil
		}
		datos, err := d.datosDeFlujo(st)
		if err != nil {
			return nil
		}
		return datos
	}
	return nil
}

// maxFuentesDocXFA acota las fuentes del /DR que se miran: Designer declara
// una por variante de cada familia que usa, y nunca llegan a decenas.
const maxFuentesDocXFA = 64

// fuentesXFA lee los anchos de las fuentes que el /DR del /AcroForm declara,
// que son las que Designer usó para maquetar. Solo las que se pueden leer sin
// adivinar: Type1 o TrueType completas (un subconjunto no trae los anchos de
// lo que no usa), con WinAnsi tal cual, y con un nombre de familia y variante
// reconocible. Nil si no hay ninguna.
func (d *PDFDoc) fuentesXFA() *fuentesDocXFA {
	forma := d.formulario()
	dr, _ := d.resolver(forma["DR"]).(pdfDict)
	fuentes, _ := d.resolver(dr["Font"]).(pdfDict)
	var out *fuentesDocXFA
	for i, k := range clavesOrdenadas(fuentes) {
		if i >= maxFuentesDocXFA {
			break
		}
		f, _ := d.resolver(fuentes[k]).(pdfDict)
		clave, anchos := d.anchosFuenteXFA(f)
		if anchos == nil {
			continue
		}
		if out == nil {
			out = &fuentesDocXFA{anchos: map[string]*[256]float64{}}
		}
		if _, ya := out.anchos[clave]; !ya {
			out.anchos[clave] = anchos
		}
	}
	return out
}

// anchosFuenteXFA son la clave (familia|variante) y los anchos de una fuente
// del /DR, o nil si no es de las que fuentesXFA acepta.
func (d *PDFDoc) anchosFuenteXFA(f pdfDict) (string, *[256]float64) {
	switch f["Subtype"] {
	case pdfName("Type1"), pdfName("TrueType"), pdfName("MMType1"):
	default:
		return "", nil
	}
	if !d.winAnsiTalCual(f["Encoding"]) {
		return "", nil
	}
	nombre, _ := d.resolver(f["BaseFont"]).(pdfName)
	familia, variante, ok := familiaDeBaseFont(string(nombre))
	if !ok {
		return "", nil
	}
	primero, ok := numeroPDF(d.resolver(f["FirstChar"]))
	anchos, _ := d.resolver(f["Widths"]).(pdfArray)
	if !ok || primero < 0 || primero != math.Trunc(primero) || len(anchos) == 0 {
		return "", nil
	}
	var t [256]float64
	hay := false
	for i, a := range anchos {
		c := int(primero) + i
		if c > 255 {
			break
		}
		if w, ok := numeroPDF(d.resolver(a)); ok && w > 0 && w <= 3000 {
			t[c] = w
			hay = true
		}
	}
	if !hay {
		return "", nil
	}
	return familia + "|" + strconv.Itoa(variante), &t
}

// winAnsiTalCual dice si una /Encoding es WinAnsi sin cambios: el nombre, o un
// diccionario con ella de base y sin /Differences.
func (d *PDFDoc) winAnsiTalCual(o pdfObj) bool {
	switch e := d.resolver(o).(type) {
	case pdfName:
		return e == "WinAnsiEncoding"
	case pdfDict:
		_, difiere := e["Differences"]
		return e["BaseEncoding"] == pdfName("WinAnsiEncoding") && !difiere
	}
	return false
}

// familiaDeBaseFont parte una /BaseFont («MyriadPro-BoldIt», «Arial,Bold»,
// «TimesNewRomanPS-BoldMT») en la clave de su familia y su variante (1 negrita,
// 2 cursiva). Solo acepta los estilos que no dejan duda: una «Semibold» o una
// «Cond» no son la familia que pide la plantilla y se dejan fuera.
func familiaDeBaseFont(nombre string) (string, int, bool) {
	if nombre == "" || strings.Contains(nombre, "+") {
		return "", 0, false
	}
	familia, estilo := nombre, ""
	if i := strings.IndexAny(nombre, "-,"); i >= 0 {
		familia, estilo = nombre[:i], nombre[i+1:]
	}
	familia = claveFamiliaXFA(familia)
	familia = strings.TrimSuffix(familia, "mt")
	familia = strings.TrimSuffix(familia, "ps")
	estilo = strings.TrimSuffix(claveFamiliaXFA(estilo), "mt")
	if familia == "" {
		return "", 0, false
	}
	switch estilo {
	case "", "regular", "roman", "book", "normal":
		return familia, 0, true
	case "bold":
		return familia, 1, true
	case "it", "italic", "oblique":
		return familia, 2, true
	case "boldit", "bolditalic", "boldoblique":
		return familia, 3, true
	}
	return "", 0, false
}

// escritorVistaXFA deja que pdffuente escriba la Liberation en la vista.
type escritorVistaXFA struct{ v *vistaEnCursoXFA }

func (w escritorVistaXFA) Objeto(cuerpo string) int { return w.v.nuevo(objetoDeTexto(cuerpo)).Num }

func (w escritorVistaXFA) Flujo(dict string, datos []byte) int {
	d, _ := objetoDeTexto("<<" + dict + ">>").(pdfDict)
	if d == nil {
		d = pdfDict{}
	}
	return w.v.nuevo(&pdfStream{Dict: d, Raw: datos, sinCifrar: true}).Num
}

type vistaEnCursoXFA struct{ objs map[int]pdfObj }

func (v *vistaEnCursoXFA) nuevo(o pdfObj) pdfRef {
	n := len(v.objs) + 1
	v.objs[n] = o
	return pdfRef{Num: n}
}

// documento arma el PDFDoc de la vista. Las fuentes y las imágenes van como
// objetos indirectos —aunque solo existan en memoria— para que el intérprete
// las construya una vez y no en cada `Tf`.
func (mq *maquetaXFA) documento(origen *PDFDoc) *PDFDoc {
	v := &vistaEnCursoXFA{objs: map[int]pdfObj{}}
	fuentes := pdfDict{}
	nombres := make([]string, 0, len(mq.m.letras))
	for n := range mq.m.letras {
		nombres = append(nombres, n)
	}
	slices.Sort(nombres)
	for _, n := range nombres {
		le := letraXFA{fam: n[1], negrita: (n[2]-'0')&1 != 0, cursiva: (n[2]-'0')&2 != 0}
		fuentes[pdfName(n)] = v.nuevo(pdfDict{
			"Type": pdfName("Font"), "Subtype": pdfName("Type1"),
			"BaseFont": pdfName(le.nombreBase()), "Encoding": pdfName("WinAnsiEncoding"),
		})
	}
	for i, sub := range mq.m.subs {
		if sub == nil || sub.Vacio() {
			continue
		}
		if num, err := sub.Escribir(escritorVistaXFA{v}); err == nil {
			fuentes[pdfName("XL"+strconv.Itoa(i))] = pdfRef{Num: num}
		}
	}
	for i, vis := range mq.m.visor {
		if vis == nil || len(vis.anchos) == 0 {
			continue
		}
		fuentes[pdfName("XV"+strconv.Itoa(i))] = v.nuevo(vis.fuente())
	}
	imagenes := pdfDict{}
	for i, img := range mq.m.imagenes {
		if mascara, ok := img.Dict["SMask"].(*pdfStream); ok {
			img.Dict["SMask"] = v.nuevo(mascara)
		}
		imagenes[pdfName("XI"+strconv.Itoa(i))] = v.nuevo(img)
	}
	sombras := pdfDict{}
	for i, sh := range mq.m.sombras {
		sombras[pdfName("XS"+strconv.Itoa(i))] = v.nuevo(sh)
	}
	recursos := pdfDict{"Font": fuentes, "XObject": imagenes, "Shading": sombras}

	vista := &PDFDoc{
		buf: origen.buf, objs: v.objs, xref: map[int]xrefEntrada{},
		trailer: pdfDict{"Root": pdfDict{"Type": pdfName("Catalog")}},
	}
	for _, pg := range mq.paginas {
		caja := [4]float64{0, 0, pg.ancho, pg.alto}
		vista.paginas = append(vista.paginas, PDFPagina{
			Ancho: pg.ancho, Alto: pg.alto, Caja: caja, media: caja,
			dict: pdfDict{
				"Type": pdfName("Page"), "MediaBox": pdfArray{0.0, 0.0, pg.ancho, pg.alto}, "Resources": recursos,
				"Contents": &pdfStream{Dict: pdfDict{}, Raw: pg.contenido, sinCifrar: true},
			},
		})
	}
	// Los identificadores del SVG llevan la huella del fichero: la de la vista es
	// otra, para que sus recursos no se confundan con los de la hoja de reserva.
	_ = origen.prefijoRecursosSVG(0)
	vista.huellaSVGOnce.Do(func() { vista.huellaSVG = origen.huellaSVG + "x" })
	return vista
}

// vistaPDF guarda la vista de un documento: se calcula una sola vez.
type vistaPDF struct {
	vista       *PDFDoc
	vistaUnaVez sync.Once
}
