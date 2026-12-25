// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

package escritorio

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var procAssocQueryString = windows.NewLazySystemDLL("shlwapi.dll").NewProc("AssocQueryStringW")

const (
	assocfIsProtocol = 0x1000
	assocstrProgID   = 20
)

// enlacesDeCorreo compara el ProgID que apuntó el instalador (`nsis_esquemas_extra`) con el
// que la persona tiene elegido en Configuración.
func enlacesDeCorreo(id string) (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Sytue\`+id+`\Capabilities\URLAssociations`, registry.QUERY_VALUE)
	if err != nil {
		return false, ErrNoDisponible
	}
	defer func() { _ = k.Close() }()
	propio, _, err := k.GetStringValue("mailto")
	if err != nil || propio == "" {
		return false, ErrNoDisponible
	}
	esquema, err := windows.UTF16PtrFromString("mailto")
	if err != nil {
		return false, err
	}
	var elegido [256]uint16
	n := uint32(len(elegido))
	r, _, _ := procAssocQueryString.Call(assocfIsProtocol, assocstrProgID,
		uintptr(unsafe.Pointer(esquema)), 0, uintptr(unsafe.Pointer(&elegido[0])), uintptr(unsafe.Pointer(&n))) //nolint:gosec // G103: AssocQueryStringW pide punteros
	// Con cualquier otro resultado no hay ninguno elegido.
	return r == 0 && strings.EqualFold(windows.UTF16ToString(elegido[:]), propio), nil
}

func pedirEnlacesDeCorreo(id, nombre string) error {
	if _, err := enlacesDeCorreo(id); err != nil {
		return err
	}
	return predeterminada(nombre, nil)
}
