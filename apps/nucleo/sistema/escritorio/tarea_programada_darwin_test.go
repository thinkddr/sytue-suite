// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && !tienda

package escritorio

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestProgramarTareaEnFondoDarwin comprueba el alta, la validación con `plutil -lint`,
// la idempotencia y la baja del LaunchAgent periódico sin tocar el launchd real.
func TestProgramarTareaEnFondoDarwin(t *testing.T) {
	casa := t.TempDir()
	t.Setenv("HOME", casa)

	antes := ejecutarLaunchctl
	t.Cleanup(func() { ejecutarLaunchctl = antes })

	var ordenes []string
	cargada := false
	ejecutarLaunchctl = func(_ context.Context, args ...string) error {
		ordenes = append(ordenes, strings.Join(args, " "))
		switch args[0] {
		case "print":
			if !cargada {
				return errors.New("not loaded")
			}
		case "bootstrap":
			cargada = true
		case "bootout":
			cargada = false
		}
		return nil
	}

	const id = "eu.sytue.photos"
	if !TareaEnFondoDisponible() || TareaEnFondoProgramada(id) || TareaEnFondoUsaBandeja(id) {
		t.Fatalf("estado inicial inesperado: disp=%v prog=%v bandeja=%v", TareaEnFondoDisponible(), TareaEnFondoProgramada(id), TareaEnFondoUsaBandeja(id))
	}

	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, false); err != nil {
		t.Fatal(err)
	}
	if len(ordenes) != 0 {
		t.Fatalf("desactivar sin instalar lanzó launchctl: %v", ordenes)
	}

	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, true); err != nil {
		t.Fatal(err)
	}
	if !TareaEnFondoProgramada(id) {
		t.Fatal("instalada y no consta")
	}
	ruta, err := rutaTareaLaunchd(id)
	if err != nil {
		t.Fatal(err)
	}
	if plutil, err := exec.LookPath("plutil"); err == nil {
		if salida, err := exec.Command(plutil, "-lint", ruta).CombinedOutput(); err != nil { //nolint:noctx // una prueba
			t.Errorf("plutil no acepta el LaunchAgent periódico: %v\n%s", err, salida)
		}
	}

	// Segunda activación idéntica: solo `print`, sin reiniciar el agente.
	ordenes = nil
	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, true); err != nil {
		t.Fatal(err)
	}
	if len(ordenes) != 1 || !strings.HasPrefix(ordenes[0], "print ") {
		t.Fatalf("la segunda activación no fue idempotente: %v", ordenes)
	}

	ordenes = nil
	if err := ProgramarTareaEnFondo(id, "Sytue Photos", exeRaro, false); err != nil {
		t.Fatal(err)
	}
	if TareaEnFondoProgramada(id) {
		t.Fatal("retirada y sigue constando")
	}
	if _, err := os.Stat(ruta); !os.IsNotExist(err) {
		t.Fatalf("el plist no se borró: %v", err)
	}
	if !slices.ContainsFunc(ordenes, func(o string) bool { return strings.HasPrefix(o, "bootout ") }) {
		t.Fatalf("al retirar no se descargó de launchd: %v", ordenes)
	}
}
