// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && tienda

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreServices -framework ServiceManagement
#include <string.h>
#import <AppKit/AppKit.h>
#import <CoreServices/CoreServices.h>
#import <ServiceManagement/ServiceManagement.h>

static int sytueArranca(void) {
	return [SMAppService mainAppService].status == SMAppServiceStatusEnabled;
}

// NULL, hecho. Si la persona la quitó antes en Ajustes, el sistema pide que sea ella quien la
// vuelva a poner: se le abre esa página, que es la que acaba de pedir.
static char *sytuePonerArranque(int si) {
	@autoreleasepool {
		SMAppService *s = [SMAppService mainAppService];
		NSError *e = nil;
		BOOL hecho = si ? [s registerAndReturnError:&e] : [s unregisterAndReturnError:&e];
		if (si && s.status == SMAppServiceStatusRequiresApproval) {
			[SMAppService openSystemSettingsLoginItems];
			return NULL;
		}
		return hecho ? NULL : strdup((e.localizedDescription ?: @"SMAppService").UTF8String);
	}
}

static int sytueAlEntrar;
// Go no enlaza una variable `static` leída con `C.`: se pide con una función.
static int sytueVinoDeAlEntrar(void) { return sytueAlEntrar; }

// Al arrancarla por esto el sistema no pasa argumentos: lo dice el suceso de apertura, que
// solo está mientras se atiende. Por eso se apunta antes de que exista la aplicación.
static void sytueMirarApertura(void) {
	[[NSNotificationCenter defaultCenter]
		addObserverForName:NSApplicationDidFinishLaunchingNotification
		            object:nil
		             queue:nil
		        usingBlock:^(NSNotification *n) {
		        	(void)n;
		        	NSAppleEventDescriptor *s = [[NSAppleEventManager sharedAppleEventManager] currentAppleEvent];
		        	sytueAlEntrar = s.eventID == kAEOpenApplication &&
		        		[s paramDescriptorForKeyword:keyAEPropData].enumCodeValue == keyAELaunchedAsLogInItem;
		        }];
}
*/
import "C"

import "errors"

func init() { C.sytueMirarApertura() }

func arrancadaAlEntrar() bool { return C.sytueVinoDeAlEntrar() != 0 }

// Sin paquete (`go run`, pruebas) no se pregunta: apuntaría entre los ítems de inicio de quien
// las corre lo que no es una app.
func alIniciarSesion(_, _, _ string, si bool) error {
	if !hayPaquete() {
		return ErrNoDisponible
	}
	if f := C.sytuePonerArranque(bool2int(si)); f != nil {
		return errors.New(C.GoString(f)) // el texto se queda sin liberar: pasa una vez, si pasa
	}
	return nil
}

func arrancaAlIniciarSesion(string) bool { return hayPaquete() && C.sytueArranca() != 0 }
