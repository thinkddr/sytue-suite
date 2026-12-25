// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"sync"

	"github.com/godbus/dbus/v5"
)

var (
	lanzadorMu sync.Mutex
	// enLanzador es lo último que enseña el icono de cada app.
	enLanzador = map[string]lanzador{}
)

func insignia(id string, n int) error {
	return pintarLanzador(id, func(l lanzador) lanzador { return l.conNumero(n) })
}

// pintarLanzador emite LauncherEntry.Update. Va por la conexión COMPARTIDA del proceso y no
// por una propia a propósito: Plasma borra el número cuando desaparece quien lo emitió, así
// que una conexión que se cierra al volver dejaría la insignia puesta un instante.
//
// La app se nombra por su .desktop, que `fyne package` llama como el identificador.
func pintarLanzador(id string, cambio func(lanzador) lanzador) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return err // sin bus de sesión no hay lanzador que lo lea; quien llama lo ignora
	}
	// Con el cerrojo hasta emitir: el último en llegar al lanzador tiene que ser el último.
	lanzadorMu.Lock()
	defer lanzadorMu.Unlock()
	l := cambio(enLanzador[id])
	enLanzador[id] = l
	return conn.Emit("/eu/sytue/insignia", "com.canonical.Unity.LauncherEntry.Update",
		"application://"+id+".desktop", variantes(l.propiedades()))
}

// hayBandeja pregunta si está el StatusNotifierWatcher, que es quien recoge los iconos de
// la bandeja. Lo ponen Plasma, XFCE y la extensión AppIndicator del GNOME de Ubuntu; el
// GNOME de serie, no.
func hayBandeja() bool {
	conn, err := dbus.SessionBus()
	return err == nil && hayBandejaEn(conn)
}

func hayBandejaEn(conn *dbus.Conn) bool { return tieneDueno(conn, "org.kde.StatusNotifierWatcher") }
