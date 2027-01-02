// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"fmt"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Lo que se les hace a los nudos
//
// Los dos editores piden órdenes, y aquí se hacen las cuentas: en píxeles del marco, con las curvas de todas las
// capas elegidas a la vez. Los nudos se cuentan de seguido, capa a capa y curva a curva.

// Orden es una de esas cosas. Lo que se arrastra se pide siempre desde cómo estaba al empezar, con todo lo
// andado: así da igual que se pierda una por el camino.
type Orden struct {
	// Que es: mover, asa, tirar, anyadir, quitar, recta, soltar, partir, romper, cerrar, unir, coser, alisar,
	// revertir, clase, alinear, repartir, llevar, seguir u otra.
	Que string `json:"que"`
	// Cuales son los nudos elegidos; Nudo, el del asa, el cabo por el que se sigue o el primero del tramo. Para
	// «recta» y «soltar», −1 son todos los tramos que van de un elegido a otro.
	Cuales []int `json:"cuales"`
	Nudo   int   `json:"nudo"`
	// Asa es la de antes (0) o la de después (1).
	Asa int `json:"asa"`
	// En es un punto, y Va, lo que se mueve o por dónde sale el asa del nudo que se pone.
	En Punto `json:"en"`
	Va Punto `json:"va"`
	// Llega es el asa por la que se llega a él, si no es la misma del otro lado.
	Llega *Punto `json:"llega"`
	Clase int    `json:"clase"`
	// Recto lleva lo que se mueve de 45 en 45 grados; Suelto mueve un asa sin la otra, y con Fijas las asas no
	// siguen al nudo.
	Recto  bool `json:"recto"`
	Suelto bool `json:"suelto"`
	Fijas  bool `json:"fijas"`
	// Ajusta es que al quitar un nudo la curva siga pasando por donde pasaba, si puede.
	Ajusta bool `json:"ajusta"`
	// Como es uno más que el nudo del que se copian las asas; cero, de ninguno.
	Como int `json:"como"`
	// Eje es a lo ancho (0) o a lo alto (1), y Lado, si al principio (−1), en el medio (0) o al final (1) de lo
	// que ocupan los elegidos; del marco, con Marco.
	Eje   int  `json:"eje"`
	Lado  int  `json:"lado"`
	Marco bool `json:"marco"`
	// De y A son una caja, con los parámetros de la de una forma, antes y después de moverla: lo que se le hace
	// a ella se les hace a los nudos.
	De Params `json:"de"`
	A  Params `json:"a"`
	// Curva es una nueva, en píxeles del marco. Con Sola ocupa el sitio de la que hubiera, que era de muestra.
	Curva *model.Curva `json:"curva"`
	Sola  bool         `json:"sola"`
	// Cose es lo cerca que hay que soltar un cabo de otro para que caiga justo encima, en píxeles.
	Cose float64 `json:"cose"`
	// Iman es a lo que se pega lo que se mueve.
	Iman *ImanDeNudos `json:"iman"`
}

// Hecho es cómo quedan las capas y qué nudos hay que dejar elegidos. Una capa que se queda sin curvas viene
// sin tipo: ya no está.
type Hecho struct {
	Pasos  []model.Paso `json:"pasos"`
	Cuales []int        `json:"cuales"`
	Guias  []Guia       `json:"guias"`
	// En es dónde cae el punto que se ha pedido «pegar».
	En *Punto `json:"en,omitempty"`
}

// deCapa es una curva y de qué capa es.
type deCapa struct {
	Curva
	capa int
}

// banco son las curvas que se están cambiando.
type banco struct {
	w, h   float64
	curvas []deCapa
	// otras son las que no se tocan, pero a las que se pega lo que se mueve.
	otras  Camino
	tocada map[int]bool
	guias  []Guia
	en     *Punto
}

// Ordenar hace lo que dice una orden a unas capas de curvas de un marco de w×h píxeles. Lo que no se puede
// hacer las deja como estaban.
func Ordenar(ps []model.Paso, w, h float64, o Orden, otras ...model.Paso) (Hecho, error) {
	b := &banco{w: w, h: h, tocada: map[int]bool{}}
	for i := range ps {
		p := &ps[i]
		if p.Tipo != model.PasoTrazado || p.Figura != "" {
			return Hecho{}, fmt.Errorf("%w: %s no lleva nudos", model.ErrInvalidInput, p.Tipo)
		}
		for _, c := range curvasEnMarco(p, w, h) {
			b.curvas = append(b.curvas, deCapa{c, i})
		}
	}
	for i := range otras {
		b.otras = append(b.otras, curvasEnMarco(&otras[i], w, h)...)
	}
	for _, n := range o.Cuales {
		if x := b.nudo(n); x != nil {
			x.elegido = true
		}
	}
	if !b.hacer(o) {
		return Hecho{}, fmt.Errorf("%w: no se puede %q", model.ErrInvalidInput, o.Que)
	}
	sale := Hecho{Pasos: slices.Clone(ps), Cuales: []int{}, Guias: append([]Guia{}, b.guias...), En: b.en}
	for i, p := range ps {
		if !b.tocada[i] {
			continue
		}
		var suyas Camino
		for _, c := range b.curvas {
			if c.capa == i {
				suyas = append(suyas, c.Curva)
			}
		}
		if len(suyas) == 0 {
			sale.Pasos[i] = model.Paso{}
			continue
		}
		sale.Pasos[i] = conCurvas(p, w, h, suyas)
		if err := sale.Pasos[i].Valida(); err != nil {
			return Hecho{}, err
		}
	}
	n := 0
	for _, c := range b.curvas {
		for i := range c.Nudos {
			if c.Nudos[i].elegido {
				sale.Cuales = append(sale.Cuales, n)
			}
			n++
		}
	}
	return sale, nil
}

func curvasEnMarco(p *model.Paso, w, h float64) Camino {
	_, c, _ := enElMarco(p, w, h)
	return c
}

// nudo es el que hace ese número, o nil.
func (b *banco) nudo(n int) *Nudo {
	c, i, hay := b.donde(n)
	if !hay {
		return nil
	}
	return &b.curvas[c].Nudos[i]
}

// donde es en qué curva está, y cuál de los suyos es.
func (b *banco) donde(n int) (curva, i int, hay bool) {
	if n < 0 {
		return 0, 0, false
	}
	for c := range b.curvas {
		if n < len(b.curvas[c].Nudos) {
			return c, n, true
		}
		n -= len(b.curvas[c].Nudos)
	}
	return 0, 0, false
}

// deElegidos son las curvas que tienen alguno elegido; sin ninguno, todas.
func (b *banco) deElegidos() []int {
	todas := make([]int, 0, len(b.curvas))
	var suyas []int
	for c := range b.curvas {
		todas = append(todas, c)
		if slices.ContainsFunc(b.curvas[c].Nudos, func(n Nudo) bool { return n.elegido }) {
			suyas = append(suyas, c)
		}
	}
	if len(suyas) == 0 {
		return todas
	}
	return suyas
}

func (b *banco) toca(c int) { b.tocada[b.curvas[c].capa] = true }

func (b *banco) soltar() {
	for c := range b.curvas {
		for i := range b.curvas[c].Nudos {
			b.curvas[c].Nudos[i].elegido = false
		}
	}
}

// solo deja elegido ese y ninguno más.
func (b *banco) solo(c, i int) {
	b.soltar()
	b.curvas[c].Nudos[i].elegido = true
}

//nolint:gocyclo // una rama por orden
func (b *banco) hacer(o Orden) bool {
	switch o.Que {
	case "otra":
		return b.otra(o)
	case "pegar":
		en := b.puntoPegado(o)
		b.en = &en
		return true
	}
	if len(b.curvas) == 0 {
		return false
	}
	switch o.Que {
	case "mover":
		b.mover(o)
	case "alinear":
		b.alinear(o)
	case "repartir":
		b.repartir(o.Eje)
	case "llevar":
		return b.llevar(o)
	case "clase":
		return b.conClase(o.Clase)
	case "quitar":
		b.quitar(o.Ajusta)
	case "partir":
		b.partirTras()
	case "romper":
		b.romper()
	case "cerrar":
		b.cerrar()
	case "unir":
		b.unir()
	case "coser":
		b.coser()
	case "alisar", "revertir":
		for _, c := range b.deElegidos() {
			k := &b.curvas[c].Curva
			if o.Que == "alisar" {
				*k = k.alisada()
			} else {
				k.revertir()
			}
			b.toca(c)
		}
	default:
		return b.enUno(o)
	}
	return true
}

// enUno son las órdenes que van a un nudo, o al tramo que sale de él.
func (b *banco) enUno(o Orden) bool {
	if o.Nudo < 0 && (o.Que == "recta" || o.Que == "soltar") {
		return b.entreElegidos(o)
	}
	c, i, hay := b.donde(o.Nudo)
	if !hay {
		return false
	}
	k := &b.curvas[c].Curva
	switch o.Que {
	case "asa":
		b.asa(c, i, o)
		b.toca(c)
		return true
	case "seguir":
		return b.seguir(c, i, o)
	}
	if i == len(k.Nudos)-1 && !k.Cerrada {
		return false
	}
	switch o.Que {
	case "tirar":
		k.tirar(i, o.En, o.Va)
	case "anyadir":
		k.fijar(i)
		n := k.partirEn(i, min(1-1e-3, max(1e-3, k.Tramos()[i].cerca(o.En))))
		b.solo(c, n)
	case "recta":
		k.enderezar(i)
	case "soltar":
		b.soltarTramo(c, i)
	default:
		return false
	}
	b.toca(c)
	return true
}

// entreElegidos es lo mismo en cada tramo que va de un elegido a otro.
func (b *banco) entreElegidos(o Orden) (hay bool) {
	for c := 0; c < len(b.curvas); c++ {
		k := &b.curvas[c].Curva
		for i := 0; i < len(k.Tramos()); i++ {
			if !k.Nudos[i].elegido || !k.Nudos[(i+1)%len(k.Nudos)].elegido {
				continue
			}
			hay = true
			if o.Que == "recta" {
				k.enderezar(i)
				b.toca(c)
				continue
			}
			// Quitarlo mueve de sitio lo que viene detrás: se vuelve a mirar desde aquí.
			b.soltarTramo(c, i)
			return b.entreElegidos(o) || hay
		}
	}
	return hay
}

// # Mover

// mover lleva los elegidos. Los listos de al lado se vuelven a poner solos.
func (b *banco) mover(o Orden) {
	va := o.Va
	if o.Recto {
		va = enOctavos(va)
	}
	if en, hay := b.alCabo(va, o); hay {
		va = en
	} else if o.Iman != nil && !o.Recto {
		va = b.pegado(va, o)
	}
	var como *Nudo
	if o.Como > 0 {
		como = b.nudo(o.Como - 1)
	}
	for c := range b.curvas {
		k := &b.curvas[c].Curva
		for i := range k.Nudos {
			n := &k.Nudos[i]
			if !n.elegido {
				continue
			}
			n.P = mas(n.P, va)
			if !o.Fijas {
				n.Antes, n.Despues = mas(n.Antes, va), mas(n.Despues, va)
			}
			if como != nil && como != n {
				n.Antes, n.Despues = mas(n.P, menos(como.Antes, como.P)), mas(n.P, menos(como.Despues, como.P))
				n.Clase = como.Clase
			}
			if o.Fijas && n.Clase != model.NudoPico {
				n.Clase = n.clase()
			}
			n.tocado = true
			b.toca(c)
		}
		k.asentar()
	}
}

// enOctavos lo lleva a la recta más cercana de las que van de 45 en 45 grados.
func enOctavos(d Punto) Punto {
	g := math.Round(math.Atan2(d[1], d[0])/(math.Pi/4)) * math.Pi / 4
	sen, cos := math.Sincos(g)
	return por(Punto{cos, sen}, d[0]*cos+d[1]*sen)
}

// asentar pone las asas de los nudos listos que se han movido, y las de los de al lado: por el nudo pasa el
// arco de los dos vecinos. Las de los que quedan lejos no cambian.
func (c *Curva) asentar() {
	n := len(c.Nudos)
	cerca := func(i, cuanto int) bool {
		for k := -cuanto; k <= cuanto; k++ {
			if j := i + k; c.Cerrada || j >= 0 && j < n {
				if c.Nudos[((j%n)+n)%n].tocado {
					return true
				}
			}
		}
		return false
	}
	var cabos []int
	for i := range c.Nudos {
		x := &c.Nudos[i]
		if x.Clase != model.NudoListo {
			continue
		}
		if !c.Cerrada && (i == 0 || i == n-1) {
			cabos = append(cabos, i)
			continue
		}
		if cerca(i, 1) {
			x.enArco(c.Nudos[(i+n-1)%n].P, c.Nudos[(i+1)%n].P)
		}
	}
	for _, i := range cabos {
		if !cerca(i, 2) {
			continue
		}
		// Un cabo sale como llega el de al lado: visto en un espejo, a mitad de camino.
		x := &c.Nudos[i]
		x.Antes, x.Despues = x.P, x.P
		if i == 0 {
			x.Despues = reflejada(c.Nudos[1].P, x.P, c.Nudos[1].Antes)
		} else {
			x.Antes = reflejada(c.Nudos[i-1].P, x.P, c.Nudos[i-1].Despues)
		}
	}
	for i := range c.Nudos {
		c.Nudos[i].tocado = false
	}
}

func reflejada(de, a, asa Punto) Punto {
	eje := rumbo(menos(a, de))
	v := menos(asa, de)
	largo, ancho := v[0]*eje[0]+v[1]*eje[1], v[1]*eje[0]-v[0]*eje[1]
	return mas(a, mas(por(eje, -largo), por(Punto{-eje[1], eje[0]}, ancho)))
}

// enArco pone sus asas en el arco que pasa por él y por sus dos vecinos.
func (n *Nudo) enArco(antes, despues Punto) {
	u, v := menos(n.P, antes), menos(despues, n.P)
	a, b := largoDe(u), largoDe(v)
	n.Antes, n.Despues = n.P, n.P
	if a < 1e-9 || b < 1e-9 {
		return
	}
	hacia := rumbo(mas(por(u, b/a), por(v, a/b)))
	if hacia == (Punto{}) {
		return
	}
	// El asa de un arco, según lo que se abre de su cuerda. De media vuelta en adelante ya no crece más.
	asa := func(d Punto, largo float64) float64 {
		coseno := (d[0]*hacia[0] + d[1]*hacia[1]) / largo
		return largo / (3 * max(0.5, (1+coseno)/2))
	}
	n.Antes, n.Despues = menos(n.P, por(hacia, asa(u, a))), mas(n.P, por(hacia, asa(v, b)))
}

// fijar deja quietas las asas de los listos de los dos lados de un tramo: poner otro nudo ahí las movería.
func (c *Curva) fijar(i int) {
	for _, j := range [2]int{i, (i + 1) % len(c.Nudos)} {
		if n := &c.Nudos[j]; n.Clase == model.NudoListo {
			n.Clase = n.clase()
		}
	}
}

// asa lleva una de las dos de un nudo.
func (b *banco) asa(c, i int, o Orden) {
	n := &b.curvas[c].Nudos[i]
	una, otra := &n.Antes, &n.Despues
	if o.Asa == 1 {
		una, otra = otra, una
	}
	va := menos(o.En, n.P)
	if o.Recto {
		va = enOctavosOEn(va, rumbo(menos(*una, n.P)))
	}
	if o.Iman != nil && !o.Recto {
		va = b.asaPegada(c, i, va, o)
	}
	*una = mas(n.P, va)
	switch {
	case o.Suelto:
		n.Clase = model.NudoPico
	case n.Clase == model.NudoPico:
	default:
		n.Clase = model.NudoSuave
		if hacia := rumbo(va); hacia != (Punto{}) {
			*otra = menos(n.P, por(hacia, largoDe(menos(*otra, n.P))))
		}
	}
}

// enOctavosOEn es como [enOctavos], y también deja seguir por donde ya iba.
func enOctavosOEn(d, iba Punto) Punto {
	a := enOctavos(d)
	if b := por(iba, max(0, d[0]*iba[0]+d[1]*iba[1])); iba != (Punto{}) && largoDe(menos(d, b)) < largoDe(menos(d, a)) {
		return b
	}
	return a
}

// tirar lleva un punto de un tramo, y el tramo con él. Un nudo suave no se quiebra: gira su otra asa.
func (c *Curva) tirar(i int, de, va Punto) {
	t := c.Tramos()[i].uniforme()
	s := min(0.9, max(0.1, t.cerca(de)))
	u := 1 - s
	k := 1 / (3 * u * s * (u*u + s*s))
	t.B, t.C = mas(t.B, por(va, k*u)), mas(t.C, por(va, k*s))
	a, b := &c.Nudos[i], &c.Nudos[(i+1)%len(c.Nudos)]
	a.Despues, b.Antes = t.B, t.C
	a.enLinea(&a.Antes, a.Despues)
	b.enLinea(&b.Despues, b.Antes)
}

// enLinea gira la otra asa de un nudo suave, para que las dos sigan en la misma recta.
func (n *Nudo) enLinea(otra *Punto, con Punto) {
	if n.Clase == model.NudoPico {
		return
	}
	n.Clase = model.NudoSuave
	*otra = menos(n.P, por(rumbo(menos(con, n.P)), largoDe(menos(*otra, n.P))))
}

// # Alinear, repartir y llevar

// alinear lleva los elegidos a un lado, o al medio, de lo que ocupan o del marco.
func (b *banco) alinear(o Orden) {
	puntos := b.elegidos()
	if len(puntos) == 0 {
		return
	}
	c := cajaDe(puntos...)
	if o.Marco {
		c = caja{Max: Punto{b.w, b.h}}
	}
	a := c.Min[o.Eje] + (c.Max[o.Eje]-c.Min[o.Eje])*float64(o.Lado+1)/2
	b.cadaElegido(func(n *Nudo) {
		var va Punto
		va[o.Eje] = a - n.P[o.Eje]
		n.correr(va)
	})
}

func (b *banco) elegidos() (p []Punto) {
	for _, c := range b.curvas {
		for _, n := range c.Nudos {
			if n.elegido {
				p = append(p, n.P)
			}
		}
	}
	return p
}

func (b *banco) cadaElegido(que func(*Nudo)) {
	for c := range b.curvas {
		k := &b.curvas[c].Curva
		for i := range k.Nudos {
			if n := &k.Nudos[i]; n.elegido {
				que(n)
				n.tocado = true
				b.toca(c)
			}
		}
		k.asentar()
	}
}

func (n *Nudo) correr(va Punto) {
	n.P, n.Antes, n.Despues = mas(n.P, va), mas(n.Antes, va), mas(n.Despues, va)
}

// repartir deja la misma distancia entre cada uno y el siguiente. Los de los extremos no se mueven.
func (b *banco) repartir(eje int) {
	var suyos []*Nudo
	b.cadaElegido(func(n *Nudo) { suyos = append(suyos, n) })
	if len(suyos) < 3 {
		return
	}
	slices.SortStableFunc(suyos, func(x, y *Nudo) int { return masOMenos(x.P[eje] - y.P[eje]) })
	de, a := suyos[0].P[eje], suyos[len(suyos)-1].P[eje]
	for i, n := range suyos {
		var va Punto
		va[eje] = de + (a-de)*float64(i)/float64(len(suyos)-1) - n.P[eje]
		n.correr(va)
	}
	b.cadaElegido(func(*Nudo) {})
}

// llevar les hace a los elegidos lo que se le ha hecho a una caja.
func (b *banco) llevar(o Orden) bool {
	de, a := marco.De(o.De, b.w, b.h, 1, 1), marco.De(o.A, b.w, b.h, 1, 1)
	if de.W == 0 || de.H == 0 {
		return false
	}
	dentro, fuera := EnFigura(de, o.De), Sitio(a, o.A)
	donde := func(p Punto) Punto {
		q := dentro(p)
		return fuera(Punto{q[0] * a.W / de.W, q[1] * a.H / de.H})
	}
	for c := range b.curvas {
		k := &b.curvas[c].Curva
		for i := range k.Nudos {
			n := &k.Nudos[i]
			if !n.elegido {
				continue
			}
			n.P, n.Antes, n.Despues = donde(n.P), donde(n.Antes), donde(n.Despues)
			if n.Clase == model.NudoListo {
				n.Clase = n.clase()
			}
			n.tocado = true
			b.toca(c)
		}
		k.asentar()
	}
	return true
}

// # Clases

// conClase cambia de clase los elegidos. A uno que pasa a suave y no tenía asas se le ponen.
func (b *banco) conClase(clase int) bool {
	if clase < model.NudoPico || clase > model.NudoListo {
		return false
	}
	for c := range b.curvas {
		k := &b.curvas[c].Curva
		n := len(k.Nudos)
		for i := range k.Nudos {
			x := &k.Nudos[i]
			if !x.elegido {
				continue
			}
			x.Clase = clase
			if clase == model.NudoSuave {
				antes, despues := x.P, x.P
				if i > 0 || k.Cerrada {
					antes = k.Nudos[(i+n-1)%n].P
				}
				if i < n-1 || k.Cerrada {
					despues = k.Nudos[(i+1)%n].P
				}
				x.suavizar(antes, despues)
			}
			x.tocado = clase == model.NudoListo
			b.toca(c)
		}
		k.asentar()
	}
	return true
}

// suavizar pone las dos asas en la misma recta: la que ya llevan, entre las dos, o la del arco de sus vecinos.
func (n *Nudo) suavizar(antes, despues Punto) {
	u, v := menos(n.P, n.Antes), menos(n.Despues, n.P)
	a, b := largoDe(u), largoDe(v)
	if a < 1e-9 && b < 1e-9 {
		n.enArco(antes, despues)
		return
	}
	hacia := rumbo(mas(rumbo(u), rumbo(v)))
	if hacia == (Punto{}) {
		// Se tocan por el mismo lado: vale la que hace un cuarto con ellas.
		hacia = deLado(rumbo(u))
	}
	if a < 1e-9 {
		a = largoDe(menos(n.P, antes)) / 3
	}
	if b < 1e-9 {
		b = largoDe(menos(despues, n.P)) / 3
	}
	n.Antes, n.Despues = menos(n.P, por(hacia, a)), mas(n.P, por(hacia, b))
}

// # Poner y quitar

// partirEn pone un nudo en un sitio de un tramo, sin que la curva cambie, y dice cuál es.
func (c *Curva) partirEn(i int, s float64) int {
	t := c.Tramos()[i]
	x := t.en(s)
	nuevo := Nudo{P: x, Antes: x, Despues: x, Clase: model.NudoPico}
	if !t.recto() {
		a, b := t.partir(s)
		sig := &c.Nudos[(i+1)%len(c.Nudos)]
		c.Nudos[i].Despues, sig.Antes = a.B, b.C
		nuevo.Antes, nuevo.Despues, nuevo.Clase = a.C, b.B, model.NudoSuave
	}
	c.Nudos = slices.Insert(c.Nudos, i+1, nuevo)
	return i + 1
}

// partirTras pone un nudo en medio del tramo que sigue a cada elegido, y lo elige a él.
func (b *banco) partirTras() {
	for c := range b.curvas {
		k := &b.curvas[c].Curva
		for i := 0; i < len(k.Nudos); i++ {
			if !k.Nudos[i].elegido || i == len(k.Nudos)-1 && !k.Cerrada {
				continue
			}
			k.Nudos[i].elegido = false
			k.fijar(i)
			n := k.partirEn(i, k.Tramos()[i].mitad())
			k.Nudos[n].elegido = true
			b.toca(c)
			i++
		}
	}
}

// mitad es el sitio de un tramo en el que se lleva andada la mitad de lo que mide.
func (t Tramo) mitad() float64 {
	const pasos = 200
	var largo [pasos + 1]float64
	for i := 1; i <= pasos; i++ {
		largo[i] = largo[i-1] + largoDe(menos(t.en(float64(i)/pasos), t.en(float64(i-1)/pasos)))
	}
	i := 1
	for i < pasos && largo[i] < largo[pasos]/2 {
		i++
	}
	return (float64(i-1) + (largo[pasos]/2-largo[i-1])/max(1e-12, largo[i]-largo[i-1])) / pasos
}

// quitar quita los elegidos. Una curva que se queda con uno ya no lo es.
func (b *banco) quitar(ajusta bool) {
	for c := len(b.curvas) - 1; c >= 0; c-- {
		k := &b.curvas[c].Curva
		if !slices.ContainsFunc(k.Nudos, func(n Nudo) bool { return n.elegido }) {
			continue
		}
		b.toca(c)
		if ajusta {
			k.ajustarSin()
		}
		k.Nudos = slices.DeleteFunc(k.Nudos, func(n Nudo) bool { return n.elegido })
		if len(k.Nudos) < 2 {
			b.curvas = slices.Delete(b.curvas, c, c+1)
			continue
		}
		k.asentar()
	}
}

// ajustarSin alarga las asas de los que se quedan para que el tramo que los une pase, todo lo cerca que pueda,
// por donde pasaban los que se van.
func (c *Curva) ajustarSin() {
	tramos := c.Tramos()
	for i := range c.Nudos {
		fin, cuantos := c.quedaTras(i)
		if c.Nudos[i].elegido || cuantos < 2 || fin == i {
			continue
		}
		var van []Punto
		ultimo := tramos[i]
		for k := range cuantos {
			ultimo = tramos[(i+k)%len(tramos)]
			for s := range 24 {
				van = append(van, ultimo.en(float64(s)/24))
			}
		}
		van = append(van, ultimo.D)
		partes, sale, llega := andado(van), tramos[i].salida(), ultimo.llegada()
		t := deUna(van, partes, sale, llega)
		for range 40 {
			for m := range partes {
				partes[m] = acercado(t, van[m], partes[m])
			}
			t = deUna(van, partes, sale, llega)
		}
		a, b := &c.Nudos[i], &c.Nudos[fin]
		a.Despues, b.Antes = t.B, t.C
		for _, x := range []*Nudo{a, b} {
			if x.Clase == model.NudoListo {
				x.Clase = model.NudoSuave
			}
		}
	}
}

// quedaTras es el primero que se queda detrás de uno, y a cuántos tramos está; cero, si no hay ninguno.
func (c *Curva) quedaTras(i int) (cual, tramos int) {
	n := len(c.Nudos)
	for k := 1; k <= n; k++ {
		if i+k >= n && !c.Cerrada {
			break
		}
		if j := (i + k) % n; !c.Nudos[j].elegido {
			return j, k
		}
	}
	return i, 0
}

// enderezar deja recto un tramo.
func (c *Curva) enderezar(i int) {
	a, b := &c.Nudos[i], &c.Nudos[(i+1)%len(c.Nudos)]
	a.Despues, b.Antes, a.Clase, b.Clase = a.P, b.P, model.NudoPico, model.NudoPico
}

// soltarTramo quita un tramo: una curva cerrada se abre por ahí, y una abierta se queda en dos.
func (b *banco) soltarTramo(c, i int) {
	k := &b.curvas[c]
	n := len(k.Nudos)
	b.toca(c)
	if k.Cerrada {
		k.Nudos = append(slices.Clone(k.Nudos[(i+1)%n:]), k.Nudos[:(i+1)%n]...)
		k.Cerrada = false
		return
	}
	otra := deCapa{Curva{Nudos: slices.Clone(k.Nudos[i+1:])}, k.capa}
	k.Nudos = k.Nudos[:i+1]
	b.curvas = slices.Insert(b.curvas, c+1, otra)
	b.sinSueltos()
}

// sinSueltos quita las curvas de un solo nudo.
func (b *banco) sinSueltos() {
	b.curvas = slices.DeleteFunc(b.curvas, func(c deCapa) bool { return len(c.Nudos) < 2 })
}

// # Abrir, cerrar y unir

// romper abre las curvas por los elegidos. Cada uno se queda en dos, uno en cada cabo.
func (b *banco) romper() {
	for c := len(b.curvas) - 1; c >= 0; c-- {
		k := &b.curvas[c]
		if k.Cerrada {
			i := slices.IndexFunc(k.Nudos, func(n Nudo) bool { return n.elegido })
			if i < 0 {
				continue
			}
			k.Nudos = append(slices.Clone(k.Nudos[i:]), k.Nudos[:i+1]...)
			k.Cerrada = false
			k.Nudos[0].elegido, k.Nudos[len(k.Nudos)-1].elegido = false, true
			k.Nudos[0].aCabo(true)
			k.Nudos[len(k.Nudos)-1].aCabo(false)
			b.toca(c)
		}
		for i := len(k.Nudos) - 2; i > 0; i-- {
			if !k.Nudos[i].elegido {
				continue
			}
			otra := deCapa{Curva{Nudos: slices.Clone(k.Nudos[i:])}, k.capa}
			otra.Nudos[0].elegido = false
			otra.Nudos[0].aCabo(true)
			k.Nudos = slices.Clip(k.Nudos[:i+1])
			k.Nudos[i].aCabo(false)
			b.curvas = slices.Insert(b.curvas, c+1, otra)
			k = &b.curvas[c]
			b.toca(c)
		}
	}
}

// aCabo deja un nudo listo para ser el primero o el último: el asa que ya no lleva a ningún sitio se quita.
func (n *Nudo) aCabo(primero bool) {
	if n.Clase == model.NudoListo {
		n.Clase = model.NudoSuave
	}
	if primero {
		n.Antes = n.P
	} else {
		n.Despues = n.P
	}
}

// juntos es lo que pueden distar dos cabos para que sean el mismo nudo.
func (b *banco) juntos() float64 { return 1e-5 * max(b.w, b.h) }

// cerrar cierra las curvas elegidas: con una recta, o cosiendo los cabos si ya se tocan.
func (b *banco) cerrar() {
	for _, c := range b.deElegidos() {
		if k := &b.curvas[c].Curva; !k.Cerrada && k.cerrar(b.juntos()) {
			b.toca(c)
		}
	}
}

func (c *Curva) cerrar(cerca float64) bool {
	n := len(c.Nudos) - 1
	if largoDe(menos(c.Nudos[0].P, c.Nudos[n].P)) <= cerca {
		if n < 2 {
			return false
		}
		c.Nudos[0].casar(c.Nudos[n])
		c.Nudos = c.Nudos[:n]
	} else {
		c.Nudos[0].tocado, c.Nudos[n].tocado = true, true
	}
	c.Cerrada = true
	c.asentar()
	return true
}

// casar hace uno de dos cabos: se llega como a uno y se sale como del otro.
func (n *Nudo) casar(final Nudo) {
	n.Antes = mas(n.P, menos(final.Antes, final.P))
	n.elegido = n.elegido || final.elegido
	if n.Clase == model.NudoListo && final.Clase == model.NudoListo {
		n.tocado = true
		return
	}
	n.Clase = n.clase()
}

// unir hace una curva de dos abiertas: las de los dos cabos elegidos o, si no, las que se tienen más cerca.
func (b *banco) unir() {
	type cabo struct {
		c, i int
	}
	var elegidos, todos []cabo
	for c, k := range b.curvas {
		if k.Cerrada {
			continue
		}
		for _, i := range []int{0, len(k.Nudos) - 1} {
			if todos = append(todos, cabo{c, i}); k.Nudos[i].elegido {
				elegidos = append(elegidos, cabo{c, i})
			}
		}
	}
	if len(elegidos) == 2 {
		todos = elegidos
	} else if suyas := b.deElegidos(); len(suyas) > 1 {
		todos = slices.DeleteFunc(todos, func(x cabo) bool { return !slices.Contains(suyas, x.c) })
	}
	mejor, una, otra := math.Inf(1), cabo{}, cabo{}
	for i, x := range todos {
		for _, y := range todos[i+1:] {
			if x.c == y.c && (len(elegidos) != 2 || x.i == y.i) {
				continue
			}
			if d := largoDe(menos(b.curvas[x.c].Nudos[x.i].P, b.curvas[y.c].Nudos[y.i].P)); d < mejor {
				mejor, una, otra = d, x, y
			}
		}
	}
	if math.IsInf(mejor, 1) {
		return
	}
	if una.c == otra.c {
		if b.curvas[una.c].cerrar(b.juntos()) {
			b.toca(una.c)
		}
		return
	}
	b.empalmar(una.c, otra.c, una.i == 0, otra.i != 0)
}

// empalmar pone una curva detrás de otra, en la capa de la primera. Con `delReves`, antes les da la vuelta.
func (b *banco) empalmar(una, otra int, unaDelReves, otraDelReves bool) {
	x, y := &b.curvas[una].Curva, &b.curvas[otra].Curva
	b.toca(una)
	b.toca(otra)
	if unaDelReves {
		x.revertir()
	}
	if otraDelReves {
		y.revertir()
	}
	fin, principio := &x.Nudos[len(x.Nudos)-1], y.Nudos[0]
	siguen := y.Nudos
	if largoDe(menos(fin.P, principio.P)) <= b.juntos() {
		principio.casar(*fin)
		principio.P = fin.P
		*fin = principio
		siguen = y.Nudos[1:]
	} else {
		fin.tocado = true
	}
	x.Nudos = append(slices.Clone(x.Nudos), siguen...)
	x.asentar()
	b.curvas = slices.Delete(b.curvas, otra, otra+1)
}

// coser une el cabo elegido con otro que esté en el mismo sitio.
func (b *banco) coser() {
	for c := range b.curvas {
		k := b.curvas[c]
		n := len(k.Nudos) - 1
		if k.Cerrada || !k.Nudos[0].elegido && !k.Nudos[n].elegido {
			continue
		}
		if largoDe(menos(k.Nudos[0].P, k.Nudos[n].P)) <= b.juntos() {
			if b.curvas[c].cerrar(b.juntos()) {
				b.toca(c)
			}
			return
		}
		for _, i := range []int{0, n} {
			if !k.Nudos[i].elegido {
				continue
			}
			if d, alFinal, hay := b.caboEn(k.Nudos[i].P, c); hay {
				b.empalmar(c, d, i == 0, alFinal)
				return
			}
		}
	}
}

// caboEn es la curva que tiene uno de los suyos en ese punto, sin contar una, y si es el último.
func (b *banco) caboEn(p Punto, menosEsa int) (d int, alFinal, hay bool) {
	for d, x := range b.curvas {
		if d == menosEsa || x.Cerrada {
			continue
		}
		for _, j := range []int{0, len(x.Nudos) - 1} {
			if largoDe(menos(x.Nudos[j].P, p)) <= b.juntos() {
				return d, j != 0, true
			}
		}
	}
	return 0, false, false
}

// revertir le da la vuelta: empieza por donde acababa.
func (c *Curva) revertir() {
	slices.Reverse(c.Nudos)
	for i := range c.Nudos {
		n := &c.Nudos[i]
		n.Antes, n.Despues = n.Despues, n.Antes
	}
	if c.Cerrada {
		// Por el mismo nudo.
		n := len(c.Nudos) - 1
		c.Nudos = append([]Nudo{c.Nudos[n]}, c.Nudos[:n]...)
	}
}

// # Dibujar

// otra pone una curva nueva, en la última capa.
func (b *banco) otra(o Orden) bool {
	if o.Curva == nil {
		return false
	}
	c := deCurvas([]model.Curva{*o.Curva}, 1, 1)[0]
	fin := len(c.Nudos) - 1
	if fin < 1 {
		return false
	}
	capa := 0
	for _, k := range b.curvas {
		capa = max(capa, k.capa)
	}
	for i := range c.Nudos {
		c.Nudos[i].tocado = true
	}
	if o.Sola {
		b.curvas = nil
	}
	// El último es el que se está poniendo, y se pega como cualquier otro.
	x := c.Nudos[fin]
	c.Nudos = c.Nudos[:fin:fin]
	b.curvas = append(b.curvas, deCapa{c, capa})
	llega := menos(x.Antes, x.P)
	o.En, o.Va, o.Llega, o.Clase, o.Cose = x.P, menos(x.Despues, x.P), &llega, x.Clase, 0
	return b.seguir(len(b.curvas)-1, fin-1, o)
}

// seguir pone un nudo detrás de un cabo, o cierra la curva si va a dar al otro. Las asas del nuevo salen de Va;
// si el cabo es el primero, la curva crece por ahí.
func (b *banco) seguir(c, i int, o Orden) bool {
	k := &b.curvas[c].Curva
	n := len(k.Nudos) - 1
	if k.Cerrada || i != 0 && i != n {
		return false
	}
	alPrincipio := i == 0 && n > 0
	if alPrincipio {
		k.revertir()
	}
	en := b.puntoPegado(o)
	if n > 1 && largoDe(menos(o.En, k.Nudos[0].P)) <= o.Cose {
		en = k.Nudos[0].P
	} else if o.Recto {
		en = mas(k.Nudos[n].P, enOctavos(menos(o.En, k.Nudos[n].P)))
	}
	llega := por(o.Va, -1)
	if o.Llega != nil {
		llega = *o.Llega
	}
	b.toca(c)
	if n > 1 && largoDe(menos(en, k.Nudos[0].P)) <= b.juntos() {
		b.cerrarCon(c, llega, alPrincipio, o)
		return true
	}
	x := Nudo{P: en, Antes: mas(en, llega), Despues: mas(en, o.Va), Clase: o.Clase, tocado: true}
	k.Nudos = append(k.Nudos, x)
	k.asentar()
	donde := n + 1
	if alPrincipio {
		k.revertir()
		donde = 0
	}
	b.solo(c, donde)
	return true
}

// cerrarCon vuelve al primer nudo llegando por un asa.
func (b *banco) cerrarCon(c int, llega Punto, alPrincipio bool, o Orden) {
	k := &b.curvas[c].Curva
	k.Cerrada = true
	x := &k.Nudos[0]
	x.Antes = mas(x.P, llega)
	switch o.Clase {
	case model.NudoListo:
		x.Clase, x.tocado = model.NudoListo, true
		k.asentar()
	case model.NudoSuave:
		// El asa que ya tenía sigue midiendo lo mismo, y va en la recta de la nueva.
		x.Clase = model.NudoSuave
		if hacia := rumbo(llega); hacia != (Punto{}) {
			x.Despues = menos(x.P, por(hacia, largoDe(menos(x.Despues, x.P))))
		}
	default:
		x.Clase = model.NudoPico
	}
	if alPrincipio {
		k.revertir()
	}
	b.solo(c, 0)
}
