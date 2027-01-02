// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

package escritorio

import (
	"cmp"
	"context"
	"log/slog"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// createNoWindow es CREATE_NO_WINDOW: sin él cada aviso abre y cierra una consola.
const createNoWindow = 0x08000000

// avisar enseña el toast y vuelve sin esperar a PowerShell, que tarda en arrancar.
//
// El toast solo sale si Windows conoce la AUMID —el identificador de paquete—: lo
// declara el instalador en `Software\Classes\AppUserModelId` (`empaquetar.sh`).
func avisar(a Aviso) error {
	if a.Esquema == "" {
		return ErrNoDisponible // sin esquema el clic no tendría por dónde volver
	}
	return ejecutarToast(guionToast(cmp.Or(a.ID, a.Nombre), a.Clave, EnlaceDeAviso(a.Esquema, apuntar(a), a.Destino), a.Titulo, a.Cuerpo, a.Acciones...))
}

func retirar(id string, claves []string) error { return ejecutarToast(guionRetirarToast(id, claves)) }

func programar(p Programado) error {
	return ejecutarToast(guionToastProgramado(p.ID, p.Enlace, p.Titulo, p.Cuerpo, p.Clave, p.Cuando))
}

func desprogramar(id string, claves []string) error {
	return ejecutarToast(guionCancelarToast(id, claves...))
}

// permisoDeAvisos: Windows lo sabe (`ToastNotifier.Setting`), pero preguntarlo es arrancar
// un PowerShell entero.
func permisoDeAvisos() Permiso { return PermisoDesconocido }

func abrirAjustesDeAvisos(string) error { return ErrNoDisponible }

var colaToast struct {
	mu        sync.Mutex
	guiones   []string
	corriendo bool
}

// ejecutarToast corre el guion sin ventana y sin esperar a PowerShell. Va entero en base64
// y lo arman los `guion…` con todo escapado: lo que viene del Hub no llega a PowerShell
// como órdenes.
//
// Van EN ORDEN y juntos los que se piden seguidos. Cada uno por su cuenta, quitar un
// recordatorio y ponerlo con otro título eran dos PowerShell a la vez, y si acababa antes el
// segundo se perdía el nuevo; y los de un mes eran cuarenta y ocho.
func ejecutarToast(guion string) error {
	if _, err := exec.LookPath("powershell.exe"); err != nil {
		return err
	}
	colaToast.mu.Lock()
	defer colaToast.mu.Unlock()
	colaToast.guiones = append(colaToast.guiones, guion)
	if !colaToast.corriendo {
		colaToast.corriendo = true
		go correrToasts()
	}
	return nil
}

func correrToasts() {
	for {
		time.Sleep(50 * time.Millisecond) // que se junten los que se piden seguidos
		colaToast.mu.Lock()
		if len(colaToast.guiones) == 0 {
			colaToast.corriendo = false
			colaToast.mu.Unlock()
			return
		}
		var guion string
		guion, colaToast.guiones = juntarGuiones(colaToast.guiones)
		colaToast.mu.Unlock()
		cmd := exec.CommandContext(context.Background(), "powershell.exe", //nolint:gosec // ver ejecutarToast
			"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", codificado(guion))
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
		if err := cmd.Run(); err != nil {
			slog.Info("escritorio: PowerShell no ha acabado bien con un aviso", "error", err)
		}
	}
}

func hayBandeja() bool { return true }
