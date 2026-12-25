// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package sistema

import (
	"testing"

	"github.com/godbus/dbus/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/internal/busprueba"
)

type perfilesFalsos struct{ activo string }

func (p perfilesFalsos) Get(_, nombre string) (dbus.Variant, *dbus.Error) {
	if nombre != "ActiveProfile" {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", nil)
	}
	return dbus.MakeVariant(p.activo), nil
}

// TestElAhorroDeEnergiaDeLinux vale con el nombre viejo del servicio, que es el que hay en
// las distribuciones de larga duración.
func TestElAhorroDeEnergiaDeLinux(t *testing.T) {
	bus := busprueba.Nuevo(t)
	if ahorroEn(bus) {
		t.Fatal("sin perfiles de energía se da por encendido el ahorro")
	}
	if _, err := bus.RequestName("net.hadess.PowerProfiles", 0); err != nil {
		t.Fatal(err)
	}
	for perfil, quiere := range map[string]bool{"balanced": false, "power-saver": true} {
		if err := bus.Export(perfilesFalsos{perfil}, "/net/hadess/PowerProfiles", "org.freedesktop.DBus.Properties"); err != nil {
			t.Fatal(err)
		}
		if got := ahorroEn(bus); got != quiere {
			t.Errorf("con el perfil %q, ahorro %v", perfil, got)
		}
	}
}
