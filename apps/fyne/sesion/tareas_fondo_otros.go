// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android

package sesion

import (
	"errors"
	"log/slog"
	"os"
	"runtime"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

var programarFondoMu sync.Mutex

// programarTareaEnFondo programa (o quita) el despertar periódico de la app con ella
// cerrada: en iOS lo hace la tarea de refresco del sistema (fondo.go); en macOS, Linux y
// Windows el programador nativo del usuario (LaunchAgent/SMAppService, temporizador de
// systemd o Programador de tareas de Windows). Corre fuera del hilo de la interfaz y de
// uno en uno para que encender y apagar seguido no se cruce.
func programarTareaEnFondo(id, nombre, producto string, activa, _ bool) {
	if runtime.GOOS == "ios" || producto == "" || id == "" {
		return
	}
	if !activa && !escritorio.TareaEnFondoProgramada(id) {
		return
	}
	go func() {
		programarFondoMu.Lock()
		defer programarFondoMu.Unlock()
		exe, err := os.Executable()
		if err != nil || exe == "" {
			return
		}
		if err := escritorio.ProgramarTareaEnFondo(id, nombre, exe, activa); err != nil && !errors.Is(err, escritorio.ErrNoDisponible) {
			slog.Info("sesion: la tarea en segundo plano no se ha podido programar", "producto", producto, "activa", activa, "error", err)
		}
	}()
}

func tareaEnFondoDisponible() bool {
	if runtime.GOOS == "ios" {
		return true
	}
	return escritorio.TareaEnFondoDisponible()
}
