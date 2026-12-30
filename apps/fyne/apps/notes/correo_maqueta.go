// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// LA MAQUETA DE UN CORREO: el flujo de bloques y de líneas de CSS sobre el árbol de
// correo.go. Lo que sale es el mismo `Maquetado` de una nota —líneas y adornos—, así que
// elegir texto, los enlaces y el pintado son los de siempre.

// tintaSobreBlanco es TINTA_SOBRE_BLANCO de la web: la del correo que trae sus colores, que se
// maquetó para un papel blanco.
var tintaSobreBlanco = color.NRGBA{R: 0x1a, G: 0x35, B: 0x41, A: 0xff}

// maxEncoger es lo más que se encoge un correo más ancho que su sitio, como en la web.
const maxEncoger float32 = 0.35

// maquetaCorreo maqueta a una escala `k`, que multiplica todas las longitudes: es el
// `transform: scale` de la web, con el tamaño del texto que se ha elegido y lo que haga falta
// encoger un boletín de 600 px en un teléfono.
type maquetaCorreo struct {
	m             *Maquetado
	k             float32
	noche         bool
	tinta, enlace color.NRGBA
	anchos        map[*nodoCorreo][2]float32
	columnas      map[*nodoCorreo][]columnaCorreo
	luces         map[*luzCorreo]bool // a quién se le da la vuelta de noche
	// De las cajas flexibles: el alto al que se estira una pieza, dónde ha quedado la caja de
	// cada una y lo que se ha vuelto a maquetar.
	estira  map[*nodoCorreo]float32
	puestas map[*nodoCorreo]cajaPuesta
	repasos int
}

// cajaPuesta es dónde están el fondo y la zona de una caja en lo maquetado; -1, no tiene.
type cajaPuesta struct{ fondo, zona int }

// zonaCorreo es la caja de un elemento con ancho propio o de un enlace, para saber cuánto
// ocupa el correo de verdad y para que un botón se pulse por todo su relleno.
type zonaCorreo struct {
	x, y, an, al float32
	href         string
}

func maquetarCorreo(m *Maquetado, c *correoLeido, ancho float32, v tema.Variante) {
	factor := m.letra.Factor
	if factor == 0 {
		factor = 1
	}
	q := maquetaCorreo{m: m, k: factor, luces: map[*luzCorreo]bool{}}
	// Los colores de `HtmlBody`: el correo con los suyos está pensado para un papel blanco, y
	// de noche se le da la vuelta a la luz, salvo que traiga su propio tema oscuro.
	q.tinta, q.enlace = tema.Color("text", v), tema.Color("primary-text", v)
	if c.opciones.ColoresPropios && (v != tema.Oscuro || !c.opciones.TemaOscuro) {
		// El enlace, el del tema claro: la web le da la vuelta al del oscuro, que ya es claro, y
		// lo deja sin contraste.
		q.tinta, q.enlace = tintaSobreBlanco, tema.Color("primary-text", tema.Claro)
		q.noche = v == tema.Oscuro
	}
	alto := q.documento(c.raiz, ancho)
	if fin := q.fin(); fin > ancho+2*q.k {
		// No cabe: se vuelve a repartir al ancho que pide y se encoge entero.
		css := fin / q.k
		m.Lineas, m.Adornos, m.Lados, m.zonas = nil, nil, nil, nil
		q.k = max(ancho/css, maxEncoger)
		alto = q.documento(c.raiz, css*q.k)
	}
	m.Alto, m.FinContenido = alto, alto
	m.Bloques = make([]CajaBloque, len(m.doc.Bloques))
	for _, l := range m.Lineas {
		b := &m.Bloques[l.Bloque]
		if b.Alto == 0 {
			*b = CajaBloque{Y: l.Y, X: l.X0, escalon: l.escalon}
		}
		b.Alto = max(b.Alto, l.Y+l.Alto-b.Y)
	}
}

func (q *maquetaCorreo) documento(raiz *nodoCorreo, ancho float32) float32 {
	q.anchos, q.columnas = map[*nodoCorreo][2]float32{}, map[*nodoCorreo][]columnaCorreo{}
	q.estira, q.puestas = map[*nodoCorreo]float32{}, map[*nodoCorreo]cajaPuesta{}
	return q.flujo(raiz, 0, 0, ancho)
}

// fin es hasta dónde llega lo maquetado por la derecha. Un bloque de código que se desplaza de
// lado no cuenta: no hay que encoger el correo entero por él.
func (q *maquetaCorreo) fin() float32 {
	var fin float32
	for _, z := range q.m.zonas {
		fin = max(fin, z.x+z.an)
	}
	for _, l := range q.m.Lineas {
		if l.lado == 0 {
			fin = max(fin, l.X1)
		}
	}
	return fin
}

// color es el de la tinta en este tema, en un elemento con la luz de `l`.
func (q *maquetaCorreo) color(t tintaCorreo, l *luzCorreo) color.NRGBA {
	c := t.c
	switch t.de {
	case tintaBase:
		c = q.tinta
	case tintaEnlace:
		c = q.enlace
	case tintaPropia:
	}
	if q.invierte(l) {
		return deNoche(c)
	}
	return c
}

// deNoche es el `invert(1) hue-rotate(180deg)` de la web: da la vuelta a la luz y deja el
// tono, así que un enlace azul sigue azul y un aviso rojo sigue rojo.
func deNoche(c color.NRGBA) color.NRGBA {
	r, g, b := 1-float64(c.R)/255, 1-float64(c.G)/255, 1-float64(c.B)/255
	canal := func(v float64) uint8 { return uint8(math.Round(min(max(v, 0), 1) * 255)) }
	return color.NRGBA{
		R: canal(-0.574*r + 1.430*g + 0.144*b),
		G: canal(0.426*r + 0.430*g + 0.144*b),
		B: canal(0.426*r + 1.430*g - 0.856*b),
		A: c.A,
	}
}

// ---- Lo maquetado, que se corre ----

// marcaCorreo es un punto de lo maquetado: lo de dentro de una celda o de un `inline-block` se
// pone primero en su sitio provisional y se corre cuando se sabe el de verdad.
type marcaCorreo struct{ lineas, adornos, zonas, lados int }

func (q *maquetaCorreo) marca() marcaCorreo {
	return marcaCorreo{len(q.m.Lineas), len(q.m.Adornos), len(q.m.zonas), len(q.m.Lados)}
}

func (q *maquetaCorreo) correr(a, b marcaCorreo, dx, dy float32) {
	if dx == 0 && dy == 0 {
		return
	}
	for i := a.lineas; i < b.lineas; i++ {
		l := &q.m.Lineas[i]
		l.Y, l.Base, l.X0, l.X1 = l.Y+dy, l.Base+dy, l.X0+dx, l.X1+dx
		if l.ZonaX1 > l.ZonaX0 {
			l.ZonaX0, l.ZonaX1 = l.ZonaX0+dx, l.ZonaX1+dx
		}
		if l.ZonaY1 > l.ZonaY0 {
			l.ZonaY0, l.ZonaY1 = l.ZonaY0+dy, l.ZonaY1+dy
		}
		for k := range l.Trozos {
			l.Trozos[k].X += dx
		}
	}
	for i := a.adornos; i < b.adornos; i++ {
		q.m.Adornos[i].X += dx
		q.m.Adornos[i].Y += dy
	}
	for i := a.zonas; i < b.zonas; i++ {
		q.m.zonas[i].x += dx
		q.m.zonas[i].y += dy
	}
	for i := a.lados; i < b.lados; i++ {
		q.m.Lados[i].X += dx
		q.m.Lados[i].Y += dy
	}
}

// ---- Las cajas ----

// margenCorreo son márgenes que se colapsan: el mayor de los que separan y el mayor de los que
// acercan.
type margenCorreo struct{ mas, menos float32 }

func (m *margenCorreo) poner(v float32) { m.mas, m.menos = max(m.mas, v), min(m.menos, v) }

func (m *margenCorreo) juntar(o margenCorreo) {
	m.mas, m.menos = max(m.mas, o.mas), min(m.menos, o.menos)
}

func (m margenCorreo) valor() float32 { return m.mas + m.menos }

// marco es lo que ocupan el borde y el relleno de un lado.
func (q *maquetaCorreo) marco(e *estiloCorreo, lado int, base float32) float32 {
	var b float32
	if e.borde[lado].visible() {
		b = e.borde[lado].an * q.k
	}
	return b + max(e.relleno[lado].de(base, q.k), 0)
}

func (q *maquetaCorreo) marcoX(e *estiloCorreo, base float32) float32 {
	return q.marco(e, ladoIzquierda, base) + q.marco(e, ladoDerecha, base)
}

// colapsa dice si el margen de lo primero (o lo último) de `n` se sale de él y se junta con el
// suyo.
func (q *maquetaCorreo) colapsa(n *nodoCorreo, lado int) bool {
	return n.clase == cajaBloque && !n.opaca && !n.flexible() && q.marco(&n.e, lado, 0) == 0 &&
		(lado == ladoArriba || n.e.alto.u != enPx && n.e.minAlto.u != enPx)
}

// nada dice si una caja no pinta ni ocupa: sus márgenes se juntan a través de ella.
func (q *maquetaCorreo) nada(n *nodoCorreo) bool {
	return n.clase == cajaBloque && n.marca == "" && (n.e.alto.u != enPx || n.e.alto.v == 0) && (n.e.minAlto.u != enPx || n.e.minAlto.v == 0) &&
		q.marco(&n.e, ladoArriba, 0) == 0 && q.marco(&n.e, ladoAbajo, 0) == 0 &&
		!slices.ContainsFunc(n.hijos, func(h *nodoCorreo) bool { return !q.nada(h) })
}

// margenes son los de `n` ya juntos con los de dentro que se salen de él.
func (q *maquetaCorreo) margenes(n *nodoCorreo, base float32) (arriba, abajo margenCorreo) {
	arriba.poner(n.e.margen[ladoArriba].de(base, q.k))
	abajo.poner(n.e.margen[ladoAbajo].de(base, q.k))
	sumar := func(lado int, hacia *margenCorreo, hijos func(func(int, *nodoCorreo) bool)) {
		if !q.colapsa(n, lado) {
			return
		}
		for _, h := range hijos {
			if h.e.flota != "" {
				continue
			}
			a, b := q.margenes(h, base)
			if q.nada(h) {
				hacia.juntar(a)
				hacia.juntar(b)
				continue
			}
			if lado == ladoArriba {
				hacia.juntar(a)
			} else {
				hacia.juntar(b)
			}
			return
		}
	}
	sumar(ladoArriba, &arriba, slices.All(n.hijos))
	sumar(ladoAbajo, &abajo, slices.Backward(n.hijos))
	return arriba, abajo
}

// flotantesCorreo es la fila de flotantes abierta: lo que ocupan a cada lado y hasta dónde.
type flotantesCorreo struct{ y, izq, der, hasta float32 }

// flujo pone los hijos de `n` uno debajo de otro desde (x, y) y devuelve su alto.
func (q *maquetaCorreo) flujo(n *nodoCorreo, x, y, an float32) float32 {
	var (
		pend margenCorreo
		fl   flotantesCorreo
		cur  = y
		hay  bool
	)
	for _, h := range n.hijos {
		if h.e.flota != "" {
			q.flotar(h, x, cur+pend.valor(), an, &fl)
			continue
		}
		arriba, abajo := q.margenes(h, an)
		pend.juntar(arriba)
		if q.nada(h) {
			pend.juntar(abajo)
			continue
		}
		if hay || !q.colapsa(n, ladoArriba) {
			cur += pend.valor()
		}
		hx, han := x, an
		if cur < fl.hasta {
			if minimo, _ := q.anchosDe(h); minimo <= an-fl.izq-fl.der {
				hx, han = x+fl.izq, an-fl.izq-fl.der
			} else {
				cur = fl.hasta
			}
		}
		px, w := q.sitio(h, hx, han, &n.e)
		cur += q.caja(h, px, cur, w)
		pend, hay = abajo, true
	}
	if !q.colapsa(n, ladoAbajo) {
		cur += pend.valor()
	}
	return max(cur, fl.hasta) - y
}

// flotar pone un flotante al lado de los que haya o, si no cabe, debajo.
func (q *maquetaCorreo) flotar(n *nodoCorreo, x, y, an float32, fl *flotantesCorreo) {
	ml, mr := n.e.margen[ladoIzquierda].de(an, q.k), n.e.margen[ladoDerecha].de(an, q.k)
	mt, mb := n.e.margen[ladoArriba].de(an, q.k), n.e.margen[ladoAbajo].de(an, q.k)
	w := q.anchoDe(n, an-ml-mr, an)
	if y >= fl.hasta {
		*fl = flotantesCorreo{y: y, hasta: y}
	}
	if fl.izq+fl.der > 0 && fl.izq+fl.der+w+ml+mr > an+0.5 {
		*fl = flotantesCorreo{y: fl.hasta, hasta: fl.hasta}
	}
	px := x + fl.izq + ml
	if n.e.flota == "right" {
		px = x + an - fl.der - mr - w
		fl.der += w + ml + mr
	} else {
		fl.izq += w + ml + mr
	}
	alto := q.caja(n, px, fl.y+mt, w)
	fl.hasta = max(fl.hasta, fl.y+mt+alto+mb)
}

// sitio es dónde cae y lo que mide de ancho una caja en su contenedor: sus márgenes, y el
// centrado por `margin: auto` o por el `align` de quien la lleva.
func (q *maquetaCorreo) sitio(n *nodoCorreo, x, an float32, padre *estiloCorreo) (px, w float32) {
	izq, der := n.e.margen[ladoIzquierda], n.e.margen[ladoDerecha]
	ml, mr := izq.de(an, q.k), der.de(an, q.k)
	w = q.anchoDe(n, an-ml-mr, an)
	libre := max(an-ml-mr-w, 0)
	switch {
	case izq.u == enAuto && der.u == enAuto:
		ml += libre / 2
	case izq.u == enAuto:
		ml += libre
	case der.u == enAuto || !padre.alinearCajas:
	case padre.alinear == "center":
		ml += libre / 2
	case padre.alinear == "right":
		ml += libre
	}
	return x + ml, w
}

// anchoDe es el ancho de la caja, borde incluido, con `libre` a su disposición; `base` es
// sobre lo que van sus porcentajes.
func (q *maquetaCorreo) anchoDe(n *nodoCorreo, libre, base float32) float32 {
	e := &n.e
	extra := q.marcoX(e, base)
	if n.clase == cajaTabla || e.cajaBorde {
		extra = 0
	}
	ajustado := n.clase == cajaTabla || n.clase != cajaTexto && (n.opaca || e.display == "table")
	var w float32
	switch {
	case n.clase == cajaImagen:
		w, _ = q.foto(n, libre, base)
	case e.ancho.u == enPx || e.ancho.u == enCiento:
		w = e.ancho.de(base, q.k) + extra
	case ajustado:
		minimo, maximo := q.anchosDe(n)
		w = min(max(minimo, libre), maximo)
	default:
		w = libre
	}
	if e.maxAncho.u == enPx || e.maxAncho.u == enCiento {
		w = min(w, e.maxAncho.de(base, q.k)+extra)
	}
	if e.minAncho.u == enPx || e.minAncho.u == enCiento {
		w = max(w, e.minAncho.de(base, q.k)+extra)
	}
	if n.clase == cajaTabla {
		minimo, _ := q.minimosTabla(n)
		w = max(w, minimo)
	}
	return max(w, 0)
}

// anchosDe es lo más estrecha y lo más ancha que puede ser una caja sin partir palabras ni
// dejar hueco (`min-content` y `max-content`), con su borde y sin sus márgenes.
func (q *maquetaCorreo) anchosDe(n *nodoCorreo) (minimo, maximo float32) {
	if a, ya := q.anchos[n]; ya {
		return a[0], a[1]
	}
	e := &n.e
	extra := q.marcoX(e, 0)
	switch n.clase {
	case cajaTexto:
		minimo, maximo = q.anchosLinea(n)
	case cajaTabla:
		minimo, maximo = q.minimosTabla(n)
	case cajaImagen:
		minimo, maximo = q.anchosFoto(n)
	case cajaBloque:
		if n.flexible() {
			minimo, maximo = q.anchosFlexible(n)
			minimo, maximo = minimo+extra, maximo+extra
			break
		}
		var fila float32
		for _, h := range n.hijos {
			a, b := q.anchosDe(h)
			m := h.e.margen[ladoIzquierda].de(0, q.k) + h.e.margen[ladoDerecha].de(0, q.k)
			minimo = max(minimo, a+m)
			if h.e.flota != "" {
				fila += b + m
			} else {
				fila = 0
			}
			maximo = max(maximo, b+m, fila)
		}
		minimo, maximo = minimo+extra, maximo+extra
	}
	if n.clase == cajaTabla || e.cajaBorde || n.clase == cajaImagen {
		extra = 0
	}
	if e.ancho.u == enPx && n.clase != cajaImagen {
		w := e.ancho.v*q.k + extra
		if n.clase == cajaTabla {
			w = max(w, minimo)
		}
		minimo, maximo = w, w
	}
	if e.maxAncho.u == enPx {
		w := e.maxAncho.v*q.k + extra
		minimo, maximo = min(minimo, w), min(maximo, w)
	}
	if e.minAncho.u == enPx {
		w := e.minAncho.v*q.k + extra
		minimo, maximo = max(minimo, w), max(maximo, w)
	}
	q.anchos[n] = [2]float32{minimo, maximo}
	return minimo, maximo
}

// caja pone `n` con su borde en (x, y) y un ancho `an`, y devuelve su alto.
func (q *maquetaCorreo) caja(n *nodoCorreo, x, y, an float32) float32 {
	if n.clase == cajaTabla {
		return q.tabla(n, x, y, an)
	}
	if n.clase == cajaTexto {
		return q.lineas(n, x, y, an)
	}
	e := &n.e
	i := q.fondo(e, x, y, an)
	antes := q.marca()
	izq, arriba := q.marco(e, ladoIzquierda, an), q.marco(e, ladoArriba, an)
	dentro := max(an-q.marcoX(e, an), 0)
	marco := arriba + q.marco(e, ladoAbajo, an)
	var alto float32
	switch {
	case n.clase == cajaImagen:
		alto = q.imagenBloque(n, x+izq, y+arriba, dentro)
	case n.flexible():
		alto = q.flexible(n, x+izq, y+arriba, dentro, max(q.altoDicho(e, marco), q.minAlto(e, marco), q.estira[n])-marco)
	default:
		alto = q.flujo(n, x+izq, y+arriba, dentro)
	}
	total := max(marco+alto, q.altoDicho(e, marco), q.minAlto(e, marco), q.estira[n])
	if n.marca != "" {
		q.marcar(n, antes, x+izq, y+arriba)
	}
	q.cerrarFondo(i, total)
	puesta := cajaPuesta{i, -1}
	if e.ancho.u == enPx || e.href != "" {
		puesta.zona = len(q.m.zonas)
		q.m.zonas = append(q.m.zonas, zonaCorreo{x, y, an, total, e.href})
	}
	q.puestas[n] = puesta
	return total
}

// altoDicho es el `height` de una caja, y minAlto su `min-height`, con el borde y el relleno, que
// son `marco`.
func (q *maquetaCorreo) altoDicho(e *estiloCorreo, marco float32) float32 {
	return q.conMarco(e, e.alto, marco)
}

func (q *maquetaCorreo) minAlto(e *estiloCorreo, marco float32) float32 {
	return q.conMarco(e, e.minAlto, marco)
}

func (q *maquetaCorreo) conMarco(e *estiloCorreo, m medidaCSS, marco float32) float32 {
	if m.u != enPx {
		return 0
	}
	if e.cajaBorde {
		marco = 0
	}
	return m.v*q.k + marco
}

// pinturaCorreo es lo que pinta una caja: su fondo, sus bordes y sus esquinas; o la marca de un
// elemento de lista. k son los puntos de un px de CSS, para las imágenes de su fondo.
type pinturaCorreo struct {
	fondo color.NRGBA
	capas []capaPintada
	k     float32
	borde [4]bordePintado
	radio [4]float32
	punto string
	marca *Trozo
}

type bordePintado struct {
	an   float32
	tipo string
	c    color.NRGBA
}

// fondo apunta la pintura de una caja, todavía sin alto; -1 si no pinta nada.
func (q *maquetaCorreo) fondo(e *estiloCorreo, x, y, an float32) int {
	p := &pinturaCorreo{fondo: q.color(propia(e.fondo), e.luz), capas: q.capasDe(e), k: q.k}
	hay := e.fondo.A > 0 || len(p.capas) > 0
	for i, b := range e.borde {
		if !b.visible() {
			continue
		}
		p.borde[i], hay = q.bordePintado(b, e), true
	}
	if !hay {
		return -1
	}
	for i, r := range e.radio {
		p.radio[i] = r * q.k
	}
	return q.pintar(p, x, y, an, 0)
}

// bordePintado es el borde `b` en un elemento de estilo `e`: si no dice su color, el de la letra.
func (q *maquetaCorreo) bordePintado(b bordeCorreo, e *estiloCorreo) bordePintado {
	if !b.hay {
		b.c = e.tinta
	}
	return bordePintado{b.an * q.k, b.tipo, q.color(b.c, e.luz)}
}

func (q *maquetaCorreo) pintar(p *pinturaCorreo, x, y, an, al float32) int {
	q.m.Adornos = append(q.m.Adornos, Adorno{Tipo: adornoCorreo, X: x, Y: y, An: an, Al: al, correo: p})
	return len(q.m.Adornos) - 1
}

func (q *maquetaCorreo) cerrarFondo(i int, alto float32) {
	if i >= 0 {
		q.m.Adornos[i].Al = alto
	}
}

// marcar pone la viñeta o el número en la primera línea de un elemento de lista.
func (q *maquetaCorreo) marcar(n *nodoCorreo, desde marcaCorreo, x, y float32) {
	est := q.estilo(&n.e)
	arriba, _ := q.metrica(est.escalon)
	base := y + arriba
	if len(q.m.Lineas) > desde.lineas {
		base = q.m.Lineas[desde.lineas].Base
	}
	switch n.marca {
	case "disc", "circle", "square":
		// Donde los pone Chromium, medido a 15 px.
		tam := est.escalon.Tam
		d := tam / 3
		q.pintar(&pinturaCorreo{punto: n.marca, fondo: est.tinta}, x-0.97*tam-d/2, base-0.37*tam-d/2, d, d)
	default:
		est.subrayado, est.tachado, est.enlace = false, false, false
		w := medirTrozo(n.marca+" ", est)
		q.pintar(&pinturaCorreo{marca: &Trozo{Texto: n.marca, Ancho: w, estilo: est}}, x-w, base, w, 0)
	}
}

// ---- Las imágenes ----

func (q *maquetaCorreo) imagenDe(src string) image.Image {
	if q.m.imagenes == nil {
		return nil
	}
	return q.m.imagenes(src)
}

// tamFoto es lo que mide una imagen con el estilo `e`: lo que dice, o lo suyo, en proporción.
func (q *maquetaCorreo) tamFoto(e *estiloCorreo, foto image.Image, base float32) (w, h float32) {
	nw, nh := float32(ladoImagenRota), float32(ladoImagenRota)
	if foto != nil {
		t := foto.Bounds().Size()
		nw, nh = max(float32(t.X), 1), max(float32(t.Y), 1)
	}
	w, h = nw*q.k, nh*q.k
	conAncho, conAlto := e.ancho.u == enPx || e.ancho.u == enCiento, e.alto.u == enPx
	if conAncho {
		w = e.ancho.de(base, q.k)
	}
	if conAlto {
		h = e.alto.de(0, q.k)
	}
	switch {
	case conAncho && !conAlto && foto != nil:
		h = w * nh / nw
	case conAlto && !conAncho && foto != nil:
		w = h * nw / nh
	}
	if e.maxAncho.u == enPx || e.maxAncho.u == enCiento {
		if tope := e.maxAncho.de(base, q.k); w > tope {
			if !conAlto && w > 0 {
				h *= tope / w
			}
			w = tope
		}
	}
	return w, h
}

// foto es la caja de una imagen en su propio renglón. La que no está y tiene `alt` es una caja
// de texto, como en el navegador.
func (q *maquetaCorreo) foto(n *nodoCorreo, libre, base float32) (w, h float32) {
	im := n.partes[0].img
	f := q.imagenDe(im.src)
	if f == nil && !im.sinAlt {
		w = libre
		if n.e.ancho.u == enPx || n.e.ancho.u == enCiento {
			w = n.e.ancho.de(base, q.k)
		}
		return w, 0
	}
	w, h = q.tamFoto(&n.e, f, base)
	x := q.marcoX(&n.e, base)
	return w + x, h
}

// anchosFoto es anchosDe de una imagen en su renglón: la que va en tanto por ciento encoge
// con su celda, así que no le pide sitio.
func (q *maquetaCorreo) anchosFoto(n *nodoCorreo) (minimo, maximo float32) {
	e := &n.e
	f := q.imagenDe(n.partes[0].img.src)
	x := q.marcoX(e, 0)
	switch {
	case f == nil && !n.partes[0].img.sinAlt:
		minimo, maximo = q.anchosLinea(n)
		if e.ancho.u == enPx {
			minimo, maximo = e.ancho.v*q.k, e.ancho.v*q.k
		}
	default:
		maximo, _ = q.tamFoto(e, f, float32(math.Inf(1)))
		if e.ancho.u == enCiento {
			sin := *e
			sin.ancho = medidaCSS{}
			maximo, _ = q.tamFoto(&sin, f, float32(math.Inf(1)))
		}
		minimo = maximo
	}
	if e.ancho.u == enCiento || e.maxAncho.u == enCiento {
		minimo = 0
	}
	return minimo + x, maximo + x
}

func (q *maquetaCorreo) imagenBloque(n *nodoCorreo, x, y, an float32) float32 {
	p := n.partes[0]
	f := q.imagenDe(p.img.src)
	if f == nil && !p.img.sinAlt {
		if p.img.alt == "" {
			return 0
		}
		return q.lineas(n, x, y, an)
	}
	_, h := q.tamFoto(&n.e, f, an)
	if alto := q.estira[n]; alto > 0 {
		h = max(alto-q.marco(&n.e, ladoArriba, an)-q.marco(&n.e, ladoAbajo, an), 0)
	}
	q.m.Lineas = append(q.m.Lineas, LineaProsa{
		Bloque: p.bloque, Y: y, Alto: h, Base: y + h, X0: x, X1: x + an, Desde: p.desde, Hasta: p.desde + 1,
		escalon: tema.Escalon{Tam: n.e.tam * q.k, Linea: h},
		Trozos: []Trozo{{
			X: x, Ancho: an, Desde: p.desde, Hasta: p.desde + 1, estilo: q.estilo(p.e),
			img: &imagenLinea{img: f, src: p.img.src, alt: p.img.alt, an: an, al: h, foto: fyne.NewSize(an, h), redondo: q.esquinasFoto(&n.e, an, h)},
		}},
	})
	return h
}

// esquinasFoto son las de una imagen de an × al: las de su caja, menos lo que le comen el borde
// y el relleno.
func (q *maquetaCorreo) esquinasFoto(e *estiloCorreo, an, al float32) (out [4]float32) {
	tope := min(an+q.marcoX(e, 0), al+q.marco(e, ladoArriba, 0)+q.marco(e, ladoAbajo, 0)) / 2
	for i, r := range e.radio {
		alto, ancho := ladoArriba, ladoIzquierda
		if i > 1 {
			alto = ladoAbajo
		}
		if i == 1 || i == 2 {
			ancho = ladoDerecha
		}
		out[i] = max(min(r*q.k, tope)-max(q.marco(e, alto, 0), q.marco(e, ancho, 0)), 0)
	}
	return out
}

// pintarFotoRedonda la pinta como el fondo de una caja de su tamaño, que ya sabe de esquinas.
func pintarFotoRedonda(im *imagenLinea, x, y float32) []fyne.CanvasObject {
	entera := medidaCSS{v: 100, u: enCiento}
	return pintarCapas(Adorno{X: x, Y: y, An: im.an, Al: im.al, correo: &pinturaCorreo{
		k: 1, capas: []capaPintada{{img: im.img, tam: tamFondo{an: entera, al: entera}}},
	}}, im.redondo)
}

// ---- Las líneas ----

// trozoCorreo es un pedazo de línea ya medido.
type trozoCorreo struct {
	pedazo
	e      *estiloCorreo
	bloque int
	an     float32 // con lo que las cajas en línea le ponen delante y detrás
	minimo float32
	izq    float32 // lo de delante
	der    float32
	cl     *cajaEnLinea
	// abren y cierran son las cajas en línea que empiezan y acaban en él.
	abren, cierran []*cajaEnLinea
	sinPartir      bool
	// De un `inline-block`: lo maquetado, lo que mide con sus márgenes y su línea base.
	nodo     *nodoCorreo
	de, a    marcaCorreo
	al, base float32
}

// corta dice si la línea se puede partir detrás.
func (t *trozoCorreo) corta() bool { return t.salto || !t.sinPartir && (t.blanco || t.corte) }

// metrica es la de una letra sobre y bajo su línea base, con el ascenso y el descenso en px
// enteros, como los redondea el navegador antes de escalar.
func (q *maquetaCorreo) metrica(e tema.Escalon) (arriba, abajo float32) {
	redondo := func(v float32) float32 { return float32(math.Round(float64(v / q.k))) }
	a, d := redondo(ascensoLetra*e.Tam), redondo((cajaLetra-ascensoLetra)*e.Tam)
	arriba = (float32(math.Floor(float64((e.Linea/q.k-a-d)/2))) + a) * q.k
	return arriba, e.Linea - arriba
}

// interlinea es la de `e`, a escala.
func (q *maquetaCorreo) interlinea(e *estiloCorreo) float32 {
	if e.lineaPx {
		return e.linea * q.k
	}
	return e.linea * e.tam * q.k
}

func (q *maquetaCorreo) estilo(e *estiloCorreo) estiloTrozo {
	return estiloTrozo{
		escalon: tema.Escalon{Tam: e.tam * q.k, Linea: q.interlinea(e)}, peso: e.peso,
		cursiva: e.cursiva, mono: e.mono, subrayado: e.subrayado, tachado: e.tachado,
		enlace: e.href != "", href: e.href, tinta: q.color(e.tinta, e.luz), bajar: e.bajar * q.k,
		entreLetras: e.entreLetras * q.k, entrePalabras: e.entrePalabras * q.k,
	}
}

// pedazosDe parte lo que va en las líneas de `n` en pedazos. Con `medir` no se maqueta nada:
// solo se sabe lo que ocupan.
func (q *maquetaCorreo) pedazosDe(n *nodoCorreo, cabe float32, medir bool) []trozoCorreo {
	var out []trozoCorreo
	for i := range n.partes {
		p := &n.partes[i]
		t := trozoCorreo{e: p.e, bloque: p.bloque, cl: p.cl, sinPartir: p.e.blancos == "nowrap" || p.e.blancos == "pre"}
		t.desde = p.desde
		switch {
		case p.salto:
			t.salto, t.estilo, t.texto = true, q.estilo(p.e), "\n"
			out = append(out, t)
		case p.nodo != nil:
			out = entero(out, q.enteroDe(t, p.nodo, cabe, medir))
		case p.img != nil:
			out = q.pedazosImagen(out, t, p.img, cabe, medir)
		default:
			out = q.pedazosTexto(out, t, p.texto)
		}
	}
	q.abrirYCerrar(out)
	return out
}

// entero mete un pedazo que no se parte por dentro: la línea se puede partir delante y detrás.
func entero(out []trozoCorreo, t trozoCorreo) []trozoCorreo {
	if n := len(out); n > 0 {
		out[n-1].corte = true
	}
	t.corte = true
	return append(out, t)
}

func (q *maquetaCorreo) pedazosTexto(out []trozoCorreo, t trozoCorreo, s string) []trozoCorreo {
	t.estilo = q.estilo(t.e)
	partes, emojis := trozosEmoji(s)
	for n, parte := range partes {
		palabras := []string{parte}
		if !emojis[n] {
			palabras = palabrasCorreo(parte)
		}
		for _, p := range palabras {
			x := t
			x.texto, x.blanco, x.estilo.emoji = p, strings.Trim(p, " ") == "", emojis[n]
			x.corte = !x.blanco && cortaDetras(p)
			if x.estilo.escalon.Tam >= 1 {
				x.an = medirTrozo(p, x.estilo)
			}
			x.minimo = x.an
			out = append(out, x)
			t.desde += letras(p)
		}
	}
	return out
}

// palabrasCorreo parte un texto donde el navegador puede partir la línea: en los blancos —no
// en los duros— y detrás de un guion, una barra o un ideograma.
func palabrasCorreo(s string) []string {
	var out []string
	r := []rune(s)
	desde := 0
	for i := 1; i < len(r); i++ {
		blanco, antes := r[i] == ' ', r[i-1] == ' '
		if blanco != antes || !blanco && partePor(r[i-1], r[i]) {
			out = append(out, string(r[desde:i]))
			desde = i
		}
	}
	return append(out, string(r[desde:]))
}

func partePor(a, b rune) bool {
	switch a {
	case '-', '/', '?', '–', '—':
		return unicode.IsLetter(b)
	}
	return unicode.In(a, unicode.Han, unicode.Hiragana, unicode.Katakana) && unicode.IsLetter(b)
}

func cortaDetras(p string) bool {
	r := []rune(p)
	return partePor(r[len(r)-1], 'a') && len(r) > 1
}

// pedazosImagen es una imagen en línea. La que no está enseña su `alt` con la letra de
// alrededor —en un boletín, a menudo es lo único que dice qué es—, y sin él, su hueco.
func (q *maquetaCorreo) pedazosImagen(out []trozoCorreo, t trozoCorreo, im *imagenCorreo, cabe float32, medir bool) []trozoCorreo {
	t.estilo = q.estilo(t.e)
	f := q.imagenDe(im.src)
	if f == nil && !im.sinAlt {
		if im.alt == "" {
			return out
		}
		lado := ladoImagenRota * q.k
		t.img = &imagenLinea{alt: im.alt, an: lado, al: lado, rota: true}
		t.an, t.minimo = lado, lado
		out = entero(out, t)
		out[len(out)-1].corte = false
		for _, p := range palabrasCorreo(im.alt) {
			x := t
			x.img = &imagenLinea{alt: im.alt, rota: true, texto: p, an: medirTrozo(p, t.estilo)}
			x.blanco, x.an, x.minimo = p == " ", x.img.an, x.img.an
			out = append(out, x)
		}
		out[len(out)-1].corte = true
		return out
	}
	e := t.e
	base := cabe
	if medir {
		base = float32(math.Inf(1))
	}
	w, h := q.tamFoto(e, f, base)
	if medir && e.ancho.u == enCiento {
		sin := *e
		sin.ancho = medidaCSS{}
		w, h = q.tamFoto(&sin, f, base)
	}
	t.img = &imagenLinea{img: f, src: im.src, alt: im.alt, an: w, al: h, foto: fyne.NewSize(w, h), redondo: q.esquinasFoto(e, w, h)}
	t.izq = e.margen[ladoIzquierda].de(0, q.k)
	t.der = e.margen[ladoDerecha].de(0, q.k)
	t.an = w + t.izq + t.der
	t.minimo = t.an
	if e.ancho.u == enCiento || e.maxAncho.u == enCiento {
		t.minimo = 0
	}
	return entero(out, t)
}

// enteroDe es un `inline-block`: se maqueta aparte, a su medida, y se corre a su sitio al
// componer la línea.
func (q *maquetaCorreo) enteroDe(t trozoCorreo, n *nodoCorreo, cabe float32, medir bool) trozoCorreo {
	e := &n.e
	t.nodo, t.estilo = n, q.estilo(e)
	mx := e.margen[ladoIzquierda].de(cabe, q.k) + e.margen[ladoDerecha].de(cabe, q.k)
	if medir {
		a, b := q.anchosDe(n)
		t.minimo, t.an = a+mx, b+mx
		return t
	}
	w := q.anchoDe(n, cabe-mx, cabe)
	t.an, t.minimo = w+mx, w+mx
	mt, mb := e.margen[ladoArriba].de(cabe, q.k), e.margen[ladoAbajo].de(cabe, q.k)
	t.de = q.marca()
	alto := q.caja(n, e.margen[ladoIzquierda].de(cabe, q.k), mt, w)
	t.a = q.marca()
	t.al = mt + alto + mb
	t.base = t.al
	if n.clase == cajaImagen {
		return t // la de una imagen es su canto de abajo, con lo que lleve alrededor
	}
	for _, l := range q.m.Lineas[t.de.lineas:t.a.lineas] {
		if t.base == t.al || l.Base > t.base {
			t.base = l.Base
		}
		if n.flexible() {
			break // la de su primera línea, y no la de la última
		}
	}
	return t
}

// cadena son las cajas en línea en las que va `c`, de dentro afuera.
func cadena(c *cajaEnLinea) []*cajaEnLinea {
	var out []*cajaEnLinea
	for ; c != nil; c = c.padre {
		out = append(out, c)
	}
	return out
}

// abrirYCerrar le da al primer pedazo de cada caja en línea su relleno de delante, y al último
// el de detrás.
func (q *maquetaCorreo) abrirYCerrar(ts []trozoCorreo) {
	var antes []*cajaEnLinea
	for i := range ts {
		ahora := cadena(ts[i].cl)
		if i > 0 {
			for _, c := range antes {
				if !slices.Contains(ahora, c) {
					ts[i-1].cierran = append(ts[i-1].cierran, c)
				}
			}
		}
		for _, c := range ahora {
			if !slices.Contains(antes, c) {
				ts[i].abren = append(ts[i].abren, c)
			}
		}
		antes = ahora
	}
	if n := len(ts); n > 0 {
		ts[n-1].cierran = append(ts[n-1].cierran, antes...)
	}
	for i := range ts {
		t := &ts[i]
		var mas float32
		for _, c := range t.abren {
			w := q.ladoLinea(c, ladoIzquierda)
			t.izq += w
			mas += w
		}
		for _, c := range t.cierran {
			w := q.ladoLinea(c, ladoDerecha)
			t.der += w
			mas += w
		}
		t.an += mas
		t.minimo += mas
	}
}

func (q *maquetaCorreo) ladoLinea(c *cajaEnLinea, lado int) float32 {
	return q.marco(c.e, lado, 0) + c.e.margen[lado].de(0, q.k)
}

// anchosLinea es anchosDe de unas líneas: la palabra más larga y el renglón más largo.
func (q *maquetaCorreo) anchosLinea(n *nodoCorreo) (minimo, maximo float32) {
	var palabra, renglon, blancos float32
	for _, t := range q.pedazosDe(n, 0, true) {
		if t.salto {
			palabra, renglon, blancos = 0, 0, 0
			continue
		}
		if t.blanco {
			blancos += t.an
			if t.sinPartir {
				palabra += t.an
			} else {
				palabra = 0
			}
			continue
		}
		renglon += blancos + t.an
		palabra += t.minimo
		blancos = 0
		minimo, maximo = max(minimo, palabra), max(maximo, renglon)
		if t.corta() {
			palabra = 0
		}
	}
	if soloCodigo(n) {
		minimo = min(minimo, 120*q.k) // se desplaza de lado: no ensancha su celda
	}
	return minimo, maximo
}

// soloCodigo dice si unas líneas son un `<pre>` sin ajuste, que se desplaza de lado.
func soloCodigo(n *nodoCorreo) bool {
	return n.clase == cajaTexto && !slices.ContainsFunc(n.partes, func(p parteLinea) bool {
		return p.img != nil || p.nodo != nil || p.e.blancos != "pre"
	})
}

// lineas reparte lo de `n` en líneas de ancho `an` desde (x, y) y devuelve lo que ocupan.
func (q *maquetaCorreo) lineas(n *nodoCorreo, x, y, an float32) float32 {
	ts := q.pedazosDe(n, an, false)
	primera := len(q.m.Lineas)
	var (
		fila []trozoCorreo
		w    float32
		cur  = y
	)
	const roce = 0.05 // de coma flotante: lo que cabe justo, cabe
	cerrar := func(sigue bool) {
		cur += q.componer(n, fila, x, cur, an, sigue)
		fila, w = nil, 0
	}
	for k := 0; k < len(ts); {
		palabra, conTinta := palabraDe(ts[k:])
		k += len(palabra)
		if len(fila) > 0 && w+conTinta > an+roce {
			cerrar(true)
		}
		if len(fila) == 0 && conTinta > an+roce {
			palabra = romper(palabra, an)
		}
		for _, t := range palabra {
			if len(fila) > 0 && !t.blanco && !t.salto && w+t.an > an+roce && len(palabra) > 1 && !t.sinPartir {
				cerrar(true)
			}
			fila = append(fila, t)
			w += t.an
		}
		if palabra[len(palabra)-1].salto {
			cerrar(false)
		}
	}
	if len(fila) > 0 {
		cerrar(false)
	}
	if soloCodigo(n) && len(n.partes) > 0 {
		q.m.ponerLado(n.partes[0].bloque, primera, false, x, y, an, cur-y)
	}
	return cur - y
}

// palabraDe son los pedazos del principio de `ts` que van juntos en una línea, y lo que ocupan
// sin el blanco del final.
func palabraDe(ts []trozoCorreo) (palabra []trozoCorreo, conTinta float32) {
	var ancho float32
	for i := range ts {
		if !ts[i].blanco && !ts[i].salto {
			conTinta = ancho + ts[i].an
		}
		ancho += ts[i].an
		if ts[i].corta() {
			return ts[:i+1], conTinta
		}
	}
	return ts, conTinta
}

// romper parte por letras una palabra que no cabe en una línea entera (`break-word`).
func romper(palabra []trozoCorreo, an float32) []trozoCorreo {
	out := make([]trozoCorreo, 0, len(palabra))
	for _, t := range palabra {
		if t.sinPartir || t.img != nil || t.nodo != nil || t.salto || t.blanco || t.an <= an {
			out = append(out, t)
			continue
		}
		ps := partirPalabra([]pedazo{t.pedazo}, max(an-t.izq-t.der, 1))
		for i, p := range ps {
			x := t
			x.pedazo, x.an = p, p.ancho()
			if i > 0 {
				x.izq, x.abren = 0, nil
			}
			if i < len(ps)-1 {
				x.der, x.cierran = 0, nil
			}
			x.an += x.izq + x.der
			out = append(out, x)
		}
	}
	return out
}

// vertical es lo que un pedazo pide por encima y por debajo de la línea base, y lo que se baja
// de ella. `suelto` es el que va arriba o abajo de la línea y no mueve su base.
func (q *maquetaCorreo) vertical(t *trozoCorreo, padre *estiloCorreo) (arriba, abajo float32, suelto bool) {
	var al, base float32
	switch {
	case t.nodo != nil:
		al, base = t.al, t.base
	case t.img != nil && t.img.rota:
		if t.img.texto == "" {
			return t.img.al * 0.8, t.img.al * 0.2, false
		}
		arriba, abajo = q.metrica(t.estilo.escalon)
		return arriba, abajo, false
	case t.img != nil:
		al = t.img.al + t.e.margen[ladoArriba].de(0, q.k) + t.e.margen[ladoAbajo].de(0, q.k)
		base = al
	default:
		arriba, abajo = q.metrica(t.estilo.escalon)
		return arriba - t.estilo.bajar, abajo + t.estilo.bajar, false
	}
	switch t.e.vertical {
	case "top", "text-top", "bottom", "text-bottom":
		return al, 0, true
	case "middle":
		x := padre.tam * q.k * 0.5 // la altura de la equis de fuera
		return al/2 + x/2, al/2 - x/2, false
	}
	return base, al - base, false
}

// componer arma una línea en `y` y devuelve su alto.
func (q *maquetaCorreo) componer(n *nodoCorreo, fila []trozoCorreo, x, y, an float32, sigue bool) float32 {
	esc := tema.Escalon{Tam: n.e.tam * q.k, Linea: q.interlinea(&n.e)}
	arriba, abajo := q.metrica(esc)
	var suelto float32
	ts := juntarIguales(fila)
	if n.e.alinear == "justify" && sigue {
		justificar(ts, an)
	}
	xs := make([]float32, len(ts))
	var w, util float32
	for i := range ts {
		t := &ts[i]
		xs[i] = w
		w += t.an
		if !t.blanco && !t.salto {
			util = w - (t.an - anchoConTinta(t))
		}
		if t.salto {
			continue
		}
		a, b, s := q.vertical(t, &n.e)
		if s {
			suelto = max(suelto, a)
			continue
		}
		arriba, abajo = max(arriba, a), max(abajo, b)
	}
	alto := max(arriba+abajo, suelto)
	base := y + arriba
	switch n.e.alinear {
	case "center":
		x += max((an-util)/2, 0)
	case "right":
		x += max(an-util, 0)
	}
	q.cajasDeLinea(ts, xs, x, base)
	desdeLinea := len(q.m.Lineas)
	for i := range ts {
		q.ponerTrozo(&ts[i], x+xs[i], y, alto, base, &n.e, desdeLinea, esc)
	}
	q.repartirZonas(desdeLinea, x, util)
	return alto
}

// anchoConTinta es lo que ocupa un texto sin los blancos del final, que cuelgan.
// justificar reparte entre los blancos de una línea lo que le falta para llegar a `an`.
func justificar(ts []trozoCorreo, an float32) {
	fin := len(ts)
	for fin > 0 && (ts[fin-1].blanco || ts[fin-1].salto) {
		fin--
	}
	var w float32
	huecos := 0
	for i := range fin {
		t := &ts[i]
		texto := t.texto
		if i == fin-1 { // los de detrás de la última palabra no cuentan
			texto = strings.TrimRight(texto, " ")
			w += anchoConTinta(t)
		} else {
			w += t.an
		}
		huecos += huecosDe(texto)
	}
	if huecos == 0 || w >= an {
		return
	}
	cada := (an - w) / float32(huecos)
	for i := range fin {
		if t := &ts[i]; t.texto != "" && huecosDe(t.texto) > 0 {
			t.estilo.entrePalabras += cada
			t.an += cada * float32(huecosDe(t.texto))
		}
	}
}

func anchoConTinta(t *trozoCorreo) float32 {
	if t.img != nil || t.nodo != nil || t.der > 0 {
		return t.an
	}
	s := strings.TrimRight(t.texto, " ")
	if len(s) == len(t.texto) {
		return t.an
	}
	return t.izq + medirTrozo(s, t.estilo)
}

// juntarIguales une los pedazos seguidos del mismo estilo y los mide enteros: la letra lleva
// su espaciado entre palabras.
func juntarIguales(fila []trozoCorreo) []trozoCorreo {
	out := make([]trozoCorreo, 0, len(fila))
	for _, t := range fila {
		if n := len(out); n > 0 {
			u := &out[n-1]
			if t.texto != "" && u.texto != "" && !t.salto && !u.salto && t.estilo == u.estilo && t.cl == u.cl && t.bloque == u.bloque &&
				u.der == 0 && t.izq == 0 && t.desde == u.desde+letras(u.texto) {
				u.texto += t.texto
				u.blanco = u.blanco && t.blanco
				u.cierran, u.der = t.cierran, t.der
				u.an = u.izq + u.der
				if u.estilo.escalon.Tam >= 1 {
					u.an += medirTrozo(u.texto, u.estilo)
				}
				continue
			}
		}
		out = append(out, t)
	}
	return out
}

// ponerTrozo mete un pedazo ya colocado en su línea, que es la del último de su bloque.
func (q *maquetaCorreo) ponerTrozo(t *trozoCorreo, x, y, alto, base float32, padre *estiloCorreo, desdeLinea int, esc tema.Escalon) {
	_, _, suelto := q.vertical(t, padre)
	if t.nodo != nil {
		arriba, _, _ := q.vertical(t, padre)
		dy := base - arriba
		if suelto {
			dy = y
			if strings.HasSuffix(t.e.vertical, "bottom") {
				dy = y + alto - t.al
			}
		}
		q.correr(t.de, t.a, x+t.izq, dy)
		return
	}
	lin := q.m.Lineas
	if len(lin) == desdeLinea || lin[len(lin)-1].Bloque != t.bloque {
		q.m.Lineas = append(q.m.Lineas, LineaProsa{Bloque: t.bloque, Y: y, Alto: alto, Base: base, X0: x, X1: x, Desde: t.desde, Hasta: t.desde, escalon: esc})
	}
	l := &q.m.Lineas[len(q.m.Lineas)-1]
	if t.salto {
		return
	}
	hasta := t.desde + t.letras()
	l.Hasta = max(l.Hasta, hasta)
	z := Trozo{Texto: t.texto, X: x + t.izq, Ancho: t.an - t.izq - t.der, Desde: t.desde, Hasta: hasta, estilo: t.estilo, img: t.img}
	if t.img != nil && !t.img.rota {
		arriba, _, _ := q.vertical(t, padre)
		pie := base - arriba + t.img.al + t.e.margen[ladoArriba].de(0, q.k)
		switch {
		case suelto && strings.HasSuffix(t.e.vertical, "bottom"):
			pie = y + alto - t.e.margen[ladoAbajo].de(0, q.k)
		case suelto:
			pie = y + t.img.al + t.e.margen[ladoArriba].de(0, q.k)
		}
		z.estilo.bajar = pie - base
	}
	if t.img != nil || t.estilo.escalon.Tam >= 1 {
		l.Trozos = append(l.Trozos, z)
	}
	l.X1 = x + anchoConTinta(t)
}

// repartirZonas les da a los bloques que comparten una línea —los de los lados de un botón— la
// franja que le toca a cada uno para el puntero.
func (q *maquetaCorreo) repartirZonas(desde int, x, util float32) {
	lin := q.m.Lineas[desde:]
	if len(lin) < 2 {
		return
	}
	for i := range lin {
		lin[i].ZonaX0, lin[i].ZonaX1 = lin[i].X0, max(lin[i].X1, lin[i].X0+1)
		if i == 0 {
			lin[i].ZonaX0 = x
		}
		if i == len(lin)-1 {
			lin[i].ZonaX1 = max(lin[i].ZonaX1, x+util)
		}
		lin[i].ZonaY0, lin[i].ZonaY1 = lin[i].Y, lin[i].Y+lin[i].Alto
	}
}

// cajasDeLinea pinta el fondo y el borde de los elementos en línea, por la caja de su letra
// más su relleno, y los hace pulsables enteros.
func (q *maquetaCorreo) cajasDeLinea(ts []trozoCorreo, xs []float32, x, base float32) {
	var vistas []*cajaEnLinea
	for i := range ts {
		for _, c := range slices.Backward(cadena(ts[i].cl)) {
			if slices.Contains(vistas, c) {
				continue
			}
			vistas = append(vistas, c)
			fin := i
			for fin+1 < len(ts) && slices.Contains(cadena(ts[fin+1].cl), c) {
				fin++
			}
			q.cajaDeLinea(c, &ts[i], &ts[fin], x+xs[i], x+xs[fin]+ts[fin].an, base)
		}
	}
}

func (q *maquetaCorreo) cajaDeLinea(c *cajaEnLinea, a, b *trozoCorreo, x0, x1, base float32) {
	e := *c.e
	for _, f := range cadena(c.padre) {
		if slices.Contains(a.abren, f) {
			x0 += q.ladoLinea(f, ladoIzquierda)
		}
		if slices.Contains(b.cierran, f) {
			x1 -= q.ladoLinea(f, ladoDerecha)
		}
	}
	if slices.Contains(a.abren, c) {
		x0 += e.margen[ladoIzquierda].de(0, q.k)
	} else {
		e.borde[ladoIzquierda], e.radio[0], e.radio[3] = bordeCorreo{}, 0, 0
	}
	if slices.Contains(b.cierran, c) {
		x1 -= e.margen[ladoDerecha].de(0, q.k)
	} else {
		e.borde[ladoDerecha], e.radio[1], e.radio[2] = bordeCorreo{}, 0, 0
	}
	tam := e.tam * q.k
	arriba := ascensoLetra*tam + q.marco(&e, ladoArriba, 0)
	alto := cajaLetra*tam + q.marco(&e, ladoArriba, 0) + q.marco(&e, ladoAbajo, 0)
	y := base + e.bajar*q.k - arriba
	q.cerrarFondo(q.fondo(&e, x0, y, x1-x0), alto)
	if e.href != "" {
		q.m.zonas = append(q.m.zonas, zonaCorreo{x0, y, x1 - x0, alto, e.href})
	}
}

// ---- El pintado ----

// pintarAdornoCorreo pinta la caja de un correo.
func pintarAdornoCorreo(a Adorno, v tema.Variante) []fyne.CanvasObject {
	p := a.correo
	switch {
	case p.marca != nil:
		t := *p.marca
		t.X = a.X
		return pintarTrozo(LineaProsa{Base: a.Y}, t, v)
	case p.punto != "":
		r := rect(p.fondo, a.X, a.Y, a.An, a.Al, a.An/2)
		switch p.punto {
		case "square":
			r.CornerRadius = 0
		case "circle":
			r.FillColor, r.StrokeColor, r.StrokeWidth = color.Transparent, p.fondo, 1
		}
		return []fyne.CanvasObject{r}
	}
	tope := min(a.An, a.Al) / 2
	var radio [4]float32
	for i, r := range p.radio {
		radio[i] = min(r, tope)
	}
	b := p.borde
	if len(p.capas) > 0 {
		return pintarConCapas(a, radio)
	}
	if bordeRedondo(b, radio) {
		// El borde de una caja redonda es la caja entera de su color con el fondo encima; sin
		// fondo, un trazo, que Fyne centra en el canto.
		if p.fondo.A == 255 {
			return []fyne.CanvasObject{redondeada(b[0].c, a, 0, radio), redondeada(p.fondo, a, b[0].an, radio)}
		}
		r := redondeada(p.fondo, a, b[0].an/2, radio)
		r.StrokeColor, r.StrokeWidth = b[0].c, b[0].an
		return []fyne.CanvasObject{r}
	}
	var out []fyne.CanvasObject
	if p.fondo.A > 0 {
		out = append(out, redondeada(p.fondo, a, 0, radio))
	}
	for i := range b {
		out = append(out, pintarBorde(b[i], i, a)...)
	}
	return out
}

// redondeada es la caja de `a` metida `dentro` por cada lado, con sus esquinas.
func redondeada(c color.NRGBA, a Adorno, dentro float32, radio [4]float32) *canvas.Rectangle {
	r := rect(c, a.X+dentro, a.Y+dentro, a.An-2*dentro, a.Al-2*dentro, 0)
	for i := range radio {
		radio[i] = max(radio[i]-dentro, 0)
	}
	if radio[0] == radio[1] && radio[1] == radio[2] && radio[2] == radio[3] {
		r.CornerRadius = radio[0]
		return r
	}
	r.TopLeftCornerRadius, r.TopRightCornerRadius, r.BottomRightCornerRadius, r.BottomLeftCornerRadius = radio[0], radio[1], radio[2], radio[3]
	return r
}

// pintarBorde es el de un lado, por dentro de la caja.
func pintarBorde(b bordePintado, lado int, a Adorno) []fyne.CanvasObject {
	if b.an <= 0 {
		return nil
	}
	x, y, an, al := a.X, a.Y, a.An, a.Al
	switch lado {
	case ladoArriba:
		al = b.an
	case ladoAbajo:
		y, al = a.Y+a.Al-b.an, b.an
	case ladoIzquierda:
		an = b.an
	case ladoDerecha:
		x, an = a.X+a.An-b.an, b.an
	}
	tira := float32(0)
	switch b.tipo {
	case "dashed":
		tira = 3 * max(b.an, 1)
	case "dotted":
		tira = max(b.an, 1)
	}
	if tira == 0 {
		return []fyne.CanvasObject{rect(b.c, x, y, an, al, 0)}
	}
	var out []fyne.CanvasObject
	largo := max(an, al)
	paso := max(2*tira, largo/200) // un borde larguísimo no son mil objetos
	for d := float32(0); d < largo; d += paso {
		t := min(tira, largo-d)
		if an > al {
			out = append(out, rect(b.c, x+d, y, t, al, 0))
		} else {
			out = append(out, rect(b.c, x, y+d, an, t, 0))
		}
	}
	return out
}

// pintarSinFoto es una imagen que no está: el icono y, detrás, su `alt`.
func pintarSinFoto(l LineaProsa, t Trozo, v tema.Variante) []fyne.CanvasObject {
	if t.img.texto != "" {
		t.Texto, t.img = t.img.texto, nil
		return pintarTrozo(l, t, v)
	}
	lado := t.img.al * 0.85
	ic := iconos.TrazoConTinta(iconos.Imagen, lado, t.estilo.tinta).Objeto()
	ic.Resize(fyne.NewSize(lado, lado))
	ic.Move(fyne.NewPos(t.X, l.Base-t.img.al*0.72))
	return []fyne.CanvasObject{ic}
}
