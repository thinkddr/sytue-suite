// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

package escritorio

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

const plazoOrdenSchtasks = 20 * time.Second

// ejecutarSchtasks invoca `schtasks.exe` sin abrir ventana de consola; las pruebas lo sustituyen.
var ejecutarSchtasks = func(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "schtasks.exe", args...) //nolint:gosec // herramienta fija del Programador de tareas de Windows
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func nombreTareaWindows(id string) string { return `\Sytue\` + id + `-copia` }

func rutaMarcaTareaWindows(id string) (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "sytue", id+"-tarea.txt"), nil
}

func tareaEnFondoDisponible() bool { return true }

func tareaEnFondoUsaBandeja(string) bool { return false }

func tareaEnFondoProgramada(id string) bool {
	marca, err := rutaMarcaTareaWindows(id)
	if err != nil {
		return false
	}
	_, err = os.Stat(marca)
	return err == nil
}

func programarTareaEnFondo(id, nombre, exe string, activa bool) error {
	marca, err := rutaMarcaTareaWindows(id)
	if err != nil {
		return err
	}
	tarea := nombreTareaWindows(id)
	ctx, fin := context.WithTimeout(context.Background(), plazoOrdenSchtasks)
	defer fin()

	if !activa {
		if _, err := os.Stat(marca); errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		_ = ejecutarSchtasks(ctx, "/Delete", "/F", "/TN", tarea)
		if err := os.Remove(marca); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}

	if actual, err := os.ReadFile(marca); err == nil && bytes.Equal(actual, []byte(exe)) { //nolint:gosec // marca interna del usuario
		if ejecutarSchtasks(ctx, "/Query", "/TN", tarea) == nil {
			return nil
		}
	}

	tmp, err := os.CreateTemp("", "sytue-tarea-*.xml")
	if err != nil {
		return err
	}
	rutaXML := tmp.Name()
	defer func() { _ = os.Remove(rutaXML) }()
	datos := codificarUTF16LE(xmlTareaWindows(nombre, exe, PeriodoTareaProgramada))
	if _, err := tmp.Write(datos); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := ejecutarSchtasks(ctx, "/Create", "/F", "/TN", tarea, "/XML", rutaXML); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(marca), 0o700); err != nil {
		return err
	}
	return os.WriteFile(marca, []byte(exe), 0o600)
}
