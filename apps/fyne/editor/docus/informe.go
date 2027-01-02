// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"context"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// «Insertar informe de Power BI» (`PowerBiPanel` de Insertar.tsx): deja la tarjeta con la
// referencia del informe, que la web abre dentro del documento.

// conexionesPowerBI pide las de la organización; si no se pueden traer, ninguna, como la web.
func (a *App) conexionesPowerBI(listo func([]api.OAuthInstance)) {
	a.lanzar(func() {
		c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
		defer cancelar()
		todas, err := a.Integraciones.OAuthInstances(c)
		if err != nil {
			todas = nil
		}
		todas = slices.DeleteFunc(todas, func(i api.OAuthInstance) bool { return i.TemplateKey != "powerbi" })
		fyne.Do(func() { listo(todas) })
	})
}

// grupoInforme es `PowerBiEmbedGroup`.
func grupoInforme(c *editor.Contexto) fyne.CanvasObject {
	return editor.NuevoGrupo(c.Traducir("group.embeddedData"), botonCuerpo(c, iconos.EdGrafico, "insert.powerBi", cuerpoInforme))
}

func cuerpoInforme(c *editor.Contexto, _ *Folio, cerrar func()) fyne.CanvasObject {
	o, col := formulario(notaDeCuerpo(c.Traducir("extdata.loading")))
	c.ConexionesPowerBI(func(conexiones []api.OAuthInstance) {
		if len(conexiones) == 0 {
			col.Objects = []fyne.CanvasObject{notaDeCuerpo(c.Traducir("insert.powerbi.none"))}
		} else {
			rellenarInforme(c, col, conexiones, cerrar)
		}
		col.Refresh()
		// La capa se abrió con el alto de «Cargando…».
		if l := fyne.CurrentApp().Driver().CanvasForObject(col); l != nil && l.Overlays().Top() != nil {
			l.Overlays().Top().Refresh()
		}
	})
	return o
}

func rellenarInforme(c *editor.Contexto, col *fyne.Container, conexiones []api.OAuthInstance, cerrar func()) {
	conexion, informe, area := conexiones[0].ID, "", ""
	var insertar *ui.Boton
	mandar := func() {
		if informe == "" {
			return
		}
		cerrar()
		c.Mandar(cmdBloque, rico.HTMLDeInforme(conexion, informe, area, c.Traducir("embed.powerbi.title"), c.Traducir("embed.powerbi.note")))
	}
	opciones := make([]editor.Opcion, len(conexiones))
	for i, x := range conexiones {
		opciones[i] = editor.Opcion{Valor: x.ID, Rotulo: x.Name}
	}
	id := campoCuerpo("reportId", "", func(s string) {
		informe = strings.TrimSpace(s)
		insertar.Inerte = informe == ""
		insertar.Refresh()
	}, mandar)
	insertar = ui.NuevoBoton(c.Traducir("insert.powerbi.insert"), mandar).Con(ui.Primario, ui.TallaSM)
	insertar.Inerte = true
	rotulo := c.Traducir("insert.powerbi.connection")
	col.Objects = []fyne.CanvasObject{
		rotulado(rotulo, editor.NuevoSelectorCinta(rotulo, AnchoCuerpo, opciones, conexion, func(v string) { conexion = v })),
		rotulado(c.Traducir("insert.powerbi.reportId"), id),
		rotulado(c.Traducir("insert.powerbi.workspace"), campoCuerpo("groupId (workspace)", "", func(s string) { area = strings.TrimSpace(s) }, mandar)),
		container.NewStack(insertar),
	}
	enfocarCampo(id)
}
