// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las PÁGINAS de un formulario XFA dinámico (LiveCycle). `pdfxfa.go` lee sus
// campos y sus datos; aquí se maquetan como lo hace un lector que sabe XFA
// —Acrobat, Foxit, pdf.js— para que el visor no enseñe la hoja de «espere, su
// lector no admite este formulario» que el fichero lleva de reserva.
//
// CÓMO. Dos pasadas, las de la especificación (XFA 3.3, §4 y §8):
//
//  1. Fusión: la plantilla con los datos. Un subformulario repetible sale tantas
//     veces como registros suyos haya (dentro de lo que diga su <occur>), y cada
//     campo toma el valor de su dato o, si no lo hay, el de la plantilla.
//  2. Maquetación: cada objeto se convierte en una caja —tamaño y contenido—.
//     Los subformularios «position» ponen a sus hijos donde dicen, y los «tb»,
//     «lr-tb» y «table» los apilan o los alinean en filas. Lo que fluye se reparte
//     por las áreas de contenido de las páginas (<pageArea>, <contentArea>), y
//     cuando una se llena se sigue en la siguiente, o en una página nueva.
//
// QUÉ SE PINTA: texto llano y enriquecido (XHTML con negrita, cursiva, cuerpo,
// color y alineación), rectángulos, líneas, arcos e imágenes; campos con su
// rótulo, su borde y su valor (texto, peine, casillas y botones de opción con su
// marca, listas con el texto que se ve); bordes con sus lados, esquinas y fondo;
// márgenes, alineación, giros de 90° y la letra (Helvetica, Times o Courier
// según a cuál se parezca, y Liberation Sans para lo que WinAnsi no tiene).
//
// QUÉ NO: los guiones —lo que un JavaScript o un FormCalc esconde o calcula al
// abrir se ve como lo deja la plantilla—, las cláusulas <picture> (un importe sale
// como está en los datos), los encabezados que se repiten al partir una tabla,
// viudas y huérfanas, las páginas pares e impares, y las barras de un código de
// barras o el trazo de una firma (sale su recuadro). Lo que es solo de pantalla
// (relevant="-print") no sale, como al imprimir. Lo que no se entiende se omite
// sin romper el resto, y todo lo que pone el fichero está acotado: páginas,
// fondo, repeticiones, pasos de maquetación, bytes de contenido y píxeles.
package pdf

import (
	"encoding/xml"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

const (
	maxPaginasXFA      = 300
	maxInstanciasXFA   = 1000      // de un subformulario repetido
	maxPasosXFA        = 200_000   // objetos fusionados y cajas maquetadas, en total
	maxBytesMaquetaXFA = 48 << 20  // contenido de todas las páginas
	maxPixelesXFA      = 24 << 20  // de todas las imágenes
	maxProtoXFA        = 8         // cadena de prototipos (use="#id")
	maxColumnasXFA     = 200       // de una tabla
	maxAltoFlujoXFA    = 1_000_000 // alto de lo que fluye, en puntos
)

// maquetadorXFA lleva el estado de una maquetación: los prototipos, los datos,
// lo gastado y lo que las páginas van a necesitar (letras e imágenes).
type maquetadorXFA struct {
	ids       map[string]*nodoXML
	resueltos map[*nodoXML]*nodoXML
	raizDatos *nodoXML
	globales  map[string]*nodoXML
	vacio     bool // sin datos: los subformularios salen las veces de `initial`
	pasos     int
	bytes     int
	pixeles   int
	letras    map[string]bool
	subs      [4]*pdffuente.Subconjunto
	visor     [4]*letraDelVisor
	imagenes  []*pdfStream
	sombras   []pdfDict
	sombraDe  map[string]string
	porHref   func(string) []byte // las imágenes que el documento guarda fuera de la plantilla
	// fuentesDoc son los anchos de las fuentes que declara el documento.
	fuentesDoc *fuentesDocXFA
}

func nuevoMaquetadorXFA() *maquetadorXFA {
	return &maquetadorXFA{ids: map[string]*nodoXML{}, resueltos: map[*nodoXML]*nodoXML{}, letras: map[string]bool{}}
}

func (m *maquetadorXFA) gastar() bool {
	m.pasos++
	return m.pasos <= maxPasosXFA
}

func (m *maquetadorXFA) usarLetra(nombre string) { m.letras[nombre] = true }

func (m *maquetadorXFA) subconjunto(v int) *pdffuente.Subconjunto {
	v &= 3
	if m.subs[v] == nil {
		m.subs[v] = pdffuente.Pila(v&1 != 0, v&2 != 0)[1].NuevoSubconjunto()
	}
	return m.subs[v]
}

func (m *maquetadorXFA) letraVisor(v int) *letraDelVisor {
	v &= 3
	if m.visor[v] == nil {
		m.visor[v] = nuevaLetraDelVisor(pdffuente.Pila(v&1 != 0, v&2 != 0)[1], &fuentePDF{negrita: v&1 != 0, italica: v&2 != 0})
	}
	return m.visor[v]
}

// --- Prototipos --------------------------------------------------------------

// res resuelve `use="#id"`: lo que el nodo no dice lo toma de su prototipo.
func (m *maquetadorXFA) res(n *nodoXML) *nodoXML { return m.resolver(n, 0) }

func (m *maquetadorXFA) resolver(n *nodoXML, prof int) *nodoXML {
	if n == nil || len(m.ids) == 0 {
		return n
	}
	uso := n.attr("use")
	if uso == "" {
		uso = n.attr("usehref")
	}
	if !strings.HasPrefix(uso, "#") {
		return n
	}
	if r, ok := m.resueltos[n]; ok {
		return r
	}
	m.resueltos[n] = n // marca de ciclo
	proto, ok := m.ids[strings.TrimPrefix(uso, "#")]
	if !ok || prof >= maxProtoXFA || proto == n {
		return n
	}
	r := conPrototipo(n, m.resolver(proto, prof+1))
	m.resueltos[n] = r
	return r
}

// conPrototipo es `n` con los atributos y las propiedades que solo trae `proto`.
func conPrototipo(n, proto *nodoXML) *nodoXML {
	r := &nodoXML{nombre: n.nombre, attrs: append([]xml.Attr(nil), n.attrs...), hijos: append([]*nodoXML(nil), n.hijos...)}
	for _, a := range proto.attrs {
		switch a.Name.Local {
		case "id", "use", "usehref", "name":
			continue
		}
		if a.Name.Space == "" && r.attr(a.Name.Local) == "" {
			r.attrs = append(r.attrs, a)
		}
	}
	tiene := map[string]bool{}
	for _, h := range n.elementos("") {
		tiene[h.local()] = true
	}
	for _, h := range proto.elementos("") {
		if !tiene[h.local()] {
			r.hijos = append(r.hijos, h)
		}
	}
	return r
}

// prop es la propiedad `local` de `n`, ya con su prototipo.
func (m *maquetadorXFA) prop(n *nodoXML, local string) *nodoXML {
	if n == nil {
		return nil
	}
	return m.res(n.primero(local))
}

func indexarIDs(n *nodoXML, ids map[string]*nodoXML, prof int) {
	if prof > maxFondoXFA {
		return
	}
	for _, h := range n.elementos("") {
		if id := h.attr("id"); id != "" {
			if _, ya := ids[id]; !ya {
				ids[id] = h
			}
		}
		indexarIDs(h, ids, prof+1)
	}
}

// --- Presencia ---------------------------------------------------------------

// ocultoXFA: ni ocupa sitio ni se pinta. Lo que no se imprime («relevant
// -print») tampoco: estas páginas son las del impreso.
func ocultoXFA(t *nodoXML) bool {
	switch t.attr("presence") {
	case "hidden", "inactive":
		return true
	}
	return strings.Contains(t.attr("relevant"), "-print")
}

// invisibleXFA: ocupa su sitio, pero no se pinta.
func invisibleXFA(t *nodoXML) bool { return t.attr("presence") == "invisible" }

// --- Fusión: la plantilla con los datos ----------------------------------------

// nodoFormaXFA es un objeto de la plantilla ya fusionado con sus datos.
type nodoFormaXFA struct {
	t     *nodoXML
	hijos []*nodoFormaXFA
	// valor es lo que guarda un campo o un grupo; rico, su XHTML si lo tiene.
	valor   string
	rico    *nodoXML
	hayDato bool
	// grupo es el <exclGroup> de un botón de opción, e indice su posición en él.
	grupo  *nodoFormaXFA
	indice int
}

// ambitoXFA es el grupo de datos donde se buscan los de un contenedor, y cuántos
// de cada nombre se han enlazado ya: el segundo campo «importe» toma el segundo
// dato «importe».
type ambitoXFA struct {
	datos  *nodoXML
	indice map[string][]*nodoXML
	usados map[string]int
}

func nuevoAmbito(d *nodoXML) *ambitoXFA { return &ambitoXFA{datos: d, usados: map[string]int{}} }

// libres son los datos llamados `nombre` que aún no se han enlazado.
func (a *ambitoXFA) libres(nombre string) []*nodoXML {
	if a.datos == nil || nombre == "" {
		return nil
	}
	if a.indice == nil {
		a.indice = map[string][]*nodoXML{}
		for _, h := range a.datos.hijos {
			if h.nombre != "" {
				a.indice[h.local()] = append(a.indice[h.local()], h)
			}
		}
	}
	todos := a.indice[nombre]
	if a.usados[nombre] >= len(todos) {
		return nil
	}
	return todos[a.usados[nombre]:]
}

// global es el primer dato llamado `nombre` en cualquier sitio (match="global").
func (m *maquetadorXFA) global(nombre string) *nodoXML {
	if m.raizDatos == nil || nombre == "" {
		return nil
	}
	if m.globales == nil {
		m.globales = map[string]*nodoXML{}
		cola := []*nodoXML{m.raizDatos}
		for len(cola) > 0 && len(m.globales) < maxNodosXFA {
			n := cola[0]
			cola = cola[1:]
			for _, h := range n.elementos("") {
				if _, ya := m.globales[h.local()]; !ya {
					m.globales[h.local()] = h
				}
				cola = append(cola, h)
			}
		}
	}
	return m.globales[nombre]
}

// porReferencia sigue un <bind match="dataRef">: «$.a.b», «$record.a.b» o
// «$data.raiz.a»; con «[*]» al final, todos los hermanos de ese nombre.
func (m *maquetadorXFA) porReferencia(ref string, amb *ambitoXFA) ([]*nodoXML, bool) {
	var base *nodoXML
	switch {
	case strings.HasPrefix(ref, "$record."):
		base, ref = amb.datos, ref[len("$record."):]
	case strings.HasPrefix(ref, "$data."):
		base, ref = m.raizDatos, ref[len("$data."):]
	case strings.HasPrefix(ref, "$."):
		base, ref = amb.datos, ref[2:]
	default:
		return nil, false
	}
	if ref == "" || strings.ContainsAny(ref, "()@#") {
		return nil, false
	}
	if base == nil {
		return nil, true
	}
	partes := strings.Split(ref, ".")
	ultimo := partes[len(partes)-1]
	if nombre, todos := strings.CutSuffix(ultimo, "[*]"); todos {
		padre := datoXFA(base, partes[:len(partes)-1], false)
		if padre == nil {
			return nil, true
		}
		return padre.elementos(nombre), true
	}
	if n := datoXFA(base, partes, false); n != nil {
		return []*nodoXML{n}, true
	}
	return nil, true
}

// ocurrenciaXFA es un <occur> ya acotado.
type ocurrenciaXFA struct{ min, max, inicial int }

func (m *maquetadorXFA) ocurrencia(t *nodoXML) ocurrenciaXFA {
	o := ocurrenciaXFA{min: 1, max: 1, inicial: -1}
	if oc := m.prop(t, "occur"); oc != nil {
		if v, err := strconv.Atoi(strings.TrimSpace(oc.attr("min"))); err == nil {
			o.min = v
		}
		if v, err := strconv.Atoi(strings.TrimSpace(oc.attr("max"))); err == nil {
			o.max = v
		}
		if v, err := strconv.Atoi(strings.TrimSpace(oc.attr("initial"))); err == nil {
			o.inicial = v
		}
	}
	o.min = min(max(o.min, 0), maxInstanciasXFA)
	switch {
	case o.max < 0 || o.max > maxInstanciasXFA: // -1 es «sin tope»
		o.max = maxInstanciasXFA
	case o.max < o.min:
		o.max = o.min
	}
	if o.inicial < 0 {
		o.inicial = o.min
	}
	o.inicial = o.acotar(o.inicial)
	return o
}

func (o ocurrenciaXFA) acotar(n int) int { return min(max(n, o.min), o.max) }

func (m *maquetadorXFA) fusionarHijos(t *nodoXML, amb *ambitoXFA, prof int) []*nodoFormaXFA {
	var out []*nodoFormaXFA
	for _, h := range t.elementos("") {
		if !m.gastar() {
			break
		}
		out = append(out, m.fusionar(m.res(h), amb, prof+1)...)
	}
	return out
}

// fusionar convierte un objeto de la plantilla en sus instancias: ninguna si no
// se ve, varias si es un subformulario que se repite.
func (m *maquetadorXFA) fusionar(t *nodoXML, amb *ambitoXFA, prof int) []*nodoFormaXFA {
	if prof > maxFondoXFA {
		return nil
	}
	switch t.local() {
	case "subform":
		return m.fusionarSubformulario(t, amb, prof)
	case "subformSet":
		if ocultoXFA(t) {
			return nil
		}
		return m.fusionarHijos(t, amb, prof)
	case "area":
		if ocultoXFA(t) {
			return nil
		}
		return []*nodoFormaXFA{{t: t, hijos: m.fusionarHijos(t, amb, prof)}}
	case "exclGroup":
		if g := m.fusionarGrupo(t, amb); g != nil {
			return []*nodoFormaXFA{g}
		}
	case "field":
		// El dato se enlaza aunque el campo esté oculto: si no, se lo llevaría
		// el siguiente campo del mismo nombre.
		n := m.fusionarCampo(t, amb)
		if !ocultoXFA(t) {
			return []*nodoFormaXFA{n}
		}
	case "draw":
		if !ocultoXFA(t) {
			return []*nodoFormaXFA{{t: t}}
		}
	}
	return nil
}

func (m *maquetadorXFA) fusionarSubformulario(t *nodoXML, amb *ambitoXFA, prof int) []*nodoFormaXFA {
	oc := m.ocurrencia(t)
	nombre := t.attr("name")
	_, guarda := enlaceXFA(t)
	enlaza := nombre != "" && guarda
	n := oc.inicial
	var registros []*nodoXML
	if enlaza {
		porRef := false
		if b := t.primero("bind"); b != nil && b.attr("match") == "dataRef" {
			registros, porRef = m.porReferencia(b.attr("ref"), amb)
		}
		if !porRef {
			registros = amb.libres(nombre)
		}
		if !m.vacio {
			n = oc.acotar(len(registros))
		}
		if !porRef {
			amb.usados[nombre] += min(n, len(registros))
		}
	}
	if ocultoXFA(t) {
		return nil
	}
	out := make([]*nodoFormaXFA, 0, n)
	for i := 0; i < n && m.gastar(); i++ {
		dentro := amb
		if enlaza {
			var d *nodoXML
			if i < len(registros) {
				d = registros[i]
			}
			dentro = nuevoAmbito(d)
		}
		out = append(out, &nodoFormaXFA{t: t, hijos: m.fusionarHijos(t, dentro, prof)})
	}
	return out
}

// datoDeCampo es el dato de un campo (o de un grupo de opciones), o nil.
func (m *maquetadorXFA) datoDeCampo(t *nodoXML, amb *ambitoXFA) *nodoXML {
	if _, guarda := enlaceXFA(t); !guarda {
		return nil
	}
	nombre := t.attr("name")
	if b := t.primero("bind"); b != nil {
		switch b.attr("match") {
		case "global":
			return m.global(nombre)
		case "dataRef":
			if regs, ok := m.porReferencia(b.attr("ref"), amb); ok {
				if len(regs) > 0 {
					return regs[0]
				}
				return nil
			}
		}
	}
	libres := amb.libres(nombre)
	if len(libres) == 0 {
		return nil
	}
	amb.usados[nombre]++
	return libres[0]
}

func (m *maquetadorXFA) fusionarCampo(t *nodoXML, amb *ambitoXFA) *nodoFormaXFA {
	n := &nodoFormaXFA{t: t}
	if d := m.datoDeCampo(t, amb); d != nil {
		n.valor, n.hayDato = d.contenido(), true
		if len(d.elementos("")) > 0 {
			n.rico = d
		}
		return n
	}
	n.valor, n.rico = m.valorDePlantilla(t)
	return n
}

// valorDePlantilla es el valor por defecto de un campo: su <value>.
func (m *maquetadorXFA) valorDePlantilla(t *nodoXML) (string, *nodoXML) {
	v := m.prop(t, "value")
	if v == nil {
		return "", nil
	}
	for _, h := range v.elementos("") {
		switch h.local() {
		case "exData":
			texto := h.contenido()
			return texto, h
		case "text", "integer", "decimal", "float", "date", "time", "dateTime", "boolean":
			return h.contenido(), nil
		}
	}
	return "", nil
}

// fusionarGrupo es un <exclGroup>: un dato para todos sus botones, y cada botón
// marcado si lo que guarda es ese dato.
func (m *maquetadorXFA) fusionarGrupo(t *nodoXML, amb *ambitoXFA) *nodoFormaXFA {
	g := m.fusionarCampo(t, amb)
	if ocultoXFA(t) {
		return nil
	}
	i := 0
	for _, h := range t.elementos("field") {
		if !m.gastar() {
			break
		}
		h = m.res(h)
		f := &nodoFormaXFA{t: h, grupo: g, indice: i}
		f.valor, f.rico = m.valorDePlantilla(h)
		i++
		if !g.hayDato && f.valor != "" && f.valor == valorDeRadioXFA(h, f.indice) {
			g.valor = f.valor // sin dato, manda el botón que la plantilla trae marcado
		}
		if !ocultoXFA(h) {
			g.hijos = append(g.hijos, f)
		}
	}
	return g
}

// --- Cajas -------------------------------------------------------------------

// cajaXFA es un objeto maquetado: su tamaño y su contenido, en coordenadas de
// XFA con el origen en su esquina de arriba a la izquierda.
type cajaXFA struct {
	w, h float64
	c    []byte
}

// dimXFA son las medidas que declara un objeto: fijas (w, h) o crecientes
// entre un mínimo y un máximo.
type dimXFA struct {
	w, h                   float64
	hayW, hayH             bool
	minW, maxW, minH, maxH float64
}

// dimDe lee las medidas de `t`; fw y fh, si son positivas, mandan sobre ellas.
func dimDe(t *nodoXML, fw, fh float64) dimXFA {
	d := dimXFA{maxW: math.Inf(1), maxH: math.Inf(1)}
	d.w, d.hayW = t.medida("w")
	d.h, d.hayH = t.medida("h")
	d.w, d.h = math.Max(0, d.w), math.Max(0, d.h)
	d.minW = math.Max(0, t.medidaO("minW", 0))
	d.minH = math.Max(0, t.medidaO("minH", 0))
	if v, ok := t.medida("maxW"); ok && v > 0 {
		d.maxW = math.Max(v, d.minW)
	}
	if v, ok := t.medida("maxH"); ok && v > 0 {
		d.maxH = math.Max(v, d.minH)
	}
	if fw > 0 {
		d.w, d.hayW = fw, true
	}
	if fh > 0 {
		d.h, d.hayH = fh, true
	}
	return d
}

func (d dimXFA) ancho(natural float64) float64 {
	if d.hayW {
		return d.w
	}
	return math.Min(math.Max(natural, d.minW), d.maxW)
}

func (d dimXFA) alto(natural float64) float64 {
	if d.hayH {
		return d.h
	}
	return math.Min(math.Max(natural, d.minH), d.maxH)
}

func disposicion(t *nodoXML) string {
	if t.local() == "area" {
		return "position"
	}
	switch l := t.attr("layout"); l {
	case "tb", "lr-tb", "rl-tb", "table", "row", "rl-row":
		return l
	}
	return "position"
}

func rotacionXFA(t *nodoXML) int {
	r, err := strconv.Atoi(strings.TrimSpace(t.attr("rotate")))
	if err != nil {
		return 0
	}
	r = ((r % 360) + 360) % 360
	if r%90 != 0 {
		return 0
	}
	return r
}

// girarXFA gira la caja en sentido contrario a las agujas del reloj alrededor de
// su esquina (x, y), y devuelve la caja girada con su nueva esquina.
func girarXFA(c cajaXFA, grados int, x, y float64) (cajaXFA, float64, float64) {
	var l lapizXFA
	var g cajaXFA
	switch grados {
	case 90:
		g = cajaXFA{w: c.h, h: c.w}
		l.nums(0, -1, 1, 0, 0, c.w)
		y -= c.w
	case 180:
		g = cajaXFA{w: c.w, h: c.h}
		l.nums(-1, 0, 0, -1, c.w, c.h)
		x, y = x-c.w, y-c.h
	case 270:
		g = cajaXFA{w: c.h, h: c.w}
		l.nums(0, 1, -1, 0, c.h, 0)
		x -= c.h
	default:
		return c, x, y
	}
	if len(c.c) == 0 {
		return g, x, y
	}
	matriz := l.b.String()
	l.b.Reset()
	l.op("q")
	l.op(matriz + "cm")
	l.b.Write(c.c)
	l.op("Q")
	g.c = l.b.Bytes()
	return g, x, y
}

// anclarXFA pasa del punto de anclaje (anchorType) a la esquina de arriba a la izquierda.
func anclarXFA(ancla string, x, y, w, h float64) (float64, float64) {
	switch {
	case strings.HasSuffix(ancla, "Center"):
		x -= w / 2
	case strings.HasSuffix(ancla, "Right"):
		x -= w
	}
	switch {
	case strings.HasPrefix(ancla, "middle"):
		y -= h / 2
	case strings.HasPrefix(ancla, "bottom"):
		y -= h
	}
	return x, y
}

// caja maquetará el objeto. `anchoDisp` es lo que hay a lo ancho para lo que
// crece o fluye; fw y fh, si son positivas, imponen el tamaño (celdas de tabla).
func (m *maquetadorXFA) caja(n *nodoFormaXFA, anchoDisp, fw, fh float64, prof int) cajaXFA {
	if prof > maxFondoXFA || !m.gastar() {
		return cajaXFA{}
	}
	var c cajaXFA
	switch n.t.local() {
	case "field":
		c = m.cajaCampo(n, fw, fh)
	case "draw":
		c = m.cajaDibujo(n, fw, fh)
	default:
		c = m.cajaContenedor(n, anchoDisp, fw, fh, nil, prof)
	}
	if invisibleXFA(n.t) {
		c.c = nil
	}
	return c
}

// cajaContenedor es un subformulario, un área o un grupo de opciones entero, sin
// partir: su borde y lo de dentro, colocado según su `layout`.
func (m *maquetadorXFA) cajaContenedor(n *nodoFormaXFA, anchoDisp, fw, fh float64, columnas []float64, prof int) cajaXFA {
	t := n.t
	d := dimDe(t, fw, fh)
	mg := margenDe(t)
	interior := anchoDisp
	if d.hayW {
		interior = d.w
	}
	interior = math.Max(0, interior-mg.izq-mg.der)
	var dentro lapizXFA
	var nw, nh float64
	switch disposicion(t) {
	case "position":
		nw, nh = m.posicionar(&dentro, n.hijos, interior, prof)
	case "row", "rl-row":
		nw, nh = m.fila(&dentro, n, columnas, prof)
	default:
		for _, f := range m.filas(n, interior, prof) {
			dentro.incrustar(f.c.c, f.x, nh)
			nw = math.Max(nw, f.x+f.c.w)
			nh = math.Min(nh+f.c.h, maxAltoFlujoXFA)
		}
	}
	w := d.ancho(nw + mg.izq + mg.der)
	h := d.alto(nh + mg.arr + mg.abj)
	var l lapizXFA
	if b, ok := m.bordeDe(m.prop(t, "border")); ok {
		b.dibujar(&l, 0, 0, w, h)
	}
	l.incrustar(dentro.b.Bytes(), mg.izq, mg.arr)
	return cajaXFA{w: w, h: h, c: l.b.Bytes()}
}

// posicionar pone cada hijo en su (x, y). Devuelve hasta dónde llegan.
func (m *maquetadorXFA) posicionar(l *lapizXFA, hijos []*nodoFormaXFA, interior float64, prof int) (float64, float64) {
	var nw, nh float64
	for _, h := range hijos {
		c := m.caja(h, interior, 0, 0, prof+1)
		c, x, y := girarXFA(c, rotacionXFA(h.t), h.t.medidaO("x", 0), h.t.medidaO("y", 0))
		x, y = anclarXFA(h.t.attr("anchorType"), x, y, c.w, c.h)
		l.incrustar(c.c, x, y)
		nw, nh = math.Max(nw, x+c.w), math.Max(nh, y+c.h)
	}
	return nw, nh
}

// filaXFA es una fila de lo que fluye: una caja que no se parte, con su sangría.
type filaXFA struct {
	x float64
	c cajaXFA
}

// filas son las filas de un contenedor que fluye: un hijo por fila en «tb»,
// los que quepan a lo ancho en «lr-tb», y las filas de la tabla en «table».
func (m *maquetadorXFA) filas(n *nodoFormaXFA, interior float64, prof int) []filaXFA {
	switch disposicion(n.t) {
	case "lr-tb", "rl-tb":
		return m.filasEnLinea(n, interior, disposicion(n.t) == "rl-tb", prof)
	case "table":
		return m.filasDeTabla(n, interior, prof)
	}
	out := make([]filaXFA, 0, len(n.hijos))
	for _, h := range n.hijos {
		c, _, _ := girarXFA(m.caja(h, interior, 0, 0, prof+1), rotacionXFA(h.t), 0, 0)
		out = append(out, filaXFA{c: c})
	}
	return out
}

func (m *maquetadorXFA) filasEnLinea(n *nodoFormaXFA, interior float64, derecha bool, prof int) []filaXFA {
	r := renglonXFA{interior: interior, derecha: derecha}
	var out []filaXFA
	for _, h := range n.hijos {
		c, _, _ := girarXFA(m.caja(h, interior, 0, 0, prof+1), rotacionXFA(h.t), 0, 0)
		if f, ok := r.poner(c); ok {
			out = append(out, f)
		}
	}
	if f, ok := r.cerrar(); ok {
		out = append(out, f)
	}
	return out
}

// renglonXFA es la línea en curso de un «lr-tb»: cajas de izquierda a derecha
// (de derecha a izquierda en «rl-tb») hasta que la siguiente no cabe.
type renglonXFA struct {
	interior float64
	derecha  bool
	cajas    []filaXFA
	x, alto  float64
}

// poner añade la caja a la línea. Si no cabía, antes cierra la anterior y la
// devuelve.
func (r *renglonXFA) poner(c cajaXFA) (cerrada filaXFA, hay bool) {
	if len(r.cajas) > 0 && r.interior > 0 && r.x+c.w > r.interior+0.01 {
		cerrada, hay = r.cerrar()
	}
	r.cajas = append(r.cajas, filaXFA{x: r.x, c: c})
	r.x += c.w
	r.alto = math.Max(r.alto, c.h)
	return cerrada, hay
}

func (r *renglonXFA) cerrar() (filaXFA, bool) {
	if len(r.cajas) == 0 {
		return filaXFA{}, false
	}
	ancho := r.x
	if r.derecha && r.interior > ancho {
		ancho = r.interior
	}
	var l lapizXFA
	for _, f := range r.cajas {
		fx := f.x
		if r.derecha {
			fx = ancho - f.x - f.c.w
		}
		l.incrustar(f.c.c, fx, 0)
	}
	fila := filaXFA{c: cajaXFA{w: ancho, h: r.alto, c: l.b.Bytes()}}
	r.cajas, r.x, r.alto = nil, 0, 0
	return fila, true
}

func esFilaXFA(n *nodoFormaXFA) bool {
	return n.t.local() == "subform" && strings.HasSuffix(disposicion(n.t), "row")
}

func colSpanXFA(t *nodoXML) int {
	v, err := strconv.Atoi(strings.TrimSpace(t.attr("colSpan")))
	if err != nil || v == 0 {
		return 1
	}
	return max(v, -1)
}

func (m *maquetadorXFA) filasDeTabla(n *nodoFormaXFA, interior float64, prof int) []filaXFA {
	columnas := m.columnas(n, prof)
	out := make([]filaXFA, 0, len(n.hijos))
	for _, h := range n.hijos {
		var c cajaXFA
		if esFilaXFA(h) && m.gastar() {
			c = m.cajaContenedor(h, interior, 0, 0, columnas, prof+1)
			if invisibleXFA(h.t) {
				c.c = nil
			}
		} else {
			c = m.caja(h, interior, 0, 0, prof+1)
		}
		out = append(out, filaXFA{c: c})
	}
	return out
}

// columnas lee `columnWidths`. Una columna de -1 toma el ancho de su celda más
// ancha.
func (m *maquetadorXFA) columnas(n *nodoFormaXFA, prof int) []float64 {
	campos := strings.Fields(n.t.attr("columnWidths"))
	if len(campos) > maxColumnasXFA {
		campos = campos[:maxColumnasXFA]
	}
	cols := make([]float64, len(campos))
	auto := false
	for i, s := range campos {
		v, ok := medidaXFA(s, 72)
		if !ok || v < 0 {
			cols[i], auto = -1, true
			continue
		}
		cols[i] = v
	}
	if !auto {
		return cols
	}
	natural := make([]float64, len(cols))
	for _, f := range n.hijos {
		if !esFilaXFA(f) {
			continue
		}
		k := 0
		for _, celda := range f.hijos {
			span := colSpanXFA(celda.t)
			if span == 1 && k < len(cols) && cols[k] < 0 {
				natural[k] = math.Max(natural[k], m.caja(celda, 0, 0, 0, prof+2).w)
			}
			if span < 1 {
				break
			}
			k += span
		}
	}
	for i := range cols {
		if cols[i] < 0 {
			cols[i] = natural[i]
		}
	}
	return cols
}

// fila coloca las celdas de una fila de tabla, cada una con el ancho de sus
// columnas, y las estira al alto de la más alta.
func (m *maquetadorXFA) fila(l *lapizXFA, n *nodoFormaXFA, cols []float64, prof int) (float64, float64) {
	type celda struct {
		n *nodoFormaXFA
		w float64
		c cajaXFA
	}
	celdas := make([]celda, 0, len(n.hijos))
	var alto float64
	k := 0
	for _, h := range n.hijos {
		var w float64
		if k < len(cols) {
			span := colSpanXFA(h.t)
			if span < 0 || k+span > len(cols) {
				span = len(cols) - k
			}
			for j := k; j < k+span; j++ {
				w += cols[j]
			}
			k += span
		}
		c := m.caja(h, w, w, 0, prof+1)
		celdas = append(celdas, celda{n: h, w: w, c: c})
		alto = math.Max(alto, c.h)
	}
	var x float64
	for _, ce := range celdas {
		c := ce.c
		if c.h < alto-0.01 {
			c = m.caja(ce.n, ce.w, ce.w, alto, prof+1)
		}
		l.incrustar(c.c, x, 0)
		x += c.w
	}
	return x, alto
}
