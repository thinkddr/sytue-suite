// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

// driverQueDuerme es el de las pruebas con el aviso que tiene el nuestro.
type driverQueDuerme struct {
	fyne.Driver
	quieta time.Duration
}

func (d *driverQueDuerme) HoldAnimation(t time.Duration) { d.quieta = t }

type appCon struct {
	fyne.App
	d fyne.Driver
}

func (a appCon) Driver() fyne.Driver { return a.d }

func TestAnimacionQuietaAvisaAlDriver(t *testing.T) {
	a := fyne.CurrentApp()
	AnimacionQuieta(time.Second) // el de las pruebas no lo tiene: no pasa nada

	d := &driverQueDuerme{Driver: a.Driver()}
	fyne.SetCurrentApp(appCon{a, d})
	t.Cleanup(func() { fyne.SetCurrentApp(a) })
	AnimacionQuieta(300 * time.Millisecond)
	if d.quieta != 300*time.Millisecond {
		t.Errorf("al driver le llega %v y no 300ms: el cursor despierta a la app en cada fotograma", d.quieta)
	}
}
