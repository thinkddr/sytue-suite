// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// menuDeMedidas son las medidas que se usan menos, en un menú con su nombre; el botón enseña la que está
// puesta: `MenuDeMedidas.tsx`.
func (b *Barra) menuDeMedidas() fyne.CanvasObject {
	cual := masMedidas[0]
	rotulo := b.t("pdf.measure.more")
	puesta := slices.Contains(masMedidas, b.Herramienta)
	if puesta {
		cual = b.Herramienta
	}
	h, _ := buscarHerramienta(cual)
	if puesta {
		rotulo = b.t(h.clave)
	}
	var a *Accion
	a = NuevaAccion("", func() {
		soltarFoco(a)
		m := b.medidasQueHay()
		m.Mostrar(a)
	})
	a.Icono, a.TamIcono, a.Despliega = h.icono, iconos.TallaSM, true
	a.PX, a.PY, a.Alto, a.Nombre = tema.Espacio(1.5), 0, ui.LadoIconoLG, rotulo
	if puesta {
		a.Fondo, a.FondoEncima = "selected", ""
	}
	if a.Inerte = !b.PuedeAnotar; a.Inerte {
		rotulo = b.t("pdf.blocked.annotate")
	}
	return b.pista(a, rotulo)
}

func (b *Barra) medidasQueHay() *ui.Menu {
	filas := make([]fyne.CanvasObject, 0, len(masMedidas))
	for _, id := range masMedidas {
		h, _ := buscarHerramienta(id)
		e := ui.NuevoElementoMenu(b.t(h.clave), h.icono, func() { b.coger(id) })
		e.Denso, e.Marcada = true, b.Herramienta == id
		filas = append(filas, e)
	}
	m := ui.NuevoMenu(filas...)
	m.Rotulo, m.AlInicio = b.t("pdf.measure.more"), true
	return m
}
