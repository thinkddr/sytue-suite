// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// repartos son los de `REPARTOS_PDF` (types.ts), en su orden: una diapositiva por página, cada una
// con sus notas, o varias.
var repartos = []model.RepartoPDF{"", model.RepartoNotas, "2", "3", "4", "6", "9"}

// dialogoImprimir es `ImprimirDialog.tsx`: cómo se reparten las diapositivas en el papel, si salen las
// ocultas —la casilla solo está si las hay— y si el PDF va a la impresora o a las descargas.
type dialogoImprimir struct {
	dlg                 *ui.Dialogo
	reparto             *ui.Selector
	ocultas             *ui.Eleccion
	imprimir, descargar *ui.Boton
}

// preguntarImpresion abre «Imprimir la presentación» (Ctrl/Cmd+P y el menú Archivo).
func (a *App) preguntarImpresion(ab *abierta, id string) *dialogoImprimir {
	c := fyne.CurrentApp().Driver().CanvasForObject(ab.marco)
	if c == nil {
		return nil
	}
	t := func(clave string) string { return ab.ctx.Traducir(clave) }
	rotulos := make([]string, len(repartos))
	for i, r := range repartos {
		switch r {
		case "":
			rotulos[i] = t("slides.print.full")
		case model.RepartoNotas:
			rotulos[i] = t("slides.print.notes")
		case "3":
			rotulos[i] = ab.ctx.Traducir("slides.print.lines", i18nVars{"n": 3})
		default:
			rotulos[i] = ab.ctx.Traducir("slides.print.handout", i18nVars{"n": string(r)})
		}
	}
	d := &dialogoImprimir{reparto: ui.NuevoSelector(rotulos, nil), ocultas: ui.NuevaCasilla(t("slides.print.hidden"), nil)}
	d.reparto.Rotulo = t("pdf.print.what")
	hacer := func(formato string) func() {
		return func() {
			d.dlg.Cerrar()
			a.exportarCon(ab, id, formato, false, model.ImpresionDiapos{
				Reparto: repartos[d.reparto.Elegida], Ocultas: d.ocultas.Marcada,
			})
		}
	}
	d.descargar = ui.NuevoBoton(t("file.downloadPdf"), hacer("pdf")).Con(ui.Secundario, ui.TallaMD)
	d.imprimir = ui.NuevoBoton(t("shortcut.print"), hacer(editor.FormatoImprimir))
	d.descargar.Inerte, d.imprimir.Inerte = ab.ctx.SinRed, ab.ctx.SinRed
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo},
		ui.NuevoBoton(t("action.cancel"), func() { d.dlg.Cerrar() }).Con(ui.Fantasma, ui.TallaMD), d.descargar, d.imprimir)
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)}, ui.GrupoCampo(t("pdf.print.what"), false, d.reparto, "", ""))
	if slices.Contains(Saltables(ab.ed.Modelo().Diapos), true) {
		cuerpo.Add(d.ocultas)
	}
	d.dlg = ui.NuevoDialogo(t("slides.print"), cuerpo).Con(ui.DialogoMD, pie)
	d.dlg.RotuloCerrar = t("ui.close")
	d.dlg.Mostrar(c)
	return d
}
