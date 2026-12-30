// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La ventana de inspección
//
// Las celdas que se vigilan (`watches` de cada hoja) viajan con el libro; que la ventana esté
// abierta es de cada persona. Es `inspeccion.ts` e `InspeccionHoja.tsx`.

// CmdInspeccion abre y cierra la ventana.
const CmdInspeccion editor.Comando = "watch"

// maxVigiladas son las que caben en un libro.
const maxVigiladas = 200

// sanearVigiladas son las celdas sueltas de una lista de fuera, sin repetir.
func sanearVigiladas(crudo any) []string {
	lista, _ := crudo.([]any)
	var out []string
	for _, x := range lista {
		s, _ := x.(string)
		p, ok := formula.ParseRangeRef(s)
		if !ok || p.C1 != p.C2 || p.R1 != p.R2 || len(out) >= maxVigiladas {
			continue
		}
		if ref := Ref(p.C1, p.R1); !slices.Contains(out, ref) {
			out = append(out, ref)
		}
	}
	return out
}

// Vigilar añade las celdas del rango; false si no caben.
func (l *Libro) Vigilar(rc formula.Rect) bool {
	n := 0
	for _, h := range l.f.hojas {
		n += len(h.vigiladas)
	}
	if (rc.C2-rc.C1+1)*(rc.R2-rc.R1+1) > maxVigiladas {
		return false
	}
	antes := l.h().vigiladas
	nuevas := slices.Clone(antes)
	for f := rc.R1; f <= rc.R2; f++ {
		for c := rc.C1; c <= rc.C2; c++ {
			if ref := Ref(c, f); !slices.Contains(nuevas, ref) {
				nuevas = append(nuevas, ref)
			}
		}
	}
	if n+len(nuevas)-len(antes) > maxVigiladas {
		return false
	}
	if len(nuevas) > len(antes) {
		l.anotar()
		l.version++
		l.h().vigiladas = nuevas
	}
	return true
}

// DejarDeVigilar la quita.
func (l *Libro) DejarDeVigilar(hoja int, ref string) {
	l.anotar()
	l.version++
	quedan := slices.DeleteFunc(slices.Clone(l.f.hojas[hoja].vigiladas), func(x string) bool { return x == ref })
	if len(quedan) == 0 {
		quedan = nil // vacío es «ninguna»: no se guarda
	}
	l.f.hojas[hoja].vigiladas = quedan
}

// celdaVigilada es una fila de la ventana. Formula va vacía si no tiene o si la protección la
// oculta; en una hoja oculta se ve lo que vale, pero no se puede ir.
type celdaVigilada struct {
	hoja                                    int
	nombreHoja, ref, nombre, valor, formula string
	oculta                                  bool
}

// Vigiladas es lo que enseña la ventana, de todas las hojas.
func (l *Libro) Vigiladas() []celdaVigilada {
	var out []celdaVigilada
	for i := range l.f.hojas {
		l.enHoja(i, func() {
			h := l.h()
			for _, ref := range h.vigiladas {
				p, ok := formula.ParseRangeRef(ref)
				if !ok {
					continue
				}
				x := celdaVigilada{hoja: i, nombreHoja: h.nombre, ref: ref, valor: l.Texto(p.C1, p.R1), oculta: h.oculta}
				suya := NormalizarRefNombre(ref, h.nombre)
				if n := slices.IndexFunc(l.f.nombres, func(n Nombre) bool { return n.Ref == suya }); n >= 0 {
					x.nombre = l.f.nombres[n].Name
				}
				if raw := l.Crudo(p.C1, p.R1); strings.HasPrefix(raw, "=") && !l.FormulaOculta(p.C1, p.R1) {
					x.formula = raw
				}
				out = append(out, x)
			}
		})
	}
	return out
}

// ---- la ventana ----

// panelInspeccion es la ventana abierta y las filas que enseña.
type panelInspeccion struct {
	celdas []celdaVigilada
	// soloLectura es cuando no se puede añadir ni quitar.
	soloLectura bool
	objeto      fyne.CanvasObject
}

// alternarInspeccion abre o cierra la ventana.
func (c *Lienzo) alternarInspeccion() {
	if c.inspeccion != nil {
		c.inspeccion = nil
	} else {
		c.inspeccion = &panelInspeccion{}
		c.rehacerInspeccion()
	}
	c.montarPie()
}

// inspeccionAlDia rehace la ventana si ha cambiado lo que enseña. Devuelve si la ha rehecho.
func (c *Lienzo) inspeccionAlDia() bool {
	p := c.inspeccion
	if p == nil || p.soloLectura == c.Rejilla.SoloLectura && slices.Equal(p.celdas, c.Libro.Vigiladas()) {
		return false
	}
	c.rehacerInspeccion()
	return true
}

func (c *Lienzo) vigilarSeleccion() {
	if !c.Libro.Vigilar(c.Rejilla.rect()) {
		if c.AlAviso != nil {
			c.AlAviso(ui.AvisoAdvertencia, c.t("sheet.watch", nil), c.t("sheet.watch.max", i18n.Vars{"n": maxVigiladas}))
		}
		return
	}
	c.trasCambio()
}

// altoFilaInspeccion y maxFilasInspeccion acotan la ventana: con más celdas, se desplaza.
var altoFilaInspeccion = tema.Espacio(7)

const maxFilasInspeccion = 5

func (c *Lienzo) rehacerInspeccion() {
	p := c.inspeccion
	p.celdas, p.soloLectura = c.Libro.Vigiladas(), c.Rejilla.SoloLectura
	quitar := !p.soloLectura
	cerrar := ui.NuevoBotonIcono(iconos.Cerrar, c.t("action.close", nil), func() {
		c.alternarInspeccion()
		c.Rejilla.recuperarFoco()
	})
	cerrar.Lado = ui.SueloTactil(cerrar.Lado)
	titulo := ui.NuevoRotulo(c.t("sheet.watch", nil), tema.TextoSM, ui.SemiNegrita, "text")
	titulo.Truncar = true
	cabecera := []fyne.CanvasObject{titulo}
	if quitar {
		cabecera = append(cabecera, ui.NuevoBoton(c.t("sheet.watch.add", nil), c.vigilarSeleccion).Con(ui.Fantasma, ui.TallaSM))
	}
	filas := []fyne.CanvasObject{container.New(filaElastica{hueco: tema.Espacio(2)}, append(cabecera, cerrar)...)}
	rotulo := func(texto, token string, e tema.Escalon, peso ui.Peso) fyne.CanvasObject {
		r := ui.NuevoRotulo(texto, e, peso, token)
		r.Truncar = true
		return r
	}
	if len(p.celdas) == 0 {
		filas = append(filas, rotulo(c.t("sheet.watch.empty", nil), "text-muted", tema.TextoSM, ui.Normal))
	} else {
		titulos := mapear([]string{"sheet.hf.sheet", "mobile.cell", "common.name", "common.value", "cf.formula"}, func(k string) fyne.CanvasObject {
			return rotulo(c.t(k, nil), "text-muted", tema.TextoXS, ui.Medio)
		})
		filas = append(filas, container.New(columnasInspeccion{}, titulos...))
		lista := make([]fyne.CanvasObject, 0, len(p.celdas))
		for _, x := range p.celdas {
			lista = append(lista, container.New(columnasInspeccion{}, c.filaInspeccion(x, quitar, rotulo)...))
		}
		cuerpo := fyne.CanvasObject(container.New(ui.Columna{}, lista...))
		if len(lista) > maxFilasInspeccion {
			cuerpo = container.New(ui.AltoFijo(altoFilaInspeccion*maxFilasInspeccion), container.NewVScroll(cuerpo))
		}
		filas = append(filas, cuerpo)
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p.objeto = container.New(pieInspeccion{},
		canvas.NewRectangle(tema.Color("surface", v)), canvas.NewRectangle(tema.Color("border", v)),
		container.New(ui.Columna{}, filas...))
}

// filaInspeccion son las piezas de una celda: la hoja, la celda, su nombre, lo que vale, su
// fórmula y quitarla.
func (c *Lienzo) filaInspeccion(x celdaVigilada, quitar bool, rotulo func(string, string, tema.Escalon, ui.Peso) fyne.CanvasObject) []fyne.CanvasObject {
	texto := func(s, token string, peso ui.Peso) fyne.CanvasObject { return rotulo(s, token, tema.TextoSM, peso) }
	ir := ui.NuevoEnlace(x.ref, tema.TextoSM, ui.Normal, "primary-text", func() {
		p, ok := formula.ParseRangeRef(x.ref)
		if !ok {
			return
		}
		c.CambiarHoja(x.hoja)
		c.Rejilla.Seleccionar(p.C1, p.R1, false)
		c.Rejilla.recuperarFoco()
	})
	ir.Boton, ir.Subrayado, ir.Inerte = true, !x.oculta, x.oculta
	out := []fyne.CanvasObject{
		texto(x.nombreHoja, "text", ui.Normal), ir, texto(x.nombre, "text", ui.Normal),
		texto(x.valor, "text", ui.Medio), texto(x.formula, "text-muted", ui.Normal),
	}
	if quitar {
		b := ui.NuevoBotonIcono(iconos.Cerrar, c.t("sheet.watch.remove", i18n.Vars{"ref": x.ref}), func() {
			c.Libro.DejarDeVigilar(x.hoja, x.ref)
			c.trasCambio()
		})
		b.Lado = altoFilaInspeccion
		out = append(out, b)
	}
	return out
}

// columnasInspeccion reparte el ancho: la celda y el botón de quitar tienen el suyo, y lo demás
// va a partes iguales. Con poco ancho no se ven el nombre ni la fórmula (`max-sm:hidden`).
type columnasInspeccion struct{}

func (columnasInspeccion) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, altoFilaInspeccion)
}

func (columnasInspeccion) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	celda, hueco := tema.Espacio(16), tema.Espacio(2)
	anchas := []int{0, 2, 3, 4}
	if t.Width < ui.CorteSM {
		anchas = []int{0, 3}
	}
	resto := (t.Width - celda - altoFilaInspeccion - hueco*float32(len(anchas)+1)) / float32(len(anchas))
	x := float32(0)
	for i, o := range objs {
		m := o.MinSize()
		ancho := max(resto, 0)
		switch {
		case i == 1:
			ancho = celda
		case i == 5:
			ancho = altoFilaInspeccion
			x = t.Width - ancho
		case !slices.Contains(anchas, i):
			o.Hide()
			continue
		}
		o.Show()
		o.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		o.Resize(fyne.NewSize(ancho, m.Height))
		x += ancho + hueco
	}
}

// pieInspeccion es la ventana: el fondo, su `border-t` y las filas con `px-2 pb-1`.
type pieInspeccion struct{}

func (pieInspeccion) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[2].MinSize()
	return fyne.NewSize(m.Width+2*tema.Espacio(2), m.Height+tema.Borde+tema.Espacio(1))
}

func (pieInspeccion) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	objs[2].Move(fyne.NewPos(tema.Espacio(2), tema.Borde))
	objs[2].Resize(fyne.NewSize(t.Width-2*tema.Espacio(2), t.Height-tema.Borde-tema.Espacio(1)))
}
