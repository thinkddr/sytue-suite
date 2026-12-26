// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Alinear, igualar y repartir lo que se ha elegido en una página (`acomodar.ts` de la web).

// acomodo es lo que se puede hacer si hay al menos esas cajas.
type acomodo struct {
	minimo int
	ops    []claveDe
}

var acomodos = []acomodo{
	{2, []claveDe{
		{"alinear-left", "align.left"},
		{"alinear-hcenter", "align.hcenter"},
		{"alinear-right", "align.right"},
		{"alinear-top", "align.top"},
		{"alinear-vmiddle", "align.vmiddle"},
		{"alinear-bottom", "align.bottom"},
	}},
	{2, []claveDe{
		{"igualar-ancho", "slides.same.width"},
		{"igualar-alto", "slides.same.height"},
		{"igualar-todo", "slides.same.size"},
	}},
	{3, []claveDe{
		{"repartir-h", "slides.distribute.h"},
		{"repartir-v", "slides.distribute.v"},
	}},
	{1, []claveDe{
		{"centrar-h", "pdf.align.pageH"},
		{"centrar-v", "pdf.align.pageV"},
	}},
}

// acomodosSinIgualar: a una imagen o a un sello, el tamaño de otro lo deforma.
var acomodosSinIgualar = slices.DeleteFunc(slices.Clone(acomodos), func(g acomodo) bool {
	return g.ops[0].valor == "igualar-ancho"
})

// menuDeAcomodo es el botón que los ofrece con tantas cajas elegidas.
func (p *Pantalla) menuDeAcomodo(grupos []acomodo, cuantas int, acomodar func(como string)) *Accion {
	var boton *Accion
	boton = enlaceBoton(p.t("slides.arrange.align"), "primary-text", func() {
		if p.Trabajando {
			return
		}
		var filas []fyne.CanvasObject
		for i, g := range grupos {
			if i > 0 {
				filas = append(filas, ui.NuevoSeparadorMenu())
			}
			for _, o := range g.ops {
				e := ui.NuevoElementoMenu(p.t(o.clave), iconos.Ninguno, func() { acomodar(o.valor) })
				e.Denso, e.Inerte = true, cuantas < g.minimo
				filas = append(filas, e)
			}
		}
		m := ui.NuevoMenu(filas...)
		m.Rotulo = p.t("slides.arrange.align")
		m.Mostrar(boton)
	})
	return boton
}

// envolvente es la caja que las abarca a todas.
func envolvente(cajas []CajaSVG) CajaSVG {
	out := cajas[0]
	for _, c := range cajas[1:] {
		x, y := max(out.X+out.Ancho, c.X+c.Ancho), max(out.Y+out.Alto, c.Y+c.Alto)
		out.X, out.Y = min(out.X, c.X), min(out.Y, c.Y)
		out.Ancho, out.Alto = x-out.X, y-out.Y
	}
	return out
}

// acomodar dice cómo quedan. Se iguala a la primera, y ninguna se sale de la página por ello; en
// la página se centran todas juntas, sin moverse unas respecto de otras.
func acomodar(pag Pagina, cajas []CajaSVG, como string) []CajaSVG {
	todas, out := envolvente(cajas), slices.Clone(cajas)
	for i := range out {
		c := &out[i]
		x := func(v float64) { c.X = max(0, min(v, pag.Ancho-c.Ancho)) }
		y := func(v float64) { c.Y = max(0, min(v, pag.Alto-c.Alto)) }
		switch como {
		case "alinear-left":
			x(todas.X)
		case "alinear-hcenter":
			x(todas.X + (todas.Ancho-c.Ancho)/2)
		case "alinear-right":
			x(todas.X + todas.Ancho - c.Ancho)
		case "alinear-top":
			y(todas.Y)
		case "alinear-vmiddle":
			y(todas.Y + (todas.Alto-c.Alto)/2)
		case "alinear-bottom":
			y(todas.Y + todas.Alto - c.Alto)
		case "igualar-ancho", "igualar-alto", "igualar-todo":
			if como != "igualar-alto" {
				c.Ancho = cajas[0].Ancho
			}
			if como != "igualar-ancho" {
				c.Alto = cajas[0].Alto
			}
			x(c.X)
			y(c.Y)
		case "centrar-h":
			c.X += (pag.Ancho-todas.Ancho)/2 - todas.X
		case "centrar-v":
			c.Y += (pag.Alto-todas.Alto)/2 - todas.Y
		}
	}
	switch como {
	case "repartir-h":
		repartir(out, func(c *CajaSVG) (*float64, float64) { return &c.X, c.Ancho })
	case "repartir-v":
		repartir(out, func(c *CajaSVG) (*float64, float64) { return &c.Y, c.Alto })
	}
	return out
}

// acomodarRects es [acomodar] con las del PDF.
func acomodarRects(pag Pagina, rects []Rect, como string) []Rect {
	cajas, out := make([]CajaSVG, len(rects)), make([]Rect, len(rects))
	for i, r := range rects {
		cajas[i] = RectEnSVG(pag, r)
	}
	for i, c := range acomodar(pag, cajas, como) {
		out[i] = cajaEnPDF(pag, c)
	}
	return out
}

// repartir deja el mismo hueco entre ellas: las de los extremos no se mueven. `en` da dónde
// empieza cada una y cuánto mide.
func repartir(cajas []CajaSVG, en func(*CajaSVG) (*float64, float64)) {
	orden, suma := make([]*CajaSVG, len(cajas)), 0.0
	for i := range cajas {
		_, lado := en(&cajas[i])
		orden[i], suma = &cajas[i], suma+lado
	}
	slices.SortStableFunc(orden, func(a, b *CajaSVG) int {
		x, lx := en(a)
		y, ly := en(b)
		return cmp.Or(cmp.Compare(*x, *y), cmp.Compare(lx, ly))
	})
	primera, _ := en(orden[0])
	ultima, lado := en(orden[len(orden)-1])
	hueco := (*ultima + lado - *primera - suma) / float64(len(orden)-1)
	va := *primera
	for _, c := range orden {
		donde, lado := en(c)
		*donde = va
		va += lado + hueco
	}
}
