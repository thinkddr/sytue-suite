// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/com"
)

// # Las tareas del icono: ICustomDestinationList
//
// Es la lista que sale con el botón derecho en el icono de la barra de tareas, también con
// la app cerrada si está anclado. Cada tarea es un acceso directo a este ejecutable con el
// enlace de la acción por argumento, así que entra por la misma puerta que cualquier otro
// enlace (`sesion/instancia.go`).
//
// No se le pone identificador (`SetAppID`): el botón, el acceso directo del menú Inicio y la
// lista comparten el que Windows deduce del ejecutable. Ponerlo solo en uno partiría en dos
// el icono que la persona tenga anclado.
//
// Con una lista propia, Windows deja de enseñar los documentos recientes si no se le piden.

var (
	clsidDestinationList  = windows.GUID{Data1: 0x77f10cf0, Data2: 0x3db5, Data3: 0x4966, Data4: [8]byte{0xb5, 0x20, 0xb7, 0xc5, 0x4f, 0xd3, 0x5e, 0xd6}}
	iidCustomDestinations = windows.GUID{Data1: 0x6332debf, Data2: 0x87b5, Data3: 0x4670, Data4: [8]byte{0x90, 0xc0, 0x5e, 0x57, 0xb4, 0x08, 0xa4, 0x9e}}
	clsidObjectCollection = windows.GUID{Data1: 0x2d3468c1, Data2: 0x36a7, Data3: 0x43b6, Data4: [8]byte{0xac, 0x24, 0xd3, 0xf0, 0x2f, 0xd9, 0x60, 0x7a}}
	iidObjectCollection   = windows.GUID{Data1: 0x5632b1a4, Data2: 0xe38a, Data3: 0x400a, Data4: [8]byte{0x92, 0x8a, 0xd4, 0xcd, 0x63, 0x23, 0x02, 0x95}}
	iidObjectArray        = windows.GUID{Data1: 0x92ca9dcd, Data2: 0x5622, Data3: 0x4bba, Data4: [8]byte{0xa8, 0x05, 0x5e, 0x9f, 0x54, 0x1b, 0xd8, 0xc9}}
	clsidShellLink        = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidShellLinkW         = windows.GUID{Data1: 0x000214f9, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidPropertyStore      = windows.GUID{Data1: 0x886d8eeb, Data2: 0x8cf2, Data3: 0x4446, Data4: [8]byte{0x8d, 0x02, 0xcd, 0xba, 0x1d, 0xbd, 0xcf, 0x99}}

	// clavePropTitulo es PKEY_Title, el nombre con el que sale la tarea.
	clavePropTitulo = claveDePropiedad{
		formato: windows.GUID{Data1: 0xf29f85e0, Data2: 0x4ff9, Data3: 0x1068, Data4: [8]byte{0xab, 0x91, 0x08, 0x00, 0x2b, 0x27, 0xb3, 0xd9}},
		numero:  2,
	}
)

// Los métodos, por su número en la tabla.
const (
	// ICustomDestinationList.
	listaBeginList           = 4
	listaAppendKnownCategory = 6
	listaAddUserTasks        = 7
	listaCommitList          = 8
	listaDeleteList          = 10
	listaAbortList           = 11
	// IObjectCollection, detrás de los dos de IObjectArray.
	coleccionAddObject = 5
	// IShellLinkW.
	accesoSetArguments    = 11
	accesoSetIconLocation = 17
	accesoSetPath         = 20
	// IPropertyStore.
	propiedadesSetValue = 6
	propiedadesCommit   = 7
)

const (
	categoriaRecientes = 2  // KDC_RECENT
	vtTexto            = 31 // VT_LPWSTR
)

// claveDePropiedad es PROPERTYKEY y valorDePropiedad, un PROPVARIANT con un texto.
type claveDePropiedad struct {
	formato windows.GUID
	numero  uint32
}

type valorDePropiedad struct {
	tipo   uint16
	_      [3]uint16
	texto  *uint16
	sobran uintptr // la unión mide dos punteros
}

func ponerAccionesRapidas(_ string, a []AccionRapida) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return com.EnVentana(func(uintptr) error { return ponerTareas(exe, a) })
}

func ponerTareas(exe string, a []AccionRapida) (err error) {
	lista, err := com.Crear(&clsidDestinationList, &iidCustomDestinations)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoDisponible, err)
	}
	defer lista.Soltar()
	if len(a) == 0 {
		// Sin tareas propias, la lista de siempre, que ya trae los recientes.
		return com.HR(lista.Llamar(listaDeleteList, 0), "DeleteList")
	}
	// Lo que la persona ha quitado de la lista: las tareas no se pueden quitar, pero hay que
	// pedirlo igual para empezar.
	var caben uint32
	var quitados *com.Objeto
	if err := com.HR(lista.Llamar(listaBeginList, uintptr(unsafe.Pointer(&caben)), uintptr(unsafe.Pointer(&iidObjectArray)),
		uintptr(unsafe.Pointer(&quitados))), "BeginList"); err != nil {
		return err
	}
	defer quitados.Soltar()
	defer func() {
		if err != nil {
			lista.Llamar(listaAbortList) // sin esto se queda a medias y la vieja no vuelve
		}
	}()
	tareas, err := com.Crear(&clsidObjectCollection, &iidObjectCollection)
	if err != nil {
		return err
	}
	defer tareas.Soltar()
	for _, x := range a {
		if err := anadirTarea(tareas, exe, x); err != nil {
			return err
		}
	}
	if err := com.HR(lista.Llamar(listaAddUserTasks, uintptr(unsafe.Pointer(tareas))), "AddUserTasks"); err != nil {
		return err
	}
	// Falla en una app sin tipos de documento propios, y con los recientes apagados en
	// Windows: entonces la lista lleva solo las tareas.
	_ = lista.Llamar(listaAppendKnownCategory, categoriaRecientes)
	return com.HR(lista.Llamar(listaCommitList), "CommitList")
}

// anadirTarea mete en la colección el acceso directo de una acción. La colección se queda
// con el suyo: lo creado aquí se suelta siempre.
func anadirTarea(tareas *com.Objeto, exe string, a AccionRapida) error {
	ruta, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	argumento, err := windows.UTF16PtrFromString(argumentoDeEnlace(a.URL))
	if err != nil {
		return err
	}
	titulo, err := windows.UTF16PtrFromString(a.Titulo)
	if err != nil {
		return err
	}
	acceso, err := com.Crear(&clsidShellLink, &iidShellLinkW)
	if err != nil {
		return err
	}
	defer acceso.Soltar()
	if err := com.HR(acceso.Llamar(accesoSetPath, uintptr(unsafe.Pointer(ruta))), "SetPath"); err != nil {
		return err
	}
	if err := com.HR(acceso.Llamar(accesoSetArguments, uintptr(unsafe.Pointer(argumento))), "SetArguments"); err != nil {
		return err
	}
	if err := com.HR(acceso.Llamar(accesoSetIconLocation, uintptr(unsafe.Pointer(ruta)), 0), "SetIconLocation"); err != nil {
		return err
	}
	propiedades, err := acceso.Pedir(&iidPropertyStore)
	if err != nil {
		return err
	}
	defer propiedades.Soltar()
	valor := valorDePropiedad{tipo: vtTexto, texto: titulo}
	err = com.HR(propiedades.Llamar(propiedadesSetValue, uintptr(unsafe.Pointer(&clavePropTitulo)), uintptr(unsafe.Pointer(&valor))), "SetValue")
	runtime.KeepAlive(titulo)
	if err != nil {
		return err
	}
	if err := com.HR(propiedades.Llamar(propiedadesCommit), "Commit"); err != nil {
		return err
	}
	return com.HR(tareas.Llamar(coleccionAddObject, uintptr(unsafe.Pointer(acceso))), "AddObject")
}
