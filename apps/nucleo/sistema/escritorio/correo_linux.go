// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Lo hace `xdg-settings` y no `xdg-mime`: en KDE, el programa de correo se apunta además en
// su propia configuración.
func enlacesDeCorreo(id string) (bool, error) {
	if !candidataDeCorreo(id) {
		return false, ErrNoDisponible
	}
	r, err := xdgSettings("check", id)
	return r == "yes", err
}

func pedirEnlacesDeCorreo(id, _ string) error {
	if !candidataDeCorreo(id) {
		return ErrNoDisponible
	}
	_, err := xdgSettings("set", id)
	return err
}

func candidataDeCorreo(id string) bool {
	if _, err := exec.LookPath("xdg-settings"); err != nil {
		return false // tampoco está dentro de Flatpak
	}
	casa, _ := os.UserHomeDir()
	for _, d := range carpetasDeDatos(os.Getenv, casa) {
		// La primera que lo tenga tapa a las demás.
		if b, err := os.ReadFile(filepath.Join(d, "applications", id+".desktop")); err == nil { //nolint:gosec // G304: las carpetas de datos de la persona y el identificador de esta app
			return ofreceCorreo(string(b))
		}
	}
	return false
}

func xdgSettings(orden, id string) (string, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	r, err := exec.CommandContext(ctx, "xdg-settings", orden, "default-url-scheme-handler", "mailto", id+".desktop").Output() //nolint:gosec // G204: programa fijo y el identificador de esta app
	if err != nil {
		return "", fmt.Errorf("escritorio: xdg-settings %s: %w", orden, err)
	}
	return strings.TrimSpace(string(r)), nil
}
