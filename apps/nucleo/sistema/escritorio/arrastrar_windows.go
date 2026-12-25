// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/com"
)

// Arrastrar un fichero al Explorador: el Shell arma el objeto de datos con las rutas (el
// mismo que haría el Explorador, CF_HDROP incluido) y lleva el arrastre entero. Corre en el
// hilo de la interfaz, donde GLFW ya ha hecho `OleInitialize`, y mientras dura lo que
// atiende los mensajes de la ventana es el bucle de `SHDoDragDrop`.
//
// Solo COPIAR: mover se llevaría el fichero de donde la app lo tiene.

var (
	fSHParseDisplayName = com.NuevaFuncion(shell32, "SHParseDisplayName")
	fSHCreateItemArray  = com.NuevaFuncion(shell32, "SHCreateShellItemArrayFromIDLists")
	fSHDoDragDrop       = com.NuevaFuncion(shell32, "SHDoDragDrop")
	fPostMessage        = com.NuevaFuncion(user32, "PostMessageW")

	bhidDataObject = windows.GUID{Data1: 0xb8c0bd9f, Data2: 0xed24, Data3: 0x455c, Data4: [8]byte{0x83, 0xe6, 0xd5, 0x39, 0x0c, 0x4f, 0xe8, 0xc4}}
	iidDataObject  = windows.GUID{Data1: 0x0000010e, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
)

const (
	conjuntoBindToHandler = 3 // el método de IShellItemArray
	soloCopiar            = 1 // DROPEFFECT_COPY
	wmLButtonUp           = 0x0202
)

// puedeArrastrarFuera: lo que aún no está en el disco, no. Escribirlo al soltar pide un
// objeto de datos propio que Windows iría leyendo desde otro proceso.
func puedeArrastrarFuera(diferido bool) bool {
	return !diferido && fSHParseDisplayName.Esta() && fSHCreateItemArray.Esta() && fSHDoDragDrop.Esta()
}

func arrastrarFuera(ventana uintptr, f []FicheroFuera) error {
	rutas, ok := rutasParaSoltar(f)
	if !ok {
		return ErrNoDisponible
	}
	// Las listas de identificadores son memoria del sistema: aquí solo se guarda dónde están.
	ids := make([]uintptr, 0, len(rutas))
	defer func() {
		for _, id := range ids {
			windows.CoTaskMemFree(*(*unsafe.Pointer)(unsafe.Pointer(&id)))
		}
	}()
	for _, ruta := range rutas {
		u, err := windows.UTF16PtrFromString(ruta)
		if err != nil {
			return err
		}
		var id uintptr
		r, err := fSHParseDisplayName.Llamar(uintptr(unsafe.Pointer(u)), 0, uintptr(unsafe.Pointer(&id)), 0, 0)
		if err != nil {
			return err
		}
		if err := com.HR(r, "SHParseDisplayName"); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	var conjunto *com.Objeto
	r, err := fSHCreateItemArray.Llamar(uintptr(len(ids)), uintptr(unsafe.Pointer(&ids[0])), uintptr(unsafe.Pointer(&conjunto)))
	if err != nil {
		return err
	}
	if err := com.HR(r, "SHCreateShellItemArrayFromIDLists"); err != nil {
		return err
	}
	defer conjunto.Soltar()
	var datos *com.Objeto
	if err := com.HR(conjunto.Llamar(conjuntoBindToHandler, 0, uintptr(unsafe.Pointer(&bhidDataObject)),
		uintptr(unsafe.Pointer(&iidDataObject)), uintptr(unsafe.Pointer(&datos))), "BindToHandler"); err != nil {
		return err
	}
	defer datos.Soltar()
	var efecto uint32
	r, err = fSHDoDragDrop.Llamar(ventana, uintptr(unsafe.Pointer(datos)), 0, soloCopiar, uintptr(unsafe.Pointer(&efecto)))
	// El «he soltado el botón» se lo ha quedado el arrastre: sin decírselo a la ventana, GLFW
	// seguiría creyéndolo apretado y el siguiente clic no haría nada.
	_, _ = fPostMessage.Llamar(ventana, wmLButtonUp, 0, 0)
	if err != nil {
		return err
	}
	// Soltarlo donde no se admite, o cancelar con Escape, no es un fallo: el HRESULT es de éxito.
	return com.HR(r, "SHDoDragDrop")
}
