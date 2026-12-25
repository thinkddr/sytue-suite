// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

package com

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

// # La ventana oculta
//
// Hay cosas que Windows solo le cuenta a una VENTANA —que el equipo se duerme, que ha
// cambiado un ajuste— y objetos del Shell que piden un hilo con un solo apartamento (STA) y
// su bucle de mensajes. Para las dos hay una ventana por proceso, que no se enseña nunca,
// con su hilo. No es `HWND_MESSAGE`: a esas no les llega lo que se difunde a todas.
//
// Se crea la primera vez que alguien la pide y vive lo que el proceso. Lo que corre en su
// hilo tiene que ser corto: mientras, no atiende mensajes, y quien difunde uno la espera.

var (
	user32 = windows.NewLazySystemDLL("user32.dll")

	fRegisterClassEx  = NuevaFuncion(user32, "RegisterClassExW")
	fCreateWindowEx   = NuevaFuncion(user32, "CreateWindowExW")
	fDefWindowProc    = NuevaFuncion(user32, "DefWindowProcW")
	fGetMessage       = NuevaFuncion(user32, "GetMessageW")
	fDispatchMessage  = NuevaFuncion(user32, "DispatchMessageW")
	fPostMessage      = NuevaFuncion(user32, "PostMessageW")
	errVentanaCerrada = errors.New("com: la ventana oculta no está")
)

const (
	wmClose = 0x0010 // WM_CLOSE
	wmApp   = 0x8000 // WM_APP: «hay trabajo en la cola»

	sinContar = 2 // GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT
)

// claseVentana es WNDCLASSEXW.
type claseVentana struct {
	tamano, estilo           uint32
	proc                     uintptr
	extraClase, extraVentana int32
	instancia                uintptr
	icono, cursor, fondo     uintptr
	menu, nombre             *uint16
	iconoPequeno             uintptr
}

// mensaje es MSG.
type mensaje struct {
	hwnd    uintptr
	mensaje uint32
	w, l    uintptr
	hora    uint32
	x, y    int32
}

type ventanaOculta struct {
	hwnd uintptr

	mu        sync.Mutex
	trabajos  []func()
	oyentes   map[int]func(mensaje uint32, w, l uintptr)
	siguiente int
}

var (
	laOculta = sync.OnceValues(crearOculta)
	// viva es la misma, para el procedimiento de ventana: Windows ya le manda mensajes
	// mientras se crea, cuando todavía no se le puede preguntar a laOculta.
	viva atomic.Pointer[ventanaOculta]
)

func crearOculta() (*ventanaOculta, error) {
	v := &ventanaOculta{oyentes: map[int]func(uint32, uintptr, uintptr){}}
	listo := make(chan error, 1)
	go func() {
		// Sin UnlockOSThread: la ventana es de este hilo, y si no llega a haberla el hilo se
		// cierra con la rutina.
		runtime.LockOSThread()
		if err := iniciarCOM(Unhilo); err != nil {
			listo <- err
			return
		}
		defer windows.CoUninitialize()
		if err := v.crear(); err != nil {
			listo <- err
			return
		}
		viva.Store(v)
		listo <- nil
		v.bucle()
	}()
	if err := <-listo; err != nil {
		return nil, err
	}
	return v, nil
}

func (v *ventanaOculta) crear() error {
	nombre, err := windows.UTF16PtrFromString("SytueOculta")
	if err != nil {
		return err
	}
	var este windows.Handle
	if err := windows.GetModuleHandleEx(sinContar, nil, &este); err != nil {
		return fmt.Errorf("com: GetModuleHandleEx: %w", err)
	}
	c := claseVentana{proc: windows.NewCallback(atenderVentana), instancia: uintptr(este), nombre: nombre}
	c.tamano = uint32(unsafe.Sizeof(c))
	if r, err := fRegisterClassEx.Llamar(uintptr(unsafe.Pointer(&c))); err != nil {
		return err
	} else if r == 0 {
		return errors.New("com: RegisterClassEx no ha podido")
	}
	// Sin WS_VISIBLE y sin dueña: es de las de arriba del todo, que son las que reciben lo
	// que se difunde, y no sale ni en la barra de tareas ni en Alt+Tab.
	h, err := fCreateWindowEx.Llamar(0, uintptr(unsafe.Pointer(nombre)), uintptr(unsafe.Pointer(nombre)),
		0, 0, 0, 0, 0, 0, 0, uintptr(este), 0)
	if err != nil {
		return err
	}
	if h == 0 {
		return errors.New("com: CreateWindowEx no ha podido")
	}
	v.hwnd = h
	return nil
}

func (v *ventanaOculta) bucle() {
	var m mensaje
	for {
		r, err := fGetMessage.Llamar(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		// 0 es WM_QUIT y −1 un error (en 32 bits: es un BOOL).
		if err != nil || int32(uint32(r)) <= 0 { //nolint:gosec // G115: un BOOL son 32 bits con signo
			viva.Store(nil)
			return
		}
		_, _ = fDispatchMessage.Llamar(uintptr(unsafe.Pointer(&m)))
	}
}

// atenderVentana es su procedimiento (WNDPROC).
func atenderVentana(hwnd, msg, w, l uintptr) uintptr {
	v, m := viva.Load(), uint32(msg) //nolint:gosec // G115: el mensaje son 32 bits
	switch {
	case m == wmClose:
		return 0 // `taskkill` se lo manda a todas las del proceso, y esta no la cierra nadie
	case v == nil:
	case m == wmApp:
		v.trabajar()
		return 0
	default:
		v.repartir(m, w, l)
	}
	r, _ := fDefWindowProc.Llamar(hwnd, msg, w, l)
	return r
}

func (v *ventanaOculta) trabajar() {
	for {
		v.mu.Lock()
		if len(v.trabajos) == 0 {
			v.mu.Unlock()
			return
		}
		f := v.trabajos[0]
		v.trabajos = v.trabajos[1:]
		v.mu.Unlock()
		f()
	}
}

func (v *ventanaOculta) repartir(m uint32, w, l uintptr) {
	v.mu.Lock()
	fs := make([]func(uint32, uintptr, uintptr), 0, len(v.oyentes))
	for _, f := range v.oyentes {
		fs = append(fs, f)
	}
	v.mu.Unlock()
	for _, f := range fs {
		f(m, w, l)
	}
}

// Escuchar llama a `f` con cada mensaje que Windows difunde a las ventanas, en el hilo de
// la ventana oculta: `f` mira si es suyo y sigue en otra rutina. `parar` deja de escuchar.
func Escuchar(f func(mensaje uint32, w, l uintptr)) (parar func(), err error) {
	v, err := laOculta()
	if err != nil {
		return nil, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	n := v.siguiente
	v.siguiente++
	v.oyentes[n] = f
	return func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		delete(v.oyentes, n)
	}, nil
}

// Encolar hace `f` en el hilo de la ventana oculta, con su HWND, y no espera: es lo que se
// llama desde el hilo de la interfaz. Lo encolado se hace en orden.
func Encolar(f func(hwnd uintptr)) error {
	v, err := laOculta()
	if err != nil {
		return err
	}
	v.mu.Lock()
	v.trabajos = append(v.trabajos, func() {
		// Un pánico aquí atravesaría a Windows, que está debajo en la pila.
		defer func() { _ = recover() }()
		f(v.hwnd)
	})
	v.mu.Unlock()
	if r, err := fPostMessage.Llamar(v.hwnd, wmApp, 0, 0); err != nil {
		return err
	} else if r == 0 {
		return errVentanaCerrada
	}
	return nil
}

// EnVentana es [Encolar] esperando a que acabe. No se llama desde el hilo de la interfaz,
// que se quedaría parado lo que tarde el Explorador.
func EnVentana(f func(hwnd uintptr) error) error {
	hecho := make(chan error, 1)
	if err := Encolar(func(h uintptr) {
		err := errors.New("com: el trabajo no ha terminado")
		defer func() { hecho <- err }()
		err = f(h)
	}); err != nil {
		return err
	}
	return <-hecho
}
