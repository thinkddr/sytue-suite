// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Las marcas de lo que no se ve: el fin de cada párrafo (¶) y de cada celda (¤), los espacios (·; ° si no
// dejan partir), los tabuladores (→), los saltos de renglón (↵) y los guiones opcionales (¬). Son de la
// vista. Es `canvas/signosOcultos.ts`, y apps/frontend/packages/office/test/vectores/docus-marcas.json
// fija las dos.

var signosOcultos = map[rune]string{' ': "·", '\u00a0': "°", '\t': "→", '\u00ad': "¬"}

// marcaOculta es una, en px desde la esquina de las líneas del bloque: su hueco y la línea base.
type marcaOculta struct {
	signo          string
	x, ancho, base float32
	est            rico.Estilo
}

// marcasDe son las de un bloque, en su orden. `ultimo`: lo es de su celda.
func marcasDe(c caja, ultimo bool) []marcaOculta {
	switch c.b.Tipo {
	case rico.Regla, rico.SaltoPagina, rico.Figura:
		return nil
	case rico.Parrafo, rico.Titulo, rico.Cita:
	}
	if c.b.Oculta || len(c.lineas) == 0 {
		return nil
	}
	runas := []rune(c.b.Texto())
	var out []marcaOculta
	alFinal := func(l linea, signo string) {
		e := c.b.Base
		if n := len(l.piezas); n > 0 {
			e = l.piezas[n-1].est
		}
		out = append(out, marcaOculta{signo, l.x0 + xEnLinea(l, l.hasta), 0, l.y + l.base, e})
	}
	for _, l := range c.lineas {
		for _, p := range l.piezas {
			for i := p.desde; i < min(p.hasta, len(runas)); i++ {
				signo := signosOcultos[runas[i]]
				if signo == "" {
					continue
				}
				ancho := p.ancho // el de un tabulador, que va solo
				if runas[i] != '\t' {
					ancho = medidor.ancho(string(runas[i]), p.est)
				}
				if runas[i] == ' ' && i+1 < l.hasta { // en un renglón justificado, el hueco estirado
					ancho += l.extra
				}
				out = append(out, marcaOculta{signo, l.x0 + xEnLinea(l, i), ancho, l.y + l.base, p.est})
			}
		}
		if l.hasta < len(runas) && runas[l.hasta] == '\n' {
			alFinal(l, "↵")
		}
	}
	fin := "¶"
	if ultimo {
		fin = "¤"
	}
	alFinal(c.lineas[len(c.lineas)-1], fin)
	return out
}

// finDeCelda dice si es el último bloque de su celda.
func finDeCelda(cajas []caja, i int) bool {
	suya := cajas[i].b.Celda
	return suya != nil && (i+1 == len(cajas) || cajas[i+1].b.Celda != suya)
}

func pintarMarcas(objs []fyne.CanvasObject, c caja, ultimo bool, ox, oy, z, yMin, yMax float32) []fyne.CanvasObject {
	tinta := tema.Color("primary-500", tema.Claro) // `--editor-select`: el papel es claro en los dos temas
	for _, m := range marcasDe(c, ultimo) {
		base := c.y + c.arribaTexto + m.base
		if base < yMin || base-m.est.Tamano > yMax {
			continue
		}
		x := c.izq + m.x
		if m.signo == "·" {
			r := max(m.est.Tamano*0.05, 0.8)
			punto := canvas.NewCircle(tinta)
			punto.Move(fyne.NewPos(ox+(x+m.ancho/2-r)*z, oy+(base-m.est.Tamano*0.28-r)*z))
			punto.Resize(fyne.NewSize(2*r*z, 2*r*z))
			objs = append(objs, punto)
			continue
		}
		t := textoContenido(m.signo, rico.Estilo{Tamano: m.est.Tamano, Color: tinta}, z)
		if m.ancho > 0 {
			x += (m.ancho - t.MinSize().Width/z) / 2
		}
		t.Move(fyne.NewPos(ox+x*z, oy+(base-ascFuente*m.est.Tamano)*z))
		objs = append(objs, t)
	}
	return objs
}
