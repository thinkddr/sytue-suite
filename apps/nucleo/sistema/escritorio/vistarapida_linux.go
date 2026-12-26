// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// Sushi, la vista previa de Archivos de GNOME: el mismo programa que sale allí con la barra
// espaciadora. Enseña un fichero, y no una lista.
const (
	sushiNombre = "org.gnome.NautilusPreviewer"
	sushiRuta   = dbus.ObjectPath("/org/gnome/NautilusPreviewer")
	sushiMetodo = sushiNombre + "2.ShowFile"
)

// haySushi se pregunta una vez, y contesta el propio bus y no Sushi: por eso se puede esperar
// en el hilo de la interfaz, y muy poco.
var haySushi = sync.OnceValue(func() bool {
	conn, err := dbus.SessionBus()
	return err == nil && sushiInstalado(conn)
})

func hayVistaRapida() bool { return haySushi() }

func sushiInstalado(conn *dbus.Conn) bool {
	r := make(chan *dbus.Call, 1)
	conn.BusObject().Go("org.freedesktop.DBus.ListActivatableNames", 0, r)
	select {
	case c := <-r:
		var nombres []string
		return c.Store(&nombres) == nil && slices.Contains(nombres, sushiNombre)
	case <-time.After(200 * time.Millisecond):
		return false
	}
}

func vistaRapida(rutas []string, cual int) error {
	if !hayVistaRapida() {
		return ErrNoDisponible
	}
	conn, err := dbus.SessionBus()
	if err != nil {
		return ErrNoDisponible
	}
	// Arrancar Sushi puede tardar, y esto se llama desde la interfaz.
	go func() { _ = abrirSushi(conn, rutas[cual]) }()
	return nil
}

// abrirSushi pasa la ventana vacía: la de Fyne no se conoce aquí, y Sushi entonces se
// centra. `true` es que la segunda vez, con el mismo fichero, lo cierre, como en Archivos.
func abrirSushi(conn *dbus.Conn, ruta string) error {
	uri := (&url.URL{Scheme: "file", Path: ruta}).String()
	o := conn.Object(sushiNombre, sushiRuta)
	ctx, parar := context.WithTimeout(context.Background(), 10*time.Second) // lo que tarda en arrancar
	defer parar()
	// Desde GNOME 50 lleva además la ficha de activación; antes, tres argumentos.
	err := o.CallWithContext(ctx, sushiMetodo, 0, uri, "", true, "").Err
	var e dbus.Error
	if errors.As(err, &e) && e.Name == "org.freedesktop.DBus.Error.InvalidArgs" {
		err = o.CallWithContext(ctx, sushiMetodo, 0, uri, "", true).Err
	}
	return err
}
