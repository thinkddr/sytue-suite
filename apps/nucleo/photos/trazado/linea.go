// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # La línea
//
// Se hace de trozos que se pisan: un cuadrilátero por cada recta, una cuña en cada nudo y los remates. El
// que rellena ([Dibujo]) los junta sin que se note.

// Linea es cómo es la de una forma.
type Linea struct {
	Grosor         float64 // en píxeles
	Remate, Union  int
	Inglete        float64
	Lado           int
	Rayas          []float64 // raya, hueco, raya…, en veces el grosor; sin ellas, seguida
	Fase           float64
	Cuadra         bool
	Punta1, Punta2 int
	Talla1, Talla2 float64
	PuntaFuera     bool
	// Aprieta es cuánto queda del grosor en cada parte de la línea, de cero a uno; nil es entero.
	Aprieta func(t float64) float64
}

// oUno es un parámetro que callado vale uno.
func oUno(q map[string]float64, p string) float64 {
	if v, hay := q[p]; hay {
		return v
	}
	return 1
}

// LineaDe es la de una capa, si se ve alguna, y uno mide `escala` píxeles.
func LineaDe(p *model.Paso, escala float64) (Linea, bool) {
	q := p.Params
	l := Linea{
		Grosor: q["grosor"] * escala, Remate: int(q["remate"]), Union: int(q["union"]), Inglete: model.IngleteDeSiempre,
		Lado: int(q["lado"]), Fase: q["fase"], Cuadra: q["cuadra"] == 1,
		Punta1: int(q["punta1"]), Punta2: int(q["punta2"]), Talla1: oUno(q, "talla1"), Talla2: oUno(q, "talla2"), PuntaFuera: q["puntafuera"] == 1,
	}
	if v, hay := q["inglete"]; hay {
		l.Inglete = v
	}
	huecos := 0.0
	for _, n := range []string{"1", "2", "3"} {
		raya, hueco := q["raya"+n], q["hueco"+n]
		if raya+hueco > 0 {
			l.Rayas, huecos = append(l.Rayas, raya, hueco), huecos+hueco
		}
	}
	if huecos == 0 {
		l.Rayas = nil
	}
	if len(p.Puntos) > 0 {
		l.Aprieta = func(t float64) float64 { return enLaCurva(p.Puntos, t) }
	}
	return l, q["lineatinta"] != model.TintaNinguna && l.Grosor > 0
}

// enLaCurva es lo que vale una de puntos x, y seguidos, por rectas: es lo que ha dibujado quien la hizo.
func enLaCurva(p []float64, x float64) float64 {
	for ; len(p) >= 4; p = p[2:] {
		if x <= p[2] {
			return p[1] + (p[3]-p[1])*max(0, x-p[0])/(p[2]-p[0])
		}
	}
	return p[len(p)-1]
}

// Dibujar es la forma con su relleno y su línea, lista para pintar. Sin relleno, sigue ahí: es con lo que
// se recorta la línea de dentro o de fuera.
func Dibujar(c Camino, parImpar bool, l *Linea) *Dibujo {
	d := &Dibujo{parImpar: parImpar}
	if l != nil {
		d.recorta = l.Lado
	}
	for _, k := range c {
		m := k.rectas()
		if len(m) < 2 {
			continue
		}
		d.poner(esRelleno, puntosDe(m))
		if l == nil {
			continue
		}
		t := trazo{d: d, l: l, clase: esLinea, medio: l.Grosor / 2}
		if k.Cerrada && l.Lado != model.LadoCentro {
			t.clase, t.medio = esBorde, l.Grosor
		}
		t.curva(m, k.Cerrada)
	}
	return d
}

// trazo es la línea de una curva a medio hacer.
type trazo struct {
	d     *Dibujo
	l     *Linea
	clase uint8
	medio float64 // la mitad del grosor
	total float64 // lo que mide la curva
}

// paso es un punto de la línea: por dónde va, qué parte se ha andado y si ahí hay una esquina.
type paso struct {
	Punto
	va      float64
	quiebro bool
}

func (t *trazo) radio(va float64) float64 {
	if t.l.Aprieta == nil || t.total <= 0 {
		return t.medio
	}
	return t.medio * max(0, min(1, t.l.Aprieta(va/t.total)))
}

func (t *trazo) curva(m []marca, cerrada bool) {
	p := make([]paso, 0, len(m))
	for i, k := range m {
		va := 0.0
		if n := len(p); i > 0 {
			va = p[n-1].va + largoDe(menos(k.Punto, p[n-1].Punto))
			if va == p[n-1].va {
				p[n-1].quiebro = p[n-1].quiebro || k.quiebro
				continue
			}
		}
		p = append(p, paso{k.Punto, va, k.quiebro})
	}
	if t.total = p[len(p)-1].va; t.total == 0 {
		return
	}
	if cerrada {
		// Las dos puntas son el mismo nudo.
		q := p[0].quiebro || p[len(p)-1].quiebro
		p[0].quiebro, p[len(p)-1].quiebro = q, q
	}
	if t.l.Aprieta != nil {
		p = t.masPasos(p)
	}
	if !cerrada {
		p = t.conPuntas(p)
	}
	if len(p) < 2 {
		return
	}
	rayas := t.rayas(p, cerrada)
	if rayas == nil {
		t.seguida(p, cerrada, t.remates(p))
		return
	}
	for _, r := range rayas {
		// En una punta de flecha acaba en llano, y el resto, como se haya pedido.
		t.seguida(r, false, [2]int{t.l.Remate, t.l.Remate})
	}
}

// remates son los de los dos cabos: donde hay una punta, la línea se acaba en llano debajo de ella.
func (t *trazo) remates(p []paso) [2]int {
	r := [2]int{t.l.Remate, t.l.Remate}
	if t.l.Punta1 != model.PuntaNinguna && p[0].va > 0 || t.l.Punta1 != model.PuntaNinguna && t.l.PuntaFuera {
		r[0] = model.RemateLlano
	}
	if t.l.Punta2 != model.PuntaNinguna && (p[len(p)-1].va < t.total || t.l.PuntaFuera) {
		r[1] = model.RemateLlano
	}
	return r
}

// masPasos parte las rectas largas: el grosor cambia también en medio de una.
func (t *trazo) masPasos(p []paso) []paso {
	cada := max(t.total/200, 0.5)
	sale := p[:1:1]
	for i := 1; i < len(p); i++ {
		a, b := p[i-1], p[i]
		n := int(math.Ceil((b.va - a.va) / cada))
		for k := 1; k < n; k++ {
			s := float64(k) / float64(n)
			sale = append(sale, paso{entre(a.Punto, b.Punto, s), a.va + s*(b.va-a.va), false})
		}
		sale = append(sale, b)
	}
	return sale
}

// en es el punto que está a esa distancia del principio, entre los pasos i-1 e i.
func enPaso(p []paso, i int, va float64) paso {
	a, b := p[i-1], p[i]
	return paso{entre(a.Punto, b.Punto, (va-a.va)/(b.va-a.va)), va, false}
}

// trozo es lo que hay de una distancia a otra. Si no hay nada, son dos pasos en el mismo sitio: con un
// remate redondo, un punto.
func trozo(p []paso, de, a float64) []paso {
	i := 1
	for i < len(p)-1 && p[i].va <= de {
		i++
	}
	sale := []paso{enPaso(p, i, de)}
	for ; i < len(p)-1 && p[i].va < a; i++ {
		sale = append(sale, p[i])
	}
	return append(sale, enPaso(p, i, a))
}

const maxRayas = 20000

// rayas son los trozos que se ven, o nil si va seguida.
func (t *trazo) rayas(p []paso, cerrada bool) [][]paso {
	r := t.l.Rayas
	if r == nil {
		return nil
	}
	periodo := 0.0
	pinta := make([]float64, len(r))
	for i, v := range r {
		pinta[i] = v * t.l.Grosor
		periodo += pinta[i]
	}
	de, hasta := p[0].va, p[len(p)-1].va
	if periodo <= 0 || (hasta-de)/periodo > maxRayas {
		return nil
	}
	if t.l.Cuadra {
		return t.cuadradas(p, cerrada, pinta, periodo)
	}
	var sale [][]paso
	// La fase corre el dibujo hacia atrás: empieza por en medio.
	va := de - math.Mod(math.Mod(t.l.Fase*t.l.Grosor, periodo)+periodo, periodo)
	for i := 0; va < hasta; i++ {
		mide := pinta[i%len(pinta)]
		if i%2 == 0 && va+mide >= de {
			sale = append(sale, trozo(p, max(de, va), min(hasta, va+mide)))
		}
		va += mide
	}
	return sale
}

// corte es una esquina o un cabo, y a qué distancia está.
type corte struct {
	va      float64
	esquina bool
}

// enLosCortes es por dónde empieza el dibujo de un trozo, y lo que hay de más para que acabe como empieza.
func enLosCortes(de, a corte, media float64) (empieza, sobra float64) {
	switch {
	case de.esquina && a.esquina:
		return media, 0
	case de.esquina:
		return media, media
	case a.esquina:
		return 0, media
	}
	return 0, 2 * media
}

// cuadradas estira un poco las rayas entre esquina y esquina, para que en cada una haya media raya a cada
// lado y en cada cabo, una entera.
func (t *trazo) cuadradas(p []paso, cerrada bool, pinta []float64, periodo float64) [][]paso {
	cortes := []corte{{p[0].va, cerrada && p[0].quiebro}}
	for _, k := range p[1 : len(p)-1] {
		if k.quiebro {
			cortes = append(cortes, corte{k.va, true})
		}
	}
	cortes = append(cortes, corte{p[len(p)-1].va, cerrada && p[0].quiebro})
	var tramos [][2]float64 // de dónde a dónde va cada raya
	media := pinta[0] / 2
	for i, a := range cortes[1:] {
		de := cortes[i]
		lisa := cerrada && len(cortes) == 2 && !de.esquina // sin esquinas ni cabos: cierra consigo misma
		mide := a.va - de.va
		empieza, sobra := enLosCortes(de, a, media)
		if lisa {
			sobra = 0
		}
		veces := max(1, math.Round((mide-sobra)/periodo))
		estira := mide / (veces*periodo + sobra)
		for va, k := de.va-empieza*estira, 0; va < a.va-1e-9; k++ {
			largo := pinta[k%len(pinta)] * estira
			if k%2 == 0 {
				uno := [2]float64{max(de.va, va), min(a.va, va+largo)}
				// La que llega a la esquina y la que sale de ella son la misma.
				if n := len(tramos) - 1; n >= 0 && k == 0 && de.esquina && math.Abs(tramos[n][1]-uno[0]) < 1e-6 {
					tramos[n][1] = uno[1]
				} else {
					tramos = append(tramos, uno)
				}
			}
			va += largo
		}
		if media == 0 && !lisa { // un punto justo donde acaba
			tramos = append(tramos, [2]float64{a.va, a.va})
		}
	}
	return trozosDe(p, tramos, cerrada && p[0].quiebro)
}

// trozosDe son los pasos de cada raya.
func trozosDe(p []paso, tramos [][2]float64, conEsquina bool) [][]paso {
	sale := make([][]paso, len(tramos))
	for i, r := range tramos {
		sale[i] = trozo(p, r[0], r[1])
	}
	// En una cerrada, la última llega a donde empieza la primera, y son una.
	if n := len(sale) - 1; conEsquina && n > 0 && tramos[n][1] > p[len(p)-1].va-1e-6 && tramos[0][0] < 1e-6 {
		sale[n][len(sale[n])-1].quiebro = true
		sale[0] = append(sale[n], sale[0][1:]...)
		sale = sale[:n]
	}
	return sale
}

// seguida dibuja un trozo sin huecos.
func (t *trazo) seguida(p []paso, cerrada bool, remates [2]int) {
	hacia := make([]Punto, 0, len(p))
	n := 0
	for i := 1; i < len(p); i++ { // fuera los que están en el mismo sitio
		d := rumbo(menos(p[i].Punto, p[n].Punto))
		if d == (Punto{}) {
			p[n].quiebro = p[n].quiebro || p[i].quiebro
			continue
		}
		n++
		p[n], hacia = p[i], append(hacia, d)
	}
	p = p[:n+1]
	if len(p) < 2 {
		// No mide nada: es un punto, si el remate lo hay. Mira hacia donde iría la línea.
		t.punto(p[0], remates[0])
		return
	}
	for i, d := range hacia {
		a, b := p[i], p[i+1]
		la, lb := por(deLado(d), t.radio(a.va)), por(deLado(d), t.radio(b.va))
		t.d.trozo(t.clase, mas(a.Punto, la), mas(b.Punto, lb), menos(b.Punto, lb), menos(a.Punto, la))
	}
	for i := 1; i < len(hacia); i++ {
		t.nudo(p[i], hacia[i-1], hacia[i])
	}
	if cerrada {
		t.nudo(p[0], hacia[len(hacia)-1], hacia[0])
		return
	}
	t.cabo(p[0], por(hacia[0], -1), remates[0])
	t.cabo(p[len(p)-1], hacia[len(hacia)-1], remates[1])
}

func (t *trazo) punto(p paso, remate int) {
	r := t.radio(p.va)
	switch remate {
	case model.RemateRedondo:
		t.abanico(p.Punto, r, 0, 2*math.Pi)
	case model.RemateCuadrado:
		c := p.Punto
		t.d.trozo(t.clase, Punto{c[0] - r, c[1] - r}, Punto{c[0] + r, c[1] - r}, Punto{c[0] + r, c[1] + r}, Punto{c[0] - r, c[1] + r})
	}
}

// abanico es un trozo de círculo, desde el eje x y como un reloj.
func (t *trazo) abanico(c Punto, r, desde, abre float64) {
	if r <= 0 {
		return
	}
	cada := 2 * math.Acos(max(0, 1-lisura/2/r))
	n := max(1, int(math.Ceil(math.Abs(abre)/cada)))
	p := make([]Punto, 0, n+2)
	if abre < 2*math.Pi-1e-9 {
		p = append(p, c)
	}
	for i := range n + 1 {
		sen, cos := math.Sincos(desde + abre*float64(i)/float64(n))
		p = append(p, Punto{c[0] + r*cos, c[1] + r*sen})
	}
	t.d.trozo(t.clase, p...)
}

func (t *trazo) cabo(p paso, hacia Punto, remate int) {
	r := t.radio(p.va)
	switch remate {
	case model.RemateRedondo:
		t.abanico(p.Punto, r, math.Atan2(hacia[1], hacia[0])-math.Pi/2, math.Pi)
	case model.RemateCuadrado:
		l, s := por(deLado(hacia), r), por(hacia, r)
		t.d.trozo(t.clase, mas(p.Punto, l), mas(mas(p.Punto, l), s), mas(menos(p.Punto, l), s), menos(p.Punto, l))
	}
}

// nudo tapa la cuña que queda por fuera entre dos rectas.
func (t *trazo) nudo(p paso, de, a Punto) {
	r := t.radio(p.va)
	giro := math.Atan2(de[0]*a[1]-de[1]*a[0], de[0]*a[0]+de[1]*a[1])
	if r <= 0 || math.Abs(giro) < 1e-9 {
		return
	}
	fuera := -1.0 // gira a la derecha: la cuña queda a la izquierda
	if giro < 0 {
		fuera = 1
	}
	u, v := mas(p.Punto, por(deLado(de), fuera*r)), mas(p.Punto, por(deLado(a), fuera*r))
	union := model.UnionRedonda // en una curva hecha rectas no se ve ninguna esquina
	if p.quiebro {
		union = t.l.Union
	}
	switch {
	case union == model.UnionRedonda:
		d := por(deLado(de), fuera)
		t.abanico(p.Punto, r, math.Atan2(d[1], d[0]), giro)
	case union == model.UnionInglete && 1/math.Cos(giro/2) <= t.l.Inglete && math.Abs(giro) < math.Pi-1e-6:
		t.d.trozo(t.clase, p.Punto, u, mas(u, por(de, r*math.Abs(math.Tan(giro/2)))), v)
	default:
		t.d.trozo(t.clase, p.Punto, u, v)
	}
}
