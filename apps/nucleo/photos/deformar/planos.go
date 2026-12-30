// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package deformar

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Planos son los de una capa de perspectiva: uno, o dos que comparten el lado de en medio.
type Planos struct {
	Caras int
	// Vista y Foto son sus esquinas, donde se ven y de donde salen: las de arriba, de izquierda a
	// derecha, y las de abajo.
	Vista, Foto []Punto
	// Corta deja lo de fuera como estaba.
	Corta            bool
	Cuartos          int
	EspejoH, EspejoV bool
}

// PlanosDe lee los de un paso.
func PlanosDe(p model.Paso) Planos {
	v := p.Params
	z := Planos{
		Caras: int(v["caras"]), Corta: v["corta"] != 0 && v["caras"] == 2,
		Cuartos: int(v["cuartos"]), EspejoH: v["espejoh"] != 0, EspejoV: v["espejov"] != 0,
	}
	n := model.EsquinasDePlanos(z.Caras)
	z.Vista, z.Foto = enPuntos(p.Puntos[:2*n]), enPuntos(p.Puntos[2*n:])
	return z
}

// En los deja en el paso.
func (z Planos) En(p model.Paso) model.Paso {
	p = p.Clonar()
	p.Puntos = append(enNumeros(z.Vista), enNumeros(z.Foto)...)
	p.Params["caras"] = float64(z.Caras)
	poner(p.Params, "cuartos", float64(z.Cuartos))
	poner(p.Params, "espejoh", siNo(z.EspejoH))
	poner(p.Params, "espejov", siNo(z.EspejoV))
	return p
}

func enPuntos(v []float64) []Punto {
	p := make([]Punto, len(v)/2)
	for i := range p {
		p[i] = Punto{v[2*i], v[2*i+1]}
	}
	return p
}

func enNumeros(p []Punto) []float64 {
	v := make([]float64, 0, 4*len(p))
	for _, q := range p {
		v = append(v, redondo(q[0]), redondo(q[1]))
	}
	return v
}

// redondo guarda seis decimales, que es lo que distingue una receta de otra, y dentro de lo que cabe
// en ella.
func redondo(v float64) float64 {
	return math.Round(min(model.MaxAlcance+1, max(-model.MaxAlcance, v))*1e6) / 1e6
}

func siNo(si bool) float64 {
	if si {
		return 1
	}
	return 0
}

// poner deja un parámetro que puede faltar, sin escribir el que vale cero.
func poner(q map[string]float64, nombre string, v float64) {
	if v == 0 {
		delete(q, nombre)
		return
	}
	q[nombre] = v
}

// PlanosNuevos son los de una foto que aún no se ha tocado.
func PlanosNuevos(caras int) Planos {
	z := Planos{Caras: caras}
	for y := range 2 {
		for i := range caras + 1 {
			z.Vista = append(z.Vista, Punto{float64(i) / float64(caras), float64(y)})
		}
	}
	z.Foto = append([]Punto(nil), z.Vista...)
	return z
}

func (z Planos) cuadro(de []Punto, cara int) Cuadro {
	n := z.Caras + 1
	return Cuadro{de[cara], de[cara+1], de[n+cara+1], de[n+cara]}
}

// Vale dice si se pueden pintar: si un cuadro se cruza consigo mismo no hay quien lo vea.
func (z Planos) Vale() bool {
	for cara := range z.Caras {
		if !z.cuadro(z.Vista, cara).Convexo() || !z.cuadro(z.Foto, cara).Convexo() {
			return false
		}
	}
	return true
}

// Quietos dice si la foto se ve como si no estuvieran.
func (z Planos) Quietos() bool {
	if z.Cuartos != 0 || z.EspejoH || z.EspejoV {
		return false
	}
	for i := range z.Vista {
		if d := menos(z.Vista[i], z.Foto[i]); math.Abs(d[0]) > 1e-6 || math.Abs(d[1]) > 1e-6 {
			return false
		}
	}
	return true
}

// Vuelta dice de dónde sale cada punto de lo que se ve.
type Vuelta struct {
	z          Planos
	alCuadro   [2]Matriz
	aLaFoto    [2]Matriz
	igualar    [2]float64
	arriba     Punto // el lado de en medio
	abajo      Punto
	izquierdas float64
}

// Vuelta la prepara; solo si valen.
func (z Planos) Vuelta() *Vuelta {
	v := &Vuelta{z: z, igualar: [2]float64{1, 1}}
	var tira [2]float64
	for cara := range z.Caras {
		m, f := DelCuadro(z.cuadro(z.Vista, cara)), DelCuadro(z.cuadro(z.Foto, cara))
		v.alCuadro[cara], v.aLaFoto[cara] = m.vuelta(), f
		// Por el lado que comparten, la foto corre en cada cuadro a su paso: `tira` es cuánto.
		u := float64(1 - cara)
		en := func(m Matriz, t float64) float64 { return m[6]*u + m[7]*t + m[8] }
		tira[cara] = en(m, 0) / en(m, 1) * en(f, 1) / en(f, 0)
	}
	if z.Caras == 2 {
		v.arriba, v.abajo = z.Vista[1], z.Vista[4]
		medio := entre(entre(z.Vista[0], z.Vista[1], 0.5), entre(z.Vista[3], z.Vista[4], 0.5), 0.5)
		v.izquierdas = cruz(v.arriba, v.abajo, medio)
		// Los dos al mismo, que es el de en medio: así la foto no se parte por ahí.
		comun := math.Sqrt(tira[0] * tira[1])
		v.igualar = [2]float64{comun / tira[0], comun / tira[1]}
	}
	return v
}

// cara es de cuál de los dos cuadros es un punto: del que tiene a su lado.
func (v *Vuelta) cara(p Punto) int {
	if v.z.Caras == 2 && cruz(v.arriba, v.abajo, p)*v.izquierdas < 0 {
		return 1
	}
	return 0
}

// De dice de dónde sale un punto de lo que se ve; `sigue`, que ahí la foto no se ha tocado, y `hay`,
// que hay algo que ver: más allá del horizonte no.
func (v *Vuelta) De(p Punto) (de Punto, sigue, hay bool) {
	cara := v.cara(p)
	q, hay := v.alCuadro[cara].delante(p)
	dentro := hay && q[0] >= 0 && q[0] <= 1 && q[1] >= 0 && q[1] <= 1
	if v.z.Corta && !dentro {
		return p, true, true
	}
	if !hay {
		return p, false, false
	}
	if k := v.igualar[cara]; k != 1 {
		// Lo que se corrige es todo en el lado que comparten, y nada en el de enfrente.
		cuanto := min(1, max(0, q[0]))
		if cara == 1 {
			cuanto = 1 - cuanto
		}
		k = math.Pow(k, cuanto)
		abajo := 1 + q[1]*(k-1)
		if abajo < 1e-6 {
			return p, false, false
		}
		q[1] *= k / abajo
	}
	if de, hay = v.aLaFoto[cara].delante(q); !hay {
		return p, false, false
	}
	return v.z.girada(de), false, true
}

// girada deshace las vueltas que se le han dado a la foto dentro de los cuadros.
func (z Planos) girada(p Punto) Punto {
	if z.EspejoH {
		p[0] = 1 - p[0]
	}
	if z.EspejoV {
		p[1] = 1 - p[1]
	}
	switch z.Cuartos {
	case 1:
		return Punto{p[1], 1 - p[0]}
	case 2:
		return Punto{1 - p[0], 1 - p[1]}
	case 3:
		return Punto{1 - p[1], p[0]}
	}
	return p
}
