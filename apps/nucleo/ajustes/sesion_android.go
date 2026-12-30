// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build android

package ajustes

import (
	"encoding/json"
	"errors"
	"os"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

func estadoPlataforma(e Estado) Estado {
	habilitada, err := sistema.SesionAndroidHabilitada()
	if err == nil && !habilitada {
		return e
	}
	var estado struct {
		Generacion       string `json:"generacion"`
		MarcaWidgets     string `json:"marca_widgets"`
		Bloqueo          bool   `json:"bloqueo"`
		DriveDesactivado bool   `json:"drive_sistema_desactivado"`
	}
	texto, errEstado := sistema.EstadoSesionAndroid()
	if err != nil || errEstado != nil || json.Unmarshal([]byte(texto), &estado) != nil {
		e.Sesion, e.Bloqueo, e.DriveSistemaDesactivado = "", true, true
		e.Epoca, e.EpocaConfirmada = "", ""
		return e
	}
	e.Sesion, e.Bloqueo, e.DriveSistemaDesactivado = estado.Generacion, estado.Bloqueo, estado.DriveDesactivado
	// Con el broker, la época de los widgets es la suya: `marca_widgets` es
	// SHA-256("sytue-widgets\0" ‖ época del broker), que solo cambia con otra identidad, el
	// bloqueo o una revocación. Es lo que compara Widgets.java, que no ve la
	// `sesion.epoca` de cada app. El broker es la verdad: queda confirmada con su
	// generación. Un broker anterior, sin la marca, deja la época vacía y nada se publica.
	e.Epoca, e.EpocaConfirmada = estado.MarcaWidgets, estado.Generacion
	return e
}

// huboCuenta le pregunta al broker, que es quien guarda la sesión de toda la suite: su
// generación no sirve, porque la tiene desde que existe. Un broker de una versión anterior
// no lo dice, y entonces —como con cualquier fallo— se da por que sí la hubo: la app abre
// con cuenta, y su página ofrece seguir sin ella.
func huboCuenta(e Estado) bool {
	if habilitada, err := sistema.SesionAndroidHabilitada(); err == nil && !habilitada {
		return e.Sesion != ""
	}
	texto, err := sistema.EstadoSesionAndroid()
	return err != nil || cuentaEnBroker(texto)
}

func abrirCerrojoSesion() (*os.File, bool, error) {
	habilitada, err := sistema.SesionAndroidHabilitada()
	if err != nil || !habilitada {
		return nil, habilitada, err
	}
	fd, err := sistema.CerrojoSesionAndroid()
	if err != nil {
		return nil, true, err
	}
	if fd < 0 {
		return nil, true, errors.New("ajustes: Android no ha dado el cerrojo de sesión")
	}
	return os.NewFile(uintptr(fd), "sytue-session-lock"), true, nil
}
