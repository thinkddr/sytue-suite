// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"errors"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
)

// El aviso de Linux va por `org.freedesktop.Notifications` a mano, y no por el
// `SendNotification` de Fyne, por una sola razón: Fyne no pide la acción «default», y
// sin ella pulsar el aviso no hace nada. Con ella, el servidor de avisos (GNOME, Plasma,
// dunst…) manda `ActionInvoked` al pulsarlo, y la suite lleva a donde el aviso dice.

const (
	avisosNombre = "org.freedesktop.Notifications"
	avisosRuta   = dbus.ObjectPath("/org/freedesktop/Notifications")
)

var (
	avisosMu sync.Mutex
	// avisosPuestos es qué hacer con cada aviso vivo, por el número que le dio el servidor.
	// Se borra al cerrarse, pulsado o no.
	avisosPuestos = map[uint32]Aviso{}
	// avisosNumero es el número de cada aviso con clave, para sustituirlo o cerrarlo.
	avisosNumero = map[string]uint32{}
	// escuchando son las conexiones que ya tienen su rutina de señales.
	escuchando = map[*dbus.Conn]bool{}
)

func avisar(a Aviso) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return err
	}
	return avisarPor(conn, a)
}

// avisarPor elige el camino. Los dos primeros devuelven el clic aunque la app se haya
// cerrado; el último, solo mientras vive el proceso que avisó, pero en Plasma deja contestar
// en el propio aviso (avisos_freedesktop.go).
//
//  1. GNOME: `org.gtk.Notifications` (avisos_gtk_linux.go).
//  2. El portal de avisos, si sabe de qué app es esta conexión: Plasma, y cualquier
//     escritorio con un xdg-desktop-portal que los atienda (avisos_portal_linux.go).
//  3. `org.freedesktop.Notifications`, que tiene todo escritorio con avisos.
func avisarPor(conn *dbus.Conn, a Aviso) error {
	a.Acciones = accionesOfrecidas(a.Acciones)
	if a.ID != "" && a.Esquema != "" {
		hay := escritorioDeAvisos{gtk: hayGtk(conn), portal: portalConoceLaApp(conn, a.ID)}
		if _, contestar := accionContestada(a.Acciones); contestar {
			_, hay.texto = capacidades(conn)
		}
		switch hay.camino(a.Acciones) {
		case porGtk:
			return avisarGtk(conn, a)
		case porPortal:
			return avisarPortal(conn, a)
		case porFreedesktop:
		}
	}
	return avisarEn(conn, a)
}

func avisarEn(conn *dbus.Conn, a Aviso) error {
	if err := escucharAvisos(conn); err != nil {
		return err
	}
	botones, texto := false, false
	if len(a.Acciones) > 0 {
		botones, texto = capacidades(conn)
	}
	// `desktop-entry` es lo que usa el servidor para el icono y para agrupar: el .desktop
	// que `fyne package` llama como el identificador.
	pistas := map[string]dbus.Variant{"desktop-entry": dbus.MakeVariant(a.ID)}
	if x, ok := accionContestada(a.Acciones); ok && texto && x.Sugerencia != "" {
		pistas["x-kde-reply-placeholder-text"] = dbus.MakeVariant(x.Sugerencia)
	}
	// Con el cerrojo puesto hasta apuntarlo: el clic llega por otra rutina y podría
	// adelantarse.
	avisosMu.Lock()
	defer avisosMu.Unlock()
	var n uint32
	err := llamar(conn.Object(avisosNombre, avisosRuta), avisosNombre+".Notify",
		a.Nombre, avisosNumero[a.Clave], "", a.Titulo, a.Cuerpo, accionesFreedesktop(a.Nombre, a.Acciones, botones, texto),
		pistas, int32(-1)).Store(&n)
	if err != nil {
		return err
	}
	avisosPuestos[n] = a
	if a.Clave != "" {
		avisosNumero[a.Clave] = n
	}
	return nil
}

// retirar los quita por el camino por el que salieron. Uno de freedesktop solo se puede
// quitar desde el proceso que lo puso: su número no lo sabe nadie más.
func retirar(id string, claves []string) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return err
	}
	return retirarPor(conn, id, claves)
}

func retirarPor(conn *dbus.Conn, id string, claves []string) error {
	gtk := hayGtk(conn)
	portal := !gtk && portalConoceLaApp(conn, id)
	var errs []error
	for _, c := range claves {
		avisosMu.Lock()
		n, propio := avisosNumero[c]
		delete(avisosNumero, c)
		avisosMu.Unlock()
		switch {
		case propio:
			errs = append(errs, llamar(conn.Object(avisosNombre, avisosRuta), avisosNombre+".CloseNotification", n).Err)
		case gtk:
			errs = append(errs, llamar(conn.Object(gtkNombre, gtkRuta), gtkNombre+".RemoveNotification", id, c).Err)
		case portal:
			errs = append(errs, llamar(conn.Object(portalNombre, portalRuta), portalAvisos+".RemoveNotification", c).Err)
		}
	}
	return errors.Join(errs...)
}

// Ningún escritorio de Linux guarda avisos para más tarde.
func programar(Programado) error { return ErrNoDisponible }

func desprogramar(string, []string) error { return ErrNoDisponible }

func permisoDeAvisos() Permiso { return PermisoDesconocido }

func abrirAjustesDeAvisos(string) error { return ErrNoDisponible }

// escucharAvisos se suscribe UNA vez por conexión a las señales que importan.
func escucharAvisos(conn *dbus.Conn) error {
	avisosMu.Lock()
	defer avisosMu.Unlock()
	if escuchando[conn] {
		return nil
	}
	for _, miembro := range []string{"ActionInvoked", "NotificationReplied", "NotificationClosed"} {
		if err := conn.AddMatchSignal(dbus.WithMatchInterface(avisosNombre), dbus.WithMatchMember(miembro)); err != nil {
			return err
		}
	}
	senales := make(chan *dbus.Signal, 16)
	conn.Signal(senales)
	escuchando[conn] = true
	go func() {
		for s := range senales {
			atenderAviso(conn, s)
		}
	}()
	return nil
}

// atenderAviso lleva a cabo un clic, un botón o una respuesta, o se olvida de un aviso
// cerrado. Una respuesta se manda en nombre de la persona, así que solo se atiende al
// servidor de avisos: a otro programa le bastaría con acertar el número.
func atenderAviso(conn *dbus.Conn, s *dbus.Signal) {
	if s == nil || s.Path != avisosRuta || len(s.Body) < 2 {
		return
	}
	suceso, _ := strings.CutPrefix(s.Name, avisosNombre+".")
	switch suceso {
	case "ActionInvoked", "NotificationReplied", "NotificationClosed":
	default: // por esta conexión pasan más señales, y Plasma manda `ActivationToken` antes del clic
		return
	}
	if s.Sender != duenoDe(conn, avisosNombre) {
		return
	}
	n, _ := s.Body[0].(uint32)
	dicho, _ := s.Body[1].(string)
	avisosMu.Lock()
	a := avisosPuestos[n]
	delete(avisosPuestos, n)
	if avisosNumero[a.Clave] == n {
		delete(avisosNumero, a.Clave)
	}
	avisosMu.Unlock()
	switch suceso {
	case "ActionInvoked":
		if x, ok := accionDe(a.Acciones, dicho); ok && a.AlActuar != nil {
			a.AlActuar(x.ID, "")
		} else if dicho == accionDefecto && a.AlPulsar != nil {
			a.AlPulsar()
		}
	case "NotificationReplied":
		if x, ok := accionContestada(a.Acciones); ok && a.AlActuar != nil {
			a.AlActuar(x.ID, respuestaAcotada(dicho))
		}
	}
}
