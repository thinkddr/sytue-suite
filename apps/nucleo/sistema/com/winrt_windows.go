// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

package com

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Lo de WinRT que comparten quienes activan una de sus clases (combase.dll, Windows 8 y
// posteriores): sus cadenas y sus fábricas.

var (
	combase = windows.NewLazySystemDLL("combase.dll")
	ole32   = windows.NewLazySystemDLL("ole32.dll")

	fRoGetActivationFactory = NuevaFuncion(combase, "RoGetActivationFactory")
	fRoActivateInstance     = NuevaFuncion(combase, "RoActivateInstance")
	fWindowsCreateString    = NuevaFuncion(combase, "WindowsCreateString")
	fWindowsDeleteString    = NuevaFuncion(combase, "WindowsDeleteString")
	fWindowsGetStringRaw    = NuevaFuncion(combase, "WindowsGetStringRawBuffer")
	fCoCreateInstance       = NuevaFuncion(ole32, "CoCreateInstance")
)

const (
	metodoQueryInterface = 0
	enProceso            = 1 // CLSCTX_INPROC_SERVER
)

// HayWinRT dice si este Windows trae WinRT.
func HayWinRT() bool { return fRoGetActivationFactory.Esta() }

// CrearCadena es un HSTRING con ese texto; hay que darlo a [SoltarCadena]. La cadena vacía
// es el HSTRING nulo, que también vale.
func CrearCadena(s string) (uintptr, error) {
	u, err := windows.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var h uintptr
	r, err := fWindowsCreateString.Llamar(uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&h)))
	if err != nil {
		return 0, err
	}
	return h, HR(r, "WindowsCreateString")
}

// SoltarCadena libera un HSTRING; el nulo no hace nada.
func SoltarCadena(h uintptr) {
	if h != 0 {
		_, _ = fWindowsDeleteString.Llamar(h)
	}
}

// LeerCadena copia el texto de un HSTRING, que sigue siendo de quien llama.
func LeerCadena(h uintptr) string {
	if h == 0 {
		return ""
	}
	var n uint32
	p, err := fWindowsGetStringRaw.Llamar(h, uintptr(unsafe.Pointer(&n)))
	if err != nil || p == 0 || n == 0 {
		return ""
	}
	// El puntero que devuelve la función, leído como *uint16 sin convertir un uintptr
	// suelto (que `go vet` no admite): el HSTRING lo mantiene vivo mientras no se suelte.
	ptr := *(**uint16)(unsafe.Pointer(&p))
	return windows.UTF16ToString(unsafe.Slice(ptr, n))
}

// Fabrica es la interfaz `iid` de la fábrica de una clase de WinRT.
func Fabrica(clase string, iid *windows.GUID) (*Objeto, error) {
	h, err := CrearCadena(clase)
	if err != nil {
		return nil, err
	}
	defer SoltarCadena(h)
	var f *Objeto
	r, err := fRoGetActivationFactory.Llamar(h, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&f)))
	return entregado(f, r, err, "RoGetActivationFactory "+clase)
}

// Activar crea un objeto de una clase de WinRT que no pide nada para crearse, y le pide la
// interfaz `iid`.
func Activar(clase string, iid *windows.GUID) (*Objeto, error) {
	h, err := CrearCadena(clase)
	if err != nil {
		return nil, err
	}
	defer SoltarCadena(h)
	var o *Objeto
	r, err := fRoActivateInstance.Llamar(h, uintptr(unsafe.Pointer(&o)))
	if o, err = entregado(o, r, err, "RoActivateInstance "+clase); err != nil {
		return nil, err
	}
	defer o.Soltar()
	return o.Pedir(iid)
}

// Crear crea un objeto COM de los que viven en el propio proceso, con su interfaz `iid`. En
// el hilo que lo pide tiene que haber COM.
func Crear(clase, iid *windows.GUID) (*Objeto, error) {
	var o *Objeto
	r, err := fCoCreateInstance.Llamar(uintptr(unsafe.Pointer(clase)), 0, enProceso, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&o)))
	return entregado(o, r, err, "CoCreateInstance "+clase.String())
}

// Pedir le pide al objeto otra de sus interfaces (QueryInterface). Lo que devuelve se suelta
// aparte.
func (o *Objeto) Pedir(iid *windows.GUID) (*Objeto, error) {
	var otra *Objeto
	r := o.Llamar(metodoQueryInterface, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&otra)))
	return entregado(otra, r, nil, "QueryInterface "+iid.String())
}

// entregado es lo que se mira siempre detrás de una función que devuelve un objeto por su
// parámetro de salida: que estaba, que ha ido bien y que de verdad lo ha dado.
func entregado(o *Objeto, r uintptr, err error, que string) (*Objeto, error) {
	if err != nil {
		return nil, err
	}
	if err := HR(r, que); err != nil {
		return nil, err
	}
	if o == nil {
		return nil, &Error{Que: que, HR: eNoInterfaz}
	}
	return o, nil
}
