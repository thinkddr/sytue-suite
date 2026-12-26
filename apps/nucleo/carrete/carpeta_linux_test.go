// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package carrete

import (
	"testing"

	"github.com/godbus/dbus/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/internal/busprueba"
)

type redFalsa struct{ medida uint32 }

func (r *redFalsa) Get(iface, nombre string) (dbus.Variant, *dbus.Error) {
	if iface != "org.freedesktop.NetworkManager" || nombre != "Metered" {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", nil)
	}
	return dbus.MakeVariant(r.medida), nil
}

// TestLaRedDeUnMovilEsMedida, y sin NetworkManager no lo es ninguna.
func TestLaRedDeUnMovilEsMedida(t *testing.T) {
	bus := busprueba.Nuevo(t)
	if redMedidaEn(bus) {
		t.Fatal("sin NetworkManager la red cuenta como de pago")
	}
	if err := bus.Export(&redFalsa{medida: 3}, "/org/freedesktop/NetworkManager", "org.freedesktop.DBus.Properties"); err != nil {
		t.Fatal(err)
	}
	if _, err := bus.RequestName("org.freedesktop.NetworkManager", 0); err != nil {
		t.Fatal(err)
	}
	if !redMedidaEn(bus) {
		t.Fatal("la red que comparte un móvil no cuenta como de pago")
	}
}
