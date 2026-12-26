// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework Foundation
#include <stdint.h>
#import <AppKit/AppKit.h>
#import <Foundation/Foundation.h>

extern void sytueAppReabierta(void);

// FourCC estándar de Apple Events (`kCoreEventClass` = 'aevt', `kAEReopenApplication` = 'rapp').
static const AEEventClass kSytueCoreEventClass = 0x61657674;
static const AEEventID kSytueReopenAppEvent = 0x72617070;

@interface SytueReabrirHandler : NSObject
- (void)manejarReabrir:(NSAppleEventDescriptor *)evento conRespuesta:(NSAppleEventDescriptor *)respuesta;
- (void)alActivarse:(NSNotification *)nota;
@end

@implementation SytueReabrirHandler
- (void)manejarReabrir:(NSAppleEventDescriptor *)evento conRespuesta:(NSAppleEventDescriptor *)respuesta {
	(void)evento;
	(void)respuesta;
	sytueAppReabierta();
}

- (void)alActivarse:(NSNotification *)nota {
	(void)nota;
	// Al cambiar con ⌘Tab a una app residente cuya ventana está oculta (`orderOut:`),
	// macOS activa el proceso sin enviar `kAEReopenApplication`. Si no hay ninguna
	// ventana principal visible, pedimos mostrarla de nuevo.
	BOOL algunaVisible = NO;
	BOOL hayVentanaPrincipal = NO;
	for (NSWindow *win in [NSApp windows]) {
		if (![win canBecomeMainWindow]) {
			continue;
		}
		hayVentanaPrincipal = YES;
		if ([win isVisible] && ![win isMiniaturized]) {
			algunaVisible = YES;
			break;
		}
	}
	if (hayVentanaPrincipal && !algunaVisible) {
		sytueAppReabierta();
	}
}
@end

static SytueReabrirHandler *sytueReabrirInstancia = nil;

static void sytueRegistrarReabrir(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (sytueReabrirInstancia != nil) {
			return;
		}
		sytueReabrirInstancia = [[SytueReabrirHandler alloc] init];
		[[NSAppleEventManager sharedAppleEventManager]
			setEventHandler:sytueReabrirInstancia
			    andSelector:@selector(manejarReabrir:conRespuesta:)
			  forEventClass:kSytueCoreEventClass
			     andEventID:kSytueReopenAppEvent];
		[[NSNotificationCenter defaultCenter]
			addObserver:sytueReabrirInstancia
			   selector:@selector(alActivarse:)
			       name:NSApplicationDidBecomeActiveNotification
			     object:NSApp];
	});
}

static void sytueActivarApp(void) {
	void (^activar)(void) = ^{
		[NSApp activateIgnoringOtherApps:YES];
		for (NSWindow *win in [NSApp windows]) {
			if (![win canBecomeMainWindow]) {
				continue;
			}
			if ([win isMiniaturized]) {
				[win deminiaturize:nil];
			}
			NSView *cv = [win contentView];
			if (cv != nil) {
				[cv setNeedsDisplay:YES];
			}
		}
	};
	if ([NSThread isMainThread]) {
		activar();
	} else {
		dispatch_async(dispatch_get_main_queue(), activar);
	}
}
*/
import "C"

func registrarReabrir() { C.sytueRegistrarReabrir() }

func activarApp() { C.sytueActivarApp() }
