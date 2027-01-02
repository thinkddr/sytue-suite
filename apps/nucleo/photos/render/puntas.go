// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Pintar con una punta
//
// Un trazo es una ristra de TOQUES: la punta se posa cada cierto trecho y en cada uno dice su
// tamaño, su giro, su color. Dónde caen y cómo son se decide midiendo en partes de la foto, y el
// azar sale de dónde empieza el trazo y de cuántos van: la previa y el original de 40 Mpx tienen
// las mismas motas en los mismos sitios.
//
// Lo que tapa se junta aparte, y solo al acabar el trazo cae sobre lo ya pintado, con su opacidad:
// así cruzarse a sí mismo no lo hace más oscuro que lo que se pidió.

// medio es el plano en el que se pinta: la foto de partida entera, a ese tamaño, y si el lienzo se
// sale de ella, lo que se sale.
type medio struct {
	w, h   int
	lado   float64 // lo que mide el lado largo de la foto
	fw, fh float64 // lo que mide ella
	x0, y0 float64 // y dónde empieza, en píxeles enteros
	lejos  tramo
}

// laFoto es ella sola, en partes de sí misma.
var laFoto = tramo{0, 0, 1, 1}

// medioDe es el de una foto de esas medidas y lo que ocupa con su lienzo.
func medioDe(ow, oh int, lejos tramo, lado float64) medio {
	largo := float64(max(ow, oh))
	kx, ky := float64(ow)/largo, float64(oh)/largo
	if lejos != laFoto {
		lado *= min(1, maxLadoDePintura/(lado*max((lejos.x1-lejos.x0)*kx, (lejos.y1-lejos.y0)*ky)))
	}
	m := medio{w: max(1, int(math.Round(kx*lado))), h: max(1, int(math.Round(ky*lado))), lado: lado, lejos: lejos}
	m.fw, m.fh = float64(m.w), float64(m.h)
	if lejos != laFoto {
		m.x0, m.y0 = math.Ceil(-lejos.x0*m.fw), math.Ceil(-lejos.y0*m.fh)
		m.w += int(m.x0 + math.Ceil((lejos.x1-1)*m.fw))
		m.h += int(m.y0 + math.Ceil((lejos.y1-1)*m.fh))
	}
	return m
}

func (m medio) rect() image.Rectangle { return image.Rect(0, 0, m.w, m.h) }

// en es dónde cae un punto de la foto, en partes de ella.
func (m medio) en(u, v float64) (x, y float64) { return u*m.fw + m.x0, v*m.fh + m.y0 }

// deLaFoto lleva los píxeles de una foto de w×h a los del plano.
func (m medio) deLaFoto(w, h int) matriz {
	return matriz{m.fw / float64(w), 0, m.x0, 0, m.fh / float64(h), m.y0, 0, 0, 1}
}

// menor es el mismo plano con otro lado para la foto.
func (m medio) menor(lado float64) medio { return medioDe(int(m.fw), int(m.fh), m.lejos, lado) }

// toque es una vez que se posa la punta, en píxeles del plano.
type toque struct {
	x, y, r  float64
	sen, cos float64
	redondez float64
	dureza   float64
	flujo    float64 // cuánto pone
	tope     float64 // hasta dónde llega el trazo ahí
	reves    bool    // la de un espejo
	// dibujo es cuál de los suyos, y entre, cuánto del siguiente.
	dibujo int
	entre  float64
	// gira y tinta son lo que cambia el color: el tono, en grados, y su saturación y su luz.
	color [3]float64
}

// Cada cuánto se posa una punta que no deja huecos, en veces su tamaño.
const (
	pasoSeguido  = 0.05
	pasoParecido = 0.2 // la que mira la foto en cada toque
	pasoMezcla   = 0.0625
	// flujoDe es el trecho en el que se gasta el flujo de una punta seguida.
	flujoDe = 0.1
	// lejosDe son los tamaños que tarda en llegar al final lo que cambia con la distancia, y vuelta,
	// los toques de un ciclo.
	lejosDe = 20
	vuelta  = 32
)

// ristra son los toques de un trazo y lo que hay que saber de todos ellos.
type ristra struct {
	toques []toque
	caja   image.Rectangle
	// seguida: no insiste, se queda con lo que más tape. Es como pinta el pincel redondo de siempre.
	seguida bool
	colores bool // no todos son del mismo color
}

// cadaCuanto es cada cuánto se posa, en veces su tamaño.
func cadaCuanto(t domain.Trazo, p domain.Punta) float64 {
	switch {
	case t.Param("brocha", 0) > 0:
		return pasoMezcla
	case t.Param("tolerancia", -1) >= 0:
		return max(pasoParecido, p.Param("separa"))
	case p.Param("separa") > 0:
		return max(0.01, p.Param("separa"))
	}
	return pasoSeguido
}

// copiasDe es cuántas veces se repite un trazo por su simetría.
func copiasDe(t domain.Trazo) int { return max(1, 2*int(t.Param("simetria", 0))) }

// largoDe es lo que mide un trazo, en partes del lado largo.
func largoDe(t domain.Trazo, m medio) (largo float64) {
	c := t.Camino()
	for i := 2; i+1 < len(c); i += 2 {
		largo += math.Hypot((c[i]-c[i-2])*m.fw, (c[i+1]-c[i-1])*m.fh)
	}
	return largo / m.lado
}

// variando es lo que cambia a lo largo del trazo, con su curva ya hecha.
type variando struct {
	domain.Variacion
	en    func(float64) float64
	canal []byte
	n     int
}

func (v *variando) vale(e *estado) float64 {
	var x float64
	switch v.Con {
	case "azar":
		x = azar.En(e.i, v.n, e.semilla)
	case "direccion":
		x = e.hacia
	case "ciclo":
		k := e.i % vuelta
		x = 1 - math.Abs(2*float64(k)/vuelta-1)
	case "distancia":
		x = min(1, e.andado/lejosDe)
	default:
		x = e.canal(v)
	}
	if v.en != nil {
		x = clamp01(v.en(x))
	}
	return x
}

// siFaltaCanal es lo que marca un canal que el trazo no trae: el ratón no aprieta ni se inclina.
var siFaltaCanal = map[string]float64{domain.CanalPresion: 1, "lentitud": 1, domain.CanalRueda: 1}

// estado es por dónde va la mano.
type estado struct {
	semilla uint32
	i       int     // cuántos toques van
	andado  float64 // en veces el tamaño del pincel
	hacia   float64 // de 0 a 1, la vuelta entera
	seg     int     // entre qué dos puntos
	s       float64
}

func (e *estado) canal(v *variando) float64 {
	if v.canal == nil {
		return siFaltaCanal[v.Con]
	}
	a := float64(v.canal[e.seg]) / 255
	b := float64(v.canal[min(e.seg+1, len(v.canal)-1)]) / 255
	x := a + (b-a)*e.s
	if v.Con == "lentitud" {
		return 1 - x
	}
	return x
}

func semillaDe(t domain.Trazo, cual int) uint32 {
	c := t.Camino()
	return azar.Semilla(azar.Semilla(uint32(int32(math.Round(c[0]*1e4))), int(math.Round(c[1]*1e4))), cual) //nolint:gosec // basta con que sea la misma
}

// maxToques son los de un trazo: con más, se posa más de tarde en tarde.
const maxToques = 1 << 17

// ristraDe da los toques de un trazo con su punta en el plano `m`. `cual` es la punta de dentro de
// otra, para que no caigan las dos en los mismos sitios.
func ristraDe(t domain.Trazo, p domain.Punta, m medio, cual int, cada float64) ristra { //nolint:gocyclo,gocognit // una rama por cada cosa que cambia una punta
	z := ristra{seguida: p.Param("separa") == 0 && p.Param("flujo") == 1 && t.Param("brocha", 0) == 0}
	camino := t.Camino()
	radio := t.Radio * m.lado
	varia := make([]variando, len(p.Varia))
	for i, v := range p.Varia {
		canal := v.Con
		if canal == "lentitud" {
			canal = domain.CanalVelocidad
		}
		varia[i] = variando{Variacion: v, en: curvaEn(v.Curva, true), canal: t.Canales[canal], n: i}
		if v.Cuanto == 0 {
			continue
		}
		switch v.Que {
		case "flujo":
			z.seguida = false
		case "tono", "saturacion", "luz":
			z.colores = true
		}
	}
	base := toque{
		redondez: p.Param("redondez"), dureza: t.Dureza, flujo: p.Param("flujo"), tope: p.Param("acumula"),
	}
	if cual > 0 {
		if d, hay := p.Params["dureza"]; hay {
			base.dureza = d
		}
	}
	angulo := p.Param("angulo")
	n := len(camino) / 2
	largo := largoDe(t, m) * m.lado
	e := estado{semilla: semillaDe(t, cual)}
	minimo := max(0.35, largo/maxToques*float64(copiasDe(t)))
	nd := len(p.Dibujos)
	poner := func(x, y float64) (paso float64) {
		d, r, giro, dibujo := base, radio, angulo, -1.0
		dx, dy := 0.0, 0.0
		for k := range varia {
			v := &varia[k]
			if v.Cuanto == 0 {
				continue
			}
			x := v.vale(&e)
			queda := 1 - v.Cuanto*(1-x)
			switch v.Que {
			case "tamanyo":
				r *= queda
			case "acumula":
				d.tope *= queda
			case "dureza":
				d.dureza *= queda
			case "flujo":
				d.flujo *= queda
			case "redondez":
				d.redondez = max(0.01, d.redondez*queda)
			case "angulo":
				if v.Con == "azar" {
					x -= 0.5
				}
				giro += v.Cuanto * 360 * x
			case "x":
				dx = v.Cuanto * (2*x - 1) * 2 * radio
			case "y":
				dy = v.Cuanto * (2*x - 1) * 2 * radio
			case "tono":
				d.color[0] = v.Cuanto * (2*x - 1) * 180
			case "saturacion":
				d.color[1] = v.Cuanto * (2*x - 1)
			case "luz":
				d.color[2] = v.Cuanto * (2*x - 1)
			case "dibujo":
				if v.Con != "ciclo" {
					dibujo = x
				}
			}
		}
		if nd > 1 {
			switch {
			case dibujo < 0:
				d.dibujo = e.i % nd
			case p.Param("interpola") != 0:
				d.dibujo = min(nd-1, int(dibujo*float64(nd-1)))
				d.entre = dibujo*float64(nd-1) - float64(d.dibujo)
			default:
				d.dibujo = min(nd-1, int(dibujo*float64(nd)))
			}
		}
		d.r = r
		if r > 0.02 && d.flujo > 0 && d.tope > 0 {
			d.sen, d.cos = math.Sincos(giro * math.Pi / 180)
			d.x, d.y = x+dx, y+dy
			z.repetido(d, t, m)
		}
		e.i++
		return max(minimo, 2*max(r, 0.1*radio)*cada)
	}
	x0, y0 := m.en(camino[0], camino[1])
	if n > 1 {
		// El primero ya mira hacia donde va a ir.
		x1, y1 := m.en(camino[2], camino[3])
		e.hacia = rumbo(x1-x0, y1-y0)
	}
	falta := poner(x0, y0)
	for i := 1; i < n; i++ {
		x1, y1 := m.en(camino[2*i], camino[2*i+1])
		tramo := math.Hypot(x1-x0, y1-y0)
		if tramo > 0 {
			e.hacia, e.seg = rumbo(x1-x0, y1-y0), i-1
		}
		hecho := 0.0
		for ; falta <= tramo-hecho; falta = poner(x0+(x1-x0)*e.s, y0+(y1-y0)*e.s) {
			hecho += falta
			e.s = hecho / tramo
			e.andado += falta / (2 * radio)
		}
		falta -= tramo - hecho
		e.andado += (tramo - hecho) / (2 * radio)
		x0, y0 = x1, y1
	}
	if n > 1 && (z.seguida || t.Param("brocha", 0) > 0) {
		e.s = 1
		poner(x0, y0) // hasta donde se soltó; con las demás se notaría que ahí se insiste
	}
	if cada < flujoDe {
		// Posándose más a menudo pone menos cada vez, y a lo largo pone lo mismo.
		for i := range z.toques {
			z.toques[i].flujo = 1 - math.Pow(1-z.toques[i].flujo, cada/flujoDe)
		}
	}
	z.caja = z.caja.Intersect(m.rect())
	return z
}

func rumbo(dx, dy float64) float64 {
	a := math.Atan2(dy, dx) / (2 * math.Pi)
	return a - math.Floor(a)
}

// repetido pone un toque y sus copias por la simetría: con espejo, tantas giradas como ejes y otras
// tantas del revés; sin él, todas giradas.
func (z *ristra) repetido(d toque, t domain.Trazo, m medio) {
	n := int(t.Param("simetria", 0))
	if n == 0 {
		z.poner(d)
		return
	}
	cx, cy := m.en(t.Param("sx", 0.5), t.Param("sy", 0.5))
	espejo := t.Param("espejo", 0) != 0
	eje := t.Param("sangulo", 0) * math.Pi / 180
	sg, cg := math.Sincos(d.giro())
	for k := range 2 * n {
		giro, reves := float64(k)*math.Pi/float64(n), false
		if espejo {
			giro, reves = float64(k/2)*2*math.Pi/float64(n), k%2 == 1
		}
		x, y := d.x-cx, d.y-cy
		ux, uy := cg, sg
		if reves {
			// El eje es una recta que pasa por el centro: a 0 grados, de arriba abajo.
			s, c := math.Sincos(eje)
			a := -x*c - y*s // lo que se aparta de él
			x, y = x+2*a*c, y+2*a*s
			b := -ux*c - uy*s
			ux, uy = ux+2*b*c, uy+2*b*s
		}
		s, c := math.Sincos(giro)
		o := d
		o.x, o.y = cx+x*c-y*s, cy+x*s+y*c
		o.cos, o.sen = ux*c-uy*s, ux*s+uy*c
		o.reves = reves
		z.poner(o)
	}
}

func (d *toque) giro() float64 { return math.Atan2(d.sen, d.cos) }

func (z *ristra) poner(d toque) {
	caja := d.caja()
	if z.toques = append(z.toques, d); z.caja.Empty() {
		z.caja = caja
		return
	}
	z.caja = z.caja.Union(caja)
}

// caja son los píxeles que puede tocar. Lejos del plano da igual dónde: un entero de muy lejos no
// cabe en ninguna máquina.
func (d *toque) caja() image.Rectangle {
	r := d.r*math.Sqrt2 + 1.5 // la esquina de un cuadrado girado
	en := func(v float64) int { return int(min(max(v, -1<<20), 1<<20)) }
	return image.Rect(en(d.x-r)-1, en(d.y-r)-1, en(d.x+r)+2, en(d.y+r)+2)
}

// # Lo que tapa cada toque

// maxTabla es en cuántos pasos se guarda lo que tapa una punta redonda, por el cuadrado de lo que
// se aparta del centro: así no hay que hacer ninguna raíz en cada píxel.
const maxTabla = 1024

// tablasDe guarda las que hacen falta en un trazo: con el tamaño y la dureza al azar son muchas,
// pero se parecen.
type tablasDe map[[2]int][]float32

// una es la tabla de una punta de ese radio menor, en píxeles, y esa dureza.
func (t tablasDe) una(menor, dureza float64) []float32 {
	// Un píxel de borde por lo menos: más duro que eso son escaleras.
	filo := min(1, 1/max(menor, 1e-3))
	clave := [2]int{int(math.Round(filo * 256)), int(math.Round(dureza * 100))}
	if v := t[clave]; v != nil {
		return v
	}
	v := make([]float32, maxTabla+1)
	// El borde cae a la mitad del píxel.
	medio, ancho := (1+dureza)/2, max(filo, 1-dureza)
	for i := range v {
		d := math.Sqrt(float64(i)/maxTabla) * (1 + filo/2)
		v[i] = float32(1 - suave((d-medio)/ancho+0.5))
	}
	v[maxTabla] = 0
	t[clave] = v
	return v
}

// golpe es lo que hace falta para poner los toques de un trazo.
type golpe struct {
	punta    domain.Punta
	formas   []*forma
	tablas   [][]float32 // la de cada toque sin dibujo
	papel    *papel
	enToque  bool // el papel se nota en cada toque, y no en el trazo entero
	cuadrada bool
	pixel    bool
}

func golpeDe(p domain.Punta, z ristra, m medio) *golpe {
	g := &golpe{punta: p, cuadrada: p.Param("cuadrada") != 0, pixel: p.Param("pixel") != 0}
	for _, d := range p.Dibujos {
		g.formas = append(g.formas, huellaDe(d))
	}
	if modo := p.Param("texmodo"); p.Textura != nil && modo != 0 {
		g.papel = papelDe(*p.Textura, p.Param("texescala"), p.Param("texinvertida") != 0, m)
		g.enToque = modo == 1
	}
	if len(g.formas) == 0 {
		tablas := tablasDe{}
		g.tablas = make([][]float32, len(z.toques))
		for i, d := range z.toques {
			g.tablas[i] = tablas.una(max(d.r, 0.5)*d.redondez, d.dureza)
		}
	}
	return g
}

// renglon es una fila de píxeles vista desde un toque: dónde cae el primero en la punta, que mide de
// -1 a 1, y cuánto se mueve de uno al siguiente.
type renglon struct {
	u, v, du, dv float64
	r            float64
	poco         float32 // la que es más pequeña que un píxel, lo que ocupa de él
	tapa         []float32
	de, a        int // el trozo en el que tapa algo
}

func (z *renglon) pon(k int, t float32) {
	z.tapa[k] = t * z.poco
	z.de, z.a = min(z.de, k), k+1
}

// fila da lo que tapa el toque `i` en una fila de píxeles desde x0, y el color si lo trae el dibujo.
// Devuelve el trozo en el que tapa algo.
func (g *golpe) fila(i int, d *toque, y, x0, x1 int, tapa []float32, color [][3]float32) (de, a int) {
	tapa = tapa[:x1-x0]
	clear(tapa)
	r := max(d.r, 0.5)
	px, py := float64(x0)+0.5-d.x, float64(y)+0.5-d.y
	z := renglon{
		u: (px*d.cos + py*d.sen) / r, v: (py*d.cos - px*d.sen) / (r * d.redondez),
		du: d.cos / r, dv: -d.sen / (r * d.redondez), r: r, poco: 1, tapa: tapa, de: len(tapa),
	}
	if d.r < 0.5 {
		z.poco = float32(4 * d.r * d.r)
	}
	if d.reves {
		z.v, z.dv = -z.v, -z.dv
	}
	if len(g.formas) > 0 {
		g.dibujada(&z, d, color)
	} else {
		g.lisa(&z, g.tablas[i], 1/(r*d.redondez))
	}
	return z.de, z.a
}

// dibujada es la fila de una punta con forma.
func (g *golpe) dibujada(z *renglon, d *toque, color [][3]float32) {
	f, otra := g.formas[d.dibujo], (*forma)(nil)
	if d.entre > 0 && d.dibujo+1 < len(g.formas) {
		otra = g.formas[d.dibujo+1]
	}
	n := f.nivelDe(z.r)
	var suyo *nivel
	if otra != nil {
		suyo = otra.nivelDe(z.r)
	}
	for k := range z.tapa {
		u, v := z.u+float64(k)*z.du, z.v+float64(k)*z.dv
		if math.Abs(u) >= 1.05 || math.Abs(v) >= 1.05 {
			continue
		}
		t, c := f.en(n, u, v)
		if otra != nil {
			t2, c2 := otra.en(suyo, u, v)
			e := float32(d.entre)
			for j := range c {
				c[j] += (c2[j] - c[j]) * e
			}
			t += (t2 - t) * e
		}
		if g.pixel {
			t = float32(math.Round(float64(t)))
		}
		if t <= 0 {
			continue
		}
		z.pon(k, t)
		if color != nil {
			color[k] = c
		}
	}
}

// lisa es la de una redonda o cuadrada, con lo que tapa según lo lejos que esté del centro.
func (g *golpe) lisa(z *renglon, tabla []float32, filo float64) {
	hasta := 1 + min(1, filo)/2
	k2 := maxTabla / (hasta * hasta)
	u, v := z.u, z.v
	for k := range z.tapa {
		q := u*u + v*v
		if g.cuadrada {
			q = max(u*u, v*v)
		}
		if g.pixel {
			if q <= 1 {
				z.pon(k, 1)
			}
		} else if j := q * k2; j < maxTabla {
			if t := tabla[int(j)]; t > 0 {
				z.pon(k, t)
			}
		}
		u, v = u+z.du, v+z.dv
	}
}

// mano es lo que ha tapado un trazo, y de qué color si no es de uno solo.
type mano struct {
	image.Rectangle
	tapa  []uint16
	color []uint16 // tres por píxel, o nada
}

func (m *mano) fila(y int) (tapa, color []uint16) {
	w := m.Dx()
	i := (y - m.Min.Y) * w
	if m.color != nil {
		color = m.color[3*i:][:3*w]
	}
	return m.tapa[i:][:w], color
}

// alto es de cuántas filas es cada tarea al repartir un trazo.
const altoDeTarea = 32

// maxRecortes son los píxeles que se miran de una vez al pintar solo sobre lo que se parece.
const maxRecortes = 8 << 20

// pasada posa todos los toques. `tinta` es el color de cada uno, si hay más de uno; `solo`, dónde
// puede caer cada toque.
func (g *golpe) pasada(parar parada, z ristra, tinta func(d *toque) [3]float32, solo func(i int, d *toque) *recorte) *mano {
	m := &mano{Rectangle: z.caja, tapa: make([]uint16, z.caja.Dx()*z.caja.Dy())}
	if tinta != nil {
		m.color = make([]uint16, 3*len(m.tapa))
	}
	if solo == nil {
		g.posar(parar, m, z, 0, len(z.toques), tinta, nil)
	}
	for i := 0; solo != nil && i < len(z.toques); {
		if parar() != nil {
			break
		}
		// De unos cuantos en unos cuantos: los de un trazo largo no caben todos a la vez.
		hasta, area := i, 0
		for ; hasta < len(z.toques) && (hasta == i || area < maxRecortes); hasta++ {
			c := z.toques[hasta].caja().Intersect(z.caja)
			area += c.Dx() * c.Dy()
		}
		donde := make([]*recorte, hasta-i)
		repartir(len(donde), len(donde), func(k int) { donde[k] = solo(i+k, &z.toques[i+k]) })
		g.posar(parar, m, z, i, hasta, tinta, donde)
		i = hasta
	}
	if g.papel != nil && !g.enToque {
		porFilas(m.Dy(), func(i int) {
			fila, _ := m.fila(m.Min.Y + i)
			g.papel.quitar16(fila, m.Min.X, m.Min.Y+i)
		})
	}
	g.mojar(m)
	return m
}

// posar posa los toques de un trozo del trazo; `solo` es dónde puede caer cada uno de ellos.
//
//nolint:gocognit,gocyclo // el bucle de cada píxel de cada toque: partirlo cuesta una llamada por píxel
func (g *golpe) posar(parar parada, m *mano, z ristra, desde, hasta int, tinta func(d *toque) [3]float32, solo []*recorte) {
	conColor := tinta != nil
	deDibujo := slices.ContainsFunc(g.formas, func(f *forma) bool { return f.color })
	w := m.Dx()
	tareas := (m.Dy() + altoDeTarea - 1) / altoDeTarea
	repartir(tareas, tareas, func(tarea int) {
		tapa := make([]float32, w)
		var suyos [][3]float32
		if deDibujo {
			suyos = make([][3]float32, w)
		}
		ya, yb := m.Min.Y+tarea*altoDeTarea, min(m.Max.Y, m.Min.Y+(tarea+1)*altoDeTarea)
		for i := desde; i < hasta; i++ {
			d := &z.toques[i]
			c := d.caja()
			y0, y1 := max(c.Min.Y, ya), min(c.Max.Y, yb)
			x0, x1 := max(c.Min.X, m.Min.X), min(c.Max.X, m.Max.X)
			if y0 >= y1 || x0 >= x1 {
				continue
			}
			if i&255 == 0 && parar() != nil {
				return
			}
			var color [3]float32
			if conColor {
				color = tinta(d)
			}
			flujo, tope := float32(d.flujo), float32(d.tope)*65535
			for y := y0; y < y1; y++ {
				de, a := g.fila(i, d, y, x0, x1, tapa, suyos)
				if de >= a {
					continue
				}
				junta, pinta := m.fila(y)
				if g.papel != nil && g.enToque {
					g.papel.quitar(tapa[de:a], x0+de, y)
				}
				if solo != nil {
					solo[i-desde].quitar(tapa[de:a], x0+de, y)
				}
				junta = junta[x0-m.Min.X:]
				for k := de; k < a; k++ {
					t := tapa[k] * flujo
					if t <= 0 {
						continue
					}
					hay := float32(junta[k])
					es := hay
					if z.seguida {
						es = max(hay, t*tope)
					} else if hay < tope {
						es = hay + (tope-hay)*t
					}
					if conColor && t > 0 {
						este := color
						if deDibujo {
							este = tenyido(suyos[k], color)
						}
						// Lo nuevo va encima de lo que hubiera de este trazo.
						cuanto := float32(1)
						if es > 0 && hay > 0 {
							cuanto = min(1, max(t, (es-hay)/es))
						}
						o := 3 * (x0 - m.Min.X + k)
						for j := range 3 {
							era := float32(pinta[o+j])
							pinta[o+j] = uint16(era + (este[j]*65535-era)*cuanto + 0.5)
						}
					}
					junta[k] = uint16(es + 0.5)
				}
			}
		}
	})
}

// tenyido es el color de un dibujo que lo trae, con lo que cambie en ese toque. `cambio` es su tono,
// en grados, su saturación y su luz.
func tenyido(c, cambio [3]float32) [3]float32 {
	if cambio == ([3]float32{}) {
		return c
	}
	n := cambiado(rgb{float64(c[0]), float64(c[1]), float64(c[2])}, [3]float64{float64(cambio[0]), float64(cambio[1]), float64(cambio[2])})
	return [3]float32{float32(n[0]), float32(n[1]), float32(n[2])}
}

func cambiado(c rgb, cambio [3]float64) rgb {
	h, s, l, _ := aTSL(c)
	return deTSL(math.Mod(h+cambio[0]+360, 360), clamp01(s+cambio[1]), clamp01(l+cambio[2]))
}

// bordeMojado es el de una acuarela: la pintura se va a la orilla, y el centro se queda más claro.
var bordeMojado = []float64{0, 0, 0.2, 0.75, 0.4, 0.85, 0.7, 0.55, 1, 0.45}

// mojar lleva lo que tapa el trazo por la curva de su borde.
func (g *golpe) mojar(m *mano) {
	curva := g.punta.Mojado
	if len(curva) == 0 {
		if g.punta.Param("mojado") == 0 {
			return
		}
		curva = bordeMojado
	}
	en := curvaEn(curva, true)
	var tabla [1025]uint16
	for i := range tabla {
		tabla[i] = uint16(clamp01(en(float64(i)/1024))*65535 + 0.5)
	}
	porFilas(m.Dy(), func(i int) {
		fila, _ := m.fila(m.Min.Y + i)
		for k, a := range fila {
			fila[k] = tabla[(int(a)+32)>>6]
		}
	})
}
