// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"strconv"
	"strings"
)

// Los puntos del documento a los que se llega: los de un enlace interno y los títulos, que salen en el
// panel de marcadores del lector.

// sitio es un punto de una página.
type sitio struct {
	pg   *pagina
	x, y float64
}

// titulo es una entrada del panel de marcadores.
type titulo struct {
	sitio
	texto string
	nivel int
}

// senalar deja apuntado dónde empieza un párrafo al que se llega.
func (d *Doc) senalar(b *BloqueCuadro, c colocado, x float64) {
	nivel := 0
	if d.conTitulos && strings.HasPrefix(b.Rol, "H") {
		nivel, _ = strconv.Atoi(b.Rol[1:])
	}
	if len(c.pasos) == 0 || d.mudo || b.Destino == "" && nivel == 0 {
		return
	}
	texto := ""
	for _, f := range b.Fragmentos {
		if f.Nota == 0 {
			texto += f.Texto
		}
	}
	texto = strings.Join(strings.Fields(texto), " ")
	pinta := c.pasos[0].pinta
	c.pasos[0].pinta = func(arriba float64) {
		p := d.enPagina([4]float64{x, arriba, x, arriba})
		s := sitio{d.cur, p[0], p[1]}
		if _, ya := d.destinos[b.Destino]; b.Destino != "" && !ya { // de dos iguales vale el primero, como en HTML
			d.destinos[b.Destino] = s
		}
		if nivel > 0 && texto != "" {
			d.titulos = append(d.titulos, titulo{s, texto, nivel})
		}
		pinta(arriba)
	}
}

// destino es la acción de ir a un sitio; el que no está, el principio.
func (d *Doc) destino(id string, pagObj map[*pagina]int) string {
	s, ok := d.destinos[id]
	if !ok {
		s = sitio{d.pages[0], 0, d.pages[0].folio.Alto}
	}
	return s.dest(pagObj)
}

func (s sitio) dest(pagObj map[*pagina]int) string {
	return "/Dest [" + strconv.Itoa(pagObj[s.pg]) + " 0 R /XYZ " + ftoa(s.x) + " " + ftoa(s.y) + " null]"
}

// escribirTitulos escribe el panel de marcadores, con cada título dentro del anterior de más nivel, y dice
// su entrada en el catálogo.
func (d *Doc) escribirTitulos(s *salida, pagObj map[*pagina]int) string {
	if len(d.titulos) == 0 {
		return ""
	}
	// El 0 es la raíz.
	n := len(d.titulos) + 1
	objs, padre, hijos := make([]int, n), make([]int, n), make([][]int, n)
	abiertos := []int{0}
	for i := range n {
		objs[i] = s.reservar()
		if i == 0 {
			continue
		}
		for len(abiertos) > 1 && d.titulos[abiertos[len(abiertos)-1]-1].nivel >= d.titulos[i-1].nivel {
			abiertos = abiertos[:len(abiertos)-1]
		}
		padre[i] = abiertos[len(abiertos)-1]
		hijos[padre[i]] = append(hijos[padre[i]], i)
		abiertos = append(abiertos, i)
	}
	ref := func(clave string, i int) string { return " /" + clave + " " + strconv.Itoa(objs[i]) + " 0 R" }
	for i := range n {
		o := "<< /Type /Outlines"
		if i > 0 {
			o = "<< /Title " + cadena(d.titulos[i-1].texto) + " " + d.titulos[i-1].dest(pagObj) + ref("Parent", padre[i])
		}
		if h := hijos[i]; len(h) > 0 {
			cuantos := len(h)
			if i > 0 { // cerrado: se abre al pulsarlo
				cuantos = -cuantos
			}
			o += ref("First", h[0]) + ref("Last", h[len(h)-1]) + " /Count " + strconv.Itoa(cuantos)
		}
		s.objs[objs[i]-1] = []byte(o)
	}
	for _, h := range hijos {
		for k, i := range h {
			if k > 0 {
				s.objs[objs[i]-1] = append(s.objs[objs[i]-1], ref("Prev", h[k-1])...)
			}
			if k < len(h)-1 {
				s.objs[objs[i]-1] = append(s.objs[objs[i]-1], ref("Next", h[k+1])...)
			}
		}
	}
	for _, o := range objs {
		s.objs[o-1] = append(s.objs[o-1], " >>"...)
	}
	return ref("Outlines", 0)
}
