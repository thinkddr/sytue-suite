// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package carrete

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"
)

// carpetasGaleria en Linux es una: la de imágenes del perfil.
func carpetasGaleria() ([]string, error) {
	r, err := raiz()
	return []string{r}, err
}

// redMedida lo sabe NetworkManager, que es quien lleva la red en casi todos los escritorios:
// marca de uso medido lo que comparte un teléfono, y la persona puede marcar cualquier otra.
// Sin él, no.
func redMedida() bool {
	conn, err := dbus.SystemBus()
	return err == nil && redMedidaEn(conn)
}

func redMedidaEn(conn *dbus.Conn) bool {
	const nm = "org.freedesktop.NetworkManager"
	ctx, parar := context.WithTimeout(context.Background(), 2*time.Second)
	defer parar()
	var v dbus.Variant
	if conn.Object(nm, "/org/freedesktop/NetworkManager").
		CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, nm, "Metered").Store(&v) != nil {
		return false
	}
	n, _ := v.Value().(uint32)
	return esMedida(n)
}
