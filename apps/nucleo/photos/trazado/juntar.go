// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Juntar formas
//
// Las líneas de todas se parten donde se cruzan, y de cada trozo se mira qué hay a un lado y al otro. Los que
// separan lo que queda de lo que no son el borde de lo que sale. Lo que no se ha partido sale como estaba: los
// mismos nudos, con sus asas.

// zona es una forma de las que se juntan. Una de corte es una línea abierta, que parte lo que cruza y no
// encierra nada.
type zona struct {
	c        Camino
	parImpar bool
	corta    bool
}

func (z *zona) dentro(vueltas int) bool {
	if z.parImpar {
		return vueltas%2 != 0
	}
	return vueltas != 0
}

// deQuien es un tramo de una de ellas, tal como estaba.
type deQuien struct {
	Tramo
	zona, curva int
	recto       bool
}

// arista es un trozo de un tramo, de un vértice a otro, que no da la vuelta a lo ancho ni a lo alto. Las que
// van justo por encima de otra son la misma, y `gira` cuenta, por cada zona, cuántas van en su sentido menos las
// que van al revés.
type arista struct {
	Tramo
	de     int // el tramo del que sale
	s0, s1 float64
	a, b   int
	gira   map[int]int
	// corta es que por aquí pasa una línea de las que cortan.
	corta bool
	// izq y der son las vueltas que da cada zona alrededor de lo que hay a cada lado.
	izq, der []int
}

// plano son las líneas de unas formas, ya partidas donde se cruzan.
type plano struct {
	zonas    []zona
	tramos   []deQuien
	vertices []Punto
	// nudo dice de qué vértices era un nudo de una de ellas.
	nudo    []bool
	aristas []*arista
	cerca   float64
	celdas  map[[2]int64][]int
}

// partidas las parte. `cerca` es lo que se puede apartar un punto de otro sin dejar de ser el mismo: lo que se
// pierde al guardar una receta.
func partidas(zonas []zona, cerca float64) *plano {
	l := &plano{zonas: zonas, cerca: cerca, celdas: map[[2]int64][]int{}}
	n := 0
	for i := range zonas {
		for _, c := range zonas[i].c {
			for _, t := range l.tramosDe(c, zonas[i].corta) {
				l.tramos = append(l.tramos, deQuien{t.uniforme(), i, n, t.recto()})
			}
			n++
		}
	}
	for _, t := range l.tramos {
		l.nudo[l.vertice(t.A)], l.nudo[l.vertice(t.D)] = true, true
	}
	l.partir()
	l.rodear()
	return l
}

// tramosDe son los de una curva. Para encerrar algo tiene que estar cerrada, y si no lo está, va derecha al
// principio.
func (l *plano) tramosDe(c Curva, corta bool) []Tramo {
	tramos := c.Tramos()
	if n := len(tramos); n > 0 && !c.Cerrada && !corta {
		a, b := tramos[n-1].D, tramos[0].A
		tramos = append(tramos, Tramo{a, a, b, b})
	}
	return slices.DeleteFunc(tramos, func(t Tramo) bool {
		c := cajaDe(t.A, t.B, t.C, t.D)
		return largoDe(menos(c.Max, c.Min)) <= l.cerca
	})
}

// uniforme es el mismo tramo, andado siempre igual de deprisa si es recto.
func (t Tramo) uniforme() Tramo {
	if t.recto() {
		return Tramo{t.A, entre(t.A, t.D, 1./3), entre(t.A, t.D, 2./3), t.D}
	}
	return t
}

// vertice es el que hay en ese sitio, o uno nuevo.
func (l *plano) vertice(p Punto) int {
	lado := 4 * l.cerca
	x, y := int64(math.Floor(p[0]/lado)), int64(math.Floor(p[1]/lado))
	for i := x - 1; i <= x+1; i++ {
		for j := y - 1; j <= y+1; j++ {
			for _, v := range l.celdas[[2]int64{i, j}] {
				if largoDe(menos(l.vertices[v], p)) <= l.cerca {
					return v
				}
			}
		}
	}
	n := len(l.vertices)
	l.vertices, l.nudo = append(l.vertices, p), append(l.nudo, false)
	k := [2]int64{x, y}
	l.celdas[k] = append(l.celdas[k], n)
	return n
}

// trocito es un tramo hasta donde da la vuelta, con los sitios por donde hay que cortarlo.
type trocito struct {
	Tramo
	de     int
	s0, s1 float64
	caja   caja
	corta  []float64
}

func (l *plano) partir() {
	var todos []*trocito
	for i, t := range l.tramos {
		s := append(append([]float64{0}, t.vueltas(0)...), t.vueltas(1)...)
		slices.Sort(s)
		s = slices.CompactFunc(append(s, 1), func(a, b float64) bool { return math.Abs(b-a) < 1e-9 })
		s[len(s)-1] = 1
		for k := range len(s) - 1 {
			z := &trocito{Tramo: t.trozo(s[k], s[k+1]), de: i, s0: s[k], s1: s[k+1]}
			z.caja = cajaDe(z.A, z.D)
			todos = append(todos, z)
			l.vertice(z.D)
		}
	}
	// De izquierda a derecha: cada uno se mira solo con los que empiezan antes de que él acabe.
	slices.SortStableFunc(todos, func(a, b *trocito) int { return masOMenos(a.caja.Min[0] - b.caja.Min[0]) })
	for i, a := range todos {
		for _, b := range todos[i+1:] {
			if b.caja.Min[0] > a.caja.Max[0]+l.cerca {
				break
			}
			if a.caja.toca(b.caja, l.cerca) {
				l.cruzar(a, b)
			}
		}
	}
	hay := map[[2]int][]*arista{}
	for _, z := range todos {
		slices.Sort(z.corta)
		s := append(append([]float64{0}, z.corta...), 1)
		for k := range len(s) - 1 {
			l.arista(z, s[k], s[k+1], hay)
		}
	}
	// En el orden de las formas, para que cada curva empiece donde empezaba.
	slices.SortStableFunc(l.aristas, func(a, b *arista) int { return masOMenos(float64(a.de-b.de) + a.s0 - b.s0) })
}

func masOMenos(d float64) int {
	switch {
	case d < 0:
		return -1
	case d > 0:
		return 1
	}
	return 0
}

// cruzar apunta por dónde se cortan dos trozos.
func (l *plano) cruzar(a, b *trocito) {
	juntos := func(p, q Punto) bool { return largoDe(menos(p, q)) <= l.cerca }
	// Las puntas de uno que caen en el otro. Dos trozos que van el uno por encima del otro se tocan así.
	var tocan []float64
	enOtro := func(uno, otro *trocito, delUno bool) {
		for i, p := range [2]Punto{uno.A, uno.D} {
			if !otro.caja.lleva(p, l.cerca) {
				continue
			}
			t := otro.cerca(p)
			if !juntos(otro.en(t), p) {
				continue
			}
			if !juntos(otro.A, p) && !juntos(otro.D, p) {
				otro.corta = append(otro.corta, t)
			}
			if delUno {
				t = float64(i)
			}
			tocan = append(tocan, t)
		}
	}
	enOtro(a, b, true)
	enOtro(b, a, false)
	if len(tocan) > 1 {
		slices.Sort(tocan)
		if de, a1 := tocan[0], tocan[len(tocan)-1]; largoDe(menos(a.en(de), a.en(a1))) > l.cerca {
			m := a.en((de + a1) / 2)
			if juntos(b.en(b.cerca(m)), m) {
				return
			}
		}
	}
	for _, c := range cruzan(a.Tramo, b.Tramo, l.cerca) {
		p := a.en(c.s)
		if juntos(p, a.A) || juntos(p, a.D) || juntos(p, b.A) || juntos(p, b.D) {
			continue
		}
		l.vertice(p)
		a.corta, b.corta = append(a.corta, c.s), append(b.corta, c.t)
	}
}

// arista pone la que va de un corte a otro.
func (l *plano) arista(z *trocito, s0, s1 float64, hay map[[2]int][]*arista) {
	if s1 <= s0 {
		return
	}
	t := z.trozo(s0, s1)
	a, b := l.vertice(t.A), l.vertice(t.D)
	if a == b {
		return
	}
	va, vb := l.vertices[a], l.vertices[b]
	e := &arista{
		Tramo: Tramo{va, mas(t.B, menos(va, t.A)), mas(t.C, menos(vb, t.D)), vb},
		de:    z.de, s0: z.s0 + s0*(z.s1-z.s0), s1: z.s1, a: a, b: b,
	}
	if s1 < 1 {
		e.s1 = z.s0 + s1*(z.s1-z.s0)
	}
	suya := l.tramos[z.de].zona
	corta := l.zonas[suya].corta
	clave := [2]int{min(a, b), max(a, b)}
	for _, x := range hay[clave] {
		if largoDe(menos(x.en(0.5), e.en(x.enElMedio(e)))) > 4*l.cerca {
			continue
		}
		if x.corta = x.corta || corta; !corta {
			x.gira[suya] += signo(x.a == a)
		}
		return
	}
	e.gira = map[int]int{}
	if e.corta = corta; !corta {
		e.gira[suya] = 1
	}
	hay[clave] = append(hay[clave], e)
	l.aristas = append(l.aristas, e)
}

// enElMedio es el sitio de otra que está al lado del medio de esta.
func (e *arista) enElMedio(otra *arista) float64 { return otra.cerca(e.en(0.5)) }

func signo(si bool) int {
	if si {
		return 1
	}
	return -1
}

// rodear cuenta las vueltas que da cada zona a los dos lados de cada arista: las líneas que hay que cruzar
// para irse de ahí en línea recta.
func (l *plano) rodear() {
	for _, e := range l.aristas {
		mejor := -1.0
		// Donde nada pase muy cerca: ahí no se sabe a qué lado está.
		for _, s := range [...]float64{0.47, 0.31, 0.73, 0.17, 0.87} {
			vueltas, libre := l.desde(e, s)
			if libre > mejor {
				mejor = libre
				d := e.deriva(s)
				eje := 1
				if math.Abs(d[1]) < math.Abs(d[0]) {
					eje = 0
				}
				otro := slices.Clone(vueltas)
				alReves := (eje == 1) != (d[eje] > 0)
				for z, n := range e.gira {
					// A la derecha hay lo que a la izquierda, y ella.
					if alReves {
						otro[z] -= n
					} else {
						otro[z] += n
					}
				}
				if e.izq, e.der = vueltas, otro; alReves {
					e.izq, e.der = otro, vueltas
				}
			}
			if libre > 8*l.cerca {
				break
			}
		}
	}
}

// desde son las vueltas que da cada zona alrededor de un punto que está al lado de una arista, por donde se
// va: a la derecha si ella va hacia arriba o hacia abajo, y hacia abajo si va de lado. Y lo cerca que pasa la
// que más cerca pasa.
func (l *plano) desde(e *arista, s float64) ([]int, float64) {
	p, d := e.en(s), e.deriva(s)
	va, cruza, sentido := 0, 1, 1
	if math.Abs(d[1]) < math.Abs(d[0]) {
		va, cruza, sentido = 1, 0, -1
	}
	vueltas, libre := make([]int, len(l.zonas)), math.Inf(1)
	for _, f := range l.aristas {
		if f == e || len(f.gira) == 0 {
			continue
		}
		antes, despues := f.A[cruza] > p[cruza], f.D[cruza] > p[cruza]
		if antes == despues {
			continue
		}
		lejos := min(f.A[va], f.D[va]) - p[va]
		if cerca := max(f.A[va], f.D[va]) - p[va]; lejos <= 0 && cerca >= 0 {
			lejos = f.en(f.alPasar(cruza, p[cruza]))[va] - p[va]
		} else if lejos < 0 {
			lejos = cerca
		}
		libre = min(libre, math.Abs(lejos))
		if lejos <= 0 {
			continue
		}
		for z, n := range f.gira {
			vueltas[z] += n * sentido * signo(despues)
		}
	}
	return vueltas, libre
}

// # El borde

// media es una arista andada en uno de sus dos sentidos.
type media struct {
	*arista
	alReves bool
}

func (m media) sale() int {
	if m.alReves {
		return m.b
	}
	return m.a
}

func (m media) llega() int { return media{m.arista, !m.alReves}.sale() }

func (m media) derecha() []int {
	if m.alReves {
		return m.izq
	}
	return m.der
}

// bordes sigue las medias dadas en vueltas, dejando siempre lo suyo a la derecha: en cada vértice sigue por la
// primera que hay al girar por dentro. Así dos trozos que solo se tocan en un punto salen cada uno por su lado.
func (l *plano) bordes(medias []media) [][]media {
	salen := map[int][]media{}
	for _, m := range medias {
		salen[m.sale()] = append(salen[m.sale()], m)
	}
	hechas := map[media]bool{}
	var vueltas [][]media
	for _, m := range medias {
		if hechas[m] {
			continue
		}
		var va []media
		for x, hay := m, true; hay && !hechas[x]; x, hay = l.siguiente(x, salen, hechas, m) {
			hechas[x] = true
			va = append(va, x)
		}
		vueltas = append(vueltas, va)
	}
	return vueltas
}

func (l *plano) siguiente(m media, salen map[int][]media, hechas map[media]bool, primera media) (media, bool) {
	v := m.llega()
	otras := salen[v]
	if len(otras) == 1 {
		return otras[0], true
	}
	radio := radioDe(append(slices.Clone(otras), m))
	vuelve := media{m.arista, !m.alReves}
	hacia := l.rumboDe(vuelve, v, radio)
	var mejor media
	menor, hay := math.Inf(1), false
	for _, x := range otras {
		if hechas[x] && x != primera {
			continue
		}
		giro := math.Mod(hacia-l.rumboDe(x, v, radio)+4*math.Pi, 2*math.Pi)
		if x == vuelve {
			giro = 2 * math.Pi
		}
		if giro < menor {
			mejor, menor, hay = x, giro, true
		}
	}
	return mejor, hay
}

// radioDe es a qué distancia de un vértice se mira hacia dónde va cada una: dos que salen rozándose solo se
// distinguen algo más allá.
func radioDe(medias []media) float64 {
	r := math.Inf(1)
	for _, m := range medias {
		r = min(r, largoDe(menos(m.D, m.A)))
	}
	return r / 2
}

func (l *plano) rumboDe(m media, v int, radio float64) float64 {
	t := m.Tramo
	if m.b == v {
		t = t.alReves()
	}
	// No da la vuelta, así que se aleja siempre.
	a, b := 0.0, 1.0
	for range 40 {
		k := (a + b) / 2
		if largoDe(menos(t.en(k), t.A)) < radio {
			a = k
		} else {
			b = k
		}
	}
	d := menos(t.en(b), l.vertices[v])
	return math.Atan2(d[1], d[0])
}

// pieza es un trozo de un tramo de los de partida, y los vértices de sus puntas.
type pieza struct {
	de     int
	s0, s1 float64
	a, b   int
}

// enUna junta dos que van seguidas, si eran el mismo tramo o van por la misma recta.
func (l *plano) enUna(a, b pieza) (pieza, bool) {
	if a.de == b.de && math.Abs(a.s1-b.s0) < 1e-3 && (a.s1 > a.s0) == (b.s1 > b.s0) {
		return pieza{a.de, a.s0, b.s1, a.a, b.b}, true
	}
	x, y := l.tramos[a.de], l.tramos[b.de]
	if a.de == b.de || !x.recto || !y.recto || l.seguidos(x, y) {
		return a, false
	}
	// Dos rectas de dos formas, la una detrás de la otra: son una.
	u, v := rumbo(menos(l.vertices[a.b], l.vertices[a.a])), rumbo(menos(l.vertices[b.b], l.vertices[b.a]))
	if u[0]*v[0]+u[1]*v[1] < 0 || math.Abs(u[0]*v[1]-u[1]*v[0])*largoDe(menos(l.vertices[b.b], l.vertices[a.a])) > 2*l.cerca {
		return a, false
	}
	return pieza{a.de, -1, -1, a.a, b.b}, true
}

// piezasDe son las aristas de una vuelta, con las que eran el mismo tramo en una.
func (l *plano) piezasDe(vuelta []media, cerrada bool) []pieza {
	hechas := make([]pieza, 0, len(vuelta))
	for _, m := range vuelta {
		p := pieza{m.de, m.s0, m.s1, m.a, m.b}
		if m.alReves {
			p = pieza{m.de, m.s1, m.s0, m.b, m.a}
		}
		if n := len(hechas); n > 0 {
			if j, si := l.enUna(hechas[n-1], p); si {
				hechas[n-1] = j
				continue
			}
		}
		hechas = append(hechas, p)
	}
	for cerrada && len(hechas) > 1 {
		j, si := l.enUna(hechas[len(hechas)-1], hechas[0])
		if !si {
			break
		}
		hechas[0], hechas = j, hechas[:len(hechas)-1]
	}
	return hechas
}

// curvaDe hace una curva con las aristas de una vuelta.
func (l *plano) curvaDe(vuelta []media, cerrada bool) (Curva, bool) {
	hechas := l.piezasDe(vuelta, cerrada)
	if cerrada && len(hechas) == 1 && !l.tramos[hechas[0].de].recto {
		// Un rizo: vuelve a donde empieza él solo, y una curva lleva dos nudos.
		p := hechas[0]
		m := (p.s0 + p.s1) / 2
		v := l.vertice(l.tramos[p.de].en(m))
		hechas = []pieza{{p.de, p.s0, m, p.a, v}, {p.de, m, p.s1, v, p.b}}
	}
	var c Curva
	c.Cerrada = cerrada
	tramos := make([]Tramo, len(hechas))
	for i, p := range hechas {
		a, b := l.vertices[p.a], l.vertices[p.b]
		de := l.tramos[p.de]
		if tramos[i] = (Tramo{a, a, b, b}); !de.recto {
			t := de.trozo(p.s0, p.s1)
			tramos[i] = Tramo{a, mas(t.B, menos(a, t.A)), mas(t.C, menos(b, t.D)), b}
		}
	}
	for i, t := range tramos {
		n := Nudo{P: t.A, Antes: t.A, Despues: t.B}
		if i > 0 || cerrada {
			n.Antes = tramos[(i+len(tramos)-1)%len(tramos)].C
		}
		c.Nudos = append(c.Nudos, n)
	}
	if !cerrada && len(tramos) > 0 {
		t := tramos[len(tramos)-1]
		c.Nudos = append(c.Nudos, Nudo{P: t.D, Antes: t.C, Despues: t.D})
	}
	for i := range c.Nudos {
		c.Nudos[i].Clase = c.Nudos[i].clase()
	}
	return c, len(tramos) > 0 && (!cerrada || math.Abs(c.area()) > l.cerca*l.cerca)
}

// seguidos dice si un tramo va detrás de otro en su propia forma: el nudo que los separa lo puso alguien.
func (l *plano) seguidos(a, b deQuien) bool {
	return a.zona == b.zona && a.curva == b.curva
}

// area es la que encierra: positiva si va con lo suyo a la derecha.
func (c Curva) area() float64 {
	var a float64
	for _, t := range c.Tramos() {
		// La integral de x·dy − y·dx de un tramo.
		cruz := func(p, q Punto) float64 { return p[0]*q[1] - p[1]*q[0] }
		a += (6*cruz(t.A, t.B) + 3*cruz(t.A, t.C) + cruz(t.A, t.D) + 3*cruz(t.B, t.C) + 3*cruz(t.B, t.D) + 6*cruz(t.C, t.D)) / 20
	}
	return a
}

// queda es el borde de lo que cumple algo: `si` recibe si se está dentro de cada zona.
func (l *plano) queda(si func(dentro []bool) bool) Camino {
	var medias []media
	for _, e := range l.aristas {
		izq, der := si(l.dentro(e.izq)), si(l.dentro(e.der))
		if izq != der {
			medias = append(medias, media{e, izq})
		}
	}
	var c Camino
	for _, v := range l.bordes(l.conRemiendos(medias)) {
		if k, hay := l.curvaDe(v, true); hay {
			c = append(c, k)
		}
	}
	return c
}

// conRemiendos añade las que faltan para que de cada vértice salgan tantas como llegan. Donde dos curvas van tan
// juntas que casi son la misma, un trozo de una milésima de píxel puede quedar del lado que no es.
func (l *plano) conRemiendos(medias []media) []media {
	faltan := make([]int, len(l.vertices))
	for _, m := range medias {
		faltan[m.sale()]--
		faltan[m.llega()]++
	}
	for a := range faltan {
		for ; faltan[a] > 0; faltan[a]-- {
			b, lejos := -1, math.Inf(1)
			for v, n := range faltan {
				if d := largoDe(menos(l.vertices[v], l.vertices[a])); n < 0 && d < lejos {
					b, lejos = v, d
				}
			}
			if b < 0 {
				break
			}
			faltan[b]++
			p, q := l.vertices[a], l.vertices[b]
			t := Tramo{p, p, q, q}.uniforme()
			medias = append(medias, media{&arista{Tramo: t, de: len(l.tramos), s1: 1, a: a, b: b}, false})
			l.tramos = append(l.tramos, deQuien{t, -1, -1, true})
		}
	}
	return medias
}

func (l *plano) dentro(vueltas []int) []bool {
	d := make([]bool, len(vueltas))
	for i := range d {
		d[i] = l.zonas[i].dentro(vueltas[i])
	}
	return d
}

// Lo que queda de unas formas al hacerles una operación detrás de otra, de abajo arriba.
func enCadena(ops []int) func([]bool) bool {
	return func(dentro []bool) bool {
		va := dentro[0]
		for i, d := range dentro[1:] {
			switch ops[i+1] {
			case model.JuntaSuma:
				va = va || d
			case model.JuntaResta:
				va = va && !d
			case model.JuntaCruza:
				va = va && d
			case model.JuntaExcluye:
				va = va != d
			}
		}
		return va
	}
}

// juntar hace con unas formas una sola. La primera operación no cuenta: es la de abajo.
func juntar(zonas []zona, ops []int, cerca float64) Camino {
	if len(zonas) == 0 {
		return nil
	}
	return partidas(zonas, cerca).queda(enCadena(ops))
}

// # Dividir

// parte es uno de los trozos en los que se dividen unas formas, y cuál de ellas es la de más arriba ahí. Una
// línea suelta, si se guardan, lleva la suya.
type parte struct {
	c Camino
	z int
}

// dividir da un trozo por cada zona del plano que está dentro de alguna.
func (l *plano) dividir(conLineas bool) []parte {
	cual := func(vueltas []int) int {
		for i, d := range slices.Backward(l.dentro(vueltas)) {
			if d {
				return i
			}
		}
		return -1
	}
	var sirven []*arista
	for _, e := range l.aristas {
		// Una línea que corta solo cuenta por dentro de algo.
		if !slices.Equal(l.dentro(e.izq), l.dentro(e.der)) || e.corta && cual(e.izq) >= 0 {
			sirven = append(sirven, e)
		}
	}
	var fuera, huecos []vuelta
	for _, v := range l.caras(sirven) {
		c, hay := l.curvaDe(v, true)
		if !hay {
			continue
		}
		x := vuelta{c, c.area(), cual(v[0].derecha()), c.Tramos()[0].en(0.4)}
		if x.area > 0 {
			fuera = append(fuera, x)
		} else {
			huecos = append(huecos, x)
		}
	}
	partes := make([]parte, len(fuera))
	for i, v := range fuera {
		partes[i] = parte{Camino{v.c}, v.z}
	}
	for _, h := range huecos {
		suya := -1
		for i, v := range fuera {
			if v.area > -h.area*(1+1e-9) && (suya < 0 || v.area < fuera[suya].area) && v.c.rodea(h.punto) {
				suya = i
			}
		}
		if suya >= 0 {
			partes[suya].c = append(partes[suya].c, h.c)
		}
	}
	partes = slices.DeleteFunc(partes, func(p parte) bool { return p.z < 0 })
	if conLineas {
		return slices.Concat(partes, l.lineas())
	}
	return partes
}

// vuelta es el borde de un trozo, por fuera o por dentro.
type vuelta struct {
	c     Curva
	area  float64
	z     int
	punto Punto
}

// caras son los bordes de los trozos que separan unas aristas. La que tiene el mismo trozo a los dos lados no
// separa nada.
func (l *plano) caras(aristas []*arista) [][]media {
	for {
		aristas = l.sinCabos(aristas)
		medias := make([]media, 0, 2*len(aristas))
		for _, e := range aristas {
			medias = append(medias, media{e, false}, media{e, true})
		}
		bordes := l.bordes(medias)
		en, sobran := map[*arista]int{}, map[*arista]bool{}
		for i, b := range bordes {
			for _, m := range b {
				if en[m.arista] == i+1 {
					sobran[m.arista] = true
				}
				en[m.arista] = i + 1
			}
		}
		if len(sobran) == 0 {
			return bordes
		}
		aristas = slices.DeleteFunc(aristas, func(e *arista) bool { return sobran[e] })
	}
}

// sinCabos quita las que no llevan a ningún sitio: una línea que se queda a medias no corta nada.
func (l *plano) sinCabos(aristas []*arista) []*arista {
	for {
		cuantas := map[int]int{}
		for _, e := range aristas {
			cuantas[e.a]++
			cuantas[e.b]++
		}
		n := len(aristas)
		aristas = slices.DeleteFunc(aristas, func(e *arista) bool { return cuantas[e.a] < 2 || cuantas[e.b] < 2 })
		if len(aristas) == n {
			return aristas
		}
	}
}

// lineas son las que cortan, partidas en cada cruce.
func (l *plano) lineas() []parte {
	cruza := map[int]int{}
	for _, e := range l.aristas {
		cruza[e.a]++
		cruza[e.b]++
	}
	var partes []parte
	porCurva := map[int][]media{}
	var orden []int
	for _, e := range l.aristas {
		if t := l.tramos[e.de]; e.corta && l.zonas[t.zona].corta {
			if porCurva[t.curva] == nil {
				orden = append(orden, t.curva)
			}
			porCurva[t.curva] = append(porCurva[t.curva], media{e, false})
		}
	}
	for _, k := range orden {
		suyas := porCurva[k]
		slices.SortFunc(suyas, func(a, b media) int { return masOMenos(float64(a.de-b.de) + a.s0 - b.s0) })
		va := []media{suyas[0]}
		pon := func() {
			if c, hay := l.curvaDe(va, false); hay {
				partes = append(partes, parte{Camino{c}, l.tramos[va[0].de].zona})
			}
		}
		for _, m := range suyas[1:] {
			if ultima := va[len(va)-1]; ultima.b != m.a || cruza[m.a] > 2 {
				pon()
				va = nil
			}
			va = append(va, m)
		}
		pon()
	}
	return partes
}

// rodea dice si un punto cae dentro de una curva cerrada.
func (c Curva) rodea(p Punto) bool {
	var dentro bool
	rectas := c.rectas()
	for i := 1; i < len(rectas); i++ {
		a, b := rectas[i-1].Punto, rectas[i].Punto
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < a[0]+(p[1]-a[1])*(b[0]-a[0])/(b[1]-a[1]) {
			dentro = !dentro
		}
	}
	return dentro
}
