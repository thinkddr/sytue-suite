// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <stdint.h>
#import <AppKit/AppKit.h>
#import <objc/runtime.h>

static NSString *sytueTextoDock(_GoString_ s) {
	return [[[NSString alloc] initWithBytes:_GoStringPtr(s) length:_GoStringLen(s) encoding:NSUTF8StringEncoding] autorelease] ?: @"";
}

@interface SytueAccionesDock : NSObject
- (void)abrir:(NSMenuItem *)entrada;
@end

@implementation SytueAccionesDock
// Con ESTE paquete y no con el que el sistema elija para el esquema: con la app del .dmg y
// la de la tienda instaladas a la vez, el enlace a secas podría abrir la otra.
- (void)abrir:(NSMenuItem *)entrada {
	NSURL *u = [NSURL URLWithString:entrada.representedObject];
	if (u != nil) {
		[[NSWorkspace sharedWorkspace] openURLs:@[u]
		                   withApplicationAtURL:[[NSBundle mainBundle] bundleURL]
		                          configuration:[NSWorkspaceOpenConfiguration configuration]
		                      completionHandler:nil];
	}
}
@end

static SytueAccionesDock *sytueDestinoDock; // solo en el hilo principal, como el menú
static NSMenu *sytueMenuDock;

static NSMenu *sytueDarMenuDock(id yo, SEL orden, NSApplication *app) {
	(void)yo, (void)orden, (void)app;
	return sytueMenuDock;
}

// El menú lo pide AppKit al delegado de la aplicación, que es de GLFW. Se le añade el método
// que no tiene en vez de poner otro delegado: es él quien atiende el cierre y las pantallas.
static void sytueAccionesDock(_GoString_ json) {
	@autoreleasepool {
		NSData *datos = [sytueTextoDock(json) dataUsingEncoding:NSUTF8StringEncoding];
		NSArray<NSDictionary *> *acciones = [NSJSONSerialization JSONObjectWithData:datos options:0 error:nil];
		dispatch_async(dispatch_get_main_queue(), ^{
			if (sytueDestinoDock == nil) {
				sytueDestinoDock = [SytueAccionesDock new];
			}
			NSMenu *m = [[NSMenu alloc] initWithTitle:@""];
			for (NSDictionary *a in acciones) {
				NSMenuItem *i = [m addItemWithTitle:a[@"Titulo"] action:@selector(abrir:) keyEquivalent:@""];
				i.target = sytueDestinoDock;
				i.representedObject = a[@"URL"];
			}
			[sytueMenuDock release];
			sytueMenuDock = m;
			id delegado = [NSApp delegate];
			if (delegado != nil) {
				class_addMethod([delegado class], @selector(applicationDockMenu:), (IMP)sytueDarMenuDock, "@@:@");
			}
		});
	}
}

static int sytueHayPaquete(void) { return [[NSBundle mainBundle] bundleIdentifier] != nil; }

// Para la prueba: un delegado como el de GLFW, sin el método, y lo que contesta después. Las
// entradas, separadas por saltos de línea, con su enlace detrás de una barra.
@interface SytueDelegadoPrueba : NSObject <NSApplicationDelegate>
@end
@implementation SytueDelegadoPrueba
@end

static void sytuePonerDelegadoPrueba(void) {
	dispatch_sync(dispatch_get_main_queue(), ^{
		[[NSApplication sharedApplication] setDelegate:[SytueDelegadoPrueba new]];
	});
}

static char *sytueMenuDockPuesto(void) {
	__block char *r = NULL;
	dispatch_sync(dispatch_get_main_queue(), ^{
		@autoreleasepool {
			id d = [NSApp delegate];
			if (![d respondsToSelector:@selector(applicationDockMenu:)]) {
				return;
			}
			NSMutableString *s = [NSMutableString string];
			for (NSMenuItem *i in [d applicationDockMenu:NSApp].itemArray) {
				[s appendFormat:@"%@|%@\n", i.title, i.representedObject];
			}
			r = strdup(s.UTF8String);
		}
	});
	return r;
}
*/
import "C"

import "encoding/json"

func ponerAccionesRapidas(_ string, a []AccionRapida) error {
	if !hayPaquete() {
		return ErrNoDisponible // `go run` o un binario suelto: no hay a quién abrirle el enlace
	}
	return menuDelDock(a)
}

func menuDelDock(a []AccionRapida) error {
	b, err := json.Marshal(a)
	if err == nil {
		C.sytueAccionesDock(string(b))
	}
	return err
}

// hayPaquete dice si se corre desde un .app. Fuera de él —`go run`, las pruebas— lo que va a
// nombre de la app (avisos, recientes, mandos, servicios) o no existe o aborta el proceso.
func hayPaquete() bool { return C.sytueHayPaquete() != 0 }

// Lo que sigue solo lo usa el guardián (integracion_darwin_test.go).

func ponerDelegadoPrueba() { C.sytuePonerDelegadoPrueba() }

func menuDockPuesto() string { return C.GoString(C.sytueMenuDockPuesto()) }
