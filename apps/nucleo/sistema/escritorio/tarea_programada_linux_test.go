// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestProgramarTareaEnFondoLinux prueba alta, idempotencia, baja y respaldo a XDG
// autostart cuando `systemctl --user` no está disponible o corre dentro de Flatpak/Snap.
func TestProgramarTareaEnFondoLinux(t *testing.T) {
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, ".config"))

	antesRun, antesSandbox := ejecutarSystemctl, dentroDeSandboxLinux
	t.Cleanup(func() { ejecutarSystemctl, dentroDeSandboxLinux = antesRun, antesSandbox })
	dentroDeSandboxLinux = func() bool { return false }

	var ordenes []string
	habilitado := false
	var falloSystemctl error
	ejecutarSystemctl = func(_ context.Context, args ...string) error {
		ordenes = append(ordenes, strings.Join(args, " "))
		if falloSystemctl != nil {
			return falloSystemctl
		}
		switch args[0] {
		case "is-enabled":
			if !habilitado {
				return errors.New("disabled")
			}
		case "enable":
			habilitado = true
		case "disable":
			habilitado = false
		}
		return nil
	}

	const id = "eu.sytue.photos"
	if !TareaEnFondoDisponible() || TareaEnFondoProgramada(id) || TareaEnFondoUsaBandeja(id) {
		t.Fatalf("estado inicial inesperado: disp=%v prog=%v bandeja=%v", TareaEnFondoDisponible(), TareaEnFondoProgramada(id), TareaEnFondoUsaBandeja(id))
	}

	// Apagar cuando no está programada no lanza systemctl.
	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, false); err != nil {
		t.Fatal(err)
	}
	if len(ordenes) != 0 {
		t.Fatalf("desactivar sin instalar lanzó órdenes: %v", ordenes)
	}

	// Activar crea .service y .timer y los habilita.
	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, true); err != nil {
		t.Fatal(err)
	}
	if !TareaEnFondoProgramada(id) || TareaEnFondoUsaBandeja(id) {
		t.Fatalf("tras activar con systemd: prog=%v bandeja=%v", TareaEnFondoProgramada(id), TareaEnFondoUsaBandeja(id))
	}
	if !slices.Contains(ordenes, "daemon-reload") || !slices.Contains(ordenes, "enable --now eu.sytue.photos-copia.timer") {
		t.Fatalf("órdenes systemd inesperadas: %v", ordenes)
	}

	// Volver a activar con el mismo ejecutable solo consulta `is-enabled` y no recarga.
	ordenes = nil
	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, true); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ordenes, []string{"is-enabled --quiet eu.sytue.photos-copia.timer"}) {
		t.Fatalf("la segunda activación idéntica no fue idempotente: %v", ordenes)
	}

	// Desactivar deshabilita y borra las dos unidades.
	ordenes = nil
	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, false); err != nil {
		t.Fatal(err)
	}
	if TareaEnFondoProgramada(id) {
		t.Fatal("desactivada y sigue constando como programada")
	}
	svc, tmr, _ := rutasSystemdTarea(id)
	for _, r := range []string{svc, tmr} {
		if _, err := os.Stat(r); !os.IsNotExist(err) {
			t.Errorf("el fichero %s no se borró: %v", r, err)
		}
	}

	// Sin systemd --user, cae al autostart XDG y activa el modo bandeja.
	falloSystemctl = errors.New("no bus")
	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, true); err != nil {
		t.Fatalf("respaldo XDG sin systemd: %v", err)
	}
	if !TareaEnFondoProgramada(id) || !ArrancaAlIniciarSesion(id) || !TareaEnFondoUsaBandeja(id) {
		t.Fatalf("respaldo XDG incompleto: prog=%v autostart=%v bandeja=%v", TareaEnFondoProgramada(id), ArrancaAlIniciarSesion(id), TareaEnFondoUsaBandeja(id))
	}
	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, false); err != nil {
		t.Fatal(err)
	}
	if TareaEnFondoProgramada(id) || ArrancaAlIniciarSesion(id) {
		t.Fatal("el respaldo XDG no se retiró al desactivar")
	}
}
