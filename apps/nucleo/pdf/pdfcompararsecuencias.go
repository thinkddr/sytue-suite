// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"slices"
)

// Emparejar dos secuencias: qué elemento de una es cuál de la otra, sin cruzarse. Las palabras
// de dos versiones de un documento, y luego sus páginas.

const (
	// maxCeldasExactas es hasta qué tamaño un tramo se compara entero, elemento a elemento. Los
	// mayores se parten antes por lo que solo está una vez en cada lado.
	maxCeldasExactas = 1 << 20
	// palabrasDePega es lo más que se parecen por casualidad dos trozos distintos.
	palabrasDePega = 3
)

// anclas son cuántas palabras seguidas tienen que ser únicas para partir por ellas.
var anclas = []int{6, 3, 1}

type emparejador struct {
	a, b []int32
	// deA es, de cada uno de a, cuál es de b, o -1.
	deA []int
}

// trozoIgual son n elementos que se sabe ya que son los mismos.
type trozoIgual struct{ a, b, n int }

func (t trozoIgual) juntar(deA []int) {
	for k := range t.n {
		deA[t.a+k] = t.b + k
	}
}

// emparejar dice, de cada elemento de a, cuál es el suyo de b, o -1. Los trozos que ya se sabe
// que son iguales vienen ordenados y sin cruzarse.
func emparejar(a, b []int32, iguales ...trozoIgual) []int {
	e := &emparejador{a: a, b: b, deA: slices.Repeat([]int{-1}, len(a))}
	i, j := 0, 0
	for _, t := range iguales {
		e.tramo(i, t.a, j, t.b)
		t.juntar(e.deA)
		i, j = t.a+t.n, t.b+t.n
	}
	e.tramo(i, len(a), j, len(b))
	return e.deA
}

func (e *emparejador) tramo(a0, a1, b0, b1 int) {
	for a0 < a1 && b0 < b1 && e.a[a0] == e.b[b0] {
		e.deA[a0] = b0
		a0, b0 = a0+1, b0+1
	}
	for a0 < a1 && b0 < b1 && e.a[a1-1] == e.b[b1-1] {
		a1, b1 = a1-1, b1-1
		e.deA[a1] = b1
	}
	n, m := a1-a0, b1-b0
	if n == 0 || m == 0 {
		return
	}
	if n <= maxCeldasExactas/m {
		e.exacto(a0, a1, b0, b1)
		return
	}
	for _, k := range anclas {
		pares := e.unicos(a0, a1, b0, b1, k)
		if len(pares) == 0 {
			continue
		}
		for _, p := range pares {
			if p[0] < a0 || p[1] < b0 { // la anterior, al alargarse, ya ha llegado hasta aquí
				continue
			}
			e.tramo(a0, p[0], b0, p[1])
			for a0, b0 = p[0], p[1]; a0 < a1 && b0 < b1 && e.a[a0] == e.b[b0]; a0, b0 = a0+1, b0+1 {
				e.deA[a0] = b0
			}
		}
		e.tramo(a0, a1, b0, b1)
		return
	}
	// Nada es único: miles de veces lo mismo. Se parte por la mitad de los dos.
	e.tramo(a0, a0+n/2, b0, b0+m/2)
	e.tramo(a0+n/2, a1, b0+m/2, b1)
}

// unicos son los sitios donde k elementos seguidos están una sola vez en cada lado, los que
// más quepan sin cruzarse.
func (e *emparejador) unicos(a0, a1, b0, b1, k int) [][2]int {
	if a1-a0 < k || b1-b0 < k {
		return nil
	}
	type clave [6]int32
	en := func(s []int32, i int) (c clave) {
		copy(c[:], s[i:i+k])
		return c
	}
	type vez struct{ a, b, enA, enB int }
	veces := make(map[clave]*vez, a1-a0)
	for i := a0; i+k <= a1; i++ {
		c := en(e.a, i)
		if v := veces[c]; v != nil {
			v.enA++
			continue
		}
		veces[c] = &vez{a: i, enA: 1}
	}
	for j := b0; j+k <= b1; j++ {
		if v := veces[en(e.b, j)]; v != nil {
			v.b, v.enB = j, v.enB+1
		}
	}
	var pares [][2]int
	for _, v := range veces {
		if v.enA == 1 && v.enB == 1 {
			pares = append(pares, [2]int{v.a, v.b})
		}
	}
	slices.SortFunc(pares, func(x, y [2]int) int { return cmp.Compare(x[0], y[0]) })
	return sinCruzarse(pares)
}

// sinCruzarse deja los más que quepan con los dos lados creciendo. Vienen ordenados por el primero.
func sinCruzarse(pares [][2]int) [][2]int {
	if len(pares) == 0 {
		return nil
	}
	antes := make([]int, len(pares))
	var colas []int // de cada longitud, el par en que acaba antes
	for i, p := range pares {
		n, _ := slices.BinarySearchFunc(colas, p[1], func(c, b int) int { return cmp.Compare(pares[c][1], b) })
		antes[i] = -1
		if n > 0 {
			antes[i] = colas[n-1]
		}
		if n == len(colas) {
			colas = append(colas, i)
		} else {
			colas[n] = i
		}
	}
	out := make([][2]int, len(colas))
	for i, n := colas[len(colas)-1], len(colas)-1; i >= 0; i, n = antes[i], n-1 {
		out[n] = pares[i]
	}
	return out
}

// exacto empareja los más que se pueda.
func (e *emparejador) exacto(a0, a1, b0, b1 int) {
	pares := mejorCamino(a1-a0, b1-b0, func(i, j int) int32 {
		if e.a[a0+i] == e.b[b0+j] {
			return 1
		}
		return 0
	})
	for _, p := range pares {
		e.deA[a0+p[0]] = b0 + p[1]
	}
}

// mejorCamino empareja n con m, sin cruzarse, para que lo que valen los pares sume lo más
// posible. Un par que vale cero no se hace.
func mejorCamino(n, m int, vale func(i, j int) int32) [][2]int {
	ancho := m + 1
	suma := make([]int32, (n+1)*ancho)
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			mejor := max(suma[(i+1)*ancho+j], suma[i*ancho+j+1])
			if v := vale(i, j); v > 0 {
				mejor = max(mejor, v+suma[(i+1)*ancho+j+1])
			}
			suma[i*ancho+j] = mejor
		}
	}
	var out [][2]int
	for i, j := 0, 0; i < n && j < m; {
		aqui := suma[i*ancho+j]
		v := vale(i, j)
		switch {
		case v > 0 && aqui == v+suma[(i+1)*ancho+j+1]:
			out = append(out, [2]int{i, j})
			i, j = i+1, j+1
		case aqui == suma[(i+1)*ancho+j]:
			i++
		default:
			j++
		}
	}
	return out
}

// soltarPegas deshace lo que solo se parece por casualidad: una, dos o tres palabras sueltas
// —«de la»— entre dos trozos cambiados más largos que ellas. midenA y midenB dicen cuánto ocupan las de un tramo.
func soltarPegas(deA []int, m int, midenA, midenB func(i, j int) int) {
	type tramo struct{ a, b, n int }
	var iguales []tramo
	for i := 0; i < len(deA); i++ {
		if deA[i] < 0 {
			continue
		}
		if k := len(iguales) - 1; k >= 0 && iguales[k].a+iguales[k].n == i && iguales[k].b+iguales[k].n == deA[i] {
			iguales[k].n++
			continue
		}
		iguales = append(iguales, tramo{i, deA[i], 1})
	}
	for soltada := true; soltada; {
		soltada = false
		for k := 0; k < len(iguales); k++ {
			t := iguales[k]
			antes, despues := tramo{}, tramo{len(deA), m, 0}
			if k > 0 {
				antes = iguales[k-1]
			}
			if k+1 < len(iguales) {
				despues = iguales[k+1]
			}
			largo := midenA(t.a, t.a+t.n)
			delante := max(midenA(antes.a+antes.n, t.a), midenB(antes.b+antes.n, t.b))
			detras := max(midenA(t.a+t.n, despues.a), midenB(t.b+t.n, despues.b))
			if t.n > palabrasDePega || largo > delante || largo > detras {
				continue
			}
			for i := t.a; i < t.a+t.n; i++ {
				deA[i] = -1
			}
			iguales = slices.Delete(iguales, k, k+1)
			soltada = true
			k = max(k-2, -1)
		}
	}
}
