// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

var _ editor.ProveedorMovil = (*Folio)(nil)

// BotonesDockMovil aporta los mandos rápidos de Docus para el dock inferior móvil.
func (f *Folio) BotonesDockMovil(c *editor.Contexto) []fyne.CanvasObject {
	fm := f.Formato()
	vista := editor.NuevoBotonCinta(iconos.EdLibro, c.Traducir("mobile.viewMode"), func() {
		c.AlternarModoMovil()
	})
	vista.Activo = f.modoMovil
	return []fyne.CanvasObject{
		c.Boton(iconos.EdNegrita, "format.bold", fm.Negrita, editor.Negrita),
		c.Boton(iconos.EdCursiva, "format.italic", fm.Cursiva, editor.Cursiva),
		c.Boton(iconos.EdSubrayado, "format.underline", fm.Subrayado, editor.Subrayado),
		c.Boton(iconos.EdTachado, "format.strike", fm.Tachado, editor.Tachado),
		c.Boton(iconos.EdAlinearIzq, "align.left", fm.Alineacion == editor.Izquierda, editor.AlinearIzq),
		c.Boton(iconos.EdAlinearCentro, "align.center", fm.Alineacion == editor.Centro, editor.AlinearCen),
		c.Boton(iconos.EdAlinearDer, "align.right", fm.Alineacion == editor.Derecha, editor.AlinearDer),
		c.Boton(iconos.EdJustificar, "align.justify", fm.Alineacion == editor.Justificado, editor.Justificar),
		c.Boton(iconos.EdListaPuntos, "list.bullet", fm.Puntos, editor.ListaPuntos),
		c.Boton(iconos.EdListaNumeros, "list.number", fm.Numeros, editor.ListaNumero),
		c.Boton(iconos.EdMenosSangria, "indent.decrease", false, editor.MenosSangria),
		c.Boton(iconos.EdMasSangria, "indent.increase", false, editor.MasSangria),
		vista,
	}
}

// PanelContextoMovil es la tercera pestaña de Formato en Docus: Vista móvil (reflujo),
// modo lectura, márgenes, orientación y acciones de tabla si el cursor está en una.
func (f *Folio) PanelContextoMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	p := f.Pagina()
	ro := c.SoloLectura
	margen := func(px float32, clave string) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, c.Traducir(clave), p.Margen == px, func() {
			np := f.Pagina()
			np.Margen, np.Margenes = px, [4]float32{}
			f.GuardarPagina(np)
		})
		b.Inerte = ro
		return b
	}
	orient := func(apaisada bool, ic iconos.Ed, clave string) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), p.Apaisada == apaisada, func() {
			np := f.Pagina()
			np.Apaisada = apaisada
			f.GuardarPagina(np)
		})
		b.Inerte = ro
		return b
	}

	bloques := []fyne.CanvasObject{
		editor.SeccionHojaMovil(c.Traducir("ribbon.tab.view")),
		editor.RejillaMovil(2,
			editor.NuevoBotonFichaMovil(iconos.EdLibro, c.Traducir("mobile.viewMode"), f.modoMovil, func() {
				c.AlternarModoMovil()
				cerrar()
			}),
			editor.NuevoBotonFichaMovil(iconos.EdEye, c.Traducir("mobile.readMode"), f.modoLectura, func() {
				c.PonerModoLectura(!f.modoLectura)
				cerrar()
			}),
		),
		editor.SeccionHojaMovil(c.Traducir("layout.margins")),
		editor.RejillaMovil(3,
			margen(48, "layout.margins.narrow"),
			margen(96, "layout.margins.normal"),
			margen(128, "layout.margins.wide"),
		),
		editor.SeccionHojaMovil(c.Traducir("layout.orientation")),
		editor.RejillaMovil(2,
			orient(false, iconos.EdVertical, "layout.orientation.portrait"),
			orient(true, iconos.EdApaisada, "layout.orientation.landscape"),
		),
	}

	if f.Formato().EnTabla {
		acc := func(ic iconos.Ed, clave string, cmd editor.Comando) fyne.CanvasObject {
			b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), false, func() {
				c.Mandar(cmd, "")
				cerrar()
			})
			b.Inerte = ro
			return b
		}
		bloques = append(bloques,
			editor.SeccionHojaMovil(c.Traducir("insert.table")),
			editor.RejillaMovil(2,
				acc(iconos.EdFilaAbajo, "table.rowBelow", editor.TablaFilaDebajo),
				acc(iconos.EdColDer, "table.colRight", editor.TablaColDer),
				acc(iconos.EdPapelera, "table.deleteRows", editor.TablaBorrarFila),
				acc(iconos.EdPapelera, "table.delete", editor.TablaBorrar),
			),
		)
	}

	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloques...)
}

// PanelInsertarMovil es la cuadrícula táctil de inserción para Docus móvil.
func (f *Folio) PanelInsertarMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	ro := c.SoloLectura
	ficha := func(ic iconos.Ed, clave string, fn func()) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), false, func() {
			fn()
			cerrar()
		})
		b.Inerte = ro
		return b
	}
	return editor.RejillaMovil(2,
		ficha(iconos.EdTabla, "insert.table", func() { c.Mandar(editor.InsertarTabla, "3x3") }),
		ficha(iconos.EdSaltoPagina, "insert.pageBreak", func() { c.Mandar(editor.SaltoPagina, "") }),
		ficha(iconos.EdSeparador, "insert.horizontalRule", func() { c.Mandar(editor.InsertarRegla, "") }),
		ficha(iconos.EdIndice, "ref.toc", func() { c.Mandar(editor.InsertarIndice, c.Traducir("ref.toc")) }),
		ficha(iconos.EdNotaPie, "ref.footnote", func() { c.Mandar(editor.NotaPie, c.Traducir("ref.note.placeholder")) }),
		ficha(iconos.EdComentarioNuevo, "insert.comment", func() { c.AbrirPanel(editor.PanelComentarios) }),
	)
}
