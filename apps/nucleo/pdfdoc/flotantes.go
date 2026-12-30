// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"slices"
	"strings"
)

// Lo que el texto rodea: un cuadro de texto o una imagen a un lado, como un `float` de CSS. Y la caja
// de un bloque, con su relleno, su borde y su fondo, que se queda abierta por donde la parte la página.

// Flota es a qué lado va lo que el texto rodea.
type Flota int

// SinFlotar es ir en su renglón.
const (
	SinFlotar Flota = iota
	FlotaIzquierda
	FlotaDerecha
)

// aireImagen es lo que separa del texto una imagen que flota, al lado y debajo.
const aireImagen = 10.5

// flotante es el hueco que ocupa algo que flota, con sus márgenes; la y, hacia abajo.
type flotante struct {
	derecha        bool
	x0, x1, y0, y1 float64
}

// flotantes son los de una columna de texto.
type flotantes []flotante

// toca dice si algo de ese alto que empieza en y se encuentra con el flotante.
func (f flotante) toca(y, alto float64) bool {
	return y < f.y1 && (y >= f.y0 || y+alto > f.y0+0.01)
}

// franja es lo que dejan libre de [izq, der) a algo de ese alto que empieza en y.
func (fl flotantes) franja(y, alto, izq, der float64) (a, b float64) {
	for _, f := range fl {
		switch {
		case !f.toca(y, alto):
		case f.derecha:
			der = min(der, f.x0)
		default:
			izq = max(izq, f.x1)
		}
	}
	return izq, der
}

// sigue es dónde acaba el primero de los que toca algo de ese alto; donde empieza, si no toca ninguno.
func (fl flotantes) sigue(y, alto float64) float64 {
	abajo := y
	for _, f := range fl {
		if f.toca(y, alto) && (abajo == y || f.y1 < abajo) {
			abajo = f.y1
		}
	}
	return abajo
}

// fondo es hasta dónde llega el más bajo.
func (fl flotantes) fondo() float64 {
	y := 0.0
	for _, f := range fl {
		y = max(y, f.y1)
	}
	return y
}

// poner deja algo de ese tamaño en el primer sitio en el que cabe desde esa altura.
func (fl *flotantes) poner(lado Flota, ancho, alto, y, izq, der float64) flotante {
	a, b := fl.franja(y, alto, izq, der)
	for b-a < ancho {
		sigue := fl.sigue(y, alto)
		if sigue <= y {
			break
		}
		y = sigue
		a, b = fl.franja(y, alto, izq, der)
	}
	f := flotante{derecha: lado == FlotaDerecha, x0: a, x1: a + ancho, y0: y, y1: y + alto}
	if f.derecha {
		f.x0, f.x1 = b-ancho, b
	}
	*fl = append(*fl, f)
	return f
}

// rodeo es por dónde va un párrafo mientras se reparte en renglones al lado de lo que flota.
type rodeo struct {
	*flotantes
	x, ancho float64             // la caja del párrafo
	y        float64             // el borde de arriba del renglón en curso
	alto     func(linea) float64 // lo que mide uno
}

// imagenPuesta es una que flota: su borde izquierdo, y el de arriba desde el del renglón en el que está.
type imagenPuesta struct {
	*imagenLay
	x, y float64
}

func hayFlotantes(frs []Fragmento) bool {
	return slices.ContainsFunc(frs, func(f Fragmento) bool { return f.Imagen != nil && f.Imagen.Flota != SinFlotar })
}

// rompedor reparte un párrafo en renglones.
type rompedor struct {
	out        []linea
	cur        linea
	tam, ancho float64 // el cuerpo, y lo que cabe en el renglón en curso
	al         *rodeo  // nil si no hay nada al lado
	esperan    []*imagenLay
	pend       []pieza // los espacios que hay detrás de lo escrito: solo se ponen si cabe lo que sigue
	pendW      float64
}

// pasar acaba el renglón en curso.
func (r *rompedor) pasar() {
	if r.al != nil {
		r.al.y += r.al.alto(r.cur)
	}
	r.out, r.cur = append(r.out, r.cur), linea{}
	r.pend, r.pendW = nil, 0 // los espacios del corte se pierden
	r.abrir()
}

// abrir empieza un renglón, con las imágenes que no cabían al lado del anterior.
func (r *rompedor) abrir() {
	if r.al == nil {
		return
	}
	for _, im := range r.esperan {
		r.poner(im)
	}
	r.esperan = nil
	r.acotar()
}

// acotar mira lo que tiene libre el renglón.
func (r *rompedor) acotar() {
	a, b := r.al.franja(r.al.y, r.al.alto(linea{}), r.al.x, r.al.x+r.al.ancho)
	r.cur.rodea, r.cur.entra, r.cur.cabe, r.ancho = true, a-r.al.x, b-a, b-a
}

// bajar lleva el renglón, aún vacío, debajo de lo que lo estrecha, si hay algo.
func (r *rompedor) bajar() bool {
	if r.al == nil {
		return false
	}
	sigue := r.al.sigue(r.al.y, r.al.alto(linea{}))
	if sigue <= r.al.y {
		return false
	}
	r.cur.baja += sigue - r.al.y
	r.al.y = sigue
	r.acotar()
	return true
}

// flotar pone una imagen al lado del renglón o, si con lo que lleva escrito no cabe, del siguiente.
func (r *rompedor) flotar(im *imagenLay, espacio float64) {
	if len(r.cur.piezas) > 0 && r.cur.ancho+espacio+im.w+aireImagen > r.ancho {
		r.esperan = append(r.esperan, im)
		return
	}
	r.poner(im)
	r.acotar()
}

func (r *rompedor) poner(im *imagenLay) {
	f := r.al.poner(im.flota, im.w+aireImagen, im.h+aireImagen, r.al.y, r.al.x, r.al.x+r.al.ancho)
	x := f.x0
	if f.derecha {
		x += aireImagen
	}
	r.cur.flotan = append(r.cur.flotan, imagenPuesta{im, x, f.y0 - r.al.y + r.cur.baja})
}

// acabar cierra el párrafo.
func (r *rompedor) acabar() []linea {
	if len(r.esperan) > 0 { // debajo del último renglón
		alto := r.al.alto(r.cur)
		r.al.y += alto
		n := len(r.cur.flotan)
		for _, im := range r.esperan {
			r.poner(im)
		}
		for i := range r.cur.flotan[n:] {
			r.cur.flotan[n+i].y += alto
		}
	}
	return append(r.out, r.cur)
}

// soloFlota dice si en un renglón no hay más que algo que flota: no ocupa.
func (l linea) soloFlota() bool { return len(l.piezas) == 0 && len(l.flotan) > 0 && !l.corte }

// cuelga es hasta dónde llegan las imágenes que flotan desde un renglón, contando desde su borde de arriba.
func (l linea) cuelga() float64 {
	y := 0.0
	for _, im := range l.flotan {
		y = max(y, im.y-l.baja+im.h)
	}
	return y
}

// --- la caja de un bloque ---

// Recuadro es lo que rodea a un bloque. En los cuatro lados: arriba, derecha, abajo, izquierda.
type Recuadro struct {
	Relleno [4]float64
	Bordes  [4]Borde
	Fondo   string // «RRGGBB»; vacío, sin él
}

// hueco es lo que ocupa por un lado.
func (r *Recuadro) hueco(lado int) float64 { return r.Relleno[lado] + r.Bordes[lado].Grosor }

// CajaTexto es un cuadro de texto: unos bloques en su recuadro, al lado del texto o en su renglón.
type CajaTexto struct {
	Recuadro
	Bloques  []BloqueCuadro
	Ancho    float64    // el de fuera; 0, todo el que hay o, si flota, el de su renglón más largo
	Margen   [4]float64 // en el orden del Recuadro
	Centrada bool
	Flota    Flota
}

// marco es el recuadro de unos pasos: del que lo lleva y de los que le siguen, n en total.
type marco struct {
	n              int
	entero         bool    // el de un cuadro de texto, que no cambia de columna
	antes, despues float64 // lo que va del borde al primero, y del último al borde
	pinta          func(arriba, abajo float64, abre, cierra bool)
}

// enmarcar rodea algo ya maquetado con su recuadro, que empieza en x.
func (d *Doc) enmarcar(dentro colocado, m Recuadro, x, ancho float64) colocado {
	c := colocado{alto: m.hueco(0)}
	c.poner(dentro)
	c.alto += m.hueco(2)
	primero, ultimo := &c.pasos[0], &c.pasos[len(c.pasos)-1]
	ultimo.debajo = c.alto - ultimo.y - ultimo.alto
	primero.marcos = append([]marco{{
		n: len(c.pasos), antes: primero.y, despues: c.alto - ultimo.y - ultimo.alto,
		pinta: func(arriba, abajo float64, abre, cierra bool) {
			d.pintarRecuadro(&m, x, arriba, ancho, abajo, abre, cierra)
		},
	}}, primero.marcos...)
	return c
}

// rayas son las de un borde, con lo que se mete cada una.
func (b Borde) rayas() (rayas []Borde, dentro []float64) {
	if !b.Doble {
		return []Borde{b}, []float64{b.Grosor / 2}
	}
	g := b.Grosor
	b.Grosor /= 3
	return []Borde{b, b}, []float64{g / 6, g * 5 / 6}
}

func (d *Doc) pintarRecuadro(m *Recuadro, x, arriba, ancho, abajo float64, abre, cierra bool) {
	d.Fondo(x, arriba, ancho, arriba-abajo, m.Fondo)
	b := m.Bordes
	if abre && cierra && b[0] == b[1] && b[1] == b[2] && b[2] == b[3] {
		rayas, dentro := b[0].rayas()
		for i, a := range dentro {
			d.Marco(x+a, arriba-a, ancho-2*a, arriba-abajo-2*a, rayas[i])
		}
		return
	}
	d.artefacto(func(s *strings.Builder) {
		for lado, t := range b {
			if lado == 0 && !abre || lado == 2 && !cierra {
				continue
			}
			rayas, dentro := t.rayas()
			for i, a := range dentro {
				switch lado {
				case 0:
					d.lado(s, rayas[i], x, arriba-a, x+ancho, arriba-a)
				case 1:
					d.lado(s, rayas[i], x+ancho-a, arriba, x+ancho-a, abajo)
				case 2:
					d.lado(s, rayas[i], x, abajo+a, x+ancho, abajo+a)
				default:
					d.lado(s, rayas[i], x+a, arriba, x+a, abajo)
				}
			}
		}
	})
}

// caja maqueta un cuadro de texto de ese ancho, con su borde en x.
func (d *Doc) caja(padre *Elem, c *CajaTexto, x, ancho float64) colocado {
	dentro := d.colocar(d.nuevo("Div", padre, true), c.Bloques, x+c.hueco(3), max(ancho-c.hueco(1)-c.hueco(3), 1))
	out := d.enmarcar(dentro, c.Recuadro, x, ancho)
	out.pasos[0].marcos[0].entero = true
	for i := range out.pasos {
		out.pasos[i].bases = nil
	}
	return out
}

// ponerCaja añade un cuadro de texto debajo de lo que hay, con ese margen, o a un lado; y dice el que deja.
func (c *colocado) ponerCaja(d *Doc, padre *Elem, q *CajaTexto, fl *flotantes, x, ancho, margen float64) float64 {
	w := d.anchoDeCaja(q, ancho)
	if q.Flota == SinFlotar {
		c.alto = max(c.alto+max(margen, q.Margen[0]), fl.fondo())
		if x += q.Margen[3]; q.Centrada {
			x += max(ancho-w, 0)/2 - q.Margen[3]
		}
		c.poner(d.caja(padre, q, x, w))
		return q.Margen[2]
	}
	f := fl.poner(q.Flota, w+q.Margen[1]+q.Margen[3], 0, c.alto+margen, x, x+ancho)
	suyo := colocado{alto: f.y0 + q.Margen[0]}
	suyo.poner(d.caja(padre, q, f.x0+q.Margen[3], w))
	fl.cerrar(q, f.y0, suyo.alto)
	c.pasos = append(c.pasos, suyo.pasos...)
	return margen
}

// aireCaja es lo que separa del texto, por encima, un cuadro que lleva más margen: el resto solo lo baja,
// y los renglones de antes van de lado a lado, como en Word.
const aireCaja = 12

// cerrar le pone al último, un cuadro, dónde empieza y acaba para el texto: su margen empezaba en arriba
// y el cuadro acaba en abajo.
func (fl flotantes) cerrar(q *CajaTexto, arriba, abajo float64) {
	f := &fl[len(fl)-1]
	f.y0, f.y1 = arriba+max(q.Margen[0]-aireCaja, 0), abajo+q.Margen[2]
}

// anchoDeCaja es el de fuera de un cuadro donde hay tanto sitio.
func (d *Doc) anchoDeCaja(c *CajaTexto, hay float64) float64 {
	switch {
	case c.Ancho > 0:
		return min(c.Ancho, hay)
	case c.Flota == SinFlotar:
		return max(hay-c.Margen[1]-c.Margen[3], 1)
	}
	defer func(mudo bool, h int) { d.mudo, d.hUltimo = mudo, h }(d.mudo, d.hUltimo)
	d.mudo = true
	w := 0.0
	for _, b := range c.Bloques {
		if b.Tabla != nil || b.Regla {
			return hay
		}
		for _, l := range d.lineasDe(&Elem{Tipo: "Document"}, b, max(hay-b.Sangria-b.Derecha, 1), false) {
			w = max(w, b.Sangria+l.ancho+b.Derecha)
		}
	}
	return min(w+0.01+c.hueco(1)+c.hueco(3), hay)
}
