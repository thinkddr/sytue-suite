// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"
)

// Contar las palabras. Se cuenta lo que se lee, como en un procesador de textos: una palabra
// cortada al final de un renglón es una, y las cabeceras, los pies y los números de página que
// se repiten van aparte.

// Recuento es cuánto texto llevan unas páginas.
type Recuento struct {
	Paginas  int `json:"paginas"`
	Palabras int `json:"palabras"`
	// Caracteres son puntos de código, sin los saltos de línea.
	Caracteres  int `json:"caracteres"`
	SinEspacios int `json:"sin_espacios"`
	Lineas      int `json:"lineas"`
	// Repetidas son las de las cabeceras, los pies y los números de página, que no se cuentan.
	Repetidas int `json:"repetidas,omitempty"`
	// SinLeer son las páginas a las que no ha dado tiempo.
	SinLeer int `json:"sin_leer,omitempty"`
}

// plazoDeRecuento cabe en los 30 s que espera el servicio.
var plazoDeRecuento = 15 * time.Second

// ContarPalabras cuenta el texto de esas páginas, contadas desde cero.
func (d *PDFDoc) ContarPalabras(paginas []int) Recuento {
	pedidas := map[int]bool{}
	for _, i := range paginas {
		pedidas[i] = true
	}
	hasta := plazoDe(plazoDeRecuento)
	var leidas []*lecturaDePagina
	cuentas := map[*piezaDePagina]Recuento{}
	total := Recuento{Paginas: len(pedidas)}
	fuentes := map[string]*fuentePDF{}
	for _, i := range d.conSusVecinas(paginas) {
		if len(leidas) > 0 && !hasta.queda() {
			if pedidas[i] {
				total.SinLeer++
			}
			continue
		}
		l, err := d.leerPagina(i, fuentes)
		if err != nil {
			continue
		}
		if pedidas[i] {
			for _, z := range l.piezas {
				cuentas[z] = z.contar()
			}
			for _, r := range enRenglones(l.adornos) {
				total.Repetidas += contarTexto(textoDeLetras(r.letras)).Palabras
			}
		}
		leidas = append(leidas, l.soloTitulos())
	}
	apartarLoQueSeRepite(leidas)
	for z, r := range cuentas {
		if z.tipo == etArtefacto {
			total.Repetidas += r.Palabras
			continue
		}
		total.sumar(r)
	}
	return total
}

func (r *Recuento) sumar(otro Recuento) {
	r.Palabras += otro.Palabras
	r.Caracteres += otro.Caracteres
	r.SinEspacios += otro.SinEspacios
	r.Lineas += otro.Lineas
}

func (z *piezaDePagina) contar() Recuento {
	var r Recuento
	rs := z.renglones
	if z.tipo == etFigura { // lo escrito en un recuadro o en un gráfico, que aún no se ha juntado
		for _, b := range enBloques(rs) {
			r.sumar(contarTexto(textoDeRenglones(b.renglones)))
		}
		rs = slices.SortedStableFunc(slices.Values(rs), func(a, b *renglonDeTexto) int { return cmp.Compare(b.b, a.b) })
	} else {
		r = contarTexto(textoDeRenglones(rs))
	}
	for i, s := range rs {
		// El título y su página, en un índice, son dos trozos de la misma línea.
		if i == 0 || math.Abs(s.b-rs[i-1].b) > s.em/2 {
			r.Lineas++
		}
	}
	lineas := 0
	for _, h := range z.hijos {
		suyo := h.contar()
		if z.tipo == etFila { // las celdas van una al lado de otra
			lineas, suyo.Lineas = max(lineas, suyo.Lineas), 0
		}
		r.sumar(suyo)
	}
	r.Lineas += lineas
	return r
}

// ContarTexto cuenta un texto seleccionado, con un salto donde acaba cada línea de la página.
func ContarTexto(s string) Recuento {
	var lineas []string
	for l := range strings.Lines(s) {
		if l = strings.TrimSpace(l); l != "" {
			lineas = append(lineas, l)
		}
	}
	var b strings.Builder
	for i, l := range lineas {
		switch {
		case i+1 == len(lineas) || trasGuion(l, lineas[i+1]) && !acabaEnGuion(l, lineas[i+1]):
			b.WriteString(l)
		case acabaEnGuion(l, lineas[i+1]):
			rs := []rune(l)
			b.WriteString(string(rs[:sinGuionFinal(rs)]))
		default:
			b.WriteString(l + " ")
		}
	}
	r := contarTexto(b.String())
	r.Lineas = len(lineas)
	return r
}

// contarTexto cuenta lo que va entre blancos y lleva alguna letra o cifra: un guion suelto, el
// punto de una lista o los puntos de un índice no son palabras. En chino y en japonés, que no
// llevan blancos, cada carácter es una.
func contarTexto(s string) Recuento {
	var r Recuento
	contada := false
	for _, c := range s {
		blanco := unicode.IsSpace(c) || strings.ContainsRune(anchoCero, c)
		if c != '\n' && !strings.ContainsRune(anchoCero, c) {
			r.Caracteres++
			if !blanco {
				r.SinEspacios++
			}
		}
		switch {
		case blanco:
			contada = false
		case unicode.In(c, unicode.Han, unicode.Hiragana, unicode.Katakana) || c == 'ー':
			r.Palabras++
			contada = false
		case !contada && (unicode.IsLetter(c) || unicode.IsNumber(c) || c == unicode.ReplacementChar):
			r.Palabras++
			contada = true
		}
	}
	return r
}
