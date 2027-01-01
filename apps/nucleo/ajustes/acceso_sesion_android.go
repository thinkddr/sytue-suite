// SPDX-License-Identifier: Apache-2.0
//go:build android

package ajustes

import (
	"context"
	"os"
	"sync/atomic"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

var trabajoProtocoloConocido atomic.Bool

var trabajoAndroid = clienteTrabajoBroker{
	disponible: func() (bool, error) {
		if trabajoProtocoloConocido.Load() {
			return true, nil
		}
		ok, broker, err := estadoTrabajoAndroid(sistema.SesionAndroidHabilitada, sistema.CapacidadTrabajoSesionAndroid)
		if err != nil || !broker {
			return false, err
		}
		if ok {
			trabajoProtocoloConocido.Store(true)
		}
		return ok, nil
	},
	pedir: func(ctx context.Context, accion, datos string) (string, error) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return sistema.TrabajoSesionAndroid(accion, datos)
	},
}

// EstadoTrabajoSesionCompartido never treats a failed new broker as an old one.
// With Android shared session disabled (`runtime_enabled: false`), each app runs
// with an isolated single-UID session and its local witness/flock locks are
// authoritative.
func EstadoTrabajoSesionCompartido() (bool, error) {
	disponible, _, err := estadoTrabajoAndroid(sistema.SesionAndroidHabilitada, sistema.CapacidadTrabajoSesionAndroid)
	return disponible, err
}

func clienteTrabajoPlataforma() (*clienteTrabajoBroker, bool) {
	if activa, err := sistema.SesionAndroidHabilitada(); err == nil && !activa {
		return nil, false
	}
	return &trabajoAndroid, true
}
func descriptorTrabajoPlataforma(ctx context.Context, datos string) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fd, err := sistema.CerrojoTrabajoSesionAndroid(datos)
	if err != nil {
		return nil, err
	}
	if fd < 0 {
		return nil, ErrProtocoloTrabajoSesion
	}
	file := os.NewFile(uintptr(fd), "sytue-session-private-work")
	if err := ctx.Err(); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}
