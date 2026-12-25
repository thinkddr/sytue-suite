// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/com"
)

var fSHAddToRecentDocs = com.NuevaFuncion(shell32, "SHAddToRecentDocs")

const conRuta = 3 // SHARD_PATHW

// apuntarReciente lo pone en los recientes del Explorador y en la lista del icono de la
// barra de tareas. Si la persona tiene los recientes apagados en Windows, no hace nada.
func apuntarReciente(ruta, _ string) error {
	u, err := windows.UTF16PtrFromString(ruta)
	if err != nil {
		return err
	}
	// Es de las que pide COM, y puede ir al disco: en el hilo de la ventana oculta.
	return com.Encolar(func(uintptr) { _, _ = fSHAddToRecentDocs.Llamar(conRuta, uintptr(unsafe.Pointer(u))) })
}

// recientes no se piden: la lista la enseña Windows, en el icono y en el Explorador.
func recientes() []string { return nil }

// olvidarRecientes no se hace: `SHAddToRecentDocs` sin fichero vacía los de TODAS las apps.
func olvidarRecientes() error { return ErrNoDisponible }
