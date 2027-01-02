// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const plazoOrdenSystemd = 15 * time.Second

// ejecutarSystemctl ejecuta `systemctl --user`; las pruebas lo sustituyen.
var ejecutarSystemctl = func(ctx context.Context, args ...string) error {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return err
	}
	completos := append([]string{"--user"}, args...)
	return exec.CommandContext(ctx, "systemctl", completos...).Run() //nolint:gosec // orden fija de systemd del usuario
}

// dentroDeSandboxLinux detecta Flatpak o Snap, donde las unidades de systemd del host no
// se gestionan desde dentro del contenedor.
var dentroDeSandboxLinux = func() bool {
	if _, err := os.Stat("/.flatpak-info"); err == nil {
		return true
	}
	return os.Getenv("SNAP") != ""
}

func rutasSystemdTarea(id string) (svc, tmr string, err error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", "", err
	}
	dir := filepath.Join(config, "systemd", "user")
	base := nombreUnidadSystemd(id)
	return filepath.Join(dir, base+".service"), filepath.Join(dir, base+".timer"), nil
}

func tareaEnFondoDisponible() bool { return true }

func tareaEnFondoUsaBandeja(id string) bool {
	return dentroDeSandboxLinux() || (id != "" && ArrancaAlIniciarSesion(id))
}

func tareaEnFondoProgramada(id string) bool {
	if _, tmr, err := rutasSystemdTarea(id); err == nil {
		if _, err := os.Stat(tmr); err == nil {
			return true
		}
	}
	return ArrancaAlIniciarSesion(id)
}

func programarTareaEnFondo(id, nombre, exe string, activa bool) error {
	svc, tmr, err := rutasSystemdTarea(id)
	if err != nil {
		return err
	}
	unidadTimer := nombreUnidadSystemd(id) + ".timer"
	ctx, fin := context.WithTimeout(context.Background(), plazoOrdenSystemd)
	defer fin()

	if !activa {
		_ = AlIniciarSesion(id, nombre, exe, false)
		_, errSvc := os.Stat(svc)
		_, errTmr := os.Stat(tmr)
		if errors.Is(errSvc, fs.ErrNotExist) && errors.Is(errTmr, fs.ErrNotExist) {
			return nil
		}
		_ = ejecutarSystemctl(ctx, "disable", "--now", unidadTimer)
		_ = os.Remove(tmr)
		_ = os.Remove(svc)
		_ = ejecutarSystemctl(ctx, "daemon-reload")
		return nil
	}

	if dentroDeSandboxLinux() {
		return AlIniciarSesion(id, nombre, exe, true)
	}

	cuerpoSvc, cuerpoTmr := unidadSystemdTarea(nombre, exe, PeriodoTareaProgramada)
	bSvc, bTmr := []byte(cuerpoSvc), []byte(cuerpoTmr)
	actualSvc, errSvc := os.ReadFile(svc) //nolint:gosec // ruta derivada del id validado y XDG_CONFIG_HOME
	actualTmr, errTmr := os.ReadFile(tmr) //nolint:gosec // ruta derivada del id validado y XDG_CONFIG_HOME
	if errSvc == nil && errTmr == nil && bytes.Equal(actualSvc, bSvc) && bytes.Equal(actualTmr, bTmr) {
		if ejecutarSystemctl(ctx, "is-enabled", "--quiet", unidadTimer) == nil {
			_ = AlIniciarSesion(id, nombre, exe, false)
			return nil
		}
	}

	if err := os.MkdirAll(filepath.Dir(svc), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(svc, bSvc, 0o644); err != nil { //nolint:gosec // unidad de systemd del usuario
		return err
	}
	if err := os.WriteFile(tmr, bTmr, 0o644); err != nil { //nolint:gosec // temporizador de systemd del usuario
		_ = os.Remove(svc)
		return err
	}
	if err := ejecutarSystemctl(ctx, "daemon-reload"); err != nil {
		_ = os.Remove(tmr)
		_ = os.Remove(svc)
		return AlIniciarSesion(id, nombre, exe, true)
	}
	if err := ejecutarSystemctl(ctx, "enable", "--now", unidadTimer); err != nil {
		_ = os.Remove(tmr)
		_ = os.Remove(svc)
		_ = ejecutarSystemctl(ctx, "daemon-reload")
		return AlIniciarSesion(id, nombre, exe, true)
	}
	_ = AlIniciarSesion(id, nombre, exe, false)
	return nil
}
