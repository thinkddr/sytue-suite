// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import "sync"

var (
	reabrirMu sync.Mutex
	alReabrir func()
)

// AlReabrir registra la acción que trae la ventana de la aplicación cuando el sistema
// pide reabrir una instancia residente en segundo plano (p. ej. clic en el icono del
// Dock, Spotlight, Finder o ⌘Tab en macOS con la ventana oculta en la bandeja).
//
// En plataformas sin este evento la función se guarda sin instalar manejador nativo.
func AlReabrir(fn func()) {
	reabrirMu.Lock()
	primero := alReabrir == nil
	alReabrir = fn
	reabrirMu.Unlock()
	if primero && fn != nil {
		registrarReabrir()
	}
}

// ActivarApp trae la aplicación al primer plano del escritorio, desminimiza ventanas
// minimizadas y marca sus vistas para repintarse (evitando marcos en blanco en macOS
// tras tiempo oculta o suspensión).
func ActivarApp() { activarApp() }

func notificarReabrir() {
	reabrirMu.Lock()
	fn := alReabrir
	reabrirMu.Unlock()
	if fn != nil {
		go fn()
	}
}
