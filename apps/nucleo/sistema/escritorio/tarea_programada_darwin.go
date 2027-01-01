// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && !tienda

package escritorio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const plazoOrdenProgramador = 15 * time.Second

// ejecutarLaunchctl ejecuta `launchctl` con un plazo acotado; las pruebas lo sustituyen.
var ejecutarLaunchctl = func(ctx context.Context, args ...string) error {
	return exec.CommandContext(ctx, "launchctl", args...).Run() //nolint:gosec // orden fija de launchd del sistema
}

func rutaTareaLaunchd(id string) (string, error) {
	casa, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(casa, "Library", "LaunchAgents", etiquetaTareaLaunchd(id)+".plist"), nil
}

func dominioLaunchd() string { return fmt.Sprintf("gui/%d", os.Getuid()) }

func tareaEnFondoDisponible() bool { return true }

func tareaEnFondoUsaBandeja(string) bool { return false }

func tareaEnFondoProgramada(id string) bool {
	ruta, err := rutaTareaLaunchd(id)
	if err != nil {
		return false
	}
	_, err = os.Stat(ruta)
	return err == nil
}

func programarTareaEnFondo(id, _, exe string, activa bool) error {
	ruta, err := rutaTareaLaunchd(id)
	if err != nil {
		return err
	}
	dom := dominioLaunchd()
	servicio := dom + "/" + etiquetaTareaLaunchd(id)
	ctx, fin := context.WithTimeout(context.Background(), plazoOrdenProgramador)
	defer fin()

	if !activa {
		if _, err := os.Stat(ruta); errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		_ = ejecutarLaunchctl(ctx, "bootout", servicio)
		if err := os.Remove(ruta); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}

	contenido := []byte(agenteTareaLaunchd(id, exe, int(PeriodoTareaProgramada/time.Second)))
	if actual, err := os.ReadFile(ruta); err == nil && bytes.Equal(actual, contenido) { //nolint:gosec // ruta derivada del id validado y HOME
		if ejecutarLaunchctl(ctx, "print", servicio) == nil {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(ruta, contenido, 0o644); err != nil { //nolint:gosec // lo lee launchd del usuario, no es secreto
		return err
	}
	_ = ejecutarLaunchctl(ctx, "bootout", servicio)
	return ejecutarLaunchctl(ctx, "bootstrap", dom, ruta)
}
