// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import (
	"runtime"
	"sync"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/com"
)

// El contraste y las animaciones se difunden a las ventanas (WM_SETTINGCHANGE). El tamaño de
// texto es un valor del registro, y ahí se mira directamente.

// claveAccesibilidad es donde Windows guarda «Tamaño del texto». Sin ella no se ha tocado
// nunca.
const claveAccesibilidad = `Software\Microsoft\Accessibility`

func escalaTexto() float32 {
	k, err := registry.OpenKey(registry.CURRENT_USER, claveAccesibilidad, registry.QUERY_VALUE)
	if err != nil {
		return 1
	}
	defer func() { _ = k.Close() }()
	v, _, err := k.GetIntegerValue("TextScaleFactor")
	if err != nil {
		return 1
	}
	return escalaDeTamano(v)
}

func alCambiarAjustes(f func()) (parar func(), err error) {
	// Cambiar de contraste manda una docena de mensajes seguidos: con uno pendiente basta.
	hay := make(chan struct{}, 1)
	avisar := func() {
		select {
		case hay <- struct{}{}:
		default:
		}
	}
	callar, err := com.Escuchar(func(m uint32, w, _ uintptr) {
		if esAjusteNuestro(m, w) {
			avisar()
		}
	})
	if err != nil {
		return nil, err
	}
	fin := make(chan struct{})
	soltar := vigilarTexto(avisar)
	go func() {
		for {
			select {
			case <-hay:
				f()
			case <-fin:
				return
			}
		}
	}()
	var una sync.Once
	return func() { una.Do(func() { callar(); soltar(); close(fin) }) }, nil
}

// vigilarTexto llama a `avisar` cuando cambia algo en la clave de accesibilidad. Si no se
// puede —la clave no está—, no vigila: quedan los mensajes de las ventanas.
func vigilarTexto(avisar func()) (soltar func()) {
	nada := func() {}
	k, err := registry.OpenKey(registry.CURRENT_USER, claveAccesibilidad, registry.NOTIFY)
	if err != nil {
		return nada
	}
	cambio, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		_ = k.Close()
		return nada
	}
	basta, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		_ = windows.CloseHandle(cambio)
		_ = k.Close()
		return nada
	}
	acabado := make(chan struct{})
	go func() {
		defer close(acabado)
		defer func() { _, _ = windows.CloseHandle(cambio), k.Close() }()
		// El aviso es del hilo que lo pide: si el hilo se acaba, Windows lo da por cumplido.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		for {
			if windows.RegNotifyChangeKeyValue(windows.Handle(k), false, windows.REG_NOTIFY_CHANGE_LAST_SET, cambio, true) != nil {
				return
			}
			n, err := windows.WaitForMultipleObjects([]windows.Handle{basta, cambio}, false, windows.INFINITE)
			if err != nil || n != windows.WAIT_OBJECT_0+1 {
				return
			}
			avisar()
		}
	}()
	return func() {
		_ = windows.SetEvent(basta)
		<-acabado
		_ = windows.CloseHandle(basta)
	}
}
