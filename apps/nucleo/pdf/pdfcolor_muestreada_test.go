// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"
)

// evaluarMuestreadaUnaAUna es evaluarMuestreada de antes de leer las muestras
// de antemano, con math.Min y math.Max: la referencia, que tiene que dar los
// mismos bits. Lleva ya la guarda del NaN, sin la que se caía.
func evaluarMuestreadaUnaAUna(f *funcionPDF, entradas []float64) []float64 {
	m := len(f.tamano)
	if m == 0 || f.nSalida == 0 {
		return []float64{0}
	}
	var (
		base     int64
		paso     int64 = 1
		pasos    [maxEntradasInterpoladas]int64
		fraccion [maxEntradasInterpoladas]float64
		activas  int
	)
	for k := range m {
		tam := f.tamano[k]
		if tam < 1 {
			return make([]float64, f.nSalida)
		}
		d0, d1 := 0.0, 1.0
		if 2*k+1 < len(f.dominio) {
			d0, d1 = f.dominio[2*k], f.dominio[2*k+1]
		}
		x := d0
		if k < len(entradas) {
			x = math.Max(math.Min(d0, d1), math.Min(math.Max(d0, d1), entradas[k]))
		}
		e0, e1 := 0.0, float64(tam-1)
		if 2*k+1 < len(f.codifica) {
			e0, e1 = f.codifica[2*k], f.codifica[2*k+1]
		}
		pos := e0 + normalizar(x, d0, d1)*(e1-e0)
		pos = math.Max(0, math.Min(float64(tam-1), pos))
		if math.IsNaN(pos) {
			pos = 0
		}
		i0 := int(math.Floor(pos))
		fr := pos - float64(i0)
		switch {
		case fr == 0 || i0 >= tam-1:
		case activas < maxEntradasInterpoladas:
			pasos[activas], fraccion[activas] = paso, fr
			activas++
		case fr >= 0.5:
			i0++
		}
		base += int64(i0) * paso
		if paso > (1<<40)/int64(tam) {
			return make([]float64, f.nSalida)
		}
		paso *= int64(tam)
	}
	maxVal := float64(uint64(1)<<uint(f.bps) - 1)
	out := make([]float64, f.nSalida)
	for esquina := range 1 << activas {
		peso, idx := 1.0, base
		for a := range activas {
			if esquina&(1<<a) != 0 {
				peso *= fraccion[a]
				idx += pasos[a]
			} else {
				peso *= 1 - fraccion[a]
			}
		}
		if peso == 0 {
			continue
		}
		for j := range f.nSalida {
			out[j] += peso * float64(f.muestra(idx*int64(f.nSalida)+int64(j))) / maxVal
		}
	}
	for j := range out {
		lo, hi := 0.0, 1.0
		switch {
		case 2*j+1 < len(f.decodif):
			lo, hi = f.decodif[2*j], f.decodif[2*j+1]
		case 2*j+1 < len(f.rango):
			lo, hi = f.rango[2*j], f.rango[2*j+1]
		}
		out[j] = lo + out[j]*(hi-lo)
	}
	return out
}

// funcionMuestreadaAlAzar escribe una función de tipo 0 con entradas, tamaños,
// bits por muestra, dominios y codificaciones al azar, y una tabla entera,
// cortada o con bytes de más.
func funcionMuestreadaAlAzar(rnd *rand.Rand) string {
	entradas, salidas := 1+rnd.IntN(4), 1+rnd.IntN(4)
	bps := []int{1, 2, 4, 8, 12, 16, 24, 32}[rnd.IntN(8)]
	pares := func(n int, centro float64) string {
		var b strings.Builder
		for range n {
			a, c := centro*rnd.Float64(), centro*rnd.Float64()
			switch rnd.IntN(4) {
			case 0:
				c = a // ancho cero
			case 1:
				a, c = 0, 1
			}
			fmt.Fprintf(&b, " %.3f %.3f", a, c)
		}
		return "[" + b.String() + " ]"
	}
	muestras := salidas
	var tam strings.Builder
	for range entradas {
		n := 1 + rnd.IntN(5)
		if rnd.IntN(40) == 0 {
			n = 0
		}
		fmt.Fprintf(&tam, " %d", n)
		muestras *= n
	}
	dict := fmt.Sprintf("/FunctionType 0 /Size [%s ] /BitsPerSample %d /Domain %s /Range %s",
		tam.String(), bps, pares(entradas, 1.5), pares(salidas, 2))
	if rnd.IntN(3) == 0 {
		dict += " /Encode " + pares(entradas, 5)
	}
	if rnd.IntN(3) == 0 {
		dict += " /Decode " + pares(salidas, 2)
	}
	largo := (muestras*bps + 7) / 8
	switch rnd.IntN(3) {
	case 0:
		largo = rnd.IntN(largo + 1)
	case 1:
		largo += rnd.IntN(5)
	}
	datos := make([]byte, largo)
	for i := range datos {
		datos[i] = byte(rnd.Uint32())
	}
	return flujoPDF(dict, datos)
}

// TestFuncionMuestreadaConMuestrasLeidas: con las muestras leídas de antemano,
// entre las que se leen solo algunas y las que faltan, cada entrada da los
// mismos bits que leyéndolas una a una.
func TestFuncionMuestreadaConMuestrasLeidas(t *testing.T) {
	rnd := rand.New(rand.NewPCG(5, 17))
	objetos := make([]string, 300)
	for i := range objetos {
		objetos[i] = funcionMuestreadaAlAzar(rnd)
	}
	d, err := LeerPDF(pdfConContenido(t, "", "", objetos...))
	if err != nil {
		t.Fatal(err)
	}
	l := &lienzo{d: d}
	conLeidas := 0
	for i := range objetos {
		f := l.funcion(pdfRef{Num: 5 + i}, 0)
		if f == nil {
			t.Fatalf("función %d: no se lee", i)
		}
		if len(f.leidas) > 0 {
			conLeidas++
		}
		parte := *f
		parte.leidas = f.leidas[:rnd.IntN(len(f.leidas)+1)]
		for range 300 {
			e := componentesDePrueba(rnd, max(len(f.tamano)+rnd.IntN(3)-1, 0), 1.6)
			quiero := evaluarMuestreadaUnaAUna(f, e)
			for _, g := range []*funcionPDF{f, &parte} {
				tengo := g.evaluarMuestreada(e)
				if len(tengo) != len(quiero) {
					t.Fatalf("función %d, %v: %d salidas, una a una %d", i, e, len(tengo), len(quiero))
				}
				for j := range quiero {
					// math.Min da su propio NaN y min el de la entrada: los bits del
					// NaN no cuentan, porque nada los mira.
					if math.Float64bits(tengo[j]) != math.Float64bits(quiero[j]) &&
						(!math.IsNaN(tengo[j]) || !math.IsNaN(quiero[j])) {
						t.Fatalf("función %d, %v, %d leídas: %v, una a una %v", i, e, len(g.leidas), tengo, quiero)
					}
				}
			}
		}
	}
	// Si el lector dejara de leerlas, todo seguiría dando lo mismo, más lento.
	if conLeidas < len(objetos)/2 {
		t.Fatalf("solo %d de %d funciones traen sus muestras leídas", conLeidas, len(objetos))
	}
}
