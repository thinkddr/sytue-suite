// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build ios && cgo

package sistema

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework UIKit -framework Foundation
#import <UIKit/UIKit.h>
#include <stdlib.h>

extern void sytueCerrojosFondo(void);
extern void sytueCerrojosPrimerPlano(void);
extern void sytueCerrojosAgotado(void);

// sytueSeguir pide a iOS unos segundos más con la app en segundo plano y devuelve el
// identificador de la tarea. El aviso de que se acaba el tiempo la cierra él mismo: una
// tarea que no se cierra a tiempo hace que iOS mate la app. Con `cerrojos`, antes de
// cerrarla suelta los cerrojos de fichero (ajustes.FondoAgotado): iOS puede suspender la
// app en cuanto se cierra. Se llama desde cualquier hilo (UIApplication lo admite para
// este método); el aviso corre en el principal.
static unsigned long sytueSeguir(const char *nombre, int cerrojos) {
	@autoreleasepool {
		__block UIBackgroundTaskIdentifier id = UIBackgroundTaskInvalid;
		UIApplication *app = [UIApplication sharedApplication];
		id = [app beginBackgroundTaskWithName:[NSString stringWithUTF8String:nombre] expirationHandler:^{
			if (cerrojos) sytueCerrojosAgotado();
			if (id != UIBackgroundTaskInvalid) {
				[app endBackgroundTask:id];
				id = UIBackgroundTaskInvalid;
			}
		}];
		return (unsigned long)id;
	}
}

static int sytueSeguirConcedido(unsigned long id) {
	return (UIBackgroundTaskIdentifier)id != UIBackgroundTaskInvalid;
}

static void sytueTerminar(unsigned long id) {
	if ((UIBackgroundTaskIdentifier)id == UIBackgroundTaskInvalid) return;
	dispatch_async(dispatch_get_main_queue(), ^{
		[[UIApplication sharedApplication] endBackgroundTask:(UIBackgroundTaskIdentifier)id];
	});
}

// sytueSeguirCerrojos sigue el paso de la app a segundo plano y su vuelta con los avisos
// de UIKit, y no con los de Fyne: llegan en el hilo principal, y hasta que no se atienden
// iOS no suspende la app (cola nula: el bloque corre dentro del aviso). Los de la escena
// no valen: la app sigue delante mientras quede una. Lanzada en segundo plano no hay
// aviso de pasar a él, y se mira al acabar de arrancar.
static void sytueSeguirCerrojos(void) {
	@autoreleasepool {
		NSNotificationCenter *centro = [NSNotificationCenter defaultCenter];
		[centro addObserverForName:UIApplicationDidFinishLaunchingNotification object:nil queue:nil usingBlock:^(NSNotification *aviso) {
			if ([UIApplication sharedApplication].applicationState == UIApplicationStateBackground) sytueCerrojosFondo();
		}];
		[centro addObserverForName:UIApplicationDidEnterBackgroundNotification object:nil queue:nil usingBlock:^(NSNotification *aviso) {
			sytueCerrojosFondo();
		}];
		for (NSNotificationName nombre in @[UIApplicationWillEnterForegroundNotification, UIApplicationDidBecomeActiveNotification]) {
			[centro addObserverForName:nombre object:nil queue:nil usingBlock:^(NSNotification *aviso) {
				sytueCerrojosPrimerPlano();
			}];
		}
	}
}
*/
import "C"

import (
	"sync"
	"unsafe"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// Los cerrojos de la suite son flock en el App Group: con uno tomado, iOS mata la app al
// suspenderla (0xdead10cc). ajustes los lleva apuntados y aquí se le dice cuándo pasa la
// app a segundo plano, se le da tiempo para soltarlos y se le avisa cuando se acaba.
func init() {
	ajustes.AlSostenerCerrojo(seguirConCerrojos)
	C.sytueSeguirCerrojos()
}

func seguirEnFondo(nombre string) func() {
	terminar, _ := seguir(nombre, 0)
	return terminar
}

// seguirConCerrojos es seguirEnFondo para los cerrojos: nil si iOS no da más tiempo.
func seguirConCerrojos(nombre string) func() {
	terminar, concedido := seguir(nombre, 1)
	if !concedido {
		return nil
	}
	return terminar
}

func seguir(nombre string, cerrojos C.int) (terminar func(), concedido bool) {
	n := C.CString(nombre)
	defer C.free(unsafe.Pointer(n))
	id := C.sytueSeguir(n, cerrojos)
	return sync.OnceFunc(func() { C.sytueTerminar(id) }), C.sytueSeguirConcedido(id) != 0
}
