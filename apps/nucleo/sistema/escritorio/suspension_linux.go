// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"sync"

	"github.com/godbus/dbus/v5"
)

// alSuceso escucha dos buses:
//
//   - El del sistema: `PrepareForSleep` de logind, con `true` justo antes de dormir y `false`
//     al despertar.
//   - El de sesión: `ActiveChanged` del salvapantallas de GNOME y del de Plasma, que es la
//     pantalla de bloqueo de los dos. Las señales `Lock` y `Unlock` de logind no sirven: son
//     la ORDEN de bloquear, y con «Bloquear» del menú no se mandan.
//
// Cada uno por su conexión, que se cierra al dejar de escuchar. Con uno que falte vale el
// otro.
func alSuceso(f func(SucesoEquipo)) (parar func(), err error) {
	var conexiones []*dbus.Conn
	escuchar := func(conn *dbus.Conn, err error, reglas ...[]dbus.MatchOption) {
		if err != nil {
			return
		}
		for _, r := range reglas {
			if conn.AddMatchSignal(r...) != nil {
				_ = conn.Close()
				return
			}
		}
		// Un canal por conexión: godbus lo cierra con ella, y ahí acaba la rutina.
		c := make(chan *dbus.Signal, 16)
		conn.Signal(c)
		conexiones = append(conexiones, conn)
		go func() {
			bloqueada := false
			for s := range c {
				if que, ok := sucesoDe(s, &bloqueada); ok {
					f(que)
				}
			}
		}()
	}
	sistema, err := dbus.ConnectSystemBus()
	escuchar(sistema, err, []dbus.MatchOption{
		dbus.WithMatchSender(logindNombre), dbus.WithMatchInterface(logindNombre + ".Manager"), dbus.WithMatchMember("PrepareForSleep"),
	})
	sesion, err := dbus.ConnectSessionBus()
	escuchar(sesion, err, bloqueoDe("org.gnome.ScreenSaver"), bloqueoDe("org.freedesktop.ScreenSaver"))
	if len(conexiones) == 0 {
		return nil, ErrNoDisponible
	}
	return sync.OnceFunc(func() {
		for _, conn := range conexiones {
			_ = conn.Close()
		}
	}), nil
}

const logindNombre = "org.freedesktop.login1"

func bloqueoDe(nombre string) []dbus.MatchOption {
	return []dbus.MatchOption{dbus.WithMatchSender(nombre), dbus.WithMatchInterface(nombre), dbus.WithMatchMember("ActiveChanged")}
}

// sucesoDe lee la señal. Plasma manda la de bloqueo desde dos rutas a la vez: cuenta la que
// cambia algo.
func sucesoDe(s *dbus.Signal, bloqueada *bool) (SucesoEquipo, bool) {
	if s == nil || len(s.Body) == 0 {
		return 0, false
	}
	si, es := s.Body[0].(bool)
	switch {
	case !es:
	case s.Name == logindNombre+".Manager.PrepareForSleep":
		if si {
			return Suspende, true
		}
		return Reanuda, true
	case (s.Name == "org.gnome.ScreenSaver.ActiveChanged" || s.Name == "org.freedesktop.ScreenSaver.ActiveChanged") && si != *bloqueada:
		*bloqueada = si
		if si {
			return Bloquea, true
		}
		return Desbloquea, true
	}
	return 0, false
}
