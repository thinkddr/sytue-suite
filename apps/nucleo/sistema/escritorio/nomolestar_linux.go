// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"context"
	"os/exec"
	"sync"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
)

var (
	silencio       atomic.Bool
	seguirSilencio = sync.OnceFunc(func() {
		go func() {
			if conn, err := dbus.SessionBus(); err == nil {
				vigilarSilencio(conn)
			}
		}()
	})
)

// noMolestar contesta con lo último que se sabe: se pregunta en el hilo de la interfaz, al
// llegar una llamada. La primera vez empieza a escuchar, así que quien vaya a preguntarlo lo
// pregunta también al arrancar.
func noMolestar() bool {
	seguirSilencio()
	return silencio.Load()
}

// vigilarSilencio pregunta ahora y cada vez que el escritorio avisa de un cambio, lo que dure
// la conexión. Lo que diga la señal no se cree: solo dice que hay que volver a preguntar.
func vigilarSilencio(conn *dbus.Conn) {
	c := make(chan *dbus.Signal, 16)
	conn.Signal(c)
	_ = conn.AddMatchSignal(dbus.WithMatchObjectPath(avisosRuta), dbus.WithMatchInterface(propiedadesI), dbus.WithMatchMember("PropertiesChanged"))
	_ = conn.AddMatchSignal(dbus.WithMatchInterface(dconfEscritor), dbus.WithMatchMember("Notify"))
	inhibido, gnome := inhibidos(conn), avisosDeGNOME()
	silencio.Store(silencioPedido(inhibido, gnome))
	for s := range c {
		switch {
		case s.Path == avisosRuta && s.Name == propiedadesI+".PropertiesChanged":
			inhibido = inhibidos(conn)
		case s.Name == dconfEscritor+".Notify" && tocaAvisosDeGNOME(s):
			gnome = avisosDeGNOME()
		default:
			continue
		}
		silencio.Store(silencioPedido(inhibido, gnome))
	}
}

const dconfEscritor = "ca.desrt.dconf.Writer"

func tocaAvisosDeGNOME(s *dbus.Signal) bool {
	if len(s.Body) < 2 {
		return false
	}
	prefijo, _ := s.Body[0].(string)
	cambios, _ := s.Body[1].([]string)
	return dconfToca(claveAvisosGNOME, prefijo, cambios)
}

// inhibidos es el No molestar de Plasma. Solo su servidor tiene esa propiedad.
func inhibidos(conn *dbus.Conn) bool {
	si, _ := propiedad(conn.Object(avisosNombre, avisosRuta), avisosNombre, "Inhibited").Value().(bool)
	return si
}

func avisosDeGNOME() string {
	ctx, parar := context.WithTimeout(context.Background(), plazoBus)
	defer parar()
	salida, _ := exec.CommandContext(ctx, "gsettings", "get", "org.gnome.desktop.notifications", "show-banners").Output()
	return string(salida)
}
