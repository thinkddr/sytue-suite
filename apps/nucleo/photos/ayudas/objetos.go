// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ayudas

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Caja es un rectángulo sin girar: izquierda, arriba, derecha y abajo.
type Caja [4]float64

// lado es donde empieza (0) o donde acaba (1) en ese eje.
func (c Caja) lado(eje, cual int) float64 { return c[eje+2*cual] }

func (c Caja) medio(eje int) float64 { return (c.lado(eje, 0) + c.lado(eje, 1)) / 2 }

// Movida es ella, llevada a otro sitio.
func (c Caja) Movida(d Punto) Caja { return Caja{c[0] + d[0], c[1] + d[1], c[2] + d[0], c[3] + d[1]} }

func (c Caja) junta(b Caja) Caja {
	return Caja{min(c[0], b[0]), min(c[1], b[1]), max(c[2], b[2]), max(c[3], b[3])}
}

// Rodea es la caja de unos puntos.
func Rodea(puntos []Punto) Caja {
	c := Caja{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range puntos {
		c = c.junta(Caja{p[0], p[1], p[0], p[1]})
	}
	return c
}

// Objeto es la forma de una capa que pone algo: su contorno, sus puntos clave —esquinas, mitades de
// lado, centro— y la caja que lo rodea.
type Objeto struct {
	Caja    Caja    `json:"caja"`
	Borde   []Punto `json:"borde"`
	Claves  []Punto `json:"claves"`
	Abierto bool    `json:"abierto"`
}

// Contiene dice si un punto cae dentro; en uno abierto, a menos de `alcance` de su línea.
func (o Objeto) Contiene(p Punto, alcance float64) bool {
	dentro := false
	for i, a := range o.Borde {
		b := o.Borde[(i+1)%len(o.Borde)]
		if o.Abierto {
			if i+1 < len(o.Borde) && Entre(p, masCercano(p, a, b)).Largo <= alcance {
				return true
			}
			continue
		}
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < a[0]+(p[1]-a[1])*(b[0]-a[0])/(b[1]-a[1]) {
			dentro = !dentro
		}
	}
	return dentro
}

// ladosDeElipse son los del contorno de una: su área se queda a dos diezmilésimas de la suya.
const ladosDeElipse = 180

// DeCapa es el de una capa, o falso si no ocupa un sitio suyo. `mide` dice lo que mide un texto, o la
// imagen de otra foto, en píxeles; falso, si no se sabe.
func DeCapa(p model.Paso, hoja Hoja, mide func(model.Paso) (float64, float64, bool)) (Objeto, bool) {
	q := p.Params
	switch p.Tipo {
	case model.PasoForma:
		a := Punto{q["x"] * hoja.W, q["y"] * hoja.H}
		b := Punto{a[0] + q["ancho"]*hoja.W, a[1] + q["alto"]*hoja.H}
		switch {
		case q["figura"] >= 2:
			return deLinea(a, b), true
		case q["figura"] == 1:
			return elipse(mitad(a, b), math.Abs(b[0]-a[0])/2, math.Abs(b[1]-a[1])/2), true
		}
		return deEsquinas(func(u, v float64) Punto {
			return Punto{min(a[0], b[0]) + (u+1)/2*math.Abs(b[0]-a[0]), min(a[1], b[1]) + (v+1)/2*math.Abs(b[1]-a[1])}
		}), true
	case model.PasoTexto:
		w, h, hay := mide(p)
		if !hay {
			return Objeto{}, false
		}
		sen, cos := math.Sincos(q["angulo"] * math.Pi / 180)
		return deEsquinas(func(u, v float64) Punto {
			x, y := u*w/2, v*h/2
			return Punto{q["x"]*hoja.W + x*cos - y*sen, q["y"]*hoja.H + x*sen + y*cos}
		}), true
	case model.PasoImagen:
		w, h, hay := mide(p)
		if !hay {
			return Objeto{}, false
		}
		c := marco.De(q, hoja.W, hoja.H, w, h)
		return deEsquinas(func(u, v float64) Punto { return Punto(c.En(u*c.W/2, v*c.H/2)) }), true
	case model.PasoTrazado:
		c := marco.De(q, hoja.W, hoja.H, 1, 1)
		return deEsquinas(func(u, v float64) Punto { return Punto(c.En(u*c.W/2, v*c.H/2)) }), true
	case model.PasoGrupo:
		return deGrupo(p, hoja, mide)
	}
	return Objeto{}, false
}

func deGrupo(p model.Paso, hoja Hoja, mide func(model.Paso) (float64, float64, bool)) (sale Objeto, hay bool) {
	for _, h := range p.Pasos {
		if suyo, vale := DeCapa(h, hoja, mide); vale && !h.Oculto {
			if !hay {
				sale.Caja, hay = suyo.Caja, true
			}
			sale.Caja = sale.Caja.junta(suyo.Caja)
		}
	}
	return deCaja(sale.Caja), hay
}

// deCaja es el de un rectángulo sin girar.
func deCaja(c Caja) Objeto {
	return deEsquinas(func(u, v float64) Punto {
		return Punto{c[0] + (u+1)/2*(c[2]-c[0]), c[1] + (v+1)/2*(c[3]-c[1])}
	})
}

// deLinea es el de una línea o una flecha.
func deLinea(a, b Punto) Objeto {
	return conCaja(Objeto{Borde: []Punto{a, b}, Claves: []Punto{a, b, mitad(a, b)}, Abierto: true})
}

func mitad(a, b Punto) Punto { return Punto{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2} }

func conCaja(o Objeto) Objeto {
	o.Caja = Rodea(o.Borde)
	return o
}

// deEsquinas es el de cuatro: `en` da un punto suyo, de -1 a 1 en cada lado.
func deEsquinas(en func(u, v float64) Punto) Objeto {
	sale := Objeto{Borde: []Punto{en(-1, -1), en(1, -1), en(1, 1), en(-1, 1)}}
	sale.Claves = append(append(sale.Claves, sale.Borde...), en(0, -1), en(1, 0), en(0, 1), en(-1, 0), en(0, 0))
	return conCaja(sale)
}

func elipse(c Punto, rx, ry float64) Objeto {
	sale := Objeto{Claves: []Punto{{c[0], c[1] - ry}, {c[0] + rx, c[1]}, {c[0], c[1] + ry}, {c[0] - rx, c[1]}, c}}
	for i := range ladosDeElipse {
		sen, cos := math.Sincos(float64(i) * 2 * math.Pi / ladosDeElipse)
		sale.Borde = append(sale.Borde, Punto{c[0] + rx*limpio(cos), c[1] + ry*limpio(sen)})
	}
	return conCaja(sale)
}
