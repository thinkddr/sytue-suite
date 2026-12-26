// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package sistema

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"
)

// ahorroDeEnergia es el perfil «Ahorro de energía» de GNOME y de Plasma, que lleva
// power-profiles-daemon. En las versiones viejas se llama de la otra forma. Sin ninguno, no
// hay ahorro que respetar.
func ahorroDeEnergia() bool {
	conn, err := dbus.SystemBus()
	return err == nil && ahorroEn(conn)
}

func ahorroEn(conn *dbus.Conn) bool {
	ctx, parar := context.WithTimeout(context.Background(), 2*time.Second)
	defer parar()
	for nombre, ruta := range map[string]dbus.ObjectPath{
		"org.freedesktop.UPower.PowerProfiles": "/org/freedesktop/UPower/PowerProfiles",
		"net.hadess.PowerProfiles":             "/net/hadess/PowerProfiles",
	} {
		var v dbus.Variant
		if conn.Object(nombre, ruta).CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, nombre, "ActiveProfile").Store(&v) == nil {
			perfil, _ := v.Value().(string)
			return perfil == "power-saver"
		}
	}
	return false
}
