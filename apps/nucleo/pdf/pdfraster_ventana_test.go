// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"math/rand/v2"
	"testing"
)

// Recortar a la ventana no cambia lo que se pinta dentro de ella: el número de
// vueltas de cada punto de dentro es el mismo con el camino recortado que con
// el entero, que es lo que decide el relleno no-cero y el par-impar. Con
// polígonos al azar, que se salen por todos los lados y se cruzan, en miles de
// puntos de la ventana. Comparar máscaras de `vector` no vale: con aristas que
// vienen de lejos, el camino entero y el recortado se separan hasta 10 niveles
// de 255 aun en coma flotante, porque `vector` lleva la x de fila en fila
// sumando en float32 y la deriva depende de dónde empiece la arista.
func TestRecortarAVentanaConservaLasVueltas(t *testing.T) {
	const ancho, alto = 100, 60
	rng := rand.New(rand.NewPCG(1, 2))
	recortados, comprobados := 0, 0
	for range 500 {
		var subs, recortadas [][]punto
		for range 1 + rng.IntN(2) {
			s := make([]punto, 3+rng.IntN(6))
			for i := range s {
				s[i] = punto{
					x: float32(rng.Float64()*5*ancho - 2*ancho),
					y: float32(rng.Float64()*5*alto - 2*alto),
				}
			}
			subs = append(subs, s)
			if enVentana(s, ancho, alto) {
				recortadas = append(recortadas, s)
				continue
			}
			recortados++
			recortadas = append(recortadas, recortarAVentana(s, ancho, alto))
		}
		for range 400 {
			x, y := rng.Float64()*(ancho+2)-1, rng.Float64()*(alto+2)-1
			if cercaDeUnaArista(subs, x, y) {
				continue // el redondeo a float32 del corte puede cambiar de lado
			}
			comprobados++
			if a, b := vueltasEn(subs, x, y), vueltasEn(recortadas, x, y); a != b {
				t.Fatalf("(%.3f, %.3f): %d vueltas con el camino entero y %d recortado\nentero: %v\nrecortado: %v",
					x, y, a, b, subs, recortadas)
			}
		}
	}
	if recortados < 500 || comprobados < 150000 {
		t.Fatalf("%d recortados y %d puntos comprobados: la prueba no prueba el recorte", recortados, comprobados)
	}
}

// Un camino que cabe en la ventana no se toca, y los puntos que no son números
// se quitan en vez de llegar al rasterizador.
func TestRecortarAVentanaCasosDeBorde(t *testing.T) {
	dentro := []punto{{0, 0}, {100, 0}, {100, 60}, {-1, 61}}
	if !enVentana(dentro, 100, 60) {
		t.Fatal("un camino dentro de la ventana, margen incluido, se iba a recortar")
	}
	nan := float32(math.NaN())
	conNaN := []punto{{10, 10}, {nan, 20}, {50, 50}, {10, 50}}
	if enVentana(conNaN, 100, 60) {
		t.Fatal("un NaN pasaba por dentro de la ventana")
	}
	for _, p := range recortarAVentana(conNaN, 100, 60) {
		if !finitos(float64(p.x), float64(p.y)) {
			t.Fatalf("el recorte dejó un punto que no es un número: %v", p)
		}
	}
	if fuera := recortarAVentana([]punto{{200, 200}, {300, 200}, {300, 300}}, 100, 60); len(fuera) != 0 {
		t.Fatalf("un camino del todo fuera dejó %v", fuera)
	}
}

// vueltasEn es el número de vueltas de los subcaminos cerrados alrededor de
// (x, y).
func vueltasEn(subs [][]punto, x, y float64) int {
	n := 0
	for _, s := range subs {
		for i := range s {
			a, b := s[i], s[(i+1)%len(s)]
			ay, by := float64(a.y), float64(b.y)
			if (ay <= y) == (by <= y) {
				continue
			}
			if xi := float64(a.x) + (y-ay)/(by-ay)*float64(b.x-a.x); xi > x {
				if by > ay {
					n++
				} else {
					n--
				}
			}
		}
	}
	return n
}

// cercaDeUnaArista dice si (x, y) está a menos de una milésima de alguna arista.
func cercaDeUnaArista(subs [][]punto, x, y float64) bool {
	for _, s := range subs {
		for i := range s {
			a, b := s[i], s[(i+1)%len(s)]
			ax, ay, bx, by := float64(a.x), float64(a.y), float64(b.x), float64(b.y)
			dx, dy := bx-ax, by-ay
			t := ((x-ax)*dx + (y-ay)*dy) / (dx*dx + dy*dy)
			t = max(0, min(1, t))
			if math.Hypot(ax+t*dx-x, ay+t*dy-y) < 1e-3 {
				return true
			}
		}
	}
	return false
}

// Lo que tiraba el pintado: coordenadas que no caben en el punto fijo de
// `vector`. Antes dividía entre cero; ahora cubre la página como debe.
func TestCaminoEnormeSinDividirEntreCero(t *testing.T) {
	for _, c := range []struct{ que, contenido string }{
		{"a lo ancho", "1 0 0 rg 0 0 m 1000000000 50 l 0 100 l f"},
		{"una CTM enorme", "1 0 0 rg 10000000 0 0 10000000 0 0 cm 0 0 m 1 0 l 1 1 l 0 1 l f"},
		{"muy por debajo", "1 0 0 rg 0 -1000000000000 m 100 -1000000000000 l 100 100 l 0 100 l f"},
	} {
		t.Run(c.que, func(t *testing.T) {
			img := pintarPaginaRGBA(t, c.contenido, "<< >>")
			cercaDe(t, img, 10, 50, 255, 0, 0, c.que)
		})
	}
}
