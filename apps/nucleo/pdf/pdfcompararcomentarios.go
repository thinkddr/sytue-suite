// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"slices"
	"strings"
)

// Los cambios, como comentarios del segundo documento: es lo que se manda a quien no tiene los
// dos delante. Se ponen con la operación de anotar, como los demás.

var colorDeCambio = map[string][3]float64{
	"quitado": {0.86, 0.15, 0.15}, "anadido": {0.35, 0.78, 0.4}, "cambiado": {0.98, 0.72, 0.15}, "movido": {0.35, 0.6, 0.95},
}

// comentarios son los de los cambios, en su orden. Los rótulos son «texto», «imagen», «campo»,
// «comentario», «dibujo», «quitado», «anadido», «cambiado» y «movido».
func (c *ComparacionLado) comentarios(a, b *PDFDoc, o OpcionesResumen) []Anotacion {
	out := make([]Anotacion, 0, len(c.Cambios))
	for _, x := range c.Cambios {
		nota := Anotacion{Color: colorDeCambio[x.Hace], Grosor: 1, Texto: x.enUnComentario(o)}
		for _, s := range x.B.Sitios {
			n := nota
			n.Pagina = s.Pagina - 1
			n.enSusZonas(b, x.Tipo == "texto", s.Zonas)
			out = append(out, n)
		}
		if len(x.B.Sitios) > 0 {
			continue
		}
		for _, s := range x.A.Sitios {
			n := nota
			n.dondeEstaba(c, a, b, s)
			out = append(out, n)
		}
	}
	return out[:min(len(out), maxAnotacionesPorDocumento)]
}

// enUnComentario es «Cambiado: «12» → «15»», y delante de qué si no es texto.
func (x CambioComparado) enUnComentario(o OpcionesResumen) string {
	que := o.rotulo(x.Hace)
	if x.Tipo != "texto" {
		que = o.rotulo(x.Tipo) + " · " + que
	}
	if x.Campo != "" {
		que += " · " + x.Campo
	}
	var dice []string
	if x.Hace != "movido" && x.Hace != "anadido" && x.A.Texto != "" {
		dice = append(dice, "«"+x.A.Texto+"»")
	}
	if x.Hace == "cambiado" && x.B.Texto != "" {
		dice = append(dice, "«"+x.B.Texto+"»")
	}
	if len(dice) == 0 {
		return que
	}
	return que + ": " + strings.Join(dice, " → ")
}

// enSusZonas: el texto se resalta; lo que falta lleva un circunflejo donde iría; y lo demás,
// un recuadro por zona, todos del mismo comentario.
func (a *Anotacion) enSusZonas(d *PDFDoc, texto bool, zonas [][4]float64) {
	switch hay := slices.ContainsFunc(zonas, func(z [4]float64) bool { return z[0] < z[2] && z[1] < z[3] }); {
	case texto && hay:
		a.Tipo, a.Cuadros = AnotResaltado, zonas
	case texto:
		a.Tipo, a.Puntos = AnotInsercion, [][2]float64{finalDeTexto(d.paginas[a.Pagina].Rotacion, zonas)}
	default:
		a.Tipo = AnotTinta
		for _, z := range zonas {
			a.Trazos = append(a.Trazos, [][2]float64{{z[0], z[1]}, {z[2], z[1]}, {z[2], z[3]}, {z[0], z[3]}, {z[0], z[1]}})
		}
	}
}

// dondeEstaba pone lo que ya no está en el sitio en que estaba, si la página sigue y mide lo
// mismo. Si no, una nota en la esquina de la que hay en su lugar.
func (a *Anotacion) dondeEstaba(c *ComparacionLado, antes, ahora *PDFDoc, s SitioDelCambio) {
	i, suya := 1, false
	for _, f := range c.Filas {
		if f.B > 0 {
			i = f.B
		}
		if f.A == s.Pagina {
			suya = f.B > 0
			break
		}
	}
	a.Pagina = i - 1
	p, q := antes.paginas[s.Pagina-1], ahora.paginas[i-1]
	if suya && p.Rotacion == q.Rotacion && cajasIguales(p.Caja, q.Caja) {
		a.enSusZonas(ahora, false, s.Zonas)
		return
	}
	a.Tipo = AnotNota
	if inversa, ok := matrizBase(q).inversa(); ok {
		a.Rect = rectEn(inversa, [4]float64{10, 10, 30, 30})
	}
}
