// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El panel «Esquema» (`OutlinePanel.tsx`): los títulos del documento, sangrados por nivel.
// Pulsar uno lo lleva arriba de la vista; una sección se pliega —solo aquí, el folio no
// cambia— y se sube o se baja entera, con el comando `moveSection`.

// esquema es lo que el panel recuerda entre recomposiciones.
type esquema struct {
	plegados map[any]bool
	filas    []filaSeccion
	visible  int // la fila cuyos mandos se ven con el ratón; -1, ninguna
}

type filaSeccion struct {
	clave      any
	texto      *filaEsquema
	sube, baja *ui.BotonIcono
}

// enseñar pone a la vista los mandos de la fila i y quita los de la que los tenía. Con el
// dedo no hay por dónde pasar: están siempre.
func (e *esquema) enseñar(i int) {
	if ui.EsTactil() {
		return
	}
	for k, x := range e.filas {
		if x.sube == nil {
			continue
		}
		switch k {
		case i:
			x.sube.Show()
			x.baja.Show()
		case e.visible:
			x.sube.Hide()
			x.baja.Hide()
		}
	}
	e.visible = i
}

// PanelEsquema es el cuerpo de «Esquema».
func (f *Folio) PanelEsquema(t func(string, i18n.Vars) string) fyne.CanvasObject {
	tr := func(k string, v i18n.Vars) string {
		if t == nil {
			return k
		}
		return t(k, v)
	}
	margen := func(x float32) fyne.Layout {
		return layout.NewCustomPaddedLayout(MargenCuerpo, MargenCuerpo, x, x)
	}
	secciones := f.doc.Secciones()
	f.esquema.filas, f.esquema.visible = nil, -1
	if len(secciones) == 0 {
		// `<p class="text-text-muted p-3 text-sm">`.
		return container.New(margen(MargenCuerpo), ui.NuevoParrafo(tr("outline.empty", nil), tema.TextoSM, ui.Normal, "text-muted",
			tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	}
	var filas []fyne.CanvasObject
	tapa := 7 // nada por debajo de un título plegado, hasta el siguiente de su nivel
	for n, s := range secciones {
		if s.Nivel > tapa {
			continue
		}
		hijos := n+1 < len(secciones) && secciones[n+1].Nivel > s.Nivel
		plegada := hijos && f.esquema.plegados[s.Clave()]
		tapa = 7
		if plegada {
			tapa = s.Nivel
		}
		filas = append(filas, f.filaDeSeccion(tr, n, s, hijos, plegada))
	}
	// `px-1 py-3` y `gap-px` entre filas.
	return container.NewVScroll(container.New(margen(tema.Espacio(1)), container.New(ui.Columna{Hueco: 1}, filas...)))
}

func (f *Folio) filaDeSeccion(tr func(string, i18n.Vars) string, n int, s rico.Seccion, hijos, plegada bool) fyne.CanvasObject {
	nombre := trim(s.Texto)
	if nombre == "" {
		nombre = tr("outline.untitled", nil)
	}
	chevron := func(i iconos.Icono, rotulo string, fn func()) *ui.BotonIcono {
		b := ui.NuevoBotonIcono(i, rotulo, fn)
		b.Lado, b.TamIcono, b.Trazo = ui.SueloTactil(ui.LadoIconoSM), 14, "text-muted"
		return b
	}
	fila := filaSeccion{clave: s.Clave(), texto: nuevaFilaEsquema(nombre, s.Nivel, func() {
		f.llevarArriba(rico.Indice(f.bloques, s.Lugar))
	})}
	puesto := len(f.esquema.filas)
	fila.texto.alLlegar = func() { f.esquema.enseñar(puesto) }

	var plegar fyne.CanvasObject = container.NewWithoutLayout()
	if hijos {
		i := iconos.ChevronAbajo
		if plegada {
			i = iconos.ChevronDerecha
		}
		plegar = chevron(i, tr("outline.fold", i18n.Vars{"name": nombre}), func() {
			if f.esquema.plegados == nil {
				f.esquema.plegados = map[any]bool{}
			}
			f.esquema.plegados[s.Clave()] = !plegada
			if f.ctx != nil && f.ctx.Refrescar != nil {
				f.ctx.Refrescar()
			}
		})
	}
	objs := []fyne.CanvasObject{plegar, fila.texto}
	if f.editable() && (s.Sube || s.Baja) {
		fila.sube = chevron(iconos.ChevronArriba, tr("common.moveUp", nil)+": "+nombre, func() { f.moverSeccion(n, true, s.Clave()) })
		fila.baja = chevron(iconos.ChevronAbajo, tr("common.moveDown", nil)+": "+nombre, func() { f.moverSeccion(n, false, s.Clave()) })
		fila.sube.Inerte, fila.baja.Inerte = !s.Sube, !s.Baja
		if !ui.EsTactil() {
			fila.sube.Hide()
			fila.baja.Hide()
		}
		objs = append(objs, fila.sube, fila.baja)
	}
	f.esquema.filas = append(f.esquema.filas, fila)
	return container.New(repartoSeccion{sangriaEsquema(s.Nivel)}, objs...)
}

// moverSeccion la manda y deja el foco en el mismo mando de la sección movida: subirla tres
// puestos son tres pulsaciones, no tres búsquedas.
func (f *Folio) moverSeccion(n int, arriba bool, clave any) {
	sentido := "down"
	if arriba {
		sentido = "up"
	}
	f.ctx.Mandar(editor.MoverSeccion, strconv.Itoa(n)+":"+sentido)
	for i, x := range f.esquema.filas {
		if x.clave != clave || x.sube == nil {
			continue
		}
		f.esquema.enseñar(i)
		b := x.baja
		if (arriba && !x.sube.Inerte) || x.baja.Inerte {
			b = x.sube
		}
		if c := fyne.CurrentApp().Driver().CanvasForObject(b); c != nil {
			c.Focus(b)
		}
	}
}

// repartoSeccion es la fila: la sangría, el botón de plegar (o su hueco), el título, que se
// lleva lo que sobre, y los dos de mover, que guardan su sitio aunque no se vean.
type repartoSeccion struct{ sangria float32 }

func (repartoSeccion) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objs[1].MinSize().Height)
}

func (r repartoSeccion) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	lado := ui.SueloTactil(ui.LadoIconoSM)
	poner := func(o fyne.CanvasObject, x float32) {
		o.Move(fyne.NewPos(x, (t.Height-lado)/2))
		o.Resize(fyne.NewSize(lado, lado))
	}
	poner(objs[0], r.sangria)
	der := t.Width
	for i := len(objs) - 1; i > 1; i-- {
		der -= lado
		poner(objs[i], der)
	}
	x := r.sangria + lado
	objs[1].Move(fyne.NewPos(x, 0))
	objs[1].Resize(fyne.NewSize(max(der-x, 0), t.Height))
}
