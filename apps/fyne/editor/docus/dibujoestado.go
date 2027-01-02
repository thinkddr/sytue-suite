// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// El estado del editor de dibujo (`editor/dibujo/estado.ts` y la parte de `DibujoEditor.tsx`
// que no toca el DOM): el historial, la selección, las herramientas y los gestos, en unidades
// de la escena. Sin nada de Fyne: el lienzo y el panel solo lo llaman, y se prueba solo.

// herramienta es lo que hace el puntero sobre el lienzo.
type herramienta string

// Las que no colocan un objeto; las demás son las formas, `linea`, `flecha` y `texto`.
const (
	herrSeleccionar herramienta = "seleccionar"
	herrLapiz       herramienta = "lapiz"
	herrBorrador    herramienta = "borrador"
	herrLinea       herramienta = "linea"
	herrFlecha      herramienta = "flecha"
	herrTexto       herramienta = "texto"
)

// coloca dice si la herramienta pone un objeto con caja o una línea.
func (h herramienta) coloca() bool {
	return h != herrSeleccionar && h != herrLapiz && h != herrBorrador
}

const (
	maxHistorialDibujo = 100
	// Tamaño (unidades de la escena) de lo que se coloca sin arrastrar.
	anchoObjeto, altoObjeto, altoObjetoTexto = 140, 90, 32
	// umbralArrastre es lo que hay que arrastrar para que no sea un clic.
	umbralArrastre = 6
	grosorLapiz    = 2.5
)

// asaDibujo es una de las ocho de redimensionar, por su punto cardinal ("nw", "n", "ne").
type asaDibujo string

var asasDibujo = []asaDibujo{"nw", "n", "ne", "e", "se", "s", "sw", "w"}

func (a asaDibujo) tiene(lado string) bool { return strings.Contains(string(a), lado) }

// en es dónde está el asa en esa caja.
func (a asaDibujo) en(c escena.Rect) escena.Punto {
	p := escena.Punto{X: c.X + c.W/2, Y: c.Y + c.H/2}
	switch {
	case a.tiene("w"):
		p.X = c.X
	case a.tiene("e"):
		p.X = c.X + c.W
	}
	switch {
	case a.tiene("n"):
		p.Y = c.Y
	case a.tiene("s"):
		p.Y = c.Y + c.H
	}
	return p
}

// caja es la nueva al llevar el asa hasta p: a unidades enteras y con 4 de lado como mínimo.
func (a asaDibujo) caja(c escena.Rect, p escena.Punto) escena.Rect {
	x1, y1, x2, y2 := c.X, c.Y, c.X+c.W, c.Y+c.H
	if a.tiene("w") {
		x1 = min(p.X, x2-4)
	}
	if a.tiene("e") {
		x2 = max(p.X, x1+4)
	}
	if a.tiene("n") {
		y1 = min(p.Y, y2-4)
	}
	if a.tiene("s") {
		y2 = max(p.Y, y1+4)
	}
	return escena.Rect{X: entero(x1), Y: entero(y1), W: entero(x2 - x1), H: entero(y2 - y1)}
}

// entero es `Math.round`: las mitades, hacia arriba.
func entero(v float64) float64 { return math.Floor(v + 0.5) }

// gestoDibujo es lo que el puntero está haciendo desde que se pulsó.
type gestoDibujo struct {
	clase string // "mover", "crear", "lapiz", "borrar", "asa" o "marco"
	desde escena.Punto
	base  *escena.Escena
	herr  herramienta
	// id es el del trazo en curso o el del nodo cuya asa se arrastra.
	id     string
	puntos []float64
	asa    asaDibujo
	caja   escena.Rect
	// previa es la selección a la que suma el marco con Mayús.
	previa []string
	// tocado dice si el gesto ha cambiado algo: el borrador es suyo.
	tocado bool
}

// estadoDibujo es una sesión del editor.
type estadoDibujo struct {
	tr func(clave string, vars ...i18n.Vars) string

	inicial, presente *escena.Escena
	pasado, futuro    []*escena.Escena
	// borrador es la escena con el gesto en curso; nil sin ninguno.
	borrador *escena.Escena

	sel  []string
	herr herramienta
	// capa es la activa: donde va lo que se dibuja.
	capa string
	// Color (vacío, la tinta) y grosor del lápiz.
	tintaLapiz  string
	grosorLapiz float64
	marco       *escena.Rect
	gesto       *gestoDibujo
	// enTirador es el tirador amarillo que mueven las flechas, y deTirador, su objeto. Sin
	// ninguno, las flechas mueven el objeto.
	enTirador asaDibujo
	deTirador string
}

func nuevoEstadoDibujo(inicial *escena.Escena, tr func(string, ...i18n.Vars) string) *estadoDibujo {
	return &estadoDibujo{
		tr: tr, inicial: inicial, presente: inicial, herr: herrSeleccionar,
		capa: inicial.Capas[len(inicial.Capas)-1].ID, grosorLapiz: grosorLapiz,
	}
}

// escena es la que se ve: la del gesto en curso o la confirmada.
func (d *estadoDibujo) escena() *escena.Escena {
	if d.borrador != nil {
		return d.borrador
	}
	return d.presente
}

// ---- el historial ----

// aplicar confirma un paso. La misma escena (una operación sin efecto) no lo abre.
func (d *estadoDibujo) aplicar(e *escena.Escena) {
	d.borrador = nil
	if e == d.presente {
		return
	}
	d.pasado = append(d.pasado, d.presente)
	if sobran := len(d.pasado) - maxHistorialDibujo; sobran > 0 {
		d.pasado = slices.Clone(d.pasado[sobran:])
	}
	d.presente, d.futuro = e, nil
}

func (d *estadoDibujo) deshacer() {
	if n := len(d.pasado); n > 0 {
		d.futuro = append(d.futuro, d.presente)
		d.presente, d.pasado = d.pasado[n-1], d.pasado[:n-1]
	}
	d.borrador = nil
}

func (d *estadoDibujo) rehacer() {
	if n := len(d.futuro); n > 0 {
		d.pasado = append(d.pasado, d.presente)
		d.presente, d.futuro = d.futuro[n-1], d.futuro[:n-1]
	}
	d.borrador = nil
}

// ---- los nombres ----

// clavesTipo son los rótulos de las herramientas que colocan algo, que es también lo que se
// dice de un objeto sin nombre.
var clavesTipo = map[herramienta]string{
	"rect": "slides.shape.rect", "ellipse": "slides.shape.ellipse", "triangle": "slides.shape.triangle",
	"diamond": "slides.shape.diamond", "pentagon": "slides.shape.pentagon", "hexagon": "slides.shape.hexagon",
	"star": "slides.shape.star", "cylinder": "slides.shape.cylinder", "callout": "slides.shape.callout",
	herrLinea: "slides.shape.line", herrFlecha: "slides.shape.arrow", herrTexto: "drawing.tool.text",
}

// claveDe es la clave del rótulo de una herramienta, también si es una forma de la galería.
func claveDe(h herramienta) string {
	if c := clavesTipo[h]; c != "" {
		return c
	}
	f, _ := editor.FormaDe(string(h))
	return f.Clave
}

// rotuloTipo es qué es ese objeto («Rectángulo»).
func (d *estadoDibujo) rotuloTipo(n *escena.Nodo) string {
	switch n.Tipo {
	case escena.Forma:
		return d.tr(claveDe(herramienta(n.Forma)))
	case escena.Texto:
		return d.tr("drawing.tool.text")
	case escena.Linea:
		if n.FlechaIni || n.FlechaFin {
			return d.tr("slides.shape.arrow")
		}
		return d.tr("slides.shape.line")
	case escena.Conector:
		return d.tr("drawing.node.connector")
	case escena.Grupo:
		return d.tr("slides.group")
	case escena.Imagen:
		return d.tr("drawing.node.image")
	case escena.Trazo:
		return d.tr("drawing.node.stroke")
	}
	return d.tr("slides.shape.rect")
}

// nombreDe es el nombre del objeto o, sin él, qué es.
func (d *estadoDibujo) nombreDe(n *escena.Nodo) string {
	if n.Nombre != "" {
		return n.Nombre
	}
	return d.rotuloTipo(n)
}

// nombreConOrdinal es «Rectángulo 2»: que dos objetos del mismo tipo se distingan en la lista.
func nombreConOrdinal(base string, e *escena.Escena) string {
	usados := map[string]bool{}
	for _, c := range e.Capas {
		for _, n := range c.Nodos {
			usados[n.Nombre] = true
		}
	}
	for n := 1; ; n++ {
		if s := base + " " + strconv.Itoa(n); !usados[s] {
			return s
		}
	}
}

// ---- la selección ----

// seleccion son los elegidos que siguen en la escena.
func (d *estadoDibujo) seleccion() []string {
	e := d.escena()
	out := make([]string, 0, len(d.sel))
	for _, id := range d.sel {
		if _, ok := escena.Buscar(e, id); ok {
			out = append(out, id)
		}
	}
	return out
}

// unico es el único elegido.
func (d *estadoDibujo) unico() (escena.Visita, bool) {
	ids := d.seleccion()
	if len(ids) != 1 {
		return escena.Visita{}, false
	}
	return escena.Buscar(d.escena(), ids[0])
}

// elegir selecciona un objeto; con `sumar` (Mayús o Ctrl/Cmd), lo añade o lo quita.
func (d *estadoDibujo) elegir(id string, sumar bool) {
	ids := d.seleccion()
	i := slices.Index(ids, id)
	switch {
	case !sumar:
		d.sel = []string{id}
	case i >= 0:
		d.sel = slices.Delete(ids, i, i+1)
	default:
		d.sel = slices.Concat(ids, []string{id})
	}
}

// recorrer pasa al objeto siguiente o al anterior, en el orden en que se pintan.
func (d *estadoDibujo) recorrer(paso int) {
	var ids []string
	for _, c := range d.escena().Capas {
		if !c.Visible || c.Bloqueada {
			continue
		}
		for _, n := range c.Nodos {
			ids = append(ids, n.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	actual := -1
	if sel := d.seleccion(); len(sel) > 0 {
		actual = slices.Index(ids, sel[len(sel)-1])
	}
	if actual < 0 && paso < 0 {
		actual = 0 // desde «ninguno», hacia atrás es el último
	}
	id := ids[(actual+paso+len(ids))%len(ids)]
	d.sel = []string{id}
	if v, ok := escena.Buscar(d.escena(), id); ok {
		d.capa = v.Capa.ID
	}
}

// cajaConAsas es la caja del único elegido si se puede redimensionar a mano: con caja, sin
// girar y fuera de un grupo.
func (d *estadoDibujo) cajaConAsas() (escena.Rect, bool) {
	v, ok := d.unico()
	if !ok || len(v.Camino) > 0 || v.Nodo.Rot != 0 ||
		v.Nodo.Tipo != escena.Forma && v.Nodo.Tipo != escena.Texto && v.Nodo.Tipo != escena.Imagen {
		return escena.Rect{}, false
	}
	return escena.CajaMundo(d.escena(), v.Nodo.ID)
}

// asaPuesta es una de las que se ven, y dónde; las amarillas llevan el ajuste que mueven (`tirador0`).
type asaPuesta struct {
	asa asaDibujo
	en  escena.Punto
}

const tirador = "tirador"

// asas son las del único elegido: primero las amarillas de su forma, que van encima.
func (d *estadoDibujo) asas() []asaPuesta {
	c, ok := d.cajaConAsas()
	if !ok {
		return nil
	}
	var out []asaPuesta
	if v, _ := d.unico(); v.Nodo.Tipo == escena.Forma {
		for _, t := range escena.TiradoresDe(v.Nodo.Forma, c.W, c.H) {
			out = append(out, asaPuesta{asaDibujo(tirador + strconv.Itoa(t.N)), escena.Punto{X: c.X + t.X, Y: c.Y + t.Y}})
		}
	}
	for _, a := range asasDibujo {
		out = append(out, asaPuesta{a, a.en(c)})
	}
	return out
}

// amarillas son los tiradores de la forma elegida, por su orden.
func (d *estadoDibujo) amarillas() []asaPuesta {
	if d.herr != herrSeleccionar {
		return nil
	}
	return slices.DeleteFunc(d.asas(), func(a asaPuesta) bool { return !strings.HasPrefix(string(a.asa), tirador) })
}

// conTeclado es el tirador que mueven las flechas, si sigue a la vista.
func (d *estadoDibujo) conTeclado() (asaPuesta, bool) {
	if v, ok := d.unico(); ok && d.enTirador != "" && v.Nodo.ID == d.deTirador {
		for _, a := range d.amarillas() {
			if a.asa == d.enTirador {
				return a, true
			}
		}
	}
	return asaPuesta{}, false
}

// tiradorJunto es el que va detrás del que tiene el teclado o, con paso -1, delante; antes del
// primero está el objeto, sin tirador. Falso si por ese lado no queda nada.
func (d *estadoDibujo) tiradorJunto(paso int) (asaDibujo, bool) {
	as, i := d.amarillas(), -1
	if a, ok := d.conTeclado(); ok {
		i = slices.Index(as, a)
	}
	switch i += paso; {
	case len(as) == 0 || i < -1 || i >= len(as):
		return "", false
	case i == -1:
		return "", true
	}
	return as[i].asa, true
}

// pasarDeTirador lleva el teclado al de al lado. Dice si lo había.
func (d *estadoDibujo) pasarDeTirador(paso int) bool {
	a, ok := d.tiradorJunto(paso)
	if ok {
		d.enTirador, d.deTirador = a, d.seleccion()[0]
	}
	return ok
}

// empujarTirador mueve v unidades por su eje el que tiene el teclado. Dice si hay alguno.
func (d *estadoDibujo) empujarTirador(v float64) bool {
	a, ok := d.conTeclado()
	if !ok {
		return false
	}
	caja, _ := d.cajaConAsas()
	g := &gestoDibujo{base: d.presente, id: d.deTirador, asa: a.asa, caja: caja}
	e := g.conAsa(escena.Punto{X: a.en.X + v, Y: a.en.Y + v})
	// En su tope no cambia nada, y no abre un paso del historial.
	antes, _ := escena.Buscar(d.presente, g.id)
	if ahora, _ := escena.Buscar(e, g.id); ahora.Nodo.Forma != antes.Nodo.Forma {
		d.aplicar(e)
	}
	return true
}

// conAsa es la escena con el asa del gesto llevada hasta p: la caja estirada o, con una amarilla, su
// forma retocada.
func (g *gestoDibujo) conAsa(p escena.Punto) *escena.Escena {
	x, ajuste := strings.CutPrefix(string(g.asa), tirador)
	if !ajuste {
		return escena.Redimensionar(g.base, g.id, g.asa.caja(g.caja, p))
	}
	n, _ := strconv.Atoi(x)
	return escena.Actualizar(g.base, g.id, func(nodo *escena.Nodo) {
		for _, t := range escena.TiradoresDe(nodo.Forma, g.caja.W, g.caja.H) {
			if t.N == n {
				en := p.X - g.caja.X
				if t.EnAlto {
					en = p.Y - g.caja.Y
				}
				nodo.Forma = escena.MoverTirador(nodo.Forma, n, g.caja.W, g.caja.H, en)
				return
			}
		}
	})
}

// ---- crear ----

// capaDestino es la activa o, si ya no está, la de más arriba.
func (d *estadoDibujo) capaDestino(e *escena.Escena) *escena.Capa {
	if c := e.CapaDe(d.capa); c != nil {
		return c
	}
	return e.Capas[len(e.Capas)-1]
}

// nodoNuevo es el objeto de una herramienta entre dos puntos o, sin arrastrar, de su tamaño
// por defecto con el centro en el primero.
func (d *estadoDibujo) nodoNuevo(h herramienta, e *escena.Escena, a, b escena.Punto) *escena.Nodo {
	rotulo := d.tr(claveDe(h))
	n := &escena.Nodo{ID: escena.NuevoID(e, "n"), Nombre: nombreConOrdinal(rotulo, e)}
	arrastrado := math.Hypot(b.X-a.X, b.Y-a.Y) >= umbralArrastre
	if h == herrLinea || h == herrFlecha {
		if !arrastrado {
			a, b = escena.Punto{X: a.X - anchoObjeto/2, Y: a.Y}, escena.Punto{X: a.X + anchoObjeto/2, Y: a.Y}
		}
		n.Tipo, n.FlechaFin = escena.Linea, h == herrFlecha
		n.X1, n.Y1, n.X2, n.Y2 = entero(a.X), entero(a.Y), entero(b.X), entero(b.Y)
		return n
	}
	w, alto := escena.CajaDeForma(string(h), anchoObjeto, altoObjeto)
	if h == herrTexto {
		alto = altoObjetoTexto
	}
	x, y := a.X-w/2, a.Y-alto/2
	if arrastrado {
		w, alto = max(8, math.Abs(b.X-a.X)), max(8, math.Abs(b.Y-a.Y))
		x, y = min(a.X, b.X), min(a.Y, b.Y)
	}
	n.X, n.Y, n.W, n.H = entero(x), entero(y), entero(w), entero(alto)
	if h == herrTexto {
		n.Tipo, n.Texto = escena.Texto, rotulo
	} else {
		n.Tipo, n.Forma = escena.Forma, string(h)
	}
	return n
}

// colocar pone el objeto, lo elige y vuelve a la herramienta de seleccionar.
func (d *estadoDibujo) colocar(h herramienta, base *escena.Escena, a, b escena.Punto) {
	n := d.nodoNuevo(h, base, a, b)
	d.aplicar(escena.Agregar(base, d.capaDestino(base).ID, n))
	d.sel, d.herr = []string{n.ID}, herrSeleccionar
}

// colocarEnCentro es Intro con una herramienta armada: dibujar sin puntero.
func (d *estadoDibujo) colocarEnCentro() {
	if c := (escena.Punto{X: d.presente.Ancho / 2, Y: d.presente.Alto / 2}); d.herr.coloca() {
		d.colocar(d.herr, d.presente, c, c)
	}
}

// conTrazo es la escena con el trazo a mano alzada en la capa activa, si se ve y no está
// bloqueada.
func (d *estadoDibujo) conTrazo(g *gestoDibujo, puntos []float64) *escena.Escena {
	c := g.base.CapaDe(d.capa)
	if c == nil || !c.Visible || c.Bloqueada {
		return g.base
	}
	grosor := d.grosorLapiz
	return escena.Agregar(g.base, c.ID, &escena.Nodo{
		ID: g.id, Tipo: escena.Trazo, Nombre: nombreConOrdinal(d.tr("drawing.node.stroke"), g.base),
		Puntos: puntos, Estilo: &escena.Estilo{Trazo: d.tintaLapiz, Grosor: &grosor},
	})
}

// ---- el puntero: cada gesto es un paso del historial ----

// pulsar empieza un gesto en p, con `tol` unidades de margen. `asa` es la que hay debajo, si
// la hay, y `sumar`, Mayús o Ctrl/Cmd.
func (d *estadoDibujo) pulsar(p escena.Punto, asa asaDibujo, tol float64, sumar bool) {
	d.cancelar()
	d.enTirador = ""
	base := d.presente
	g := &gestoDibujo{desde: p, base: base, herr: d.herr}
	d.gesto = g
	switch {
	case d.herr == herrBorrador:
		g.clase = "borrar"
		d.borrarBajo(p, tol)
		return
	case d.herr == herrLapiz:
		g.clase, g.id, g.puntos = "lapiz", escena.NuevoID(base, "n"), []float64{p.X, p.Y}
		d.borrador = d.conTrazo(g, g.puntos)
		return
	case d.herr != herrSeleccionar:
		g.clase = "crear"
		return
	}
	if caja, ok := d.cajaConAsas(); ok && asa != "" {
		g.clase, g.asa, g.caja, g.id = "asa", asa, caja, d.seleccion()[0]
		return
	}
	if n, c := escena.Golpear(base, p, tol); n != nil {
		if sumar || !slices.Contains(d.sel, n.ID) {
			d.elegir(n.ID, sumar)
		}
		d.capa = c.ID
		g.clase = "mover"
		return
	}
	g.clase = "marco"
	if sumar {
		g.previa = d.seleccion()
	} else {
		d.sel = nil
	}
}

// borrarBajo quita el trazo a mano alzada que haya bajo p; las formas no las toca la goma.
func (d *estadoDibujo) borrarBajo(p escena.Punto, tol float64) {
	e := d.escena()
	if n, _ := escena.Golpear(e, p, tol); n != nil && n.Tipo == escena.Trazo {
		d.borrador, d.gesto.tocado = escena.Eliminar(e, n.ID), true
	}
}

// arrastrar sigue el gesto hasta p.
func (d *estadoDibujo) arrastrar(p escena.Punto, tol float64) {
	g := d.gesto
	if g == nil {
		return
	}
	switch g.clase {
	case "lapiz":
		g.puntos = append(g.puntos, p.X, p.Y)
		d.borrador = d.conTrazo(g, g.puntos)
	case "borrar":
		d.borrarBajo(p, tol)
	case "mover":
		d.borrador = escena.Mover(g.base, entero(p.X-g.desde.X), entero(p.Y-g.desde.Y), d.sel...)
	case "crear":
		d.borrador = escena.Agregar(g.base, d.capaDestino(g.base).ID, d.nodoNuevo(g.herr, g.base, g.desde, p))
	case "asa":
		d.borrador = g.conAsa(p)
	case "marco":
		r := escena.Rect{X: min(g.desde.X, p.X), Y: min(g.desde.Y, p.Y), W: math.Abs(p.X - g.desde.X), H: math.Abs(p.Y - g.desde.Y)}
		d.marco = &r
		d.sel = slices.Clone(g.previa)
		for _, id := range escena.EnRect(g.base, r) {
			if !slices.Contains(d.sel, id) {
				d.sel = append(d.sel, id)
			}
		}
	}
}

// soltar termina el gesto y lo confirma.
func (d *estadoDibujo) soltar(p escena.Punto) {
	g := d.gesto
	d.gesto, d.marco = nil, nil
	if g == nil {
		return
	}
	switch g.clase {
	case "crear":
		d.colocar(g.herr, g.base, g.desde, p)
	case "lapiz":
		d.aplicar(d.conTrazo(g, escena.Limpiar(g.puntos)))
	default:
		if d.borrador != nil {
			d.aplicar(d.borrador)
		}
	}
}

// cancelar deja el gesto a medias sin efecto. Dice si había uno.
func (d *estadoDibujo) cancelar() bool {
	habia := d.gesto != nil
	d.gesto, d.borrador, d.marco = nil, nil, nil
	return habia
}

// soltarAlgo es Escape: el gesto a medias, la herramienta armada, el tirador del teclado y la
// selección, en ese orden. Dice si había algo que soltar.
func (d *estadoDibujo) soltarAlgo() bool {
	_, enTirador := d.conTeclado()
	switch {
	case d.cancelar():
	case d.herr != herrSeleccionar:
		d.herr = herrSeleccionar
	case enTirador:
		d.enTirador = ""
	case len(d.seleccion()) > 0:
		d.sel = nil
	default:
		return false
	}
	return true
}

// ---- las acciones ----

func (d *estadoDibujo) borrar() {
	if ids := d.seleccion(); len(ids) > 0 {
		d.aplicar(escena.Eliminar(d.presente, ids...))
		d.sel = nil
	}
}

func (d *estadoDibujo) mover(dx, dy float64) {
	d.aplicar(escena.Mover(d.presente, dx, dy, d.seleccion()...))
}

func (d *estadoDibujo) ordenar(op escena.OrdenZ) {
	d.aplicar(escena.Ordenar(d.presente, op, d.seleccion()...))
}

// alinear es con la envolvente de los elegidos o, si solo hay uno, con el lienzo.
func (d *estadoDibujo) alinear(b escena.Borde) {
	ids := d.seleccion()
	d.aplicar(escena.Alinear(d.presente, b, len(ids) < 2, ids...))
}

func (d *estadoDibujo) distribuir(vertical bool) {
	d.aplicar(escena.Distribuir(d.presente, vertical, d.seleccion()...))
}

// conectar une los dos elegidos con una flecha que los sigue al moverlos.
func (d *estadoDibujo) conectar() {
	ids := d.seleccion()
	if len(ids) != 2 {
		return
	}
	capa := d.capaDestino(d.presente)
	if v, ok := escena.Buscar(d.presente, ids[0]); ok {
		capa = v.Capa
	}
	n := &escena.Nodo{
		ID: escena.NuevoID(d.presente, "n"), Tipo: escena.Conector, Nombre: nombreConOrdinal(d.tr("drawing.node.connector"), d.presente),
		Trazado: "straight", Desde: escena.Extremo{Nodo: ids[0]}, Hasta: escena.Extremo{Nodo: ids[1]}, FlechaFin: true,
	}
	d.aplicar(escena.Agregar(d.presente, capa.ID, n))
	d.sel = []string{n.ID}
}

func (d *estadoDibujo) agrupar() {
	id := escena.NuevoID(d.presente, "g")
	e := escena.Agrupar(d.presente, id, d.seleccion()...)
	if e == d.presente {
		return
	}
	nombre := nombreConOrdinal(d.tr("slides.group"), e)
	d.aplicar(escena.Actualizar(e, id, func(n *escena.Nodo) { n.Nombre = nombre }))
	d.sel = []string{id}
}

func (d *estadoDibujo) desagrupar() {
	v, ok := d.unico()
	if !ok || v.Nodo.Tipo != escena.Grupo {
		return
	}
	d.sel = nil
	for _, h := range v.Nodo.Hijos {
		d.sel = append(d.sel, h.ID)
	}
	d.aplicar(escena.Desagrupar(d.presente, v.Nodo.ID))
}

// diagrama pone uno de cuatro elementos de ejemplo en una capa nueva: son formas como las
// demás, y se retocan igual.
func (d *estadoDibujo) diagrama(tipo string) {
	textos := make([]string, 4)
	for i := range textos {
		textos[i] = d.tr("drawing.diagram.item", i18n.Vars{"n": i + 1})
	}
	e, ids := escena.AgregarDiagrama(d.presente, tipo, textos, d.tr("drawing.diagram."+tipo))
	if len(ids) == 0 {
		return
	}
	d.aplicar(e)
	d.sel, d.capa = ids, e.Capas[len(e.Capas)-1].ID
}

// ---- las capas ----

func (d *estadoDibujo) nombreCapa(n int) string {
	return d.tr("drawing.layer.default", i18n.Vars{"n": n})
}

func (d *estadoDibujo) capaNueva() {
	id := escena.NuevoID(d.presente, "c")
	d.aplicar(escena.AgregarCapa(d.presente, id, d.nombreCapa(len(d.presente.Capas)+1)))
	d.capa = id
}

func (d *estadoDibujo) cambiarCapa(id string, fn func(*escena.Capa)) {
	d.aplicar(escena.ActualizarCapa(d.presente, id, fn))
}

func (d *estadoDibujo) ordenarCapa(id string, op escena.OrdenZ) {
	d.aplicar(escena.OrdenarCapa(d.presente, id, op))
}

func (d *estadoDibujo) borrarCapa(id string) {
	if len(d.presente.Capas) < 2 {
		return
	}
	d.aplicar(escena.EliminarCapa(d.presente, id))
	d.sel = nil
	if d.capa == id {
		d.capa = d.presente.Capas[0].ID
	}
}

// ---- las propiedades ----

// cambiar aplica un parche al objeto.
func (d *estadoDibujo) cambiar(id string, fn func(*escena.Nodo)) {
	d.aplicar(escena.Actualizar(d.presente, id, fn))
}

// estilo aplica un parche a su estilo.
func (d *estadoDibujo) estilo(id string, fn func(*escena.Estilo)) {
	d.cambiar(id, func(n *escena.Nodo) {
		e := escena.Estilo{}
		if n.Estilo != nil {
			e = *n.Estilo
		}
		fn(&e)
		n.Estilo = &e
		if e == (escena.Estilo{}) {
			n.Estilo = nil // sin nada fijado no se guarda un estilo vacío
		}
	})
}

// lienzo cambia el título, la descripción o las medidas de la escena.
func (d *estadoDibujo) lienzo(fn func(*escena.Escena)) {
	e := *d.presente
	fn(&e)
	if e.Titulo == d.presente.Titulo && e.Descripcion == d.presente.Descripcion && e.Ancho == d.presente.Ancho && e.Alto == d.presente.Alto {
		return
	}
	d.aplicar(&e)
}
