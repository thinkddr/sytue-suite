// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var procEstadoDeEnergia = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemPowerStatus")

// estadoDeEnergia es SYSTEM_POWER_STATUS.
type estadoDeEnergia struct {
	enchufado, bateria, porCiento uint8
	// ahorro es uno con el «Ahorro de batería» encendido. Antes de Windows 10, siempre cero.
	ahorro       uint8
	queda, llena uint32
}

func ahorroDeEnergia() bool {
	var e estadoDeEnergia
	r, _, _ := procEstadoDeEnergia.Call(uintptr(unsafe.Pointer(&e)))
	return r != 0 && e.ahorro == 1
}
