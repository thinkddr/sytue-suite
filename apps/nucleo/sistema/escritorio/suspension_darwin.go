// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <stdint.h>
#import <AppKit/AppKit.h>

extern void sytueSucesoEquipo(int suceso);

// Los números son los de SucesoEquipo (suspension.go).
@interface SytueSucesosEquipo : NSObject
@end

@implementation SytueSucesosEquipo
- (void)alDormir:(NSNotification *)n { (void)n; sytueSucesoEquipo(0); }
- (void)alDespertar:(NSNotification *)n { (void)n; sytueSucesoEquipo(1); }
- (void)alBloquear:(NSNotification *)n { (void)n; sytueSucesoEquipo(2); }
- (void)alDesbloquear:(NSNotification *)n { (void)n; sytueSucesoEquipo(3); }
@end

// Una sola vez por proceso. Dormir y despertar los da NSWorkspace; el bloqueo de la pantalla
// no tiene API y lo cuenta el sistema a todas las apps por el centro distribuido (en el
// sandbox puede no llegar: con lo primero basta). `DeliverImmediately` porque a una app que
// no está delante se le guardan hasta que vuelva, y aquí importa justo entonces.
static void sytueSeguirEquipo(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		static SytueSucesosEquipo *oyente;
		if (oyente != nil) {
			return;
		}
		oyente = [SytueSucesosEquipo new];
		NSNotificationCenter *equipo = [[NSWorkspace sharedWorkspace] notificationCenter];
		[equipo addObserver:oyente selector:@selector(alDormir:) name:NSWorkspaceWillSleepNotification object:nil];
		[equipo addObserver:oyente selector:@selector(alDespertar:) name:NSWorkspaceDidWakeNotification object:nil];
		NSDistributedNotificationCenter *todos = [NSDistributedNotificationCenter defaultCenter];
		[todos addObserver:oyente selector:@selector(alBloquear:) name:@"com.apple.screenIsLocked" object:nil
		    suspensionBehavior:NSNotificationSuspensionBehaviorDeliverImmediately];
		[todos addObserver:oyente selector:@selector(alDesbloquear:) name:@"com.apple.screenIsUnlocked" object:nil
		    suspensionBehavior:NSNotificationSuspensionBehaviorDeliverImmediately];
	});
}

// Para la prueba: el aviso de NSWorkspace, que no sale de este proceso.
static void sytueFingirSuceso(int despertar) {
	dispatch_sync(dispatch_get_main_queue(), ^{
		[[[NSWorkspace sharedWorkspace] notificationCenter]
			postNotificationName:(despertar ? NSWorkspaceDidWakeNotification : NSWorkspaceWillSleepNotification)
			              object:[NSWorkspace sharedWorkspace]];
	});
}
*/
import "C"

import "sync"

// oyentesEquipo son los que escuchan; cada uno con su cola, para que le llegue en orden y en
// su rutina sin parar al hilo principal, que es donde avisa el sistema.
var (
	oyentesMu     sync.Mutex
	oyentesEquipo = map[int]chan SucesoEquipo{}
	oyenteNuevo   int
)

func alSuceso(f func(SucesoEquipo)) (parar func(), err error) {
	c := make(chan SucesoEquipo, 16)
	oyentesMu.Lock()
	oyenteNuevo++
	n := oyenteNuevo
	oyentesEquipo[n] = c
	oyentesMu.Unlock()
	go func() {
		for s := range c {
			f(s)
		}
	}()
	C.sytueSeguirEquipo()
	return sync.OnceFunc(func() {
		oyentesMu.Lock()
		defer oyentesMu.Unlock()
		delete(oyentesEquipo, n)
		close(c)
	}), nil
}

func repartirSuceso(s SucesoEquipo) {
	oyentesMu.Lock()
	defer oyentesMu.Unlock()
	for _, c := range oyentesEquipo {
		select {
		case c <- s:
		default: // dieciséis sin atender: esa rutina está atascada, y aquí no se espera a nadie
		}
	}
}

// fingirSuceso solo lo usa el guardián (integracion_darwin_test.go).
func fingirSuceso(despertar bool) { C.sytueFingirSuceso(bool2int(despertar)) }
