// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

var _ editor.ProveedorMovil = (*Lienzo)(nil)

// BotonesDockMovil aporta los atajos de formato rápido de Calcus para el dock móvil.
func (lz *Lienzo) BotonesDockMovil(c *editor.Contexto) []fyne.CanvasObject {
	st := lz.Estado()
	f := lz.Formato()
	ro := c.SoloLectura
	btn := func(ic iconos.Ed, clave string, act bool, cmd editor.Comando, val string) fyne.CanvasObject {
		b := editor.NuevoBotonCinta(ic, c.Traducir(clave), func() { c.Mandar(cmd, val) })
		b.Activo, b.Inerte = act, ro
		return b
	}
	return []fyne.CanvasObject{
		btn(iconos.EdNegrita, "format.bold", f.Negrita, editor.Negrita, ""),
		btn(iconos.EdCursiva, "format.italic", f.Cursiva, editor.Cursiva, ""),
		btn(iconos.EdSubrayado, "format.underline", st.Estilo.Subraya, CmdEstilo, fmt.Sprintf(`{"u":%t}`, !st.Estilo.Subraya)),
		btn(iconos.EdAlinearIzq, "align.left", false, CmdAlinear, "left"),
		btn(iconos.EdAlinearCentro, "align.center", false, CmdAlinear, "center"),
		btn(iconos.EdAlinearDer, "align.right", false, CmdAlinear, "right"),
		btn(iconos.EdCombinar, "sheet.merge.center", false, CmdCombinar, "center"),
		btn(iconos.EdTabla, "sheet.borders.all", false, CmdBordes, "all"),
		btn(iconos.EdFilaAbajo, "table.rowBelow", false, CmdInsFila, "below"),
	}
}

// PanelContextoMovil es la pestaña «Celda» de la hoja Formato en Calcus móvil:
// formatos numéricos, decimales, ajuste de texto, alineación vertical y orden/filtros.
func (lz *Lienzo) PanelContextoMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	st := lz.Estado()
	ro := c.SoloLectura
	ficha := func(ic iconos.Ed, clave string, act bool, cmd editor.Comando, val string) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), act, func() {
			c.Mandar(cmd, val)
		})
		b.Inerte = ro
		return b
	}

	formatos := make([]fyne.CanvasObject, 0, len(PresetsFormato))
	for _, p := range PresetsFormato {
		formatos = append(formatos, ficha(iconos.EdNinguno, p.Clave, st.Numero.ID == p.ID, CmdFormatoNum, p.ID))
	}

	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		editor.SeccionHojaMovil(c.Traducir("sheet.numberFormat")),
		editor.RejillaMovil(2, formatos...),
		editor.RejillaMovil(2,
			ficha(iconos.EdMenosDecimales, "sheet.decimals.decrease", false, CmdDecimales, "-1"),
			ficha(iconos.EdMasDecimales, "sheet.decimals.increase", false, CmdDecimales, "+1"),
		),
		editor.SeccionHojaMovil(c.Traducir("sheet.valign")),
		editor.RejillaMovil(3,
			ficha(iconos.EdNinguno, "sheet.valign.top", st.Estilo.Vertical == "top", CmdEstilo, `{"valign":"top"}`),
			ficha(iconos.EdNinguno, "sheet.valign.middle", st.Estilo.Vertical == "" || st.Estilo.Vertical == "middle", CmdEstilo, `{"valign":"middle"}`),
			ficha(iconos.EdNinguno, "sheet.valign.bottom", st.Estilo.Vertical == "bottom", CmdEstilo, `{"valign":"bottom"}`),
		),
		ficha(iconos.EdNinguno, "sheet.wrapText", st.Estilo.Ajustar, CmdEstilo, fmt.Sprintf(`{"wrap":%t}`, !st.Estilo.Ajustar)),
		editor.SeccionHojaMovil(c.Traducir("group.cells")),
		editor.RejillaMovil(2,
			editor.NuevoBotonFichaMovil(iconos.EdOrdenAsc, c.Traducir("data.sortAsc"), false, func() {
				c.Mandar(CmdOrdenar, "asc")
				cerrar()
			}),
			editor.NuevoBotonFichaMovil(iconos.EdOrdenDesc, c.Traducir("data.sortDesc"), false, func() {
				c.Mandar(CmdOrdenar, "desc")
				cerrar()
			}),
		),
	)
}

// PanelInsertarMovil es la cuadrícula táctil de inserción en Calcus móvil.
func (lz *Lienzo) PanelInsertarMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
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
		ficha(iconos.EdFilaArriba, "table.rowAbove", func() { c.Mandar(CmdInsFila, "above") }),
		ficha(iconos.EdFilaAbajo, "table.rowBelow", func() { c.Mandar(CmdInsFila, "below") }),
		ficha(iconos.EdColIzq, "table.colLeft", func() { c.Mandar(CmdInsCol, "left") }),
		ficha(iconos.EdColDer, "table.colRight", func() { c.Mandar(CmdInsCol, "right") }),
		ficha(iconos.EdSubtotal, "sheet.autosum", func() { c.Mandar(CmdAutosuma, "SUM") }),
		ficha(iconos.EdFiltro, "data.autofilter", func() { c.Mandar(CmdAutofiltro, "") }),
		ficha(iconos.EdInmovilizar, "data.freezePanes", func() { c.Mandar(CmdFijar, "0,1") }),
		ficha(iconos.EdComentarioNuevo, "insert.comment", func() { c.AbrirPanel(editor.PanelComentarios) }),
	)
}
