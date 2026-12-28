// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"math"
	"strconv"
)

// Diagramas son los de «Diagrama» (`TIPOS_DIAGRAMA`), en su orden.
var Diagramas = []string{"matriz", "piramide", "radial", "ciclo"}

// Los diagramas se arman a 640 de ancho.
const anchoDiagrama = 640

func altoDiagrama(tipo string, n int) float64 {
	switch tipo {
	case "matriz":
		return min(max(220, math.Ceil(float64(n)/float64(columnas(n)))*110+20), 800)
	case "piramide":
		return min(max(220, float64(n)*64+20), 1600)
	}
	return 420
}

func columnas(n int) int {
	if n <= 4 {
		return 2
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

func formaDiagrama(i int, texto, forma string, x, y, w, h float64) *Nodo {
	return &Nodo{
		ID: "n" + strconv.Itoa(i+1), Tipo: Forma, Forma: forma, Nombre: texto, Texto: texto,
		X: a1(x), Y: a1(y), W: a1(w), H: a1(h),
		TamTexto: max(10, min(22, min(h*0.28, w*0.13))),
	}
}

// alrededor son n formas repartidas en una elipse, desde arriba y en el sentido del reloj.
func alrededor(desde int, textos []string, forma string, alto, w, h, margen float64) []*Nodo {
	rx, ry := anchoDiagrama/2-w/2-margen, alto/2-h/2-margen
	out := make([]*Nodo, len(textos))
	for k, t := range textos {
		s, c := math.Sincos(-math.Pi/2 + float64(k)*2*math.Pi/float64(len(textos)))
		out[k] = formaDiagrama(desde+k, t, forma, anchoDiagrama/2+float64(rx*c)-w/2, alto/2+float64(ry*s)-h/2, w, h)
	}
	return out
}

func diagrama(tipo string, textos []string) (nodos []*Nodo, alto float64) {
	n := len(textos)
	alto = altoDiagrama(tipo, n)
	const pad = 10
	switch tipo {
	case "matriz":
		cols := columnas(n)
		filas := (n + cols - 1) / cols
		const hueco = 12
		w := (anchoDiagrama - 2*pad - hueco*float64(cols-1)) / float64(cols)
		h := (alto - 2*pad - hueco*float64(filas-1)) / float64(filas)
		for i, t := range textos {
			nodos = append(nodos, formaDiagrama(i, t, "rect", pad+float64(float64(i%cols)*(w+hueco)), pad+float64(float64(i/cols)*(h+hueco)), w, h))
		}
	case "piramide":
		const hueco, base = 6, anchoDiagrama - 2*pad
		h := (alto - 2*pad - hueco*float64(n-1)) / float64(n)
		for i, t := range textos {
			w, forma := float64(base), "rect"
			if n > 1 {
				w = base * (0.25 + 0.75*float64(i)/float64(n-1))
			}
			if i == 0 {
				forma = "triangle"
			}
			nodos = append(nodos, formaDiagrama(i, t, forma, (anchoDiagrama-w)/2, pad+float64(float64(i)*(h+hueco)), w, h))
		}
	case "radial":
		w, h := 150.0, 62.0
		if n > 7 {
			w, h = 120, 54
		}
		nodos = append(nodos, formaDiagrama(0, textos[0], "ellipse", anchoDiagrama/2-85, alto/2-45, 170, 90))
		nodos = append(nodos, alrededor(1, textos[1:], "rect", alto, w, h, 12)...)
		for k := 1; k < n; k++ {
			nodos = append(nodos, conectorDiagrama(k, nodos[0], nodos[k], false))
		}
	case "ciclo":
		w, h := 150.0, 60.0
		if n > 6 {
			w, h = 120, 50
		}
		nodos = alrededor(0, textos, "ellipse", alto, w, h, 30)
		for k := 0; k < n && n > 1; k++ {
			nodos = append(nodos, conectorDiagrama(k+1, nodos[k], nodos[(k+1)%n], true))
		}
	}
	return nodos, alto
}

func conectorDiagrama(i int, a, b *Nodo, curvo bool) *Nodo {
	c := &Nodo{
		ID: "c" + strconv.Itoa(i), Tipo: Conector, Nombre: a.Texto + " → " + b.Texto, Trazado: "straight",
		Desde: Extremo{Nodo: a.ID}, Hasta: Extremo{Nodo: b.ID},
	}
	if curvo {
		g := 2.0
		c.Trazado, c.FlechaFin, c.Estilo = "curved", true, &Estilo{Grosor: &g}
	}
	return c
}

// AgregarDiagrama pone un diagrama en una capa nueva, encima de las demás, y da los ids de
// sus nodos. El lienzo crece si hace falta. Son formas y conectores como los demás: se
// retocan igual.
func AgregarDiagrama(e *Escena, tipo string, textos []string, nombreCapa string) (*Escena, []string) {
	if len(textos) == 0 {
		return e, nil
	}
	nodos, alto := diagrama(tipo, textos)
	nueva := AgregarCapa(e, NuevoID(e, "c"), nombreCapa)
	capa := nueva.Capas[len(nueva.Capas)-1] // recién hecha: se puede llenar en su sitio
	mapa := map[string]string{}
	var ids []string
	for _, n := range nodos {
		viejo := n.ID
		n.ID = NuevoID(nueva, "n")
		mapa[viejo] = n.ID
		ids = append(ids, n.ID)
		capa.Nodos = append(capa.Nodos, n)
	}
	for _, n := range nodos {
		if n.Tipo == Conector {
			n.Desde.Nodo, n.Hasta.Nodo = mapa[n.Desde.Nodo], mapa[n.Hasta.Nodo]
		}
	}
	nueva.Ancho, nueva.Alto = max(e.Ancho, anchoDiagrama), max(e.Alto, alto)
	return nueva, ids
}
