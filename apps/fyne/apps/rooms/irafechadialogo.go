// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// AbrirIrAFecha es «Ir a una fecha»: pide el día y lleva al primer mensaje de ese día o, si
// no hay, al más cercano (irafecha.go).
func (sa *Sala) AbrirIrAFecha() {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	canal := sa.abierto
	if lienzo == nil || canal == "" {
		return
	}
	t, v := sa.P.T, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	campo := ui.ConCalendario(ui.CampoFecha(ui.CampoMD), sa.P.Locale, time.Local)
	campo.Rotulo = t.T("goDate.action", nil)
	aviso := ui.NuevoParrafo("", tema.TextoSM, ui.Normal, "danger-text", v)
	aviso.Hide()
	var d *ui.Dialogo
	ir := ui.NuevoBoton(t.T("message.goTo", nil), nil).Con(ui.Primario, ui.TallaMD)
	ir.Inerte = true
	decir := func(clave string) {
		aviso.Texto, aviso.Hidden = "", clave == ""
		if clave != "" {
			aviso.Texto = t.T(clave, nil)
		}
		aviso.Refresh()
		d.Recolocar()
	}
	leer := func() (time.Time, bool) {
		dia, vacia, ok := ui.LeerFecha(campo.Texto(), time.Local)
		return dia, ok && !vacia
	}
	buscar := func() {
		dia, ok := leer()
		if !ok || ir.Cargando {
			return
		}
		ir.Cargando = true
		ir.Refresh()
		decir("")
		pedir(sa, func(ctx context.Context) (string, error) { return buscarFecha(ctx, sa.S, canal, dia) },
			func(id string, err error) {
				ir.Cargando = false
				ir.Refresh()
				switch {
				case err != nil:
					decir("error.loadFailed")
				case id == "":
					decir("goDate.none")
				default:
					d.Cerrar()
					sa.IrAMensaje(canal, id)
				}
			})
	}
	ir.AlPulsar = buscar
	campo.AlCambiar(func(string) {
		_, ok := leer()
		ir.Inerte = !ok
		ir.Refresh()
		if aviso.Visible() {
			decir("")
		}
	})
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		buscar()
		return true
	}
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)}, campo,
		ui.NuevoParrafo(t.T("goDate.help", nil), tema.TextoXS, ui.Normal, "text-muted", v), aviso)
	d = ui.NuevoDialogo(t.T("goDate.action", nil), cuerpo).
		Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, ir))
	d.RotuloCerrar, d.Foco = t.T("action.close", nil), campo
	sa.pregunta = d
	d.Mostrar(lienzo)
}
