// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ayudas

import (
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # A qué se pega lo que se mueve
//
// Una caja que se arrastra se pega por sus lados y por su centro; un asa o un punto, por donde está.
// Cada eje va por su cuenta: a lo ancho puede pegarse a una guía, y a lo alto, a otra capa.

// Linea es una a la que pegarse: a lo ancho (0) está en una x, y a lo alto (1), en una y.
type Linea struct {
	Eje int     `json:"eje"`
	En  float64 `json:"en"`
	// Borde es que lo es de algo: el centro de una caja no se pega a él.
	Borde bool `json:"borde"`
	// Desde y Hasta son lo que ocupa a lo largo: la guía que se enseña llega hasta ahí.
	Desde float64 `json:"desde"`
	Hasta float64 `json:"hasta"`
	// Talla es la de otra capa que mide lo mismo que mediría la que se estira.
	Talla *Caja `json:"talla,omitempty"`
}

// Dianas es todo a lo que se puede pegar algo.
type Dianas struct {
	Lineas   []Linea
	Familias []Familia
	// Cajas son las de las otras capas, para dejar entre dos lo mismo que entre otras.
	Cajas []Caja
	// Claves son los puntos clave, y Bordes, los contornos.
	Claves []Punto
	Bordes []Objeto
}

// Senyal es lo que se enseña al pegarse: una línea ("x" o "y", según lo que se haya quedado quieto), un
// "punto" o una "flecha" entre dos lados. Mide es lo que se escribe a su lado; cero, nada.
type Senyal struct {
	Clase string  `json:"clase"`
	Tramo Tramo   `json:"tramo"`
	Mide  float64 `json:"mide"`
}

// Pegada es cuánto hay que mover algo para que quede pegado, y lo que se enseña.
type Pegada struct {
	D        Punto    `json:"d"`
	Senyales []Senyal `json:"senyales"`
}

// Agarre es por dónde se pega algo en un eje; Medio, si es su centro.
type Agarre struct {
	En    float64
	Medio bool
}

// Pieza es lo que se mueve: su caja, por dónde se pega en cada eje y, para los puntos clave, los suyos.
// Suelta es que se lleva entera: entonces también se reparte entre las demás.
type Pieza struct {
	Caja    Caja
	Agarres [2][]Agarre
	Claves  []Punto
	Suelta  bool
}

// PiezaEntera es una caja que se arrastra.
func PiezaEntera(c Caja, claves []Punto) Pieza {
	p := Pieza{Caja: c, Claves: claves, Suelta: true}
	for eje := range 2 {
		p.Agarres[eje] = []Agarre{{c.lado(eje, 0), false}, {c.medio(eje), true}, {c.lado(eje, 1), false}}
	}
	return p
}

// PiezaDePunto es un punto que se lleva; un asa de un lado solo se pega en su eje.
func PiezaDePunto(p Punto, ejes [2]bool) Pieza {
	z := Pieza{Caja: Caja{p[0], p[1], p[0], p[1]}}
	for eje, si := range ejes {
		if si {
			z.Agarres[eje] = []Agarre{{En: p[eje]}}
		}
	}
	if ejes[0] && ejes[1] {
		z.Claves = []Punto{p}
	}
	return z
}

// quieto es lo que se perdona a dos cosas que caen en el mismo sitio.
const quieto = 1e-6

// Pegar busca lo más cercano a menos de `alcance`.
func (d Dianas) Pegar(z Pieza, alcance float64) Pegada {
	if v, punto, hay := d.aUnPunto(z.Claves, alcance); hay {
		sale := Pegada{D: v, Senyales: []Senyal{{Clase: "punto", Tramo: Tramo{punto, punto}}}}
		sale.Senyales = append(sale.Senyales, d.enLinea(z, v)...)
		return sale
	}
	var sale Pegada
	var flechas [2][]Senyal
	pegado, inclinada := false, d.inclinada()
	for eje := range 2 {
		cerca := alcance + quieto
		probar := func(v float64, f []Senyal) {
			if math.Abs(v) < cerca-quieto {
				cerca, sale.D[eje], flechas[eje], pegado = math.Abs(v), v, f, true
			}
		}
		d.recorrerLineas(z.Agarres[eje], eje, !inclinada, func(v float64) { probar(v, nil) })
		if z.Suelta {
			for _, h := range huecos(eje, z.Caja, d.Cajas) {
				probar(h.va, h.flechas)
			}
		}
	}
	if !pegado && inclinada {
		if v, hay := d.aLaRejilla(z, alcance); hay {
			return Pegada{D: v}
		}
	}
	sale.Senyales = append(append(d.enLinea(z, sale.D), flechas[0]...), flechas[1]...)
	return sale
}

// recorrerLineas pasa por lo que le falta a cada agarre para cada línea de ese eje y, con `rejilla`, para
// las de la cuadrícula que van con él.
func (d Dianas) recorrerLineas(agarres []Agarre, eje int, rejilla bool, probar func(float64)) {
	for _, a := range agarres {
		for _, l := range d.Lineas {
			if l.Eje == eje && a.vaCon(l) {
				probar(l.En - a.En)
			}
		}
		if !rejilla {
			continue
		}
		for _, f := range d.Familias {
			if n := f.normal(); n[1-eje] == 0 {
				probar(n[eje] * f.falta(Punto{a.En, a.En}))
			}
		}
	}
}

// vaCon dice si puede pegarse a esa línea: el medio de algo, al borde de otra cosa no.
func (a Agarre) vaCon(l Linea) bool { return !a.Medio || !l.Borde }

// PegarEnRecta es para lo que solo puede ir por una recta —una esquina que guarda la proporción, una línea
// con la tecla de ir recto—: busca dónde cruza algo la que va de `de` a `p`.
func (d Dianas) PegarEnRecta(de, p Punto, alcance float64) Pegada {
	largo := Entre(de, p).Largo
	if largo == 0 {
		return Pegada{}
	}
	u := Punto{(p[0] - de[0]) / largo, (p[1] - de[1]) / largo}
	cerca, va := alcance+quieto, 0.0
	probar := func(lejos, por float64) { // la que va en su misma dirección queda infinitamente lejos
		if v := lejos / por; math.Abs(v) < cerca-quieto {
			cerca, va = math.Abs(v), v
		}
	}
	for _, l := range d.Lineas {
		probar(l.En-p[l.Eje], u[l.Eje])
	}
	for _, f := range d.Familias {
		n := f.normal()
		probar(f.falta(p), n[0]*u[0]+n[1]*u[1])
	}
	if va == 0 {
		return Pegada{}
	}
	sale := Punto{u[0] * va, u[1] * va}
	return Pegada{D: sale, Senyales: d.enLinea(PiezaDePunto(p, [2]bool{true, true}), sale)}
}

// aUnPunto pega uno de los puntos a uno clave o, si no hay ninguno a tiro, a un contorno.
func (d Dianas) aUnPunto(suyos []Punto, alcance float64) (va, punto Punto, hay bool) {
	cerca := alcance + quieto
	probar := func(de, a Punto) {
		if l := Entre(de, a).Largo; l < cerca-quieto {
			cerca, va, punto, hay = l, Punto{a[0] - de[0], a[1] - de[1]}, a, true
		}
	}
	for _, p := range suyos {
		for _, c := range d.Claves {
			probar(p, c)
		}
	}
	if hay {
		return va, punto, true
	}
	for _, p := range suyos {
		for _, b := range d.Bordes {
			for i, a := range b.Borde {
				if i+1 < len(b.Borde) || !b.Abierto {
					probar(p, masCercano(p, a, b.Borde[(i+1)%len(b.Borde)]))
				}
			}
		}
	}
	return va, punto, hay
}

// masCercano es el punto de un tramo que está más cerca de otro.
func masCercano(p, a, b Punto) Punto {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l := dx*dx + dy*dy
	if l == 0 {
		return a
	}
	k := min(1, max(0, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/l))
	return Punto{a[0] + k*dx, a[1] + k*dy}
}

// aLaRejilla pega una esquina, o el centro, a un cruce de una cuadrícula inclinada o, si no hay ninguno
// a tiro, a una de sus líneas.
func (d Dianas) aLaRejilla(z Pieza, alcance float64) (va Punto, hay bool) {
	cerca := alcance + quieto
	probar := func(v Punto) {
		if l := math.Hypot(v[0], v[1]); l < cerca-quieto {
			cerca, va, hay = l, v, true
		}
	}
	var puntos []Punto
	for _, x := range z.Agarres[0] {
		for _, y := range z.Agarres[1] {
			if x.Medio == y.Medio {
				puntos = append(puntos, Punto{x.En, y.En})
			}
		}
	}
	for _, p := range puntos {
		for i, f := range d.Familias {
			for _, g := range d.Familias[i+1:] {
				if v, cruzan := alCruce(p, f, g); cruzan {
					probar(v)
				}
			}
		}
	}
	if hay {
		return va, true
	}
	for _, p := range puntos {
		for _, f := range d.Familias {
			n, v := f.normal(), f.falta(p)
			probar(Punto{n[0] * v, n[1] * v})
		}
	}
	return va, hay
}

// inclinada dice si alguna de sus líneas no va a nivel ni a plomo.
func (d Dianas) inclinada() bool {
	return slices.ContainsFunc(d.Familias, func(f Familia) bool { n := f.normal(); return n[0] != 0 && n[1] != 0 })
}

// falta es lo que hay de un punto a la línea más cercana.
func (f Familia) falta(p Punto) float64 {
	cada, lejos := f.Cada/float64(f.Partes), f.lejos(p)
	return entero(lejos/cada)*cada - lejos
}

// alCruce es lo que hay hasta el cruce más cercano de dos familias.
func alCruce(p Punto, f, g Familia) (Punto, bool) {
	n, m := f.normal(), g.normal()
	det := n[0]*m[1] - n[1]*m[0]
	if math.Abs(det) < 1e-9 {
		return Punto{}, false
	}
	a, b := f.falta(p), g.falta(p)
	return Punto{(a*m[1] - b*n[1]) / det, (b*n[0] - a*m[0]) / det}, true
}

// enLinea son las líneas en las que ha quedado algo ya movido, cada una hasta lo último que toca.
func (d Dianas) enLinea(z Pieza, va Punto) (senyales []Senyal) {
	c := z.Caja.Movida(va)
	for _, l := range d.Lineas {
		if !slices.ContainsFunc(z.Agarres[l.Eje], func(a Agarre) bool {
			return a.vaCon(l) && math.Abs(a.En+va[l.Eje]-l.En) <= quieto
		}) {
			continue
		}
		if l.Talla != nil {
			senyales = append(senyales, flecha(l.Eje, l.Talla.lado(l.Eje, 0), l.Talla.lado(l.Eje, 1), l.Talla.medio(1-l.Eje)))
			continue
		}
		otro := 1 - l.Eje
		s := Senyal{Clase: [2]string{"x", "y"}[l.Eje], Mide: max(0, l.Desde-c.lado(otro, 1), c.lado(otro, 0)-l.Hasta)}
		s.Tramo[0][l.Eje], s.Tramo[1][l.Eje] = l.En, l.En
		s.Tramo[0][otro], s.Tramo[1][otro] = min(l.Desde, c.lado(otro, 0)), max(l.Hasta, c.lado(otro, 1))
		if i := slices.IndexFunc(senyales, func(x Senyal) bool { return x.Clase == s.Clase && x.Tramo[0][l.Eje] == l.En }); i >= 0 {
			x := &senyales[i]
			x.Tramo[0][otro], x.Tramo[1][otro] = min(x.Tramo[0][otro], s.Tramo[0][otro]), max(x.Tramo[1][otro], s.Tramo[1][otro])
			x.Mide = min(x.Mide, s.Mide)
			continue
		}
		senyales = append(senyales, s)
	}
	return senyales
}

func flecha(eje int, desde, hasta, a float64) Senyal {
	s := Senyal{Clase: "flecha", Mide: hasta - desde}
	s.Tramo[0][eje], s.Tramo[1][eje] = desde, hasta
	s.Tramo[0][1-eje], s.Tramo[1][1-eje] = a, a
	return s
}

// hueco es un sitio en el que algo queda a la misma distancia que otras dos capas entre sí, o en medio
// de ellas.
type hueco struct {
	va      float64
	flechas []Senyal
}

func huecos(eje int, c Caja, cajas []Caja) (sitios []hueco) {
	otro := 1 - eje
	var enFila []Caja
	for _, b := range cajas {
		if b.lado(otro, 0) < c.lado(otro, 1) && c.lado(otro, 0) < b.lado(otro, 1) {
			enFila = append(enFila, b)
		}
	}
	slices.SortStableFunc(enFila, func(a, b Caja) int {
		switch d := a.lado(eje, 0) - b.lado(eje, 0); {
		case d < 0:
			return -1
		case d > 0:
			return 1
		}
		return 0
	})
	c0, c1, medio := c.lado(eje, 0), c.lado(eje, 1), c.medio(otro)
	mide := c1 - c0
	for i, a := range enFila {
		a0, a1 := a.lado(eje, 0), a.lado(eje, 1)
		j := slices.IndexFunc(enFila[i+1:], func(b Caja) bool { return b.lado(eje, 0) > a1 })
		if j < 0 {
			continue
		}
		b0, b1 := enFila[i+1+j].lado(eje, 0), enFila[i+1+j].lado(eje, 1)
		hay := b0 - a1
		entre := func(empieza, x0, x1, y0, y1 float64) {
			sitios = append(sitios, hueco{empieza - c0, []Senyal{flecha(eje, x0, x1, medio), flecha(eje, y0, y1, medio)}})
		}
		entre(b1+hay, a1, b0, b1, b1+hay)
		entre(a0-hay-mide, a0-hay, a0, a1, b0)
		if hay > mide {
			sobra := (hay - mide) / 2
			entre(a1+sobra, a1, a1+sobra, b0-sobra, b0)
		}
	}
	return sitios
}

// Iman es a qué se pega lo que se mueve, como lo haya dejado cada persona en su dispositivo.
type Iman struct {
	Si bool `json:"si"`
	// Alcance es a cuántos píxeles de la pantalla se nota.
	Alcance float64 `json:"alcance"`

	Rejilla     bool `json:"rejilla"`
	Guias       bool `json:"guias"`
	Pagina      bool `json:"pagina"`
	MediaPagina bool `json:"mediapagina"`
	Margenes    bool `json:"margenes"`
	MedioMargen bool `json:"mediomargen"`
	Cajas       bool `json:"cajas"`
	Medios      bool `json:"medios"`
	Huecos      bool `json:"huecos"`
	Claves      bool `json:"claves"`
	Contornos   bool `json:"contornos"`
	Seleccion   bool `json:"seleccion"`
	// Trazos es que también lo que se pinta.
	Trazos bool `json:"trazos"`

	// Pixeles es que todo cae en píxeles enteros, y Enteros, que se mueve de uno en uno desde donde
	// estuviera. Valen aunque no se pegue a nada.
	Pixeles bool `json:"pixeles"`
	Enteros bool `json:"enteros"`

	// Candidatas son las capas a las que se pega: "todas", las de su "nivel", las de su nivel y lo que
	// llevan "dentro", o las ultimas `Cuantas` que se hayan tocado, "recientes".
	Candidatas string `json:"candidatas"`
	Cuantas    int    `json:"cuantas"`
	Visibles   bool   `json:"visibles"`
	Ensenyar   bool   `json:"ensenyar"`
}

// Las capas a las que se pega: todas, las de su nivel, las de su nivel con lo que llevan dentro, o las
// últimas que se hayan tocado.
const (
	CandidatasTodas     = "todas"
	CandidatasNivel     = "nivel"
	CandidatasDentro    = "dentro"
	CandidatasRecientes = "recientes"
)

// Rama es una capa de la lista: su sitio, desde la receta hacia dentro, si está oculta y si se ha dejado
// fuera de esto. Lo de un grupo vale para lo que lleva.
type Rama struct {
	Ruta    []int `json:"ruta"`
	Oculta  bool  `json:"oculta"`
	SinIman bool  `json:"siniman"`
}

// Elegir son las capas a las que se pega lo que se mueve: nunca a sí mismo, ni a lo que lleva dentro, ni
// al grupo en el que está, que crece con ello. `recientes` son las últimas tocadas, de la más nueva a la
// más vieja, y la que se mueve no cuenta entre ellas.
func (m Iman) Elegir(ramas []Rama, movidas, recientes []int) (cuales []int) {
	dentroDe := func(r, de []int) bool { return len(r) >= len(de) && slices.Equal(r[:len(de)], de) }
	var nivel []int
	if len(movidas) > 0 {
		suya := ramas[movidas[0]].Ruta
		nivel = suya[:len(suya)-1]
	}
	recientes = slices.DeleteFunc(slices.Clone(recientes), func(n int) bool { return slices.Contains(movidas, n) })
	recientes = recientes[:min(len(recientes), m.Cuantas)]
	for i, r := range ramas {
		switch {
		case m.Candidatas == CandidatasNivel && (len(r.Ruta) != len(nivel)+1 || !dentroDe(r.Ruta, nivel)),
			m.Candidatas == CandidatasDentro && !dentroDe(r.Ruta, nivel),
			m.Candidatas == CandidatasRecientes && !slices.Contains(recientes, i),
			slices.ContainsFunc(movidas, func(n int) bool {
				return dentroDe(r.Ruta, ramas[n].Ruta) || dentroDe(ramas[n].Ruta, r.Ruta)
			}),
			slices.ContainsFunc(ramas, func(x Rama) bool {
				return (x.SinIman || x.Oculta && m.Visibles) && dentroDe(r.Ruta, x.Ruta)
			}):
			continue
		}
		cuales = append(cuales, i)
	}
	return cuales
}

// Siguen son dónde han quedado unos sitios de una lista a la que se le ha puesto o quitado algo: lo que es
// igual al principio y al final no se ha movido. Los que ya no están se pierden.
func Siguen[V any](cuales []int, antes, ahora []V, igual func(a, b V) bool) (quedan []int) {
	corta := min(len(antes), len(ahora))
	delante := 0
	for delante < corta && igual(antes[delante], ahora[delante]) {
		delante++
	}
	detras := 0
	for detras < corta-delante && igual(antes[len(antes)-1-detras], ahora[len(ahora)-1-detras]) {
		detras++
	}
	for _, i := range cuales {
		switch {
		case i < delante || len(antes) == len(ahora):
			quedan = append(quedan, i)
		case i >= len(antes)-detras:
			quedan = append(quedan, i+len(ahora)-len(antes))
		}
	}
	return quedan
}

// Reunir junta todo a lo que se puede pegar algo. `objetos` son las demás capas; `cogido`, lo que hay
// seleccionado, y `familias`, la cuadrícula que se ve.
func (m Iman) Reunir(a *model.Ayudas, hoja Hoja, objetos []Objeto, cogido *Caja, familias []Familia) Dianas {
	var d Dianas
	if !m.Si {
		return d
	}
	if a == nil {
		a = &model.Ayudas{}
	}
	if m.Guias {
		for eje, guias := range [][]float64{a.Verticales, a.Horizontales} {
			for _, v := range guias {
				d.Lineas = append(d.Lineas, Linea{eje, v * hoja.lado(eje), false, 0, hoja.lado(1 - eje), nil})
			}
		}
		for _, c := range Casillas(a.Params, hoja) {
			d.conCaja(c, true, false)
		}
	}
	d.conCaja(Caja{0, 0, hoja.W, hoja.H}, m.Pagina, m.Pagina && m.MediaPagina)
	if c, hay := Margenes(a.Params, hoja); hay {
		d.conCaja(c, m.Margenes, m.Margenes && m.MedioMargen)
	}
	if cogido != nil && m.Seleccion {
		d.conCaja(*cogido, true, true)
	}
	for _, x := range objetos {
		d.conCaja(x.Caja, m.Cajas, m.Cajas && m.Medios)
		if m.Huecos {
			d.Cajas = append(d.Cajas, x.Caja)
		}
		if m.Claves {
			d.Claves = append(d.Claves, x.Claves...)
		}
		if m.Contornos {
			d.Bordes = append(d.Bordes, x)
		}
	}
	if m.Rejilla {
		d.Familias = familias
	}
	return d
}

// conCaja añade los bordes y los medios de una.
func (d *Dianas) conCaja(c Caja, bordes, medios bool) {
	for eje := range 2 {
		desde, hasta := c.lado(1-eje, 0), c.lado(1-eje, 1)
		if bordes {
			d.Lineas = append(d.Lineas, Linea{eje, c.lado(eje, 0), true, desde, hasta, nil}, Linea{eje, c.lado(eje, 1), true, desde, hasta, nil})
		}
		if medios {
			d.Lineas = append(d.Lineas, Linea{eje, c.medio(eje), false, desde, hasta, nil})
		}
	}
}

// ConTallas añade dónde tendría que quedar lo que se estira para medir lo mismo que otra capa. `fijo` es
// lo que no se mueve, y `hacia`, hacia dónde crece en cada eje; cero, no crece.
func (d Dianas) ConTallas(fijo Punto, hacia [2]int) Dianas {
	d.Lineas = slices.Clone(d.Lineas)
	for _, c := range d.Cajas {
		for eje, k := range hacia {
			if k != 0 {
				en := fijo[eje] + float64(k)*(c.lado(eje, 1)-c.lado(eje, 0))
				d.Lineas = append(d.Lineas, Linea{Eje: eje, En: en, Talla: &c})
			}
		}
	}
	return d
}

// Cuadrar deja en píxeles enteros lo que se mueve `va`: donde cae o, con `Enteros`, lo que anda.
func (m Iman) Cuadrar(desde, va Punto) Punto {
	if !m.Pixeles {
		return va
	}
	for eje := range va {
		if m.Enteros {
			va[eje] = entero(va[eje])
		} else {
			va[eje] = entero(desde[eje]+va[eje]) - desde[eje]
		}
	}
	return va
}
