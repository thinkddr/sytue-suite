// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/com"
)

var (
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	fSHQueryUserNotificationState = com.NuevaFuncion(shell32, "SHQueryUserNotificationState")
)

// noMolestar pregunta si hay una presentación o algo a pantalla completa. El «No molestar»
// que se enciende a mano en Windows 11 no tiene función pública que lo diga: con él, los
// avisos se los calla Windows, y lo que suena por su cuenta sigue sonando.
func noMolestar() bool {
	var estado int32
	r, err := fSHQueryUserNotificationState.Llamar(uintptr(unsafe.Pointer(&estado)))
	if err != nil || com.HR(r, "SHQueryUserNotificationState") != nil {
		return false
	}
	var pid uint32
	if h := windows.GetForegroundWindow(); h != 0 {
		_, _ = windows.GetWindowThreadProcessId(h, &pid)
	}
	return callaEnWindows(estado, pid == uint32(os.Getpid())) //nolint:gosec // G115: un PID de Windows son 32 bits
}
