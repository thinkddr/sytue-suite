// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Lo que hace la mano
//
// La misma cuenta que `editor/captura.ts`, con los casos de `testdata/captura.json`: lo que se pinta
// con la app y lo que se pinta con el navegador son la misma línea.

// Pulso es por dónde pasa la mano, en veces el lado largo de la foto, y lo que hace en ese punto.
type Pulso struct {
	X, Y float64
	// T es cuándo, en segundos.
	T       float64
	Canales map[string]float64
}

// Los estabilizadores: la cuerda arrastra el pincel a esa distancia, y así una esquina se puede
// hacer; la ventana es la media de los últimos sitios.
const (
	SinEstabilizar = iota
	Cuerda
	Ventana
)

const (
	// deprisa es a cuántas fotos por segundo va la mano cuando no puede ir más rápido.
	deprisa = 2.5
	// aFlojar es lo que tarda en cambiar la velocidad que se apunta: a golpes no se podría pintar.
	aFlojar = 0.35
	// canalTolera es lo que se puede apartar un canal de una recta sin que se note.
	canalTolera = 0.05
	// maxSueltos son los puntos que se miran cada vez: yendo despacio llegan a cientos.
	maxSueltos = 64
)

// Captura junta los puntos de un trazo según llegan. Lo que ya ha dado por bueno no lo cambia: la
// punta cae en los mismos sitios mientras se pinta y al acabar.
type Captura struct {
	modo  int
	largo float64
	// canales son los que hacen falta, y tolera, lo que se puede apartar la línea.
	canales []string
	tolera  float64

	ultimos []Pulso // los de la ventana
	antes   Pulso
	hay     bool
	rapidez float64
	fijos   []Pulso // los que ya no cambian
	sueltos []Pulso // los de después del último fijo
	quieto  Pulso
}

// Capturar empieza una. `largo` es la cuerda, en partes del lado largo, o cuántos sitios promedia la
// ventana; `radio`, el del pincel.
func Capturar(modo int, largo, radio float64, canales []string) *Captura {
	return &Captura{modo: modo, largo: largo, canales: canales, tolera: radio / 20}
}

// Mover lleva la mano a otro punto.
func (c *Captura) Mover(p Pulso) {
	if c.hay {
		if d, s := math.Sqrt((p.X-c.antes.X)*(p.X-c.antes.X)+(p.Y-c.antes.Y)*(p.Y-c.antes.Y)), p.T-c.antes.T; s > 0 {
			c.rapidez += (min(1, d/s/deprisa) - c.rapidez) * aFlojar
		}
	}
	c.antes = p
	con := map[string]float64{}
	for _, n := range c.canales {
		if n == model.CanalVelocidad {
			con[n] = c.rapidez
		} else if v, hay := p.Canales[n]; hay {
			con[n] = v
		}
	}
	p.Canales = con
	if !c.hay {
		c.hay, c.quieto = true, p
		c.ultimos = []Pulso{p}
		c.fijos = []Pulso{p}
		return
	}
	switch c.modo {
	case Cuerda:
		dx, dy := p.X-c.quieto.X, p.Y-c.quieto.Y
		d := math.Sqrt(dx*dx + dy*dy)
		if d <= c.largo {
			return
		}
		k := (d - c.largo) / d
		p.X, p.Y = c.quieto.X+dx*k, c.quieto.Y+dy*k
	case Ventana:
		if c.ultimos = append(c.ultimos, p); float64(len(c.ultimos)) > max(1, c.largo) {
			c.ultimos = c.ultimos[1:]
		}
		p.X, p.Y = c.media()
	}
	c.quieto = p
	c.poner(p)
}

// poner añade un punto. Mientras los de en medio no se aparten de la recta, sobran.
func (c *Captura) poner(p Pulso) {
	a := c.fijos[len(c.fijos)-1]
	if len(c.sueltos) >= maxSueltos || slices.ContainsFunc(c.sueltos, func(q Pulso) bool { return c.lejos(a, p, q) }) {
		c.fijos = append(c.fijos, c.sueltos[len(c.sueltos)-1])
		c.sueltos = c.sueltos[:0]
	}
	c.sueltos = append(c.sueltos, p)
}

// lejos dice si `q` se notaría al ir recto de `a` a `b`.
func (c *Captura) lejos(a, b, q Pulso) bool {
	dx, dy := b.X-a.X, b.Y-a.Y
	largo := dx*dx + dy*dy
	s := 0.0
	if largo > 0 {
		s = min(1, max(0, ((q.X-a.X)*dx+(q.Y-a.Y)*dy)/largo))
	}
	ex, ey := q.X-a.X-s*dx, q.Y-a.Y-s*dy
	if math.Sqrt(ex*ex+ey*ey) > c.tolera {
		return true
	}
	for _, n := range c.canales {
		if v, hay := q.Canales[n]; hay {
			va, vb := a.Canales[n], b.Canales[n]
			if math.Abs(v-(va+(vb-va)*s)) > canalTolera {
				return true
			}
		}
	}
	return false
}

// media es la de los sitios de la ventana.
func (c *Captura) media() (x, y float64) {
	for _, u := range c.ultimos {
		x, y = x+u.X, y+u.Y
	}
	return x / float64(len(c.ultimos)), y / float64(len(c.ultimos))
}

// Acabar suelta el pincel. La media iba por detrás de la mano: se cierra poco a poco, hasta donde
// está. La cuerda no, que se queda donde se la ve.
func (c *Captura) Acabar() {
	if c.modo != Ventana {
		return
	}
	for len(c.ultimos) > 1 {
		c.ultimos = c.ultimos[1:]
		p := c.quieto
		if p.X, p.Y = c.media(); p.X != c.quieto.X || p.Y != c.quieto.Y {
			c.quieto = p
			c.poner(p)
		}
	}
}

// Quieto es dónde está el pincel, que con la cuerda no es donde está la mano.
func (c *Captura) Quieto() Pulso { return c.quieto }

// Puntos son los del trazo hasta ahora.
func (c *Captura) Puntos() []Pulso {
	p := slices.Clone(c.fijos)
	if n := len(c.sueltos); n > 0 {
		p = append(p, c.sueltos[n-1])
	}
	return p
}

// EnTrazo pone en un trazo por dónde ha pasado la mano, en una foto de esas medidas.
func (c *Captura) EnTrazo(t model.Trazo, foto [2]float64) model.Trazo {
	largo := max(foto[0], foto[1])
	puntos := c.Puntos()
	linea := make([]float64, 0, 2*len(puntos))
	canales := map[string][]byte{}
	for i, p := range puntos {
		linea = append(linea, p.X*largo/foto[0], p.Y*largo/foto[1])
		for n, v := range p.Canales {
			if canales[n] == nil {
				canales[n] = make([]byte, len(puntos))
			}
			canales[n][i] = byte(math.Round(255 * entre(v)))
		}
	}
	t.Puntos, t.Canales = nil, nil
	t.Linea, t.Alcance = model.Apretada(linea)
	if len(canales) > 0 {
		t.Canales = canales
	}
	return t
}
