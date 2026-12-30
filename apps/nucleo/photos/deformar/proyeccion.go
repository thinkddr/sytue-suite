// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package deformar

import (
	"image"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// vector es una dirección: a la derecha, arriba y hacia delante.
type vector [3]float64

// Esfera es hacia dónde se mira en una foto de 360×180.
type Esfera struct{ filas [3]vector }

// EsferaDe es la de unos grados: a los lados, arriba, y con la cabeza ladeada a la derecha.
func EsferaDe(giro, cabeceo, alabeo float64) Esfera {
	sg, cg := math.Sincos(giro * math.Pi / 180)
	sc, cc := math.Sincos(cabeceo * math.Pi / 180)
	sa, ca := math.Sincos(alabeo * math.Pi / 180)
	// Primero se ladea la cabeza, luego se levanta y luego se gira.
	return Esfera{[3]vector{
		{cg*ca + sg*sc*sa, cg*sa - sg*sc*ca, sg * cc},
		{-cc * sa, cc * ca, sc},
		{cg*sc*sa - sg*ca, -sg*sa - cg*sc*ca, cg * cc},
	}}
}

func (e Esfera) deLaVista(v vector) (w vector) {
	for i, f := range e.filas {
		w[i] = f[0]*v[0] + f[1]*v[1] + f[2]*v[2]
	}
	return w
}

func (e Esfera) aLaVista(w vector) (v vector) {
	for i, f := range e.filas {
		for j := range v {
			v[j] += f[j] * w[i]
		}
	}
	return v
}

// haciaDonde es la dirección de un punto de la foto, y enLaFoto, el camino de vuelta.
func haciaDonde(p Punto) vector {
	sl, cl := math.Sincos((p[0] - 0.5) * 2 * math.Pi)
	sa, ca := math.Sincos((0.5 - p[1]) * math.Pi)
	return vector{ca * sl, sa, ca * cl}
}

func enLaFoto(v vector) Punto {
	return Punto{math.Atan2(v[0], v[2])/(2*math.Pi) + 0.5, 0.5 - math.Atan2(v[1], math.Hypot(v[0], v[2]))/math.Pi}
}

// De dice de dónde sale un punto de la foto con la esfera girada.
func (e Esfera) De(p Punto) Punto { return enLaFoto(e.deLaVista(haciaDonde(p))) }

// Plano es la vista de una proyección: lo que mide, en píxeles, y cómo se va de ella al marco y se
// vuelve. Lo que no se ve en una de las dos no está.
type Plano struct {
	Ancho, Alto int
	alMarco     Matriz
	alPlano     Matriz
	esfera      *Esfera
	tan         Punto
}

// PlanoDe es el de un paso, en un marco de ese tamaño.
func PlanoDe(p model.Paso, marco image.Point) (z Plano, vale bool) {
	w, h := float64(marco.X), float64(marco.Y)
	q := p.Params
	estirar := 1.0
	if v, hay := q["estirar"]; hay {
		estirar = v
	}
	if q["modo"] == model.ProyeccionEsfera {
		e := EsferaDe(q["giro"], q["cabeceo"], q["alabeo"])
		tan := math.Tan(q["campo"] * math.Pi / 360)
		z = medido(tan*w/math.Pi*estirar, tan*w/math.Pi/proporcionDeEsfera, w*h)
		z.esfera, z.tan = &e, Punto{tan, tan / proporcionDeEsfera}
		return z, true
	}
	if len(p.Puntos) != 8 {
		return z, false
	}
	c := Cuadro(enPuntos(p.Puntos))
	if !c.Convexo() {
		return z, false
	}
	largo := func(a, b Punto) float64 { return math.Hypot((a[0]-b[0])*w, (a[1]-b[1])*h) }
	z = medido(max(largo(c[0], c[1]), largo(c[3], c[2]))*estirar, max(largo(c[0], c[3]), largo(c[1], c[2])), w*h)
	z.alMarco = DelCuadro(c)
	z.alPlano = z.alMarco.vuelta()
	return z, true
}

// proporcionDeEsfera es la de la vista de una foto de 360×180, a lo ancho.
const proporcionDeEsfera = 1.5

// medido es una vista que tendría que medir eso, o lo que quepa: no más píxeles que el marco.
func medido(w, h, tope float64) Plano {
	k := min(1, math.Sqrt(tope/(w*h)), model.MaxLadoDelMarco/w, model.MaxLadoDelMarco/h)
	return Plano{Ancho: max(1, int(math.Round(w*k))), Alto: max(1, int(math.Round(h*k)))}
}

// AlMarco lleva un punto de la vista al marco.
func (z *Plano) AlMarco(p Punto) (Punto, bool) {
	if z.esfera == nil {
		return z.alMarco.delante(p)
	}
	return enLaFoto(z.esfera.deLaVista(vector{(2*p[0] - 1) * z.tan[0], (1 - 2*p[1]) * z.tan[1], 1})), true
}

// AlPlano lleva un punto del marco a la vista, que puede caer fuera de ella.
func (z *Plano) AlPlano(p Punto) (Punto, bool) {
	if z.esfera == nil {
		return z.alPlano.delante(p)
	}
	v := z.esfera.aLaVista(haciaDonde(p))
	if v[2] < 1e-6 {
		return Punto{}, false
	}
	return Punto{(v[0]/v[2]/z.tan[0] + 1) / 2, (1 - v[1]/v[2]/z.tan[1]) / 2}, true
}

// Redonda dice si da la vuelta: lo que se sale por un lado del marco entra por el otro.
func (z *Plano) Redonda() bool { return z.esfera != nil }
