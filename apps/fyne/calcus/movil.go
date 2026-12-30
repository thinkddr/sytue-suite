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

// BotonesDockMovil aporta los atajos de formato rápido de Calcus para el dock móvil
// (paridad con `MobileFormatDock.tsx`: B/I/U | alineación | combinar/bordes/formato/fila).
func (lz *Lienzo) BotonesDockMovil(c *editor.Contexto) []fyne.CanvasObject {
	st := lz.Estado()
	f := lz.Formato()
	ro := c.SoloLectura
	btn := func(ic iconos.Ed, clave string, act bool, cmd editor.Comando, val string) fyne.CanvasObject {
		b := editor.NuevoBotonCinta(ic, c.Traducir(clave), func() { c.Mandar(cmd, val) })
		b.Activo, b.Inerte = act, ro
		return b
	}
	numFmt := editor.NuevoBotonCinta(iconos.EdFormatoNumero, c.Traducir("sheet.numberFormat"), func() {
		if c.AbrirFormatoMovil != nil {
			c.AbrirFormatoMovil()
		}
	})
	numFmt.Inerte = ro
	return []fyne.CanvasObject{
		btn(iconos.EdNegrita, "format.bold", f.Negrita, editor.Negrita, ""),
		btn(iconos.EdCursiva, "format.italic", f.Cursiva, editor.Cursiva, ""),
		btn(iconos.EdSubrayado, "format.underline", st.Estilo.Subraya, CmdEstilo, fmt.Sprintf(`{"u":%t}`, !st.Estilo.Subraya)),
		editor.Divisor(),
		btn(iconos.EdAlinearIzq, "align.left", f.Alineacion == editor.Izquierda, CmdAlinear, "left"),
		btn(iconos.EdAlinearCentro, "align.center", f.Alineacion == editor.Centro, CmdAlinear, "center"),
		btn(iconos.EdAlinearDer, "align.right", f.Alineacion == editor.Derecha, CmdAlinear, "right"),
		editor.Divisor(),
		btn(iconos.EdCombinar, "sheet.merge.center", false, CmdCombinar, "center"),
		btn(iconos.EdTabla, "sheet.borders.all", false, CmdBordes, "all"),
		numFmt,
		btn(iconos.EdFilaAbajo, "table.rowBelow", false, CmdInsFila, "below"),
	}
}

// PanelContextoMovil es la pestaña «Celda» de la hoja Formato en Calcus móvil:
// formatos numéricos, decimales y acciones de celda (orden, filtro, inmovilizar).
// La alineación vertical y el ajuste de texto viven en la pestaña «Alineación» (paridad
// con `MobileInspectorSheet.tsx`).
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
	accion := func(ic iconos.Ed, clave string, act bool, cmd editor.Comando, val string) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), act, func() {
			c.Mandar(cmd, val)
			cerrar()
		})
		b.Inerte = ro
		return b
	}

	formatos := make([]fyne.CanvasObject, 0, len(PresetsFormato))
	for _, p := range PresetsFormato {
		formatos = append(formatos, ficha(iconos.EdNinguno, p.Clave, st.Numero.ID == p.ID, CmdFormatoNum, p.ID))
	}
	congelado := st.Fijas.Rows > 0 || st.Fijas.Cols > 0
	valCongelar := "0,1"
	if congelado {
		valCongelar = "0,0"
	}

	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		editor.SeccionHojaMovil(c.Traducir("sheet.numberFormat")),
		editor.RejillaMovil(2, formatos...),
		editor.RejillaMovil(2,
			ficha(iconos.EdMenosDecimales, "sheet.decimals.decrease", false, CmdDecimales, "-1"),
			ficha(iconos.EdMasDecimales, "sheet.decimals.increase", false, CmdDecimales, "+1"),
		),
		editor.SeccionHojaMovil(c.Traducir("group.cells")),
		editor.RejillaMovil(2,
			accion(iconos.EdOrdenAsc, "data.sortAsc", false, CmdOrdenar, "asc"),
			accion(iconos.EdOrdenDesc, "data.sortDesc", false, CmdOrdenar, "desc"),
			accion(iconos.EdFiltro, "data.autofilter", st.Autofiltro, CmdAutofiltro, ""),
			accion(iconos.EdInmovilizar, "data.freezePanes", congelado, CmdFijar, valCongelar),
			accion(iconos.EdDividirVentana, "data.splitWindow", lz.Libro.Division() != nil, CmdDividir, ""),
		),
		container.New(ui.Columna{Hueco: tema.Espacio(3)}, lz.herramientasMovil(c, cerrar)...),
	)
}

// PanelInsertarMovil es la cuadrícula táctil de inserción en Calcus móvil (paridad con
// `MobileInspectorSheet.tsx`: filas, columnas, autosuma, gráfico, autofiltro y comentario).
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
	fijas := lz.figurasFijas()
	formas := editor.GaleriaFormas{Movil: true, Inerte: fijas, AlElegir: func(id string) {
		cerrar()
		c.Mandar(CmdForma, id)
	}}
	imagen := editor.NuevoBotonFichaMovil(iconos.EdImagen, c.Traducir("insert.image"), false, func() {
		lz.pedirImagen(func(src string) {
			c.Mandar(CmdImagen, src)
			cerrar()
		})
	})
	imagen.Inerte = fijas || lz.ElegirImagen == nil
	texto := ficha(iconos.EdCajaTexto, "slides.textBox", func() { c.Mandar(CmdForma, FormaTexto) })
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, editor.RejillaMovil(2,
		ficha(iconos.EdFilaArriba, "table.rowAbove", func() { c.Mandar(CmdInsFila, "above") }),
		ficha(iconos.EdFilaAbajo, "table.rowBelow", func() { c.Mandar(CmdInsFila, "below") }),
		ficha(iconos.EdColIzq, "table.colLeft", func() { c.Mandar(CmdInsCol, "left") }),
		ficha(iconos.EdColDer, "table.colRight", func() { c.Mandar(CmdInsCol, "right") }),
		ficha(iconos.EdSubtotal, "sheet.autosum", func() { c.Mandar(CmdAutosuma, "SUM") }),
		ficha(iconos.EdGrafico, "data.chart.insert", func() {
			c.Mandar(CmdGrafico, fmt.Sprintf(`{"type":"bar","range":%q}`, rangoTexto(lz.Rejilla)))
		}),
		ficha(iconos.EdFiltro, "data.autofilter", func() { c.Mandar(CmdAutofiltro, "") }),
		imagen, texto,
		ficha(iconos.EdComentarioNuevo, "insert.comment", func() { c.AbrirPanel(editor.PanelComentarios) }),
	),
		formas.Pintar(c),
	)
}
