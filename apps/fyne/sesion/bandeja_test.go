// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

type ventanaSeguida struct {
	fyne.Window
	titulo   string
	mostrada bool
	enfocada bool
}

func (v *ventanaSeguida) Title() string { return v.titulo }
func (v *ventanaSeguida) Show()         { v.mostrada = true }
func (v *ventanaSeguida) RequestFocus() { v.enfocada = true }

type driverVentanas struct {
	fyne.Driver
	ventanas []fyne.Window
}

func (d driverVentanas) AllWindows() []fyne.Window { return d.ventanas }

type appVentanas struct {
	fyne.App
	drv fyne.Driver
}

func (a appVentanas) Driver() fyne.Driver { return a.drv }

func TestAparecerOmiteSystrayMonitorYPrefiereVentanaResidente(t *testing.T) {
	base := test.NewApp()
	t.Cleanup(base.Quit)
	wBase := test.NewWindow(nil)
	t.Cleanup(wBase.Close)

	tray := &ventanaSeguida{Window: wBase, titulo: "SystrayMonitor"}
	principal := &ventanaSeguida{Window: wBase, titulo: "Sytue Hub"}
	a := appVentanas{App: base, drv: driverVentanas{Driver: base.Driver(), ventanas: []fyne.Window{tray, principal}}}

	residenteMu.Lock()
	anterior := ventanaResidente
	ventanaResidente = nil
	residenteMu.Unlock()
	t.Cleanup(func() {
		residenteMu.Lock()
		ventanaResidente = anterior
		residenteMu.Unlock()
	})

	aparecer(a)
	if tray.mostrada {
		t.Fatal("aparecer mostró la ventana interna SystrayMonitor")
	}
	if !principal.mostrada || !principal.enfocada {
		t.Fatal("aparecer no mostró ni enfocó la ventana principal")
	}
}
