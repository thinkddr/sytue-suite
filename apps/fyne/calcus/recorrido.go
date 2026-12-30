// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// recorridoEspecial es «Ir a especial» en marcha: qué se busca y dónde. Las celdas se vuelven a
// buscar a cada paso, que entre uno y otro se ha podido escribir en ellas.
type recorridoEspecial struct {
	clase string
	hoja  int
	rect  formula.Rect
	i, n  int
}

// especiales son las celdas de esa clase que se ven y se pueden elegir. De las fórmulas que
// oculta la protección no se dice nada, y de lo que tapa una combinada solo cuenta su ancla.
func (c *Lienzo) especiales(clase string, rc formula.Rect) []Celda {
	l := c.Libro
	fila, col := c.filasQueNoSeVen(), c.colsQueNoSeVen()
	fus := l.Fusiones()
	return celdasEspeciales(l.h().celdas, rc, clase, miradaEspecial{
		zonas: c.zonasEspeciales(clase), noValida: l.noCumple, activa: c.Rejilla.sel,
		esError: func(c, f int) bool { _, mal := l.Valor(c, f).(formula.Error); return mal },
		saltar: func(c, f int) bool {
			if fila(f) || col(c) || !l.Seleccionable(c, f) || l.FormulaOculta(c, f) {
				return true
			}
			u, ok := fusionEn(fus, c, f)
			return ok && u.ancla() != (Celda{C: c, F: f})
		},
	})
}

// zonasEspeciales son las celdas con comentario, o los rangos con formato condicional o con
// validación.
func (c *Lienzo) zonasEspeciales(clase string) (out []formula.Rect) {
	h := c.Libro.h()
	var rangos []string
	switch clase {
	case "note":
		for k := range c.Libro.marcasDeComentarios(c.Rejilla.comentarios) {
			out = append(out, formula.Rect{C1: k.C, R1: k.F, C2: k.C, R2: k.F})
		}
	case "cond":
		rangos = mapear(h.condiciones, func(x ReglaCond) string { return x.Rango })
	case "validation":
		rangos = mapear(h.validaciones, func(x Validacion) string { return x.Rango })
	}
	for _, x := range rangos {
		if r, ok := formula.ParseRangeRef(x); ok {
			out = append(out, r)
		}
	}
	return out
}

// irAEspecial busca dentro de lo elegido o, con una celda suelta, en todo lo usado, y va a la
// primera; «Última celda» no mira lo elegido. Sin clase abre su cuadro.
func (c *Lienzo) irAEspecial(clase string) {
	if !slices.Contains(ClasesEspecial, clase) {
		if clase == "" {
			c.cuadroEspecial()
		}
		return
	}
	r, l := c.Rejilla, c.Libro
	if clase == especialUltima {
		c.recorrer(nil)
		if u := l.h().ultimaCelda(c.colsQueNoSeVen(), c.filasQueNoSeVen()); l.Seleccionable(u.C, u.F) {
			r.Seleccionar(u.C, u.F, false)
			r.recuperarFoco()
		} else {
			c.advertir("sheet.goToSpecial", "sheet.special.none")
		}
		return
	}
	c1, f1, c2, f2, hay := l.usado()
	rc := formula.Rect{C1: c1, R1: f1, C2: c2, R2: f2}
	if r.ext != nil {
		rc, hay = r.rect(), true
	}
	var celdas []Celda
	if hay {
		celdas = c.especiales(clase, rc)
	}
	if len(celdas) == 0 {
		c.recorrer(nil)
		c.advertir("sheet.goToSpecial", "sheet.special.none")
		return
	}
	r.Seleccionar(celdas[0].C, celdas[0].F, false)
	r.recuperarFoco()
	c.recorrer(&recorridoEspecial{clase: clase, hoja: l.Activa(), rect: rc, n: len(celdas)})
}

// pasoEspecial va a la siguiente (1) o a la anterior (-1), contando desde donde se está ahora.
func (c *Lienzo) pasoEspecial(dir int) {
	x := c.especial
	if x == nil || x.hoja != c.Libro.Activa() {
		c.recorrer(nil)
		return
	}
	celdas := c.especiales(x.clase, x.rect)
	i := vecinaEspecial(celdas, c.Rejilla.sel, dir)
	if i < 0 {
		c.recorrer(nil)
		return
	}
	x.i, x.n = i, len(celdas)
	c.Rejilla.Seleccionar(celdas[i].C, celdas[i].F, false)
	c.recorrer(x)
}

// recorrer pone (o quita, con nil) la barra del pie.
func (c *Lienzo) recorrer(x *recorridoEspecial) {
	c.especial = x
	c.montarPie()
}

// AltoRecorrido es el `h-9` de su barra; con el dedo, los 44 px de los botones.
var AltoRecorrido = tema.Espacio(9)

// barraEspecial es `BarraEspecial`: por cuál se va, y pasar a la siguiente o a la anterior.
func (c *Lienzo) barraEspecial(x *recorridoEspecial) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	boton := func(i iconos.Icono, clave string, fn func()) fyne.CanvasObject {
		b := ui.NuevoBotonIcono(i, c.t(clave, nil), fn)
		b.Lado = ui.SueloTactil(b.Lado)
		return b
	}
	texto := c.t("sheet.special."+x.clase, nil) + ": " + c.t("find.position", i18n.Vars{"index": x.i + 1, "total": x.n})
	return container.New(pieRecorrido{},
		canvas.NewRectangle(tema.Color("surface", v)), canvas.NewRectangle(tema.Color("border", v)),
		container.New(filaElastica{hueco: tema.Espacio(1)},
			ui.NuevoRotulo(texto, tema.TextoSM, ui.Normal, "text"),
			boton(iconos.ChevronArriba, "find.previous", func() { c.pasoEspecial(-1) }),
			boton(iconos.ChevronAbajo, "find.next", func() { c.pasoEspecial(1) }),
			boton(iconos.Cerrar, "action.close", func() { c.recorrer(nil); c.Rejilla.recuperarFoco() })))
}

// pieRecorrido es la barra: el fondo, su `border-t` y la fila con `px-2`.
type pieRecorrido struct{}

func (pieRecorrido) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[2].MinSize()
	return fyne.NewSize(m.Width+2*tema.Espacio(2), max(AltoRecorrido, m.Height+tema.Borde))
}

func (pieRecorrido) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	objs[2].Move(fyne.NewPos(tema.Espacio(2), tema.Borde))
	objs[2].Resize(fyne.NewSize(t.Width-2*tema.Espacio(2), t.Height-tema.Borde))
}
