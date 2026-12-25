// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && cgo

package sistema

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#include <stdint.h>
#import <AppKit/AppKit.h>

extern void sytueAjustesCambiados(void);

static int sytueMasContraste(void) {
	return [NSWorkspace sharedWorkspace].accessibilityDisplayShouldIncreaseContrast;
}
static int sytueMenosMovimiento(void) {
	return [NSWorkspace sharedWorkspace].accessibilityDisplayShouldReduceMotion;
}

// Un solo aviso para todo lo de Accesibilidad → Pantalla. Lo da el centro de NSWorkspace y no
// el de siempre: apuntarse al otro no falla, solo no llega nunca.
static void sytueSeguirAjustes(void) {
	static id oyente;
	static dispatch_once_t una;
	dispatch_once(&una, ^{
		oyente = [[[NSWorkspace sharedWorkspace] notificationCenter]
			addObserverForName:NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification
			            object:nil
			             queue:nil
			        usingBlock:^(NSNotification *n) {
			        	(void)n;
			        	sytueAjustesCambiados();
			        }];
		(void)oyente;
	});
}

// Para la prueba: el aviso, que no sale de este proceso.
static void sytueFingirAjustes(void) {
	[[[NSWorkspace sharedWorkspace] notificationCenter]
		postNotificationName:NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification
		              object:nil];
}
*/
import "C"

import "sync"

// Al sistema y no a `defaults read com.apple.universalaccess`, que era un proceso por
// pregunta.
func masContraste() bool    { return C.sytueMasContraste() != 0 }
func menosMovimiento() bool { return C.sytueMenosMovimiento() != 0 }

// macOS no tiene un tamaño de texto para todo el sistema: el de Accesibilidad es una lista
// de apps suyas.
func escalaTexto() float32 { return 1 }

var (
	oyentesMu      sync.Mutex
	oyentesAjustes = map[*byte]func(){}
)

func alCambiarAjustes(f func()) (parar func(), err error) {
	quien := new(byte)
	oyentesMu.Lock()
	oyentesAjustes[quien] = f
	oyentesMu.Unlock()
	C.sytueSeguirAjustes()
	return func() {
		oyentesMu.Lock()
		defer oyentesMu.Unlock()
		delete(oyentesAjustes, quien)
	}, nil
}

func ajustesCambiados() {
	oyentesMu.Lock()
	defer oyentesMu.Unlock()
	for _, f := range oyentesAjustes {
		go f()
	}
}

// fingirAjustes solo lo usa el guardián (seguir_darwin_test.go).
func fingirAjustes() { C.sytueFingirAjustes() }
