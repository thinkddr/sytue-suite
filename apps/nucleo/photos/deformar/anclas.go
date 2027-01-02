// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package deformar

// Anclas estira una foto para que unos puntos caigan en otros. Uno la mueve; dos, además, la giran y
// la agrandan; con más, cada zona sigue a los que tiene cerca (Schaefer, McPhail y Warren, «Image
// Deformation Using Moving Least Squares», con semejanzas).
type Anclas struct {
	foto, vista []Punto
	proporcion  float64
}

// AnclasDe son las de un paso, en un marco que mide `proporcion` veces más de ancho que de alto.
func AnclasDe(puntos []float64, proporcion float64) Anclas {
	z := Anclas{proporcion: proporcion}
	todos := enPuntos(puntos)
	for i := 0; i+1 < len(todos); i += 2 {
		z.foto, z.vista = append(z.foto, z.enCuadrado(todos[i])), append(z.vista, z.enCuadrado(todos[i+1]))
	}
	return z
}

func (z Anclas) enCuadrado(p Punto) Punto { return Punto{p[0] * z.proporcion, p[1]} }

// De dice de dónde sale un punto de lo que se ve.
func (z Anclas) De(p Punto) Punto {
	p = z.enCuadrado(p)
	var suma float64
	var cv, cf Punto
	peso := func(i int) float64 {
		d := menos(z.vista[i], p)
		return 1 / max(d[0]*d[0]+d[1]*d[1], 1e-12)
	}
	for i := range z.vista {
		w := peso(i)
		suma += w
		cv, cf = mas(cv, por(z.vista[i], w)), mas(cf, por(z.foto[i], w))
	}
	cv, cf = por(cv, 1/suma), por(cf, 1/suma)
	// La semejanza que mejor lleva unas a otras, pesando más las de cerca: a + ib, en complejos.
	var a, b, mide float64
	for i := range z.vista {
		w, v, f := peso(i), menos(z.vista[i], cv), menos(z.foto[i], cf)
		a += w * (v[0]*f[0] + v[1]*f[1])
		b += w * (v[0]*f[1] - v[1]*f[0])
		mide += w * (v[0]*v[0] + v[1]*v[1])
	}
	a, b = a/max(mide, 1e-12), b/max(mide, 1e-12)
	if mide < 1e-9*suma || len(z.vista) == 1 {
		a, b = 1, 0
	}
	d := menos(p, cv)
	s := mas(cf, Punto{a*d[0] - b*d[1], b*d[0] + a*d[1]})
	return Punto{s[0] / z.proporcion, s[1]}
}
