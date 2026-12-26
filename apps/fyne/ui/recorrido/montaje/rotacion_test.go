// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package montaje

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func TestElMontajeDeRotacionDevuelveLaAppAlRecorrido(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	previo := tema.AppElegida()
	t.Cleanup(func() { tema.ElegirApp(previo) })
	tema.ElegirApp("drive")
	b := widget.NewButton("Acción", nil)
	contenido := container.NewWithoutLayout(b)
	w := test.NewTempWindow(t, contenido)
	w.SetPadded(true)
	w.Resize(fyne.NewSize(900, 600))
	b.Move(fyne.NewPos(1000, 1000))
	ComprobarRotacion(t, w, "fixture", iconos.Docs, false, func() {
		if w.Padded() {
			t.Fatal("el montaje conserva el padding que las apps reales desactivan")
		}
		tam := contenido.Size()
		b.Resize(fyne.NewSize(32, 32))
		b.Move(fyne.NewPos(tam.Width-32, tam.Height-64)) // un mando no llega al borde de abajo
	})
	if w.Canvas().Content() != contenido || w.Canvas().Size() != fyne.NewSize(900, 600) || tema.AppElegida() != "drive" || !w.Padded() {
		t.Fatal("el montaje no ha devuelto el contenido, tamaño y producto originales")
	}
}

// Sin vestir, el retrato «de teléfono» era la app de escritorio estrecha: 32 px donde el
// dedo pide 44 y ni rastro de la barra de la suite.
func TestElRetratoFielVisteLaAppDeTelefonoYLaDevuelve(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	contenido := container.NewWithoutLayout(widget.NewButton("Acción", nil))
	w := test.NewTempWindow(t, contenido)
	w.SetPadded(true)
	restaurar := vestirDeTelefono(tr, iconos.Mail)(w)
	if !ui.EsMovil() || ui.SueloTactil(32) != 44 {
		t.Error("el retrato fiel no lleva el dedo ni las piezas del móvil")
	}
	if w.Canvas().Content() == contenido || w.Padded() {
		t.Error("la app no está montada bajo la barra de la suite")
	}
	restaurar()
	if ui.EsMovil() || ui.SueloTactil(32) != 32 {
		t.Error("el teléfono de mentira se ha quedado puesto")
	}
	if w.Canvas().Content() != contenido || !w.Padded() {
		t.Error("la app no ha vuelto a quedar como estaba")
	}
}
