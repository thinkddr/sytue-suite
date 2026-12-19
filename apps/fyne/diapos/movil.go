// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

var _ editor.ProveedorMovil = (*Editor)(nil)

// BotonesDockMovil aporta Presentar, Nueva diapositiva, Caja de texto, formato rápido y
// notas para el dock móvil de Diapos.
func (e *Editor) BotonesDockMovil(c *editor.Contexto) []fyne.CanvasObject {
	f := e.Formato()
	ro := c.SoloLectura
	presentar := editor.NuevoBotonCinta(iconos.EdPresentar, c.Traducir("slides.present"), func() {
		e.Presentar(false)
	})
	nueva := editor.NuevoBotonCinta(iconos.EdDiapoNueva, c.Traducir("slides.new"), e.NuevaDiapositiva)
	nueva.Inerte = ro
	caja := editor.NuevoBotonCinta(iconos.EdCajaTexto, c.Traducir("slides.textBox"), e.NuevaCajaTexto)
	caja.Inerte = ro
	notas := editor.NuevoBotonCinta(iconos.EdComentario, c.Traducir("slides.notes"), e.AlternarNotas)
	notas.Activo = e.abajo == abajoNotas
	return []fyne.CanvasObject{
		presentar,
		nueva,
		caja,
		c.Boton(iconos.EdNegrita, "format.bold", f.Negrita, editor.Negrita),
		c.Boton(iconos.EdCursiva, "format.italic", f.Cursiva, editor.Cursiva),
		c.Boton(iconos.EdSubrayado, "format.underline", f.Subrayado, editor.Subrayado),
		c.Boton(iconos.EdAlinearIzq, "align.left", f.Alineacion == editor.Izquierda, editor.AlinearIzq),
		c.Boton(iconos.EdAlinearCentro, "align.center", f.Alineacion == editor.Centro, editor.AlinearCen),
		c.Boton(iconos.EdAlinearDer, "align.right", f.Alineacion == editor.Derecha, editor.AlinearDer),
		notas,
	}
}

// PanelContextoMovil es la pestaña «Diapositiva» de la hoja Formato en Diapos móvil:
// disposición, fondo, tema, transición, notas y ocultar diapositiva.
func (e *Editor) PanelContextoMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	ro := c.SoloLectura
	diapo := e.m.Diapos[e.activa]

	dispBtns := make([]fyne.CanvasObject, 0, len(Disposiciones))
	for _, d := range Disposiciones {
		id := d.ID
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, c.Traducir(d.Clave), false, func() {
			e.AplicarDisposicion(id)
			cerrar()
		})
		b.Inerte = ro
		dispBtns = append(dispBtns, b)
	}

	fondos := make([]fyne.CanvasObject, 0, len(paletaFondo))
	for _, hex := range paletaFondo {
		h := hex
		rot := c.Traducir("palette.color", i18n.Vars{"hex": h})
		if h == "transparent" {
			rot = c.Traducir("palette.none")
		}
		activo := (h == "transparent" && diapo.Fondo == "") || diapo.Fondo == h
		m := editor.NuevaMuestraColorMovil(h, rot, activo, func() {
			e.cambiar(func() { e.m.PonerFondo(e.activa, h) }, true)
		})
		m.Inerte = ro
		fondos = append(fondos, m)
	}

	temas := make([]fyne.CanvasObject, 0, len(temasSelector))
	for _, th := range temasSelector {
		id := th.ID
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, c.Traducir(th.Clave), e.m.Tema == id, func() {
			e.cambiar(func() { e.m.PonerTema(id) }, true)
		})
		b.Inerte = ro
		temas = append(temas, b)
	}

	trans := make([]fyne.CanvasObject, 0, len(transiciones))
	for _, tr := range transiciones {
		id := tr.ID
		actual := diapo.Transicion
		if actual == "" {
			actual = "none"
		}
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, c.Traducir(tr.Clave), actual == id, func() {
			e.cambiar(func() { e.m.PonerTransicion(e.activa, id) }, true)
		})
		b.Inerte = ro
		trans = append(trans, b)
	}

	ocultaAct := diapo.Oculta != nil && *diapo.Oculta
	oculta := editor.NuevoBotonFichaMovil(iconos.EdEyeOff, c.Traducir("slides.hideSlide"), ocultaAct, func() {
		e.AlternarOculta(e.activa)
	})
	oculta.Inerte = ro

	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		editor.SeccionHojaMovil(c.Traducir("slides.layout")),
		editor.RejillaMovil(3, dispBtns...),
		editor.SeccionHojaMovil(c.Traducir("slides.background")),
		editor.RejillaMovil(7, fondos...),
		editor.SeccionHojaMovil(c.Traducir("slides.theme")),
		editor.RejillaMovil(2, temas...),
		editor.SeccionHojaMovil(c.Traducir("slides.transition")),
		editor.RejillaMovil(2, trans...),
		editor.RejillaMovil(2,
			editor.NuevoBotonFichaMovil(iconos.EdComentario, c.Traducir("slides.notes"), e.abajo == abajoNotas, func() {
				e.AlternarNotas()
				cerrar()
			}),
			oculta,
		),
	)
}

// PanelInsertarMovil es la cuadrícula táctil de inserción en Diapos móvil.
func (e *Editor) PanelInsertarMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	ro := c.SoloLectura
	ficha := func(ic iconos.Ed, clave string, fn func()) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), false, func() {
			fn()
			cerrar()
		})
		b.Inerte = ro
		return b
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		editor.RejillaMovil(2,
			ficha(iconos.EdDiapoNueva, "slides.new", e.NuevaDiapositiva),
			ficha(iconos.EdCopiar, "slides.duplicate", e.Duplicar),
			ficha(iconos.EdCajaTexto, "slides.textBox", e.NuevaCajaTexto),
			ficha(iconos.EdGrafico, "data.chart.insert", e.NuevoGrafico),
			ficha(iconos.EdPresentar, "slides.present", func() { e.Presentar(false) }),
			ficha(iconos.EdComentarioNuevo, "insert.comment", func() { c.AbrirPanel(editor.PanelComentarios) }),
		),
		editor.SeccionHojaMovil(c.Traducir("slides.box.shape")),
		editor.RejillaMovil(4,
			ficha(iconos.EdRect, "slides.shape.rect", func() { e.NuevaForma("rect") }),
			ficha(iconos.EdElipse, "slides.shape.ellipse", func() { e.NuevaForma("ellipse") }),
			ficha(iconos.EdFlecha, "slides.shape.arrow", func() { e.NuevaForma("arrow") }),
			ficha(iconos.EdEstrella, "slides.shape.star", func() { e.NuevaForma("star") }),
		),
	)
}
