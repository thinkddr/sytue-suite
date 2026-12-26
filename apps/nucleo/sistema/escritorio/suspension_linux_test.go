// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"os"
	"testing"

	"github.com/godbus/dbus/v5"
)

// TestSeOyeDormirDespertarYElBloqueo: logind y el salvapantallas, con sus señales de verdad
// en un bus de prueba que hace de los dos. Plasma avisa del bloqueo desde dos rutas, y llega
// una vez; y al parar deja de oírse.
func TestSeOyeDormirDespertarYElBloqueo(t *testing.T) {
	otro := busPropio(t)
	t.Setenv("DBUS_SYSTEM_BUS_ADDRESS", os.Getenv("DBUS_SESSION_BUS_ADDRESS"))
	for _, n := range []string{logindNombre, "org.freedesktop.ScreenSaver"} {
		if _, err := otro.RequestName(n, 0); err != nil {
			t.Fatal(err)
		}
	}
	oido := make(chan SucesoEquipo, 8)
	parar, err := AlSuceso(func(s SucesoEquipo) { oido <- s })
	if err != nil {
		t.Fatal(err)
	}
	defer parar()
	emitir := func(ruta dbus.ObjectPath, nombre string, si bool) {
		if err := otro.Emit(ruta, nombre, si); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		hacer  func()
		quiere SucesoEquipo
	}{
		{func() {
			emitir("/ScreenSaver", "org.freedesktop.ScreenSaver.ActiveChanged", true)
			emitir("/org/freedesktop/ScreenSaver", "org.freedesktop.ScreenSaver.ActiveChanged", true)
		}, Bloquea},
		{func() { emitir("/org/freedesktop/login1", logindNombre+".Manager.PrepareForSleep", true) }, Suspende},
		{func() { emitir("/org/freedesktop/login1", logindNombre+".Manager.PrepareForSleep", false) }, Reanuda},
	} {
		c.hacer()
		if got, ok := espera(oido); !ok || got != c.quiere {
			t.Errorf("ha llegado %v (%v), y se esperaba %v", got, ok, c.quiere)
		}
	}
	parar()
	emitir("/org/freedesktop/login1", logindNombre+".Manager.PrepareForSleep", true)
	if got, ok := espera(oido); ok {
		t.Errorf("después de parar sigue llegando %v", got)
	}
}
