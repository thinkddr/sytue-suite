// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package ventana es lo que la suite le pide a la VENTANA del escritorio y el toolkit no
// da: abrirse donde estaba, llamar la atención desde su icono, F11 y Ctrl+W, la pantalla
// encendida mientras hace falta, y lo que se enseña en el icono de la app (progreso y
// acciones rápidas).
//
// Lo que se DECIDE —dónde cabe una ventana, qué tecla es cuál, cada cuánto se pinta el
// progreso— está en ficheros sin etiqueta, con su prueba. Lo que se ejecuta va en
// ventana_glfw.go (por debajo de Fyne) o en `apps/nucleo/sistema/escritorio`.
//
// Lo usan la suite, Sytue Office y `ui`: por eso no importa ni `ui` ni `sesion`. Todo se
// llama en el hilo de la interfaz, salvo [Progreso].
package ventana

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Nativa es el identificador de la ventana en el sistema (la NSWindow, el HWND o la
// ventana de X11), o cero si aún no se ha enseñado o el sistema no lo da (Wayland).
func Nativa(w fyne.Window) (h uintptr) {
	nw, ok := w.(driver.NativeWindow)
	if !ok {
		return 0
	}
	nw.RunNative(func(ctx any) {
		switch x := ctx.(type) {
		case driver.MacWindowContext:
			h = x.NSWindow
		case driver.WindowsWindowContext:
			h = x.HWND
		case driver.X11WindowContext:
			h = x.WindowHandle
		}
	})
	return h
}

// LlamarAtencion hace saltar el icono en el Dock, o lo hace parpadear en la barra de
// tareas, hasta que la persona mira. Es para una llamada, no para un mensaje: para eso
// está el número del icono.
func LlamarAtencion(w fyne.Window) {
	if w != nil {
		llamarAtencion(w)
	}
}

// ArrastrarFuera empieza a arrastrar esos ficheros desde `w` hacia otro programa y dice si
// se ha hecho. Puede volver antes de que la persona suelte el botón (macOS).
func ArrastrarFuera(w fyne.Window, f []escritorio.FicheroFuera) bool {
	return w != nil && escritorio.ArrastrarFuera(Nativa(w), f) == nil
}
