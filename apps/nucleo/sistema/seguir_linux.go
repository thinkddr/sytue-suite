// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package sistema

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	portalNombre  = "org.freedesktop.portal.Desktop"
	portalAjustes = "org.freedesktop.portal.Settings"
)

// alCambiarAjustes escucha al portal de ajustes, que avisa de los de GNOME y de los de Plasma.
// La conexión es propia, y cerrarla es dejar de escuchar. Sin portal no llega nada, y los
// ajustes se quedan como al abrir la app.
func alCambiarAjustes(f func()) (parar func(), err error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	if err := conn.AddMatchSignal(dbus.WithMatchSender(portalNombre), dbus.WithMatchInterface(portalAjustes), dbus.WithMatchMember("SettingChanged")); err != nil {
		_ = conn.Close()
		return nil, err
	}
	c := make(chan *dbus.Signal, 16)
	conn.Signal(c)
	go func() {
		for s := range c { // godbus lo cierra con la conexión
			if s.Name != portalAjustes+".SettingChanged" || len(s.Body) < 2 {
				continue
			}
			espacio, _ := s.Body[0].(string)
			clave, _ := s.Body[1].(string)
			if ajusteSeguido(espacio, clave) {
				f()
			}
		}
	}()
	return sync.OnceFunc(func() { _ = conn.Close() }), nil
}

// escalaTexto es el `text-scaling-factor` de GNOME: el «Texto grande» de Accesibilidad y el
// tamaño de Retoques. Se pregunta antes de crear la ventana, así que se espera poco.
func escalaTexto() float32 {
	if textoYaEscalado(os.Getenv("FYNE_PLATFORM"), os.Getenv("WAYLAND_DISPLAY"), os.Getenv("DISPLAY"), os.Getenv("XDG_CURRENT_DESKTOP")) {
		return 1
	}
	if conn, err := dbus.SessionBus(); err == nil {
		if v, ok := escalaDelPortal(conn); ok {
			return v
		}
	}
	// Un portal anterior al método que se usa aquí, o ninguno.
	ctx, parar := context.WithTimeout(context.Background(), time.Second)
	defer parar()
	salida, _ := exec.CommandContext(ctx, "gsettings", "get", "org.gnome.desktop.interface", "text-scaling-factor").Output()
	v, err := strconv.ParseFloat(strings.TrimSpace(string(salida)), 32)
	if err != nil {
		return 1
	}
	return float32(v)
}

func escalaDelPortal(conn *dbus.Conn) (float32, bool) {
	ctx, parar := context.WithTimeout(context.Background(), time.Second)
	defer parar()
	var v dbus.Variant
	err := conn.Object(portalNombre, "/org/freedesktop/portal/desktop").
		CallWithContext(ctx, portalAjustes+".ReadOne", 0, "org.gnome.desktop.interface", "text-scaling-factor").Store(&v)
	n, ok := v.Value().(float64)
	return float32(n), err == nil && ok
}
