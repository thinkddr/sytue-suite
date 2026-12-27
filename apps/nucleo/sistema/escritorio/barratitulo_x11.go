// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android && cgo

package escritorio

/*
#cgo LDFLAGS: -lX11
#include <stdlib.h>
#include <string.h>
#include <X11/Xatom.h>
#include <X11/Xutil.h>
#include <X11/Xlib.h>

// La ventana llega por fyne.Do y puede estar ya destruida: el BadWindow iba al
// manejador por omisión de Xlib, que hace exit(1). Este lo ignora. El manejador es de
// todo el proceso: se pone una vez, desde el hilo de la interfaz (el de GLFW, que guarda
// el que haya y lo devuelve tras los suyos), y solo traga errores.
static int sytueIgnorarX11(Display *d, XErrorEvent *e) {
	(void)d; (void)e;
	return 0;
}

static Display *sytueAbrirX11(void) {
	static int manejador;
	if (!manejador) { manejador = 1; XSetErrorHandler(sytueIgnorarX11); }
	return XOpenDisplay(NULL);
}

// Una conexión propia y de un solo uso: la de GLFW no sale de su paquete, y las
// propiedades de una ventana las puede cambiar cualquier cliente. XCloseDisplay vacía
// la cola, así que la propiedad llega antes de volver.
static void sytueVarianteGTK(unsigned long w, int oscuro) {
	Display *d = sytueAbrirX11();
	if (!d) return;
	const char *v = oscuro ? "dark" : "light";
	XChangeProperty(d, (Window)w, XInternAtom(d, "_GTK_THEME_VARIANT", False),
		XInternAtom(d, "UTF8_STRING", False), 8, PropModeReplace,
		(const unsigned char *)v, (int)strlen(v));
	XCloseDisplay(d);
}

// Dice de qué app es la ventana, que es como la une a su .desktop el escritorio: la
// clase ICCCM (GLFW pone el TÍTULO) y las dos propiedades que leen KWin y Mutter. Sin
// esto, en Plasma la ventana no se juntaba con su lanzador y el número no salía.
static void sytueIdentificar(unsigned long w, char *id) {
	Display *d = sytueAbrirX11();
	if (!d) { free(id); return; }
	XClassHint h = { (char *)id, (char *)id };
	XSetClassHint(d, (Window)w, &h);
	Atom utf8 = XInternAtom(d, "UTF8_STRING", False);
	XChangeProperty(d, (Window)w, XInternAtom(d, "_KDE_NET_WM_DESKTOP_FILE", False), utf8, 8,
		PropModeReplace, (const unsigned char *)id, (int)strlen(id));
	XChangeProperty(d, (Window)w, XInternAtom(d, "_GTK_APPLICATION_ID", False), utf8, 8,
		PropModeReplace, (const unsigned char *)id, (int)strlen(id));
	XCloseDisplay(d);
	free(id);
}

// Alterna el maximizado de `w` mediante EWMH (_NET_WM_STATE). Consulta el estado antes
// para no tocar una ventana a pantalla completa y para que una acoplada en un solo eje
// pase a maximizada entera en vez de invertirse. También respeta las de tamaño fijo.
static void sytueAlternarMaximizar(unsigned long w) {
	Display *d = sytueAbrirX11();
	if (!d) return;

	XSizeHints tam;
	long suministrado = 0;
	if (XGetWMNormalHints(d, (Window)w, &tam, &suministrado) &&
	    (tam.flags & (PMinSize | PMaxSize)) == (PMinSize | PMaxSize) &&
	    tam.min_width == tam.max_width && tam.min_height == tam.max_height) {
		XCloseDisplay(d);
		return;
	}

	Atom estado = XInternAtom(d, "_NET_WM_STATE", False);
	Atom vert = XInternAtom(d, "_NET_WM_STATE_MAXIMIZED_VERT", False);
	Atom horz = XInternAtom(d, "_NET_WM_STATE_MAXIMIZED_HORZ", False);
	Atom completa = XInternAtom(d, "_NET_WM_STATE_FULLSCREEN", False);

	Atom tipo = None;
	int formato = 0;
	unsigned long n = 0, resto = 0;
	unsigned char *datos = NULL;
	int tieneVert = 0, tieneHorz = 0, enCompleta = 0;
	if (XGetWindowProperty(d, (Window)w, estado, 0, 1024, False, XA_ATOM,
	        &tipo, &formato, &n, &resto, &datos) == Success && datos != NULL) {
		if (tipo == XA_ATOM && formato == 32) {
			Atom *atomos = (Atom *)datos;
			for (unsigned long i = 0; i < n; i++) {
				if (atomos[i] == vert) tieneVert = 1;
				else if (atomos[i] == horz) tieneHorz = 1;
				else if (atomos[i] == completa) enCompleta = 1;
			}
		}
		XFree(datos);
	}
	if (enCompleta) {
		XCloseDisplay(d);
		return;
	}

	XWindowAttributes attr;
	Window raiz = DefaultRootWindow(d);
	if (XGetWindowAttributes(d, (Window)w, &attr) && attr.root != None) {
		raiz = attr.root;
	}

	XEvent ev;
	memset(&ev, 0, sizeof(ev));
	ev.xclient.type = ClientMessage;
	ev.xclient.window = (Window)w;
	ev.xclient.message_type = estado;
	ev.xclient.format = 32;
	ev.xclient.data.l[0] = (tieneVert && tieneHorz) ? 0 : 1; // _NET_WM_STATE_REMOVE : _NET_WM_STATE_ADD
	ev.xclient.data.l[1] = (long)vert;
	ev.xclient.data.l[2] = (long)horz;
	ev.xclient.data.l[3] = 1; // aplicación normal
	ev.xclient.data.l[4] = 0;

	XSendEvent(d, raiz, False, SubstructureRedirectMask | SubstructureNotifyMask, &ev);
	XCloseDisplay(d);
}
*/
import "C"

import "image/color"

func colorearBarraTitulo(w uintptr, _ color.NRGBA, oscuro bool) {
	o := 0
	if oscuro {
		o = 1
	}
	C.sytueVarianteGTK(C.ulong(w), C.int(o))
}

func identificarVentana(w uintptr, id string) {
	C.sytueIdentificar(C.ulong(w), C.CString(id)) // la libera la función de C
}

func alternarMaximizarVentana(w uintptr) {
	C.sytueAlternarMaximizar(C.ulong(w))
}

func dobleClicRellena() bool { return false }
