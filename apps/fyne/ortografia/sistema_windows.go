// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ortografia

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Hay dice si el sistema puede revisar alguno de esos idiomas. Windows trae el corrector desde la 8,
// y cuáles tiene se le pregunta en delSistema.
func Hay(idiomas []string) bool { return len(idiomas) > 0 }

// objeto es una interfaz COM: lo primero que hay en ella es su tabla de funciones.
type objeto struct{ tabla *[16]uintptr }

// Las posiciones en la tabla de cada interfaz, contando las tres de IUnknown (spellcheck.h).
const (
	soltarla = 2 // IUnknown.Release

	fabricaIdiomas = 3 // ISpellCheckerFactory.get_SupportedLanguages
	fabricaCrear   = 5 // .CreateSpellChecker

	correctorMirar   = 4 // ISpellChecker.Check
	correctorSugerir = 5 // .Suggest
	correctorAnadir  = 6 // .Add

	siguiente = 3 // IEnumSpellingError.Next e IEnumString.Next
)

var (
	ole32             = windows.NewLazySystemDLL("ole32.dll")
	coCreateInstance  = ole32.NewProc("CoCreateInstance")
	claseFabrica      = windows.GUID{Data1: 0x7ab36653, Data2: 0x1796, Data3: 0x484b, Data4: [8]byte{0xbd, 0xfa, 0xe7, 0x4f, 0x1d, 0xb7, 0xc1, 0xdc}}
	interfazDeFabrica = windows.GUID{Data1: 0x8e018a9d, Data2: 0x2415, Data3: 0x4677, Data4: [8]byte{0xbf, 0x08, 0x79, 0x4e, 0xa6, 0x1f, 0x94, 0xbb}}
)

// llama a una función del objeto y dice su HRESULT.
//
//go:uintptrescapes
func (o *objeto) llama(cual int, con ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(o.tabla[cual], append([]uintptr{uintptr(unsafe.Pointer(o))}, con...)...)
	return r & 0xFFFFFFFF
}

const (
	bien  = 0 // S_OK
	falso = 1 // S_FALSE
)

// hiloCOM es el único desde el que se habla con el corrector.
var hiloCOM = sync.OnceValue(func() chan<- func() {
	pedidos := make(chan func())
	go func() {
		runtime.LockOSThread()
		_ = windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED)
		for f := range pedidos {
			f()
		}
	}()
	return pedidos
})

func enSuHilo(f func()) {
	hecho := make(chan struct{})
	hiloCOM() <- func() {
		defer close(hecho)
		f()
	}
	<-hecho
}

type corrector struct{ o *objeto }

func delSistema(idioma string) (d diccionario) {
	if coCreateInstance.Find() != nil {
		return nil
	}
	enSuHilo(func() {
		var fabrica *objeto
		const enProceso = 1 // CLSCTX_INPROC_SERVER
		if r, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&claseFabrica)), 0, enProceso,
			uintptr(unsafe.Pointer(&interfazDeFabrica)), uintptr(unsafe.Pointer(&fabrica))); r != bien || fabrica == nil {
			return
		}
		defer fabrica.llama(soltarla)
		var cuales *objeto
		if fabrica.llama(fabricaIdiomas, uintptr(unsafe.Pointer(&cuales))) != bien {
			return
		}
		suyo, err := windows.UTF16PtrFromString(elQueTiene(cuales.cadenas(500), idioma))
		if err != nil || *suyo == 0 {
			return
		}
		var c *objeto
		if fabrica.llama(fabricaCrear, uintptr(unsafe.Pointer(suyo)), uintptr(unsafe.Pointer(&c))) == bien && c != nil {
			d = &corrector{c}
		}
	})
	return d
}

func (c *corrector) Sabe(palabra string) bool {
	sabe := true
	p, err := windows.UTF16PtrFromString(palabra)
	if err != nil {
		return true
	}
	enSuHilo(func() {
		var errores, uno *objeto
		if c.o.llama(correctorMirar, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&errores))) != bien || errores == nil {
			return
		}
		defer errores.llama(soltarla)
		if errores.llama(siguiente, uintptr(unsafe.Pointer(&uno))) == bien && uno != nil {
			uno.llama(soltarla)
			sabe = false
		}
	})
	return sabe
}

func (c *corrector) Sugiere(palabra string) (salen []string) {
	p, err := windows.UTF16PtrFromString(palabra)
	if err != nil {
		return nil
	}
	enSuHilo(func() {
		var son *objeto
		// S_FALSE es que la palabra está bien, y entonces la única que sale es ella.
		if r := c.o.llama(correctorSugerir, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&son))); r == bien {
			salen = son.cadenas(maxSugerencias)
		} else if r == falso {
			son.cadenas(0)
		}
	})
	return salen
}

func (c *corrector) Aprende(palabra string) {
	if p, err := windows.UTF16PtrFromString(palabra); err == nil {
		enSuHilo(func() { c.o.llama(correctorAnadir, uintptr(unsafe.Pointer(p))) })
	}
}

// cadenas son las de un IEnumString, que se suelta.
func (o *objeto) cadenas(tope int) (salen []string) {
	if o == nil {
		return nil
	}
	defer o.llama(soltarla)
	for len(salen) < tope {
		var s *uint16
		if o.llama(siguiente, 1, uintptr(unsafe.Pointer(&s)), 0) != bien || s == nil {
			break
		}
		salen = append(salen, windows.UTF16PtrToString(s))
		windows.CoTaskMemFree(unsafe.Pointer(s))
	}
	return salen
}
