// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Los enlaces de lo que se lee, uno a uno
//
// Lo maquetado no son elementos: un enlace son los trozos seguidos que llevan el mismo destino,
// repartidos en las líneas que hagan falta, y si es un botón del correo, su caja entera. De ahí
// salen las paradas del tabulador (`ui.EnlacesDeTexto`), en el orden del documento, que es el
// que sigue el navegador.

// trozoEnlazado es un trozo de un enlace: en qué línea va, su franja y la caja de botón en la que
// cae (su sitio en Maquetado.zonas), o -1.
type trozoEnlazado struct {
	Trozo
	n     int
	linea LineaProsa
	caja  ui.Franja
	zona  int
}

// enlacesColocados son los enlaces de lo que hay pintado, en orden.
func (p *Prosa) enlacesColocados() []ui.EnlaceColocado {
	m := p.maq
	var todos [][]trozoEnlazado
	var en []trozoEnlazado
	cerrar := func() {
		if len(en) > 0 {
			todos = append(todos, en)
			en = nil
		}
	}
	for i, l := range m.Lineas {
		for _, t := range l.Trozos {
			x := trozoEnlazado{Trozo: t, n: i, linea: l, caja: m.cajaDeTrozo(l, t)}
			x.zona = m.zonaDe(t.estilo.href, x.caja)
			if n := len(en); n > 0 && !x.sigueA(en[n-1]) {
				cerrar()
			}
			if t.estilo.href != "" {
				en = append(en, x)
			}
		}
	}
	cerrar()
	// Un `inline-block` de un correo se maqueta antes que la línea en la que va.
	slices.SortStableFunc(todos, func(a, b []trozoEnlazado) int {
		return cmp.Or(cmp.Compare(a[0].linea.Bloque, b[0].linea.Bloque), cmp.Compare(a[0].Desde, b[0].Desde))
	})
	out := make([]ui.EnlaceColocado, len(todos))
	for i, x := range todos {
		out[i] = p.enlaceDe(x)
	}
	return out
}

// sigueA dice si es del mismo enlace que el trozo de antes: el mismo destino en el mismo bloque,
// o dentro del mismo botón.
func (x trozoEnlazado) sigueA(y trozoEnlazado) bool {
	return x.estilo.href == y.estilo.href && (x.linea.Bloque == y.linea.Bloque || (x.zona >= 0 && x.zona == y.zona))
}

// enlaceDe junta los trozos de un enlace: lo que dice y sus cajas, una por línea o por botón.
func (p *Prosa) enlaceDe(trozos []trozoEnlazado) ui.EnlaceColocado {
	e := ui.EnlaceColocado{Destino: trozos[0].estilo.href}
	var texto strings.Builder
	for i, x := range trozos {
		otraLinea, otraZona := i == 0 || x.n != trozos[i-1].n, i == 0 || x.zona != trozos[i-1].zona
		if i > 0 && (x.linea.Bloque != trozos[i-1].linea.Bloque || x.Desde != trozos[i-1].Hasta) {
			texto.WriteByte(' ') // el blanco por el que se parte una línea no se pinta
		}
		switch {
		case x.img == nil:
			texto.WriteString(x.Texto)
		case x.img.texto == "": // las palabras del `alt` de una que falta ya las dice su icono
			texto.WriteString(x.img.alt)
		}
		n := len(e.Cajas)
		switch {
		case x.zona >= 0 && otraZona:
			z := p.maq.zonas[x.zona]
			e.Cajas = append(e.Cajas, ui.Franja{Pos: fyne.NewPos(z.x, z.y), Tam: fyne.NewSize(z.an, z.al)})
		case x.zona < 0 && (otraLinea || otraZona):
			e.Cajas = append(e.Cajas, x.caja)
		case x.zona < 0:
			e.Cajas[n-1] = ui.EnlaceColocado{Cajas: []ui.Franja{e.Cajas[n-1], x.caja}}.Caja()
		}
	}
	e.Texto = cmp.Or(strings.Join(strings.Fields(texto.String()), " "), e.Destino)
	if k := trozos[0].linea.lado - 1; k >= 0 && k < len(p.lados.ds) {
		// En un bloque que se desplaza de lado puede empezar fuera de lo que se ve.
		x := trozos[0].X - p.maq.Lados[k].X + p.lados.ds[k].X()
		e.Asomar = func() { p.lados.mostrar(k, x, trozos[0].Ancho) }
	}
	return e
}

// cajaDeTrozo es la de su letra, y no la de su línea, como el anillo de un `<a>`; la de una
// imagen, la suya. En un bloque que se desplaza de lado, lo que se ve de ella.
func (m *Maquetado) cajaDeTrozo(l LineaProsa, t Trozo) ui.Franja {
	base := l.Base + t.estilo.bajar
	y, alto := base-ascensoLetra*t.estilo.escalon.Tam, altoFuenteDe(t.estilo.escalon.Tam)
	if t.img != nil && t.img.texto == "" {
		y, alto = base-t.img.al, t.img.al
	}
	x0, x1 := m.xEnLinea(l, t.X), m.xEnLinea(l, t.X+t.Ancho)
	return ui.Franja{Pos: fyne.NewPos(x0, y), Tam: fyne.NewSize(x1-x0, alto)}
}

// zonaDe es la caja de un correo más grande que lleva a ese destino y contiene esa franja, o -1:
// un botón se rodea entero, no por sus letras.
func (m *Maquetado) zonaDe(href string, f ui.Franja) int {
	mejor := -1
	if href == "" {
		return mejor
	}
	x, y := f.Pos.X+f.Tam.Width/2, f.Pos.Y+f.Tam.Height/2
	for i, z := range m.zonas {
		if z.href == href && x >= z.x && x <= z.x+z.an && y >= z.y && y <= z.y+z.al &&
			(mejor < 0 || z.an*z.al > m.zonas[mejor].an*m.zonas[mejor].al) {
			mejor = i
		}
	}
	return mejor
}
