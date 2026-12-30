// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package puntas son las formas con las que se pinta: las de serie, que se dibujan solas, y las que
// se traen de los pinceles de otro programa.
//
// Las de serie son cuentas y no ficheros: no hay que bajarlas ni tienen licencia de nadie, y en una
// receta ocupan lo que su nombre.
package puntas

import (
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// tapa es una forma: lo que cubre en cada punto, de 0 a 1. Se mide de -1 a 1, con el centro en medio.
type tapa func(x, y float64) float64

// formas son las de serie; papeles, los que se repiten por todo el trazo, medidos de 0 a 1.
var (
	formas = map[string]tapa{
		"tiza":        tiza,
		"carbon":      carbon,
		"lapiz":       lapiz,
		"cerdas":      cerdas(46, 0.075, 11),
		"brocha":      brocha,
		"esponja":     esponja,
		"salpicadura": gotas(70, 0.012, 0.11, 21),
		"rociado":     gotas(260, 0.008, 0.03, 33),
		"nube":        nube,
		"mancha":      mancha,
		"hoja":        hoja,
		"hierba":      hierba,
		"estrella":    estrella,
		"copo":        copo,
		"burbuja":     burbuja,
		"grieta":      grieta,
		"hojarasca":   hojarasca,
	}
	papeles = map[string]tapa{
		"papel":  papel,
		"lienzo": lienzo,
		"grano":  grano,
		"fibras": fibras,
	}
)

// Lista son los nombres de las formas y de los papeles, en orden.
func Lista() (deFormas, dePapeles []string) {
	for n := range formas {
		deFormas = append(deFormas, n)
	}
	for n := range papeles {
		dePapeles = append(dePapeles, n)
	}
	slices.Sort(deFormas)
	slices.Sort(dePapeles)
	return deFormas, dePapeles
}

// Serie dibuja una; si no se conoce —la de una versión más nueva—, un círculo suave, y `hay` lo dice.
func Serie(nombre string) (d model.Dibujo, hay bool) {
	const lado = model.MaxLadoPunta
	if f := papeles[nombre]; f != nil {
		return model.NuevoDibujo(lado, lado, false, func(x, y int) [4]float64 {
			return [4]float64{3: entre(f((float64(x)+0.5)/lado, (float64(y)+0.5)/lado))}
		}), true
	}
	f := formas[nombre]
	if hay = f != nil; !hay {
		f = func(x, y float64) float64 { return 1 - escalon(0.4, 1, math.Hypot(x, y)) }
	}
	return model.NuevoDibujo(lado, lado, false, func(x, y int) [4]float64 {
		// Cuatro lecturas por píxel: los bordes duros salen lisos.
		s := 0.0
		for k := range 4 {
			u := (float64(x)+0.25+0.5*float64(k%2))/lado*2 - 1
			v := (float64(y)+0.25+0.5*float64(k/2))/lado*2 - 1
			s += entre(f(u, v)) / 4
		}
		return [4]float64{3: s}
	}), hay
}

func entre(v float64) float64 { return min(1, max(0, v)) }

// escalon sube de 0 a 1 entre dos valores, sin esquinas.
func escalon(a, b, v float64) float64 {
	t := entre((v - a) / (b - a))
	return t * t * (3 - 2*t)
}

// ruido es el de las nubes, con más contraste: llega casi siempre a los dos extremos.
func ruido(x, y float64, octavas int, semilla uint32) float64 {
	return entre(0.5 + 1.25*(azar.Nubes(x, y, octavas, 0.55, semilla)-0.5))
}

func tiza(x, y float64) float64 {
	r := math.Hypot(x, y)
	borde := 1 - escalon(0.72+0.16*ruido(x*4, y*4, 2, 5), 0.98, r)
	return borde * escalon(0.32, 0.58, ruido(x*17, y*17, 3, 6)) * (0.75 + 0.25*ruido(x*3, y*3, 2, 7))
}

func carbon(x, y float64) float64 {
	r := math.Hypot(x*0.95, y*1.5)
	borde := 1 - escalon(0.6+0.3*ruido(x*3, y*3, 3, 12), 1, r)
	return borde * escalon(0.4, 0.55, ruido(x*22, y*9, 3, 13))
}

func lapiz(x, y float64) float64 {
	r := math.Hypot(x, y)
	return (1 - escalon(0.5, 1, r)) * escalon(0.3, 0.6, ruido(x*9, y*9, 2, 17))
}

// cerdas son las de un pincel visto de punta: un montón de pelos.
func cerdas(n int, grueso float64, semilla uint32) tapa {
	type pelo struct{ x, y, r, a float64 }
	pelos := make([]pelo, n)
	for i := range pelos {
		// El ángulo áureo los reparte sin que se vean filas.
		d := math.Sqrt((float64(i)+0.5)/float64(n)) * 0.92
		g := float64(i)*2.399963 + azar.En(i, 0, semilla)
		pelos[i] = pelo{d * math.Cos(g), d * math.Sin(g), grueso * (0.5 + azar.En(i, 1, semilla)), 0.45 + 0.55*azar.En(i, 2, semilla)}
	}
	return func(x, y float64) (v float64) {
		for _, p := range pelos {
			if d := math.Hypot(x-p.x, y-p.y); d < p.r {
				v = max(v, p.a*(1-escalon(0.4, 1, d/p.r)))
			}
		}
		return v
	}
}

// brocha es una plana: los pelos en fila, unos con más pintura que otros.
func brocha(x, y float64) float64 {
	if math.Abs(y) > 0.24 || math.Abs(x) > 0.97 {
		return 0
	}
	pelo := escalon(0.2, 0.62, ruido(x*26, 0.5, 2, 41))
	return pelo * (1 - escalon(0.14, 0.24, math.Abs(y)+0.05*ruido(x*20, 3, 2, 42))) * (1 - escalon(0.88, 0.97, math.Abs(x)))
}

func esponja(x, y float64) float64 {
	r := math.Hypot(x, y)
	borde := 1 - escalon(0.6+0.35*ruido(x*2.5, y*2.5, 2, 51), 1, r)
	return borde * escalon(0.46, 0.56, ruido(x*6, y*6, 3, 52)) * (0.6 + 0.4*ruido(x*14, y*14, 2, 53))
}

func gotas(n int, chica, grande float64, semilla uint32) tapa {
	type gota struct{ x, y, r float64 }
	todas := make([]gota, n)
	for i := range todas {
		d := math.Pow(azar.En(i, 0, semilla), 0.7) * 0.9
		g := azar.En(i, 1, semilla) * 2 * math.Pi
		r := chica + (grande-chica)*math.Pow(azar.En(i, 2, semilla), 4)
		todas[i] = gota{d * math.Cos(g), d * math.Sin(g), min(r, 1-d)}
	}
	return func(x, y float64) (v float64) {
		for _, g := range todas {
			if d := math.Hypot(x-g.x, y-g.y); d < g.r {
				v = max(v, 1-escalon(0.7, 1, d/g.r))
			}
		}
		return v
	}
}

func nube(x, y float64) float64 {
	r := math.Hypot(x, y)
	return (1 - escalon(0.1, 1, r)) * escalon(0.25, 0.85, ruido(x*2.2, y*2.2, 5, 61))
}

func mancha(x, y float64) float64 {
	g := math.Atan2(y, x)
	borde := 0.7 + 0.24*(ruido(math.Cos(g)*1.6, math.Sin(g)*1.6, 3, 71)-0.5)*2
	r := math.Hypot(x, y) / borde
	if r >= 1.05 {
		return 0
	}
	// La orilla, más cargada que el centro: como se seca una gota de acuarela.
	return (1 - escalon(0.96, 1.05, r)) * (0.5 + 0.5*escalon(0.75, 0.98, r)) * (0.75 + 0.25*ruido(x*3, y*3, 3, 72))
}

func hoja(x, y float64) float64 {
	t := (y + 0.95) / 1.9
	if t < 0 || t > 1 {
		return 0
	}
	ancho := 0.52 * math.Pow(math.Sin(math.Pi*math.Pow(t, 0.8)), 1.1)
	borde := 1 - escalon(ancho-0.03, ancho+0.01, math.Abs(x))
	nervio := escalon(0.008, 0.03, math.Abs(x))
	lados := escalon(0.1, 0.3, math.Abs(math.Mod(math.Abs(t*9+math.Abs(x)*4), 1)-0.5)*2)
	return borde * (0.45 + 0.3*nervio + 0.25*lados)
}

func hierba(x, y float64) float64 {
	t := (1 - y) / 2 // de abajo arriba
	centro := 0.55 * (t*t - 0.35)
	ancho := 0.075 * math.Pow(1-t, 0.7)
	return (1 - escalon(ancho*0.75, ancho+0.004, math.Abs(x-centro))) * (0.65 + 0.35*t)
}

func estrella(x, y float64) float64 {
	r := math.Hypot(x, y)
	rayo := func(a, b float64) float64 { return 0.012 / (math.Abs(a) + 0.012) * (1 - escalon(0, 0.95, math.Abs(b))) }
	return entre(rayo(x, y) + rayo(y, x) + 0.4*(rayo((x+y)*math.Sqrt2, x-y)+rayo((x-y)*math.Sqrt2, x+y)) + 1 - escalon(0, 0.22, r))
}

func copo(x, y float64) float64 {
	r, g := math.Hypot(x, y), math.Atan2(y, x)
	// Un sexto, y del revés: basta dibujar media rama.
	g = math.Abs(math.Remainder(g, math.Pi/3))
	a, b := r*math.Cos(g), r*math.Sin(g)
	v := 1 - escalon(0.025, 0.04, b)
	for _, rama := range [][2]float64{{0.3, 0.2}, {0.52, 0.26}, {0.74, 0.16}} {
		// Cada ramita sale a 60 grados.
		dx, dy := a-rama[0], b
		s, d := dx*0.5+dy*0.866, math.Abs(dx*0.866-dy*0.5)
		if s >= 0 && s <= rama[1] {
			v = max(v, 1-escalon(0.02, 0.035, d))
		}
	}
	return v * (1 - escalon(0.94, 0.97, r))
}

func burbuja(x, y float64) float64 {
	r := math.Hypot(x, y)
	borde := escalon(0.55, 0.93, r) * (1 - escalon(0.94, 0.99, r))
	brillo := 1 - escalon(0.06, 0.2, math.Hypot(x+0.38, y+0.42))
	return max(0.85*borde, brillo, 0.08*(1-escalon(0.93, 0.97, r)))
}

func grieta(x, y float64) float64 {
	r := math.Hypot(x, y)
	v := math.Abs(ruido(x*2.4, y*2.4, 4, 81)-0.5) * 2
	return (1 - escalon(0.02, 0.1, v)) * (1 - escalon(0.6, 1, r))
}

func hojarasca(x, y float64) (v float64) {
	for i := range 9 {
		d, g := 0.62*math.Sqrt(azar.En(i, 0, 91)), azar.En(i, 1, 91)*2*math.Pi
		s, c := math.Sincos(azar.En(i, 2, 91) * 2 * math.Pi)
		k := 3 + 1.5*azar.En(i, 3, 91)
		u, w := (x-d*math.Cos(g))*k, (y-d*math.Sin(g))*k
		v = max(v, hoja(u*c-w*s, u*s+w*c)*(0.6+0.4*azar.En(i, 4, 91)))
	}
	return v
}

// sinCostura hace que una textura case consigo misma: en cada punto junta cuatro, corridas una vuelta.
func sinCostura(f func(x, y float64) float64) tapa {
	return func(x, y float64) float64 {
		s := 0.0
		for k := range 4 {
			i, j := float64(k%2), float64(k/2)
			s += f(x-i, y-j) * (1 - math.Abs(i-1+x)) * (1 - math.Abs(j-1+y))
		}
		return s
	}
}

var (
	granoDePapel  = sinCostura(func(x, y float64) float64 { return ruido(x*20, y*20, 3, 101) })
	granoDePiedra = sinCostura(func(x, y float64) float64 { return ruido(x*34, y*34, 2, 103) })
	hebras        = sinCostura(func(x, y float64) float64 { return ruido(x*5, y*40, 3, 105) })
)

func papel(x, y float64) float64 { return 0.35 + 0.65*escalon(0.3, 0.68, granoDePapel(x, y)) }

func grano(x, y float64) float64 { return escalon(0.4, 0.62, granoDePiedra(x, y)) }

func fibras(x, y float64) float64 { return 0.15 + 0.85*escalon(0.32, 0.68, hebras(x, y)) }

// lienzo es una tela: hilos que pasan por encima y por debajo unos de otros.
func lienzo(x, y float64) float64 {
	const hilos = 16
	u, v := x*hilos, y*hilos
	i, j := math.Floor(u), math.Floor(v)
	a, b := math.Sin(math.Pi*(u-i)), math.Sin(math.Pi*(v-j))
	encima, cruza := a, b
	if int(i+j)%2 != 0 {
		encima, cruza = b, a
	}
	return (0.25 + 0.75*math.Sqrt(encima)*(0.55+0.45*cruza)) * (0.8 + 0.2*granoDePapel(x, y))
}
