// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// cortina es una transición en la que se ven a la vez la diapositiva que sale y la que entra
// (barrer, cubrir, descubrir, dividir y caja): lo que en la web hacen un `clip-path` o un
// `translateX` sobre la que sale. Al retroceder van al revés.
type cortina struct {
	efecto string
	dir    float32
	va     float32 // cuánto lleva, de 0 a 1, ya con su curva
	// sale es la diapositiva que se va, quieta en el paso en el que estaba; nil al abrir el
	// visor, que entra sobre la tinta. recorte es por donde se ve: el escenario.
	sale    *Lienzo
	recorte *container.Clip
}

func (p *Presentacion) nuevaCortina(efecto string, dir, desde, paso int) *cortina {
	c := &cortina{efecto: efecto, dir: float32(dir)}
	if desde == p.Diapo || desde < 0 || desde >= len(p.M.Diapos) {
		return c
	}
	c.sale = NuevoLienzo(p.M, desde)
	c.sale.Variante, c.sale.ConPasos, c.sale.Paso, c.sale.Rotulo = p.lienzo.Variante, true, paso, p.lienzo.Rotulo
	c.recorte = container.NewClip(container.NewWithoutLayout(c.sale))
	return c
}

// fotogramaDe pinta el instante a de una cortina; en el último, la que sale se suelta.
func (p *Presentacion) fotogramaDe(c *cortina, a float32) {
	p.velo, p.corre, c.va, p.cortina = 0, 0, a, c
	if a >= 1 {
		p.cortina = nil
	}
	if p.r == nil {
		return
	}
	p.r.velo.FillColor = conAlfa(tinta, 0)
	p.r.Layout(p.Size())
	canvas.Refresh(p) // cambia lo que se pinta, no solo dónde
}

// colocar pone la que sale y dice por qué hueco del visor se ve la que entra y cuánto va
// corrida. t es el visor y esc el escenario, que va centrado en él.
func (c *cortina) colocar(t, esc fyne.Size) (sitio fyne.Position, hueco fyne.Size, dx float32) {
	origen := fyne.NewPos((t.Width-esc.Width)/2, (t.Height-esc.Height)/2)
	sitio, hueco = origen, esc
	falta := 1 - c.va
	var corre float32 // lo corrido de la que sale
	switch c.efecto {
	case "wipe", "cover":
		hueco.Width = esc.Width * c.va
		if c.dir > 0 {
			sitio.X += esc.Width * falta
		}
		if c.efecto == "cover" {
			dx = c.dir * esc.Width * falta
		}
	case "uncover":
		corre = -c.dir * esc.Width * c.va
	case "split", "box":
		hueco.Width = esc.Width * c.va
		sitio.X += esc.Width * falta / 2
		if c.efecto == "box" {
			hueco.Height = esc.Height * c.va
			sitio.Y += esc.Height * falta / 2
		}
	}
	if c.sale != nil {
		c.recorte.Move(origen)
		c.recorte.Resize(esc)
		c.sale.Resize(t)
		c.sale.Move(fyne.NewPos(corre, 0).Subtract(origen))
	}
	return sitio, hueco, dx
}
