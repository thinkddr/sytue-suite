// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"math"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
El marco de lo que se ha elegido sobre la página, un comentario, un campo del formulario, una
imagen o un texto: se arrastra, se estira por sus tiradores y se mueve con las flechas
(`cajaMovil.tsx` de la web). Quien lo pone dice cómo se guarda.
*/

// Con qué se estira lo elegido.
type tiradoresDe uint8

const (
	sinTiradores tiradoresDe = iota // un icono solo se mueve
	porEsquinas
	porPuntos
	porLados   // la columna de un texto: solo cambia su ancho, vaya hacia donde vaya
	porTrazado // vértices y puntos de control Bézier de una forma
)

// Los dos lados de un texto, con los números de estirarCaja.
const (
	ladoDerecho   = 5
	ladoIzquierdo = 7
)

// moverCaja la mueve sin sacarla de la página; una que ya se sale puede volver.
func moverCaja(pag Pagina, c CajaSVG, dx, dy float64) CajaSVG {
	c.X = max(min(0, c.X), min(max(pag.Ancho-c.Ancho, c.X), c.X+dx))
	c.Y = max(min(0, c.Y), min(max(pag.Alto-c.Alto, c.Y), c.Y+dy))
	return c
}

// ladoMinimo es lo más corto a lo que se deja encoger: menos no se puede volver a coger.
const ladoMinimo = 8

// estirarCaja lleva una esquina (0 arriba izquierda, 1 arriba derecha, 2 abajo derecha, 3
// abajo izquierda) o un lado (4 arriba, 5 derecha, 6 abajo, 7 izquierda), que nunca guarda la
// proporción, y deja quieto lo de enfrente.
func estirarCaja(c CajaSVG, esquina int, dx, dy float64, conProporcion bool) CajaSVG {
	izquierda, arriba := esquina == 0 || esquina == 3 || esquina == 7, esquina < 2 || esquina == 4
	if izquierda {
		dx = -dx
	}
	if arriba {
		dy = -dy
	}
	ancho, alto := c.Ancho, c.Alto
	if esquina != 4 && esquina != 6 {
		ancho = max(min(ladoMinimo, ancho), ancho+dx)
	}
	if esquina != 5 && esquina != 7 {
		alto = max(min(ladoMinimo, alto), alto+dy)
	}
	if conProporcion && esquina < 4 && c.Ancho > 0 && c.Alto > 0 {
		// Un sello o una firma estirados de un lado ya no son los mismos. Manda el lado que
		// más cambia, a más o a menos; si uno crece y el otro encoge, lo que quede de los dos.
		a, b := ancho/c.Ancho-1, alto/c.Alto-1
		crece := a + b
		if a*b > 0 {
			crece = max(a, b)
			if a < 0 {
				crece = min(a, b)
			}
		}
		escala := max(min(1, ladoMinimo/min(c.Ancho, c.Alto)), 1+crece)
		ancho, alto = c.Ancho*escala, c.Alto*escala
	}
	out := CajaSVG{X: c.X, Y: c.Y, Ancho: ancho, Alto: alto}
	if izquierda {
		out.X = c.X + c.Ancho - ancho
	}
	if arriba {
		out.Y = c.Y + c.Alto - alto
	}
	return out
}

// recortarCaja es lo que queda de un recorte que se mueve o se estira: no pasa de lo que hay que
// ver (`recortar` de `comentarios.ts`).
func recortarCaja(entera, c CajaSVG, tirador int, dx, dy float64) CajaSVG {
	if tirador < 0 {
		c.X = max(entera.X, min(entera.X+entera.Ancho-c.Ancho, c.X+dx))
		c.Y = max(entera.Y, min(entera.Y+entera.Alto-c.Alto, c.Y+dy))
		return c
	}
	q := estirarCaja(c, tirador, dx, dy, false)
	x, y := max(q.X, entera.X), max(q.Y, entera.Y)
	return CajaSVG{
		X: x, Y: y,
		Ancho: min(q.X+q.Ancho, entera.X+entera.Ancho) - x, Alto: min(q.Y+q.Alto, entera.Y+entera.Alto) - y,
	}
}

// estirarColumna lleva uno de los dos lados de una caja que puede estar girada, dada por sus
// cuatro esquinas desde donde empieza el texto, y deja quieto el otro.
func estirarColumna(q [][2]float64, lado int, dx, dy float64) {
	ux, uy := q[1][0]-q[0][0], q[1][1]-q[0][1]
	ancho := math.Hypot(ux, uy)
	if ancho == 0 {
		return
	}
	ux, uy = ux/ancho, uy/ancho
	d, mueve := dx*ux+dy*uy, [2]int{1, 2}
	if tope := ancho - min(ladoMinimo, ancho); lado == ladoIzquierdo {
		d, mueve = min(d, tope), [2]int{0, 3}
	} else {
		d = max(d, -tope)
	}
	for _, i := range mueve {
		q[i][0] += d * ux
		q[i][1] += d * uy
	}
}

// puntosEnSVG son esos puntos del PDF, donde se ven en la hoja.
func puntosEnSVG(pag Pagina, puntos [][2]float64) [][2]float64 {
	out := make([][2]float64, len(puntos))
	for i, q := range puntos {
		out[i][0], out[i][1] = ASVG(pag, q[0], q[1])
	}
	return out
}

// cajaEnPDF es esa caja de la hoja, en el PDF.
func cajaEnPDF(pag Pagina, c CajaSVG) Rect {
	return rectPDF(pag, Gesto{Desde: [2]float64{c.X, c.Y}, Hasta: [2]float64{c.X + c.Ancho, c.Y + c.Alto}})
}

// margenMarco es lo que el marco se sale de la caja de lo elegido, en píxeles: sitio para
// los tiradores, y una nota de veinte puntos se coge mejor con él.
const margenMarco float32 = 10

// ladoConTiradores es lo más corto que se ve un lado con un tirador en medio, en píxeles.
const ladoConTiradores = 36

// cogible es lo que se elige en una página para moverlo, estirarlo o cambiarlo: un
// comentario, un campo, unas imágenes o unos textos.
type cogible struct {
	rect Rect
	// puntos son los de una línea, en el PDF; con cerrada, vuelve a su principio.
	puntos  [][2]float64
	cerrada bool
	// trazado son los segmentos editables de una forma, en puntos del PDF (porTrazado).
	trazado []motor.SegmentoDeTrazado
	asas    tiradoresDe
	// quieto no se mueve, y bloqueado ni siquiera se quita.
	quieto, bloqueado bool
	// proporcion: un sello o una firma estirados de un lado ya no son los mismos.
	proporcion bool
	// lados: se estira también por los lados, y entonces no la guarda.
	lados bool
	// entera, si se está recortando, es la caja que tendría sin recortes: lo que se mueve y se
	// estira es lo que se ve de él, y no él.
	entera *Rect
	// nombre es cómo se anuncia y teclas, con cuáles se mueve.
	nombre, teclas string

	// partes son, en el SVG, los que lleva dentro si son varios: se ve cuáles y van con él.
	partes []CajaSVG

	cambiar func(cambio map[string]any, hecho func(bool))
	borrar  func()
	abrir   func()
	soltar  func()
	// pulsar es un clic, doble o suelto, dentro del marco, y teclear, una letra. Sin ellos, no
	// hacen nada.
	pulsar  func(Gesto)
	teclear func(rune)
	// alCoger avisa de que empieza a moverse, o de que se ha dejado donde estaba.
	alCoger func()
}

// abarcar pone el marco de varios: los rodea a todos, y no se estira.
func (c *cogible) abarcar(pag Pagina, rects []Rect) {
	c.partes, c.asas, c.rect = make([]CajaSVG, len(rects)), sinTiradores, rects[0]
	for i, r := range rects {
		c.partes[i], c.rect = RectEnSVG(pag, r), juntas(c.rect, r)
	}
}

// llevados es adónde van con él al moverlo hasta ahí: todos lo mismo.
func (c *cogible) llevados(rects []Rect, hasta Rect) []Rect {
	dx, dy, out := hasta[0]-c.rect[0], hasta[1]-c.rect[1], slices.Clone(rects)
	for i, r := range out {
		out[i] = Rect{r[0] + dx, r[1] + dy, r[2] + dx, r[3] + dy}
	}
	return out
}

// marcoMovil es lo elegido: su contorno y sus tiradores. Se arrastra, y con el teclado las
// flechas lo mueven y Ctrl con ellas lo estira.
type marcoMovil struct {
	widget.BaseWidget
	cogible
	p *Pantalla
	h *Hoja
	// opciones es lo que se le puede hacer, junto a él.
	opciones fyne.CanvasObject

	// Lo arrastrado, en puntos: el tirador (-1, el objeto entero) y cuánto. crudo es lo que ha
	// corrido el puntero, sin lo que lo llevan las guías.
	cogido  bool
	tirador int
	dx, dy  float64
	crudo   [2]float64
	// porTeclado: se movió con las flechas y se guarda al soltar el foco o al parar.
	porTeclado int
	enfocado   bool
	// pulsado es cuándo se pulsó la última vez: el doble clic no se le pide a Fyne porque
	// retrasaría todos los demás.
	pulsado time.Time
}

var (
	_ fyne.Draggable     = (*marcoMovil)(nil)
	_ fyne.Tappable      = (*marcoMovil)(nil)
	_ fyne.Focusable     = (*marcoMovil)(nil)
	_ desktop.Cursorable = (*marcoMovil)(nil)
)

func (p *Pantalla) nuevoMarco(h *Hoja, c cogible, opciones fyne.CanvasObject) *marcoMovil {
	m := &marcoMovil{p: p, h: h, cogible: c, opciones: opciones}
	m.ExtendBaseWidget(m)
	return m
}

// marcoPara es el marco de lo elegido si está en esa hoja; nil si no.
func (p *Pantalla) marcoPara(h *Hoja) *marcoMovil {
	switch p.barra.Herramienta {
	case CampoNuevo:
		return p.marcoDeCampos(h)
	case EditarImagenes:
		return p.marcoDeObjetos(&p.puestas, h)
	case EditarObjetos:
		return p.marcoDeObjetos(&p.objetos, h)
	case EditarTexto:
		return p.marcoDeTextos(h)
	case PonerMultimedia:
		return p.marcoDeMedio(h)
	default:
		return p.marcoDeComentarios(h)
	}
}

// ponerMarcos lleva a cada hoja el marco de lo elegido, o el texto que se escribe.
func (p *Pantalla) ponerMarcos() {
	if len(p.comentarios)+len(p.campos)+len(p.puestas.elegidas.ids)+len(p.objetos.elegidas.ids) == 0 {
		p.elegirVarios = false
	}
	for _, h := range p.hojas {
		h.PonerEscritura(p.escrituraDe(h))
		h.PonerMarco(p.marcoPara(h))
		if h.objetos != nil {
			h.objetos.Refresh()
		}
	}
}

// esRaya: tan fina que las esquinas de un lado y del otro caerían en el mismo sitio. Se tira
// solo de las puntas.
func (m *marcoMovil) esRaya() bool {
	c, z := RectEnSVG(m.h.pagina, m.rect), m.h.zoom
	return m.asas == porEsquinas && m.lados && min(c.Ancho, c.Alto)*z < 12 && max(c.Ancho, c.Alto)*z >= ladoConTiradores
}

func (m *marcoMovil) fijo() bool { return m.quieto || m.bloqueado || m.p.Trabajando }

// comoQueda es la caja y los puntos con lo arrastrado, en el SVG de la página.
func (m *marcoMovil) comoQueda() (CajaSVG, [][2]float64) {
	pag := m.h.pagina
	caja, puntos := RectEnSVG(pag, m.rect), puntosEnSVG(pag, m.puntos)
	if !m.cogido {
		return caja, puntos
	}
	if m.tirador >= 0 && m.asas == porPuntos {
		if m.tirador < len(puntos) {
			puntos[m.tirador][0] += m.dx
			puntos[m.tirador][1] += m.dy
		}
		return caja, puntos
	}
	if m.tirador >= 0 && m.asas == porLados {
		estirarColumna(puntos, m.tirador, m.dx, m.dy)
		return caja, puntos
	}
	nueva := moverCaja(pag, caja, m.dx, m.dy)
	if m.entera != nil {
		nueva = recortarCaja(RectEnSVG(pag, *m.entera), caja, m.tirador, m.dx, m.dy)
	} else if m.tirador >= 0 {
		nueva = estirarCaja(caja, m.tirador, m.dx, m.dy, m.proporcion && !m.esRaya())
	}
	for i := range puntos {
		puntos[i][0] += nueva.X - caja.X
		puntos[i][1] += nueva.Y - caja.Y
	}
	return nueva, puntos
}

// asaDeTrazado señala un punto movible (vértice o control Bézier) de un SegmentoDeTrazado.
type asaDeTrazado struct {
	seg, pt   int
	esControl bool
}

func clonarTrazado(segs []motor.SegmentoDeTrazado) []motor.SegmentoDeTrazado {
	out := make([]motor.SegmentoDeTrazado, len(segs))
	for i, s := range segs {
		out[i] = motor.SegmentoDeTrazado{Op: s.Op, Puntos: slices.Clone(s.Puntos)}
	}
	return out
}

func asasDeTrazado(segs []motor.SegmentoDeTrazado) []asaDeTrazado {
	var out []asaDeTrazado
	for i, s := range segs {
		switch s.Op {
		case "m", "l":
			if len(s.Puntos) >= 1 {
				out = append(out, asaDeTrazado{seg: i, pt: 0})
			}
		case "c":
			if len(s.Puntos) >= 3 {
				out = append(out,
					asaDeTrazado{seg: i, pt: 0, esControl: true},
					asaDeTrazado{seg: i, pt: 1, esControl: true},
					asaDeTrazado{seg: i, pt: 2},
				)
			}
		}
	}
	return out
}

func (m *marcoMovil) trazadoEnSVG(conArrastre bool) []motor.SegmentoDeTrazado {
	pag := m.h.pagina
	out := make([]motor.SegmentoDeTrazado, len(m.trazado))
	for i, s := range m.trazado {
		pts := make([][2]float64, len(s.Puntos))
		for j, p := range s.Puntos {
			pts[j][0], pts[j][1] = ASVG(pag, p[0], p[1])
		}
		out[i] = motor.SegmentoDeTrazado{Op: s.Op, Puntos: pts}
	}
	if conArrastre && m.cogido && m.tirador >= 0 {
		if asas := asasDeTrazado(out); m.tirador < len(asas) {
			a := asas[m.tirador]
			out[a.seg].Puntos[a.pt][0] += m.dx
			out[a.seg].Puntos[a.pt][1] += m.dy
		}
	}
	return out
}

func puntosDeAsas(segs []motor.SegmentoDeTrazado, asas []asaDeTrazado) [][2]float64 {
	out := make([][2]float64, len(asas))
	for i, a := range asas {
		out[i] = segs[a.seg].Puntos[a.pt]
	}
	return out
}

// contorno es lo que ocupa el marco, en el SVG.
func (m *marcoMovil) contorno() CajaSVG {
	if m.asas == porTrazado && len(m.trazado) > 0 {
		c := RectEnSVG(m.h.pagina, m.rect)
		x0, y0, x1, y1 := c.X, c.Y, c.X+c.Ancho, c.Y+c.Alto
		for _, q := range puntosDeAsas(m.trazadoEnSVG(true), asasDeTrazado(m.trazado)) {
			x0, y0, x1, y1 = min(x0, q[0]), min(y0, q[1]), max(x1, q[0]), max(y1, q[1])
		}
		return CajaSVG{X: x0, Y: y0, Ancho: x1 - x0, Alto: y1 - y0}
	}
	caja, puntos := m.comoQueda()
	if len(puntos) < 2 {
		return caja
	}
	x0, y0, x1, y1 := puntos[0][0], puntos[0][1], puntos[0][0], puntos[0][1]
	for _, q := range puntos {
		x0, y0, x1, y1 = min(x0, q[0]), min(y0, q[1]), max(x1, q[0]), max(y1, q[1])
	}
	return CajaSVG{X: x0, Y: y0, Ancho: x1 - x0, Alto: y1 - y0}
}

// mangos son los sitios de los tiradores, en el SVG.
func (m *marcoMovil) mangos() [][2]float64 {
	caja, puntos := m.comoQueda()
	switch {
	case m.fijo():
		return nil
	case m.asas == porTrazado:
		return puntosDeAsas(m.trazadoEnSVG(true), asasDeTrazado(m.trazado))
	case m.asas == porPuntos:
		return puntos
	case m.asas == porLados:
		medio := func(a, b [2]float64) [2]float64 { return [2]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2} }
		return [][2]float64{medio(puntos[1], puntos[2]), medio(puntos[3], puntos[0])}
	case m.asas == porEsquinas:
		x1, y1 := caja.X+caja.Ancho, caja.Y+caja.Alto
		x, y := caja.X+caja.Ancho/2, caja.Y+caja.Alto/2
		if max(caja.Ancho, caja.Alto)*m.h.zoom < 12 {
			return nil // lo taparían, y no habría de dónde moverlo
		}
		if m.esRaya() {
			if caja.Ancho > caja.Alto {
				return [][2]float64{{caja.X, y}, {x1, y}}
			}
			return [][2]float64{{x, caja.Y}, {x, y1}}
		}
		out := [][2]float64{{caja.X, caja.Y}, {x1, caja.Y}, {x1, y1}, {caja.X, y1}}
		// Los de los lados, donde caben.
		if m.lados && min(caja.Ancho, caja.Alto)*m.h.zoom >= ladoConTiradores {
			out = append(out, [2]float64{x, caja.Y}, [2]float64{x1, y}, [2]float64{x, y1}, [2]float64{caja.X, y})
		}
		return out
	}
	return nil
}

// cualEs es de qué tira el mango i, como lo cuenta [estirarCaja] o, en un texto, [estirarColumna].
func (m *marcoMovil) cualEs(i int) int {
	switch c := RectEnSVG(m.h.pagina, m.rect); {
	case m.asas == porLados:
		return [2]int{ladoDerecho, ladoIzquierdo}[i]
	case !m.esRaya():
		return i
	case c.Ancho > c.Alto:
		return [2]int{7, 5}[i]
	}
	return [2]int{4, 6}[i]
}

// radioDeMango es a cuánto se coge uno, en píxeles. En lo pequeño, menos: si no, no quedaría de
// dónde moverlo.
func (m *marcoMovil) radioDeMango() float64 {
	const radio = 12
	if m.asas != porEsquinas {
		return radio
	}
	c := m.contorno()
	lado := min(c.Ancho, c.Alto)
	if m.esRaya() {
		lado = max(c.Ancho, c.Alto)
	}
	return max(5, min(radio, lado*m.h.zoom/3))
}

// colocar pone el marco, y sus opciones por encima o por debajo, en la hoja.
func (m *marcoMovil) colocar() {
	c, z := m.contorno(), m.h.zoom
	m.Move(fyne.NewPos(float32(c.X*z)-margenMarco, float32(c.Y*z)-margenMarco))
	m.Resize(fyne.NewSize(float32(c.Ancho*z)+2*margenMarco, float32(c.Alto*z)+2*margenMarco))
	m.opcionesALaVista()
}

// colocarOpciones las pone por encima de esa caja, o por debajo si no caben.
func (h *Hoja) colocarOpciones(opciones fyne.CanvasObject, c CajaSVG) {
	z, t := h.zoom, opciones.MinSize()
	ancho, _ := MedidaPapel(h.pagina, z)
	y := float32(c.Y*z) - t.Height - margenMarco
	if y < 0 {
		y = float32((c.Y+c.Alto)*z) + margenMarco
	}
	opciones.Move(fyne.NewPos(max(min(float32(c.X*z), ancho-t.Width), 0), y))
	opciones.Resize(t)
}

// opcionesALaVista las pone junto al marco. De algo alto, ese extremo puede no verse: se quedan
// donde se vean mientras se vea lo elegido, y sin salirse de la hoja.
func (m *marcoMovil) opcionesALaVista() {
	c, z, d := m.contorno(), m.h.zoom, m.p.desplazar
	if m.entera != nil { // sin tapar lo que se puede destapar
		c = RectEnSVG(m.h.pagina, *m.entera)
	}
	m.h.colocarOpciones(m.opciones, c)
	arriba, abajo, alto := float32(c.Y*z), float32((c.Y+c.Alto)*z), m.opciones.Size().Height
	if d == nil || abajo-arriba <= 3*alto {
		return
	}
	en := m.opciones.Position()
	desde, hasta := en.Y, abajo-alto
	if en.Y > arriba {
		_, hoja := MedidaPapel(m.h.pagina, z)
		desde, hasta = arriba, min(en.Y, hoja-alto)
	}
	seVe := d.Offset.Y - m.h.Position().Y + margenMarco
	en.Y = max(min(en.Y, seVe+d.Size().Height-alto-2*margenMarco), seVe)
	en.Y = max(min(en.Y, hasta), desde)
	m.opciones.Move(en)
}

// seguir lleva el objeto con un gesto que empezó sobre él, y al acabar lo guarda.
func (m *marcoMovil) seguir(g Gesto, fin bool) {
	if m == nil {
		return
	}
	m.arrastrar(-1, g.Hasta[0]-g.Desde[0], g.Hasta[1]-g.Desde[1])
	if fin {
		m.guardar(false)
		m.tomarFoco()
	}
}

func (m *marcoMovil) llevar(tirador int, dx, dy float64) {
	if m.fijo() || m.asas == porTrazado && tirador < 0 {
		return
	}
	antes := m.cogido
	m.cogido, m.tirador, m.dx, m.dy, m.crudo = true, tirador, dx, dy, [2]float64{dx, dy}
	m.colocar()
	m.Refresh()
	if !antes && m.alCoger != nil {
		m.alCoger()
	}
}

// arrastrar es llevar con la mano: cae en las guías y en la cuadrícula, entero por cualquiera
// de sus bordes y, tirando de él, por el tirador.
func (m *marcoMovil) arrastrar(tirador int, dx, dy float64) {
	if m.fijo() || m.asas == porTrazado && tirador < 0 {
		return
	}
	cogido := m.cogido
	m.cogido = false // los puntos de donde está ahora
	puntos := puntosEnSVG(m.h.pagina, m.puntos)
	if c := RectEnSVG(m.h.pagina, m.rect); len(puntos) == 0 {
		puntos = [][2]float64{{c.X, c.Y}, {c.X + c.Ancho, c.Y + c.Alto}}
	}
	if q := m.mangos(); tirador >= 0 && tirador < len(q) {
		puntos = [][2]float64{q[tirador]}
	}
	for i := range puntos {
		puntos[i][0] += dx
		puntos[i][1] += dy
	}
	m.cogido = cogido
	x, y := m.h.iman.corre(m.h.zoom, puntos...)
	m.llevar(tirador, dx+x, dy+y)
	m.crudo = [2]float64{dx, dy}
}

func (m *marcoMovil) dejar() {
	m.cogido, m.dx, m.dy, m.crudo, m.porTeclado = false, 0, 0, [2]float64{}, 0
	m.colocar()
	m.Refresh()
	if m.alCoger != nil {
		m.alCoger()
	}
}

// sigueIgual: estaba contra el borde de la hoja y no había adónde llevarlo.
func (m *marcoMovil) sigueIgual() bool {
	const nada = 1e-6 // de restar con decimales
	if m.asas == porTrazado {
		asas := asasDeTrazado(m.trazado)
		antes := puntosDeAsas(m.trazadoEnSVG(false), asas)
		despues := puntosDeAsas(m.trazadoEnSVG(true), asas)
		return slices.EqualFunc(antes, despues, func(a, b [2]float64) bool {
			return math.Abs(a[0]-b[0]) < nada && math.Abs(a[1]-b[1]) < nada
		})
	}
	antes := puntosEnSVG(m.h.pagina, m.puntos)
	caja, puntos := m.comoQueda()
	c := RectEnSVG(m.h.pagina, m.rect)
	antes = append(antes, [2]float64{c.X, c.Y}, [2]float64{c.Ancho, c.Alto})
	puntos = append(puntos, [2]float64{caja.X, caja.Y}, [2]float64{caja.Ancho, caja.Alto})
	return slices.EqualFunc(antes, puntos, func(a, b [2]float64) bool {
		return math.Abs(a[0]-b[0]) < nada && math.Abs(a[1]-b[1]) < nada
	})
}

// guardar manda lo arrastrado. Un clic mueve algún punto sin querer: por debajo de dos no
// es arrastrar, salvo con las flechas.
func (m *marcoMovil) guardar(conTeclado bool) {
	if !m.cogido || !conTeclado && math.Abs(m.dx) < 2 && math.Abs(m.dy) < 2 || m.sigueIgual() {
		m.dejar()
		return
	}
	m.porTeclado = 0
	m.cambiar(m.cambio(), func(hecho bool) {
		if !hecho {
			m.dejar()
		}
	})
}

// cambio es lo arrastrado como lo espera el motor, en coordenadas del PDF.
func (m *marcoMovil) cambio() map[string]any {
	pag := m.h.pagina
	if m.asas == porTrazado {
		segs := m.trazadoEnSVG(true)
		for i := range segs {
			for j, q := range segs[i].Puntos {
				segs[i].Puntos[j][0], segs[i].Puntos[j][1] = APDF(pag, q[0], q[1])
			}
		}
		return map[string]any{"trazado": segs}
	}
	caja, puntos := m.comoQueda()
	if m.entera != nil {
		return map[string]any{"recorte": cajaEnPDF(pag, caja)}
	}
	if m.tirador < 0 || m.asas == porEsquinas {
		return map[string]any{"rect": cajaEnPDF(pag, caja)}
	}
	lista := make([][2]float64, len(puntos))
	for i, q := range puntos {
		lista[i][0], lista[i][1] = APDF(pag, q[0], q[1])
	}
	if m.asas == porLados {
		return map[string]any{
			"mover": [2]float64{lista[0][0] - m.puntos[0][0], lista[0][1] - m.puntos[0][1]},
			"ancho": math.Hypot(lista[1][0]-lista[0][0], lista[1][1]-lista[0][1]),
		}
	}
	return map[string]any{"puntos": lista}
}

// Dragged coge el tirador que haya donde empieza, o el objeto entero.
func (m *marcoMovil) Dragged(e *fyne.DragEvent) {
	if m.fijo() {
		return
	}
	z := m.h.zoom
	if !m.cogido {
		m.tirador = m.tiradorEn(e.Position.Subtract(e.Dragged))
	}
	m.arrastrar(m.tirador, m.crudo[0]+float64(e.Dragged.DX)/z, m.crudo[1]+float64(e.Dragged.DY)/z)
}

// DragEnd lo guarda donde se suelta.
func (m *marcoMovil) DragEnd() { m.guardar(false) }

// CancelarArrastre lo deja donde estaba.
func (m *marcoMovil) CancelarArrastre() { m.dejar() }

// SinAtras: lo elegido se mueve también si está pegado al borde.
func (m *marcoMovil) SinAtras() bool { return !m.fijo() }

// tiradorEn es el que hay en ese punto del marco, el más cercano; -1, ninguno.
func (m *marcoMovil) tiradorEn(pos fyne.Position) int {
	c, z, cual, cerca := m.contorno(), m.h.zoom, -1, m.radioDeMango()
	x, y := float64(pos.X+m.Position().X)/z, float64(pos.Y+m.Position().Y)/z
	fuera := x < c.X || y < c.Y || x > c.X+c.Ancho || y > c.Y+c.Alto
	if fuera && ui.EsTactil() && !m.esRaya() {
		cerca = float64(ui.SueloTactilBarra) / 2 // por fuera no quita sitio de donde moverlo
	}
	for i, q := range m.mangos() {
		if d := math.Hypot(q[0]-x, q[1]-y) * z; d <= cerca {
			cual, cerca = m.cualEs(i), d
		}
	}
	return cual
}

// Tapped le da el teclado, y a quien lo puso, el clic.
func (m *marcoMovil) Tapped(e *fyne.PointEvent) {
	m.tomarFoco()
	if m.pulsar == nil || m.h.zoom <= 0 {
		return
	}
	q := [2]float64{float64(e.Position.X+m.Position().X) / m.h.zoom, float64(e.Position.Y+m.Position().Y) / m.h.zoom}
	g := Gesto{Desde: q, Hasta: q}
	if time.Since(m.pulsado) < plazoDoble {
		g.Clics = 2
	}
	m.pulsado = time.Now()
	m.pulsar(g)
}

// plazoDoble es lo que puede tardar el segundo clic.
const plazoDoble = 500 * time.Millisecond

// tomarFoco pregunta por la ventana de la pantalla: la suya no se sabe hasta que se pinta.
func (m *marcoMovil) tomarFoco() {
	if m == nil {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(m.p.raiz); c != nil {
		c.Focus(m)
	}
}

func (m *marcoMovil) Cursor() desktop.Cursor {
	if m.fijo() {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (m *marcoMovil) FocusGained() { m.enfocado = true }

// FocusLost guarda lo movido con las flechas.
func (m *marcoMovil) FocusLost() {
	m.enfocado = false
	if m.porTeclado > 0 {
		m.guardar(true)
	}
}

// TypedRune empieza a escribir, si es de lo que se escribe.
func (m *marcoMovil) TypedRune(r rune) {
	if m.teclear != nil {
		m.teclear(r)
	}
}

// luego corre lo que espera a que se deje de mover con las flechas; las pruebas lo cambian.
var luego = func(f func()) { time.AfterFunc(700*time.Millisecond, func() { fyne.Do(f) }) }

// conControl dice si Ctrl (o Cmd) está pulsada; en el móvil, nunca. Las pruebas lo cambian.
var conControl = func() bool {
	dr, ok := fyne.CurrentApp().Driver().(desktop.Driver)
	return ok && dr.CurrentKeyModifiers()&fyne.KeyModifierShortcutDefault != 0
}

// TypedKey mueve con las flechas (de diez con Mayúsculas), estira con Ctrl y quita con Supr.
func (m *marcoMovil) TypedKey(e *fyne.KeyEvent) {
	flecha, esFlecha := map[fyne.KeyName][2]float64{
		fyne.KeyLeft: {-1, 0}, fyne.KeyRight: {1, 0}, fyne.KeyUp: {0, -1}, fyne.KeyDown: {0, 1},
	}[e.Name]
	switch {
	case esFlecha && !m.fijo() && m.asas != porTrazado:
		m.moverConFlecha(flecha)
	case e.Name == fyne.KeyDelete || e.Name == fyne.KeyBackspace:
		if !m.bloqueado && !m.p.Trabajando {
			m.borrar()
		}
	case e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter || e.Name == fyne.KeySpace && m.teclear == nil:
		m.abrir()
	case e.Name == fyne.KeyEscape:
		m.soltar()
	default:
		teclaAjena(m.p, m, e)
	}
}

func (m *marcoMovil) moverConFlecha(flecha [2]float64) {
	tirador, paso := -1, 1.0
	if mayusculas() {
		paso = 10
	}
	if conControl() && m.asas == porEsquinas {
		tirador = 2
	}
	if conControl() && m.asas == porLados {
		// A lo largo del texto: a la derecha y abajo crece, vaya hacia donde vaya.
		tirador, flecha = ladoDerecho, m.haciaDondeVa(flecha[0]+flecha[1])
	}
	if m.cogido && m.tirador != tirador {
		m.dx, m.dy = 0, 0
	}
	m.porTeclado++
	turno := m.porTeclado
	m.llevar(tirador, m.dx+flecha[0]*paso, m.dy+flecha[1]*paso)
	luego(func() {
		if m.porTeclado == turno {
			m.guardar(true)
		}
	})
}

// haciaDondeVa es ese paso en el rumbo de su texto.
func (m *marcoMovil) haciaDondeVa(paso float64) [2]float64 {
	q := puntosEnSVG(m.h.pagina, m.puntos)
	sen, cos := math.Sincos(math.Atan2(q[1][1]-q[0][1], q[1][0]-q[0][0]))
	return [2]float64{paso * cos, paso * sen}
}

// AccessibilityLabel dice qué es y con qué teclas se mueve.
func (m *marcoMovil) AccessibilityLabel() string {
	if m.fijo() {
		return m.nombre
	}
	return m.nombre + ". " + m.teclas
}

func (m *marcoMovil) CreateRenderer() fyne.WidgetRenderer {
	r := &marcoRenderer{m: m}
	r.Refresh()
	return r
}

// loRecortado es, a oscuras, lo que no se ve de lo que se está recortando.
func (m *marcoMovil) loRecortado(en func([2]float64) fyne.Position) []fyne.CanvasObject {
	if m.entera == nil {
		return nil
	}
	e, c := RectEnSVG(m.h.pagina, *m.entera), m.contorno()
	abajo, derecha := c.Y+c.Alto, c.X+c.Ancho
	velo := tema.Color("overlay", sobreElPapel(m.h.papel, tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	var out []fyne.CanvasObject
	for _, s := range []CajaSVG{
		{X: e.X, Y: e.Y, Ancho: e.Ancho, Alto: c.Y - e.Y},
		{X: e.X, Y: abajo, Ancho: e.Ancho, Alto: e.Y + e.Alto - abajo},
		{X: e.X, Y: c.Y, Ancho: c.X - e.X, Alto: c.Alto},
		{X: derecha, Y: c.Y, Ancho: e.X + e.Ancho - derecha, Alto: c.Alto},
	} {
		if s.Ancho <= 0 || s.Alto <= 0 {
			continue
		}
		q := canvas.NewRectangle(velo)
		q.Move(en([2]float64{s.X, s.Y}))
		q.Resize(fyne.NewSize(float32(s.Ancho*m.h.zoom), float32(s.Alto*m.h.zoom)))
		out = append(out, q)
	}
	return out
}

type marcoRenderer struct {
	m    *marcoMovil
	objs []fyne.CanvasObject
}

func (r *marcoRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *marcoRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *marcoRenderer) Destroy()                     {}
func (r *marcoRenderer) Layout(fyne.Size)             { r.rehacer() }
func (r *marcoRenderer) Refresh() {
	r.rehacer()
	canvas.Refresh(r.m)
}

func (r *marcoRenderer) rehacer() {
	m := r.m
	v := sobreElPapel(m.h.papel, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	acento, z := m.h.papel.acento(), m.h.zoom
	c := m.contorno()
	en := func(q [2]float64) fyne.Position {
		return fyne.NewPos(float32((q[0]-c.X)*z)+margenMarco, float32((q[1]-c.Y)*z)+margenMarco)
	}
	r.objs = r.objs[:0]
	if m.asas == porTrazado && len(m.trazado) > 0 {
		r.rehacerTrazado(v, acento, en)
		return
	}
	if _, puntos := m.comoQueda(); len(puntos) > 1 {
		if m.cerrada {
			puntos = append(puntos, puntos[0])
		}
		for i := 1; i < len(puntos); i++ {
			l := canvas.NewLine(acento)
			l.StrokeWidth, l.Position1, l.Position2 = 1.5, en(puntos[i-1]), en(puntos[i])
			r.objs = append(r.objs, l)
		}
	} else {
		q := canvas.NewRectangle(color.Transparent)
		q.StrokeColor, q.StrokeWidth = acento, 1.5
		q.Move(fyne.NewPos(margenMarco, margenMarco))
		q.Resize(fyne.NewSize(float32(c.Ancho*z), float32(c.Alto*z)))
		r.objs = append(r.objs, q)
	}
	r.objs = append(r.objs, m.loRecortado(en)...)
	antes := RectEnSVG(m.h.pagina, m.rect)
	for _, s := range m.partes {
		q := canvas.NewRectangle(color.NRGBA{R: acento.R, G: acento.G, B: acento.B, A: 60})
		q.StrokeColor, q.StrokeWidth = acento, 1.5
		q.Move(en([2]float64{s.X + c.X - antes.X, s.Y + c.Y - antes.Y}))
		q.Resize(fyne.NewSize(float32(s.Ancho*z), float32(s.Alto*z)))
		r.objs = append(r.objs, q)
	}
	for _, q := range m.mangos() {
		o := canvas.NewCircle(tema.Color("surface", v))
		o.StrokeColor, o.StrokeWidth = acento, 1.5
		o.Move(en(q).SubtractXY(5, 5))
		o.Resize(fyne.NewSize(10, 10))
		r.objs = append(r.objs, o)
	}
}

// rehacerTrazado dibuja el trazado de una forma con sus curvas, sus líneas tangentes y sus
// tiradores (vértices cuadrados y controles Bézier circulares).
func (r *marcoRenderer) rehacerTrazado(v tema.Variante, acento color.NRGBA, en func([2]float64) fyne.Position) {
	segs := r.m.trazadoEnSVG(true)
	tangente := tema.Color("text-muted", v)
	linea := func(a, b [2]float64, col color.Color, grosor float32) {
		l := canvas.NewLine(col)
		l.StrokeWidth, l.Position1, l.Position2 = grosor, en(a), en(b)
		r.objs = append(r.objs, l)
	}
	var inicio, actual [2]float64
	hayActual := false
	for _, s := range segs {
		switch s.Op {
		case "m":
			if len(s.Puntos) >= 1 {
				inicio, actual, hayActual = s.Puntos[0], s.Puntos[0], true
			}
		case "l":
			if hayActual && len(s.Puntos) >= 1 {
				linea(actual, s.Puntos[0], acento, 1.5)
				actual = s.Puntos[0]
			}
		case "c":
			if hayActual && len(s.Puntos) >= 3 {
				c1, c2, fin := s.Puntos[0], s.Puntos[1], s.Puntos[2]
				linea(actual, c1, tangente, 1)
				linea(fin, c2, tangente, 1)
				prev := actual
				for _, q := range muestrearBezier(actual, c1, c2, fin, 16) {
					linea(prev, q, acento, 1.5)
					prev = q
				}
				actual = fin
			}
		case "h":
			if hayActual {
				linea(actual, inicio, acento, 1.5)
				actual = inicio
			}
		}
	}
	if r.m.fijo() {
		return
	}
	superficie := tema.Color("surface", v)
	for _, a := range asasDeTrazado(segs) {
		q := segs[a.seg].Puntos[a.pt]
		if a.esControl {
			o := canvas.NewCircle(superficie)
			o.StrokeColor, o.StrokeWidth = tangente, 1.5
			o.Move(en(q).SubtractXY(4, 4))
			o.Resize(fyne.NewSize(8, 8))
			r.objs = append(r.objs, o)
		} else {
			o := canvas.NewRectangle(superficie)
			o.StrokeColor, o.StrokeWidth = acento, 2
			o.Move(en(q).SubtractXY(4.5, 4.5))
			o.Resize(fyne.NewSize(9, 9))
			r.objs = append(r.objs, o)
		}
	}
}

func muestrearBezier(p0, c1, c2, p3 [2]float64, pasos int) [][2]float64 {
	out := make([][2]float64, pasos)
	for i := 1; i <= pasos; i++ {
		t := float64(i) / float64(pasos)
		u := 1 - t
		b0, b1, b2, b3 := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		out[i-1] = [2]float64{
			b0*p0[0] + b1*c1[0] + b2*c2[0] + b3*p3[0],
			b0*p0[1] + b1*c1[1] + b2*c2[1] + b3*p3[1],
		}
	}
	return out
}
