// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"maps"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
La herramienta de objetos (`ObjetosEnPagina.tsx` de la web): se eligen las imágenes y las formas
de la página. Un clic elige el más pequeño de los que hay debajo, y arrastrando en lo vacío, los
que queden enteros dentro del recuadro.

Una página puede traer miles: no hay una zona por cada uno, sino la del que tiene el teclado y
sus vecinas, y cuál se elegiría se cuenta sobre sus cajas.
*/

// topeDeFormas son las que da el motor de una página: a partir de ahí faltan.
const topeDeFormas = 5000

// holguraDeRaton y holguraDeDedo son, en píxeles, la mitad de lo más fino que se coge.
const (
	holguraDeRaton = 4
	holguraDeDedo  = 12
)

// holgura es la que toca, en puntos de la página.
func (h *Hoja) holgura() float64 {
	if ui.EsTactil() {
		return holguraDeDedo / h.zoom
	}
	return holguraDeRaton / h.zoom
}

// conHolgura es esa caja, ensanchada si es más fina que eso.
func conHolgura(c CajaSVG, holgura float64) CajaSVG {
	x, y := max(0, holgura-c.Ancho/2), max(0, holgura-c.Alto/2)
	return CajaSVG{X: c.X - x, Y: c.Y - y, Ancho: c.Ancho + 2*x, Alto: c.Alto + 2*y}
}

// aQueDistancia está ese punto de la caja, y si se coge desde ahí: lo más fino que `holgura`,
// también desde al lado, que una raya no se acierta.
func aQueDistancia(c CajaSVG, q [2]float64, holgura float64) (d float64, fina, seCoge bool) {
	masX, masY := max(holgura-c.Ancho/2, 0), max(holgura-c.Alto/2, 0)
	x := max(c.X-q[0], q[0]-c.X-c.Ancho, 0)
	y := max(c.Y-q[1], q[1]-c.Y-c.Alto, 0)
	return max(x, y), masX > 0 || masY > 0, x <= masX && y <= masY
}

// bajoElPuntero es cuál se elige al pulsar en ese punto de la hoja: el más pequeño de los que
// hay debajo, y así una celda gana al recuadro que la contiene. Lo fino gana a lo grande que
// tiene detrás y, de varios así, el más cercano. -1 si no hay ninguno.
func bajoElPuntero(cajas []CajaSVG, q [2]float64, holgura float64) int {
	mejor, deEse := -1, [3]float64{}
	// De arriba abajo: de dos iguales, el que se ve.
	for i, c := range slices.Backward(cajas) {
		d, fina, seCoge := aQueDistancia(c, q, holgura)
		if !seCoge {
			continue
		}
		este := [3]float64{1, d, c.Ancho * c.Alto}
		if fina {
			este[0] = 0
		}
		if mejor < 0 || slices.Compare(este[:], deEse[:]) < 0 {
			mejor, deEse = i, este
		}
	}
	return mejor
}

// quedaDentro dice si la caja queda entera dentro de esa otra.
func quedaDentro(c, marco CajaSVG) bool {
	return c.X >= marco.X && c.Y >= marco.Y && c.X+c.Ancho <= marco.X+marco.Ancho && c.Y+c.Alto <= marco.Y+marco.Alto
}

// esFondo: ocupa la página entera. Está debajo de todo lo demás, así que arrastrar en lo que
// parece vacío lo movería.
func esFondo(pag Pagina, c CajaSVG) bool {
	x, y := pag.Ancho*0.02, pag.Alto*0.02
	return c.X <= x && c.Y <= y && c.X+c.Ancho >= pag.Ancho-x && c.Y+c.Alto >= pag.Alto-y
}

// capaDeObjetos son los de una hoja, debajo de la tapa: lo que se ve de ellos y por dónde va
// el tabulador.
type capaDeObjetos struct {
	widget.BaseWidget
	p     *Pantalla
	h     *Hoja
	r     *capaRenderer
	suyos []ObjetoPuesto
	cajas []CajaSVG
	// elegidos son los puestos de los que lo están, y encima, el que hay bajo el puntero; -1,
	// ninguno.
	elegidos []int
	encima   int
	// coge: donde está el puntero hay algo, o un tirador del marco.
	coge bool
	// zonas son las que recorre el tabulador, por su puesto.
	zonas map[int]*enlaceHoja
}

// capaDe es la de esa hoja: la que ya tiene, si no ha cambiado nada. Nil si aún no se han leído.
func (p *Pantalla) capaDe(h *Hoja) *capaDeObjetos {
	suyos, leidos := p.objetos.de[h.pagina.Numero-1]
	if !leidos {
		return nil
	}
	if c := h.objetos; c != nil && len(c.suyos) == len(suyos) && (len(suyos) == 0 || &c.suyos[0] == &suyos[0]) {
		c.Refresh() // puede ser otro el papel
		return c
	}
	c := &capaDeObjetos{p: p, h: h, suyos: suyos, cajas: make([]CajaSVG, len(suyos)), encima: -1}
	for i, o := range suyos {
		c.cajas[i] = RectEnSVG(h.pagina, o.Rect)
	}
	c.ExtendBaseWidget(c)
	return c
}

// en es el que se elegiría en ese punto de la hoja.
func (c *capaDeObjetos) en(q [2]float64) int { return bajoElPuntero(c.cajas, q, c.h.holgura()) }

// sobreLoElegido dice si en ese punto se arrastra lo elegido, aunque encima haya otro más
// pequeño: para elegir ese basta con soltar sin mover.
func (c *capaDeObjetos) sobreLoElegido(q [2]float64) bool {
	return slices.ContainsFunc(c.elegidos, func(k int) bool {
		_, _, seCoge := aQueDistancia(c.cajas[k], q, c.h.holgura())
		return seCoge && !esFondo(c.h.pagina, c.cajas[k])
	})
}

// tiradorEn es el del marco que hay en ese punto de la hoja; -1, ninguno.
func (c *capaDeObjetos) tiradorEn(q [2]float64) int {
	m, z := c.h.marco, c.h.zoom
	if m == nil {
		return -1
	}
	return m.tiradorEn(fyne.NewPos(float32(q[0]*z), float32(q[1]*z)).Subtract(m.Position()))
}

// apuntar marca el que se elegiría con un clic; -1, ninguno.
func (c *capaDeObjetos) apuntar(k int) {
	if c.encima == k {
		return
	}
	c.encima = k
	if c.r != nil { // aún no se ha pintado
		c.r.colocarEncima()
		canvas.Refresh(c)
	}
}

// zona es la de ese puesto, que pasa a ser el último que ha tenido el teclado.
func (c *capaDeObjetos) zona(k int) *enlaceHoja {
	c.p.objetos.foco, c.p.objetos.enFoco = k+1, c.h.pagina.Numero-1
	c.Refresh()
	return c.zonas[k]
}

// conZona son los puestos que la tienen: el último que tuvo el teclado y sus vecinos o, si no lo
// ha tenido ninguno, los de las puntas.
func (c *capaDeObjetos) conZona() []int {
	v, ultimo := &c.p.objetos, len(c.suyos)-1
	k := min(v.foco-1, ultimo)
	van := []int{k - 1, k, k + 1}
	if k < 0 || v.enFoco != c.h.pagina.Numero-1 {
		van = slices.Compact([]int{0, ultimo})
	}
	return slices.DeleteFunc(van, func(i int) bool { return i < 0 || i > ultimo })
}

func (c *capaDeObjetos) rehacerZonas() {
	antes := c.zonas
	c.zonas = map[int]*enlaceHoja{}
	for _, k := range c.conZona() {
		z := antes[k]
		if z == nil {
			z = c.p.zonaDeObjeto(&c.p.objetos, c.h, c.suyos, k)
			z.callado = true
			z.alFoco = func() {
				c.zona(k)
				// Desde la hoja: de lo que aún no se ha pintado no se sabe dónde está.
				c.p.asomarCaja(fyne.CurrentApp().Driver().AbsolutePositionForObject(c.h).Add(z.Position()), z.Size())
			}
		}
		z.papel = c.h.papel
		c.zonas[k] = z
	}
}

func (c *capaDeObjetos) CreateRenderer() fyne.WidgetRenderer {
	c.r = &capaRenderer{c: c, encima: canvas.NewRectangle(color.Transparent)}
	c.r.Refresh()
	return c.r
}

// maximoContornos es de cuántos elegidos se enseña el suyo, además del marco de todos: miles de
// recuadros se pintarían en cada fotograma.
const maximoContornos = 500

type capaRenderer struct {
	c         *capaDeObjetos
	encima    *canvas.Rectangle
	contornos []*canvas.Rectangle
}

func (r *capaRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *capaRenderer) Destroy()           {}

func (r *capaRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(r.contornos)+4)
	for _, o := range r.contornos {
		objs = append(objs, o)
	}
	objs = append(objs, r.encima)
	for _, k := range slices.Sorted(maps.Keys(r.c.zonas)) {
		objs = append(objs, r.c.zonas[k])
	}
	return objs
}

func (r *capaRenderer) moviendo() bool { return r.c.h.marco != nil && r.c.h.marco.cogido }

func (r *capaRenderer) Refresh() {
	c := r.c
	c.rehacerZonas()
	c.elegidos = nil
	if v := &c.p.objetos; v.elegidas.pagina == c.h.pagina.Numero-1 {
		_, c.elegidos = v.ahora(v.elegidas)
	}
	r.contornos = nil
	if n := len(c.elegidos); n > 1 && n <= maximoContornos && !r.moviendo() {
		for range n {
			o := canvas.NewRectangle(color.Transparent)
			o.StrokeColor, o.StrokeWidth = c.h.papel.acento(), 1
			r.contornos = append(r.contornos, o)
		}
	}
	r.Layout(c.Size())
	for _, z := range c.zonas {
		z.Refresh()
	}
	canvas.Refresh(c)
}

func (r *capaRenderer) Layout(fyne.Size) {
	for i, o := range r.contornos {
		r.poner(o, r.c.cajas[r.c.elegidos[i]])
	}
	for k, z := range r.c.zonas {
		r.poner(z, conHolgura(r.c.cajas[k], r.c.h.holgura()))
	}
	r.colocarEncima()
}

func (r *capaRenderer) poner(o fyne.CanvasObject, q CajaSVG) {
	z := r.c.h.zoom
	o.Move(fyne.NewPos(float32(q.X*z), float32(q.Y*z)))
	o.Resize(fyne.NewSize(float32(q.Ancho*z), float32(q.Alto*z)))
}

func (r *capaRenderer) colocarEncima() {
	c := r.c
	if c.encima < 0 || r.moviendo() || slices.Contains(c.elegidos, c.encima) {
		r.encima.Hide()
		return
	}
	a := c.h.papel.acento()
	r.encima.StrokeColor, r.encima.StrokeWidth = a, 1
	a.A = 20
	r.encima.FillColor = a
	r.poner(r.encima, conHolgura(c.cajas[c.encima], 2/c.h.zoom))
	r.encima.Show()
}

// pasarPorObjetos marca el que se elegiría en ese punto.
func (p *Pantalla) pasarPorObjetos(h *Hoja, q [2]float64, dentro bool) {
	if h.objetos == nil {
		return
	}
	if p.objetos.editandoPuntos {
		h.objetos.coge = dentro && !p.Trabajando && h.objetos.tiradorEn(q) >= 0
		h.objetos.apuntar(-1)
		return
	}
	k := -1
	if dentro && !p.Trabajando {
		k = h.objetos.en(q)
	}
	h.objetos.coge = k >= 0 || dentro && h.objetos.tiradorEn(q) >= 0
	h.objetos.apuntar(k)
}

// haceElArrastre es lo que hace un arrastre con la herramienta de objetos.
type haceElArrastre uint8

const (
	nada       haceElArrastre = iota // se está guardando algo
	llevarlos                        // mueve lo elegido, o lo estira
	enRecuadro                       // elige lo que quede dentro
)

// arrastreDeObjetos es el que está en curso.
type arrastreDeObjetos struct {
	vivo  bool
	desde [2]float64
	hace  haceElArrastre
	// tirador es del que se tira; -1, de todo.
	tirador int
	sumar   bool
}

// gestoSobreObjeto elige o mueve con el puntero. Dice si dibuja el recuadro.
func (p *Pantalla) gestoSobreObjeto(h *Hoja, g Gesto, fin, sumar bool) bool {
	if h.objetos == nil {
		return false
	}
	if !p.arrastre.vivo || p.arrastre.desde != g.Desde {
		p.arrastre = p.empezarSobreObjetos(h, g.Desde, sumar)
	}
	x := p.arrastre
	p.arrastre.vivo = !fin
	dx, dy := g.Hasta[0]-g.Desde[0], g.Hasta[1]-g.Desde[1]
	const minimo = 4 // píxeles: un clic mueve alguno sin querer
	switch {
	case x.hace == nada:
	case fin && max(math.Abs(dx), math.Abs(dy))*h.zoom < minimo:
		if h.marco != nil {
			h.marco.dejar()
		}
		if x.tirador < 0 || x.sumar {
			p.clicEnObjetos(h, g.Desde, x.sumar)
		}
	case x.hace == enRecuadro:
		if fin {
			p.elegirEnRecuadro(h, g, x.sumar)
		}
	case h.marco != nil:
		h.marco.arrastrar(x.tirador, dx, dy)
		if fin {
			h.marco.guardar(true)
			h.marco.tomarFoco()
		}
	}
	return x.hace == enRecuadro
}

func (p *Pantalla) empezarSobreObjetos(h *Hoja, q [2]float64, sumar bool) arrastreDeObjetos {
	c, m := h.objetos, h.marco
	x := arrastreDeObjetos{vivo: true, desde: q, tirador: -1, sumar: sumar}
	c.apuntar(-1)
	if p.Trabajando {
		return x
	}
	if m != nil && m.porTeclado > 0 {
		m.guardar(true) // lo movido con las flechas, antes que nada
		return x
	}
	if p.objetos.editandoPuntos {
		if t := c.tiradorEn(q); t >= 0 {
			x.hace, x.tirador = llevarlos, t
		}
		return x
	}
	x.hace, x.tirador = llevarlos, c.tiradorEn(q)
	k := c.en(q)
	switch {
	case x.tirador >= 0 || (!sumar || p.elegirVarios) && c.sobreLoElegido(q):
	// Con el dedo solo se arrastra lo que ya está elegido: sin querer se movería cualquier cosa.
	case !sumar && k >= 0 && !ui.EsTactil() && !esFondo(h.pagina, c.cajas[k]):
		p.elegirObjetos(&p.objetos, elegidos{pagina: h.pagina.Numero - 1, ids: []string{c.suyos[k].ID}})
	default:
		x.hace = enRecuadro
	}
	return x
}

// clicEnObjetos elige el que hay ahí o, si no hay ninguno, suelta lo elegido.
func (p *Pantalla) clicEnObjetos(h *Hoja, q [2]float64, sumar bool) {
	if k := h.objetos.en(q); k >= 0 {
		p.pulsarObjeto(&p.objetos, h, h.objetos.suyos[k].ID, sumar)
	} else if !sumar {
		p.elegirObjetos(&p.objetos, elegidos{})
	}
}

// elegirEnRecuadro elige los que quedan enteros dentro; con `sumar`, además de los que hubiera.
func (p *Pantalla) elegirEnRecuadro(h *Hoja, g Gesto, sumar bool) {
	c := h.objetos
	x, y, ancho, alto := cajaDe(g.Desde[0], g.Desde[1], g.Hasta[0], g.Hasta[1])
	e := elegidos{pagina: h.pagina.Numero - 1}
	if sumar && p.objetos.elegidas.pagina == e.pagina {
		e.ids = slices.Clone(p.objetos.elegidas.ids)
	}
	ya := map[string]bool{}
	for _, id := range e.ids {
		ya[id] = true
	}
	for k, q := range c.cajas {
		if id := c.suyos[k].ID; !ya[id] && quedaDentro(q, CajaSVG{X: x, Y: y, Ancho: ancho, Alto: alto}) {
			e.ids = append(e.ids, id)
		}
	}
	p.elegirObjetos(&p.objetos, e)
	h.marco.tomarFoco()
}

func (p *Pantalla) conFranjaDeObjetos() bool {
	return p.barra.Herramienta == EditarObjetos && p.barra.PuedeAnotar
}

// hayDemasiadas dice si el motor no ha dado todas las formas de la página que se mira.
func (p *Pantalla) hayDemasiadas() bool {
	formas := 0
	for _, o := range p.objetos.de[p.PaginaActual-1] {
		if o.Tipo != "" {
			formas++
		}
	}
	return formas >= topeDeFormas
}

// franjaObjetos dice qué se puede hacer con la herramienta puesta, y si no están todos.
func (p *Pantalla) franjaObjetos() fyne.CanvasObject {
	if !p.conFranjaDeObjetos() {
		return nil
	}
	texto := p.t("pdf.objects.hint")
	if p.hayDemasiadas() {
		texto += " " + p.tv("pdf.objects.many", i18n.Vars{"count": topeDeFormas})
	}
	return nuevaFranja("bg-subtle", "text", texto, p.anchoVentana)
}
