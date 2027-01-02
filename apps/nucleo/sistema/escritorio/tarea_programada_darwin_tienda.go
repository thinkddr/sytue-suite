// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && tienda

package escritorio

// En la Mac App Store el App Sandbox impide escribir ni cargar LaunchAgents: la app usa
// SMAppService (AlIniciarSesion) para arrancar al entrar y permanece residente en la
// barra de menús mientras la copia esté activa.

func tareaEnFondoDisponible() bool { return true }

func tareaEnFondoUsaBandeja(string) bool { return true }

func tareaEnFondoProgramada(id string) bool { return ArrancaAlIniciarSesion(id) }

func programarTareaEnFondo(id, nombre, exe string, activa bool) error {
	if !hayPaquete() {
		return ErrNoDisponible
	}
	if ArrancaAlIniciarSesion(id) == activa {
		return nil
	}
	return AlIniciarSesion(id, nombre, exe, activa)
}
