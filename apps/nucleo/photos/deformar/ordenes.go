// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package deformar

import (
	"fmt"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Orden es algo que se le hace a la malla, a los planos, a las anclas o a la vista de una capa, como lo
// piden los dos editores. Lo que se arrastra se pide siempre desde cómo estaba al empezar, con todo lo andado:
// así da igual que se pierda una por el camino.
type Orden struct {
	// Que es: en una malla, anyadir, partir, quitar, asa o agudo; en los planos, esquina, caras, girar
	// o espejar; en una vista, esquina o mirar; en unas anclas, anyadir; y en los tres primeros, mover,
	// tirar, igualar o reiniciar, si tienen sentido.
	Que string `json:"que"`
	// X e Y son un punto del marco, y DX y DY, lo que se mueve.
	X, Y, DX, DY float64
	// Cuales son los nudos o las esquinas; Asa, la del nudo que se mueve.
	Cuales []int
	Asa    int
	// Cerca es lo que ocupa en el marco un dedo, a lo ancho y a lo alto: lo que cuenta como acertar.
	Cerca Punto
	// Fuente mueve la rejilla y deja la foto como se ve.
	Fuente bool
	// Suelto mueve el asa sola en un nudo que no es agudo; Recto lleva una esquina solo a lo ancho o
	// solo a lo alto, e Iman, al borde del marco si pasa cerca.
	Suelto, Recto, Iman bool
	Agudo               bool
	Filas               bool // partir por filas, y no por columnas
	Caras, Cuartos      int
	Eje                 string
}

// Aplicar hace lo que dice una orden a una capa. Lo que no se puede hacer —cruzar dos lados, partir una
// malla que ya no puede más— la deja como estaba.
func Aplicar(p model.Paso, o Orden) (model.Paso, error) {
	if err := p.Valida(); err != nil {
		return p, err
	}
	var sale model.Paso
	sabe := false
	switch p.Tipo {
	case model.PasoMalla:
		var m Malla
		if m, sabe = MallaDe(p).ordenada(o); sabe {
			sale = m.En(p)
		}
	case model.PasoPlanos:
		var z Planos
		if z, sabe = PlanosDe(p).ordenados(o); sabe {
			sale = z.En(p)
		}
	case model.PasoProyeccion:
		sale, sabe = vista(p, o)
	case model.PasoAnclas:
		sale, sabe = conAncla(p, o), o.Que == "anyadir"
	}
	if !sabe {
		return p, fmt.Errorf("%w: a %s no se le puede hacer %q", model.ErrInvalidInput, p.Tipo, o.Que)
	}
	if sale.Valida() != nil {
		return p, nil //nolint:nilerr // no es un fallo: es lo que no se puede hacer
	}
	return sale, nil
}

func (o Orden) cerca() Punto {
	if o.Cerca[0] > 0 && o.Cerca[1] > 0 {
		return o.Cerca
	}
	return Punto{0.01, 0.01}
}

// ── La malla ────────────────────────────────────────────────────────────────

//nolint:gocyclo // una rama por orden
func (m Malla) ordenada(o Orden) (Malla, bool) {
	for _, n := range o.Cuales {
		if n < 0 || n >= len(m.Nudos) {
			return m, false
		}
	}
	switch o.Que {
	case "anyadir":
		return m.conPunto(Punto{o.X, o.Y}, o.cerca()), true
	case "partir":
		if o.Filas {
			return m.alReves().partidaPorDonde().alReves(), true
		}
		return m.partidaPorDonde(), true
	case "quitar":
		return m.sin(o.Cuales), true
	case "mover":
		return m.movida(o.Cuales, Punto{o.DX, o.DY}, o.Fuente), true
	case "asa":
		if len(o.Cuales) != 1 || o.Asa < 0 || o.Asa > Abajo {
			return m, false
		}
		return m.conAsa(o.Cuales[0], o.Asa, Punto{o.X, o.Y}, o.Fuente, o.Suelto), true
	case "tirar":
		return m.tirada(Punto{o.X, o.Y}, Punto{o.DX, o.DY}, o.cerca(), o.Fuente), true
	case "agudo":
		return m.conAgudos(o.Cuales, o.Agudo), true
	case "igualar":
		m = m.clonar()
		for i := range m.Nudos {
			m.Nudos[i].Foto = m.Nudos[i].Vista
		}
		return m, true
	case "reiniciar":
		return MallaNueva(m.Columnas, m.Filas), true
	}
	return m, false
}

// conPunto pone un nudo donde se pide: una columna y una fila que se cruzan ahí. En un borde, solo la
// línea que sale de él, y sobre una que ya está, solo la otra.
func (m Malla) conPunto(p, cerca Punto) Malla {
	s, _ := m.Donde(p, cerca)
	vista, _ := m.Parches(s.I, s.J)
	aqui := vista.En(s.U, s.V)
	junto := func(q Punto) bool { return math.Hypot((q[0]-aqui[0])/cerca[0], (q[1]-aqui[1])/cerca[1]) <= 1 }
	izquierda, derecha := junto(vista.En(0, s.V)), junto(vista.En(1, s.V))
	arriba, abajo := junto(vista.En(s.U, 0)), junto(vista.En(s.U, 1))
	alLado := izquierda && s.I == 0 || derecha && s.I == m.Columnas-2
	encima := arriba && s.J == 0 || abajo && s.J == m.Filas-2
	if !izquierda && !derecha && !alLado {
		m = m.siCabe(m.ConColumna(s.I, s.U))
	}
	if !arriba && !abajo && !encima {
		m = m.siCabe(m.ConFila(s.J, s.V))
	}
	return m
}

func (m Malla) siCabe(otra Malla) Malla {
	if otra.Columnas > model.MaxLadoDeMalla || otra.Filas > model.MaxLadoDeMalla || len(otra.Nudos) > model.MaxNudos {
		return m
	}
	return otra
}

// partidaPorDonde pone una columna en medio de la más ancha.
func (m Malla) partidaPorDonde() Malla {
	cual, mayor := 0, 0.0
	for i := range m.Columnas - 1 {
		ancho := 0.0
		for j := range m.Filas {
			d := menos(m.nudo(i+1, j).Vista.En, m.nudo(i, j).Vista.En)
			ancho += math.Hypot(d[0], d[1])
		}
		if ancho > mayor+1e-9 {
			cual, mayor = i, ancho
		}
	}
	return m.siCabe(m.ConColumna(cual, 0.5))
}

// sin quita las líneas que pasan por unos nudos; las de fuera no se quitan.
func (m Malla) sin(nudos []int) Malla {
	columnas, filas := make([]int, len(nudos)), make([]int, len(nudos))
	for k, n := range nudos {
		columnas[k], filas[k] = n%m.Columnas, n/m.Columnas
	}
	slices.Sort(columnas)
	slices.Sort(filas)
	for _, i := range slices.Backward(slices.Compact(columnas)) {
		if i > 0 && i < m.Columnas-1 {
			m = m.SinColumna(i)
		}
	}
	for _, j := range slices.Backward(slices.Compact(filas)) {
		if j > 0 && j < m.Filas-1 {
			m = m.SinFila(j)
		}
	}
	return m
}

func (m Malla) movida(nudos []int, d Punto, fuente bool) Malla {
	sale := m.clonar()
	for _, n := range nudos {
		sale.llevar(m, n, d, fuente)
	}
	return sale
}

// llevar mueve un nudo de una malla que era `antes`. Con `fuente` va también de dónde sale, para que
// la foto no se mueva con él.
func (m Malla) llevar(antes Malla, n int, d Punto, fuente bool) {
	v := &m.Nudos[n]
	v.Vista.En = mas(v.Vista.En, d)
	if !fuente {
		return
	}
	s, lejos := antes.Donde(v.Vista.En, Punto{0.001, 0.001})
	de, lleva := antes.foto(s)
	if lejos > 1 { // fuera de la malla no hay foto a la que preguntar
		v.Foto.En = mas(v.Foto.En, lleva(d))
		return
	}
	v.Foto.En = de
	for i := range v.Foto.Asas {
		v.Foto.Asas[i] = lleva(v.Vista.Asas[i])
	}
}

// conAsa lleva la punta de un asa a un punto. En un nudo que no es agudo, la de enfrente gira con ella.
func (m Malla) conAsa(n, asa int, a Punto, fuente, suelta bool) Malla {
	sale := m.clonar()
	v := &sale.Nudos[n]
	antes := v.Vista
	v.Vista.Asas[asa] = menos(a, v.Vista.En)
	otra := asa ^ 1
	if largo := math.Hypot(v.Vista.Asas[asa][0], v.Vista.Asas[asa][1]); !v.Agudo && !suelta && largo > 1e-6 {
		suyo := math.Hypot(antes.Asas[otra][0], antes.Asas[otra][1])
		v.Vista.Asas[otra] = por(v.Vista.Asas[asa], -suyo/largo)
	}
	if fuente {
		s, _ := m.Donde(v.Vista.En, Punto{0.001, 0.001})
		_, lleva := m.foto(s)
		v.Foto.Asas[asa], v.Foto.Asas[otra] = lleva(v.Vista.Asas[asa]), lleva(v.Vista.Asas[otra])
	}
	return sale
}

// tirada mueve lo que hay en un punto: los nudos de alrededor, tanto como hace falta para que ese
// punto acabe donde se lleva. En una línea son dos, y en medio de un parche, los cuatro.
func (m Malla) tirada(p, d, cerca Punto, fuente bool) Malla {
	s, lejos := m.Donde(p, cerca)
	if lejos > 1 {
		return m
	}
	vista, _ := m.Parches(s.I, s.J)
	pegado := func(t float64, a, b Punto) float64 { // a una línea, si pasa cerca
		aqui := vista.En(s.U, s.V)
		for i, q := range []Punto{a, b} {
			if math.Hypot((q[0]-aqui[0])/cerca[0], (q[1]-aqui[1])/cerca[1]) <= 1 {
				return float64(i)
			}
		}
		return t
	}
	u, v := pegado(s.U, vista.En(0, s.V), vista.En(1, s.V)), pegado(s.V, vista.En(s.U, 0), vista.En(s.U, 1))
	su, sv := u*u*(3-2*u), v*v*(3-2*v)
	pesan := [4]float64{(1 - su) * (1 - sv), su * (1 - sv), (1 - su) * sv, su * sv}
	suma := 0.0
	for _, k := range pesan {
		suma += k * k
	}
	sale := m.clonar()
	for i, k := range pesan {
		if k > 1e-9 {
			sale.llevar(m, (s.J+i/2)*m.Columnas+s.I+i%2, por(d, k/suma), fuente)
		}
	}
	return sale
}

// conAgudos cambia unos nudos: en los agudos las líneas llegan rectas y hacen esquina; en los otros
// pasan de largo.
func (m Malla) conAgudos(nudos []int, agudo bool) Malla {
	sale := m.clonar()
	for _, n := range nudos {
		i, j := n%m.Columnas, n/m.Columnas
		v := &sale.Nudos[n]
		v.Agudo = agudo
		for eje, paso := range []Punto{{1, 0}, {0, 1}} {
			antes, despues := (*Punto)(nil), (*Punto)(nil)
			if k := i - int(paso[0]); k >= 0 && j-int(paso[1]) >= 0 {
				antes = &m.nudo(k, j-int(paso[1])).Vista.En
			}
			if k := i + int(paso[0]); k < m.Columnas && j+int(paso[1]) < m.Filas {
				despues = &m.nudo(k, j+int(paso[1])).Vista.En
			}
			v.Vista.Asas[2*eje], v.Vista.Asas[2*eje+1] = haciaLosLados(v.Vista.En, antes, despues, agudo)
		}
	}
	return sale
}

// haciaLosLados son las dos asas de un nudo hacia los que tiene a los lados: cada una al suyo, o las
// dos en la recta que va de uno a otro. En un borde solo hay uno.
func haciaLosLados(en Punto, antes, despues *Punto, agudo bool) (a, b Punto) {
	switch {
	case antes == nil && despues == nil:
		return a, b
	case antes == nil:
		b = por(menos(*despues, en), 1.0/3)
		return por(b, -1), b
	case despues == nil:
		a = por(menos(*antes, en), 1.0/3)
		return a, por(a, -1)
	}
	a, b = por(menos(*antes, en), 1.0/3), por(menos(*despues, en), 1.0/3)
	if agudo {
		return a, b
	}
	recta := menos(*despues, *antes)
	largo := max(math.Hypot(recta[0], recta[1]), 1e-9)
	return por(recta, -math.Hypot(a[0], a[1])/largo), por(recta, math.Hypot(b[0], b[1])/largo)
}

// ── Los planos ──────────────────────────────────────────────────────────────

//nolint:gocyclo // una rama por orden
func (z Planos) ordenados(o Orden) (Planos, bool) {
	z.Vista, z.Foto = slices.Clone(z.Vista), slices.Clone(z.Foto)
	antes := z
	antes.Vista, antes.Foto = slices.Clone(z.Vista), slices.Clone(z.Foto)
	switch o.Que {
	case "esquina":
		if len(o.Cuales) != 1 || o.Cuales[0] < 0 || o.Cuales[0] >= len(z.Vista) {
			return z, false
		}
		i := o.Cuales[0]
		z.Vista[i] = o.destino(z.Vista[i])
	case "tirar", "mover":
		for i := range z.Vista {
			z.Vista[i] = mas(z.Vista[i], Punto{o.DX, o.DY})
		}
	case "caras":
		return z.conCaras(o.Caras)
	case "girar":
		// Con un espejo, dar la vuelta a la derecha es, por dentro, darla a la izquierda.
		cuartos := o.Cuartos
		if z.EspejoH != z.EspejoV {
			cuartos = -cuartos
		}
		z.Cuartos = ((z.Cuartos+cuartos)%4 + 4) % 4
		return z, true
	case "espejar":
		if o.Eje == "v" {
			z.EspejoV = !z.EspejoV
		} else {
			z.EspejoH = !z.EspejoH
		}
		return z, true
	case "igualar":
		z.Foto = slices.Clone(z.Vista)
		z.Cuartos, z.EspejoH, z.EspejoV = 0, false, false
		return z, true
	case "reiniciar":
		return PlanosNuevos(z.Caras), true
	default:
		return z, false
	}
	if o.Fuente && antes.Vale() {
		z.seguirA(antes)
	}
	if !z.Vale() {
		return antes, true
	}
	return z, true
}

// seguirA lleva de dónde sale cada esquina a donde salía lo que ahora tiene debajo: la foto no se
// mueve.
func (z Planos) seguirA(antes Planos) {
	antes.Corta, antes.Cuartos, antes.EspejoH, antes.EspejoV = false, 0, false, false
	v := antes.Vuelta()
	for i := range z.Vista {
		if z.Vista[i] == antes.Vista[i] {
			continue
		}
		if de, _, hay := v.De(z.Vista[i]); hay {
			z.Foto[i] = de
		}
	}
}

// destino es a dónde va una esquina.
func (o Orden) destino(estaba Punto) Punto {
	a, cerca := Punto{o.X, o.Y}, o.cerca()
	if o.Iman {
		for i := range a {
			for _, borde := range []float64{0, 1} {
				if math.Abs(a[i]-borde) <= cerca[i] {
					a[i] = borde
				}
			}
		}
	}
	if o.Recto {
		if math.Abs(a[0]-estaba[0])/cerca[0] > math.Abs(a[1]-estaba[1])/cerca[1] {
			a[1] = estaba[1]
		} else {
			a[0] = estaba[0]
		}
	}
	return a
}

// conCaras pasa de un cuadro a dos, partiéndolo por la mitad, o al revés. La foto no se mueve al
// partirlo.
func (z Planos) conCaras(caras int) (Planos, bool) {
	switch {
	case caras != 1 && caras != 2:
		return z, false
	case caras == z.Caras:
		return z, true
	case caras == 1:
		quitar := func(p []Punto) []Punto { return []Punto{p[0], p[2], p[3], p[5]} }
		z.Vista, z.Foto = quitar(z.Vista), quitar(z.Foto)
	default:
		partir := func(p []Punto) []Punto {
			m := DelCuadro(z.cuadro(p, 0))
			ax, ay := m.Aplicar(0.5, 0)
			bx, by := m.Aplicar(0.5, 1)
			return []Punto{p[0], {ax, ay}, p[1], p[2], {bx, by}, p[3]}
		}
		z.Vista, z.Foto = partir(z.Vista), partir(z.Foto)
	}
	z.Caras = caras
	return z, true
}

// conAncla pone una más donde se pide, sin que la foto se mueva: sale de lo que se ve ahí.
func conAncla(p model.Paso, o Orden) model.Paso {
	cerca, en := o.cerca(), Punto{o.X, o.Y}
	de := AnclasDe(p.Puntos, cerca[1]/cerca[0]).De(en)
	p = p.Clonar()
	p.Puntos = append(p.Puntos, enNumeros([]Punto{de, en})...)
	return p
}

// ── La vista de una proyección ──────────────────────────────────────────────

func vista(p model.Paso, o Orden) (model.Paso, bool) {
	p = p.Clonar()
	if p.Params["modo"] == model.ProyeccionEsfera {
		if o.Que != "mirar" {
			return p, false
		}
		mirar(p.Params, o)
		return p, true
	}
	c := enPuntos(p.Puntos)
	switch o.Que {
	case "esquina":
		if len(o.Cuales) != 1 || o.Cuales[0] < 0 || o.Cuales[0] > 3 {
			return p, false
		}
		c[o.Cuales[0]] = o.destino(c[o.Cuales[0]])
	case "tirar", "mover":
		for i := range c {
			c[i] = mas(c[i], Punto{o.DX, o.DY})
		}
	case "reiniciar":
		c = Entero[:]
	default:
		return p, false
	}
	if Cuadro(c).Convexo() {
		p.Puntos = enNumeros(c)
	}
	return p, true
}

// enGrados guarda cuatro decimales, que en un ángulo sobran.
func enGrados(v float64) float64 { return math.Round(v*1e4) / 1e4 }

// mirar arrastra la vista de una esfera, en partes de ella: lo que se coge va con el dedo.
func mirar(q map[string]float64, o Orden) {
	sen, cos := math.Sincos(q["alabeo"] * math.Pi / 180)
	alto := q["campo"] / proporcionDeEsfera
	x, y := o.DX*q["campo"], o.DY*alto
	x, y = x*cos-y*sen, x*sen+y*cos
	q["cabeceo"] = enGrados(min(90, max(-90, q["cabeceo"]+y)))
	giro := q["giro"] - x/max(0.1, math.Cos(q["cabeceo"]*math.Pi/180))
	q["giro"] = enGrados(math.Mod(math.Mod(giro+180, 360)+360, 360) - 180)
}
