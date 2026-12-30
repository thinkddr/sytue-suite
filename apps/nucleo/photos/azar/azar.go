// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package azar es el azar de los filtros de Photos, que no lo es: sale de mezclar los bits de
// cada sitio, así que da lo mismo en el servicio, en el navegador y en la app.
package azar

import "math"

// En es un número entre 0 y 1 para cada casilla; con otra semilla, otro.
func En(i, j int, semilla uint32) float64 {
	return float64(mezclar(i, j, semilla)) / math.MaxUint32
}

func mezclar(i, j int, semilla uint32) uint32 {
	h := uint32(i)*374761393 + uint32(j)*668265263 + semilla*2246822519 //nolint:gosec // da la vuelta a propósito
	h = (h ^ h>>15) * 2654435761
	h = (h ^ h>>13) * 1274126177
	return h ^ h>>16
}

// rumbos son hacia dónde puede subir el ruido en una casilla. Con una tabla, las nubes de una
// foto grande cuestan la tercera parte que preguntando cada vez el seno y el coseno.
var rumbos = func() (r [256][2]float64) {
	for i := range r {
		r[i][1], r[i][0] = math.Sincos(float64(i) * math.Pi / 128)
	}
	return r
}()

// Perlin es ruido de gradiente, entre -1 y 1: cambia sin saltos, y en los enteros vale 0.
func Perlin(x, y float64, semilla uint32) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	i, j := int(fx), int(fy)
	x, y = x-fx, y-fy
	en := func(di, dj int) float64 {
		hacia := &rumbos[mezclar(i+di, j+dj, semilla)>>24]
		return hacia[0]*(x-float64(di)) + hacia[1]*(y-float64(dj))
	}
	u, v := suave(x), suave(y)
	arriba, abajo := en(0, 0), en(0, 1)
	arriba += (en(1, 0) - arriba) * u
	abajo += (en(1, 1) - abajo) * u
	return min(1, max(-1, (arriba+(abajo-arriba)*v)*math.Sqrt2))
}

func suave(t float64) float64 { return t * t * t * (t*(6*t-15) + 10) }

// Nubes son varias capas de Perlin, cada una el doble de fina y con menos peso que la de
// antes; entre 0 y 1.
func Nubes(x, y float64, octavas int, persistencia float64, semilla uint32) float64 {
	suma, total, peso, k := 0.0, 0.0, 1.0, 1.0
	for o := range octavas {
		suma += peso * Perlin(x*k, y*k, semilla+uint32(o)*7919) //nolint:gosec // diez octavas
		total += peso
		peso, k = peso*persistencia, k*2
	}
	return min(1, max(0, 0.5+0.75*suma/total))
}

// Semilla es otra que sale de una: la de cada vuelta de lo que se repite.
func Semilla(semilla uint32, vuelta int) uint32 { return mezclar(vuelta, 0, semilla) }
