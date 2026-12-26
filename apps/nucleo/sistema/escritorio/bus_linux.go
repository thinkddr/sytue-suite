// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"
)

// plazoBus es lo que se espera a un programa del escritorio por D-Bus. Uno colgado —o una
// extensión de GNOME que no contesta— no puede dejar la app esperando los 25 s de siempre.
const plazoBus = 2 * time.Second

// llamar llama a `metodo` (interfaz incluida) y espera la respuesta [plazoBus] como mucho.
func llamar(o dbus.BusObject, metodo string, args ...any) *dbus.Call {
	ctx, parar := context.WithTimeout(context.Background(), plazoBus)
	defer parar()
	return o.CallWithContext(ctx, metodo, 0, args...)
}

// propiedad lee una propiedad con el mismo plazo; vacía si no está.
func propiedad(o dbus.BusObject, iface, nombre string) dbus.Variant {
	var v dbus.Variant
	if llamar(o, "org.freedesktop.DBus.Properties.Get", iface, nombre).Store(&v) != nil {
		return dbus.Variant{}
	}
	return v
}

// tieneDueno dice si algún programa atiende ese nombre. Contesta el propio bus.
func tieneDueno(conn *dbus.Conn, nombre string) bool {
	var tiene bool
	return llamar(conn.BusObject(), "org.freedesktop.DBus.NameHasOwner", nombre).Store(&tiene) == nil && tiene
}

// duenoDe es el nombre único de quien atiende `nombre`, o "" si nadie.
func duenoDe(conn *dbus.Conn, nombre string) string {
	var d string
	_ = llamar(conn.BusObject(), "org.freedesktop.DBus.GetNameOwner", nombre).Store(&d)
	return d
}
