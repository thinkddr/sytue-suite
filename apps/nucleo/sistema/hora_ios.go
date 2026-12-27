// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build ios && cgo

package sistema

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation
#include <stdlib.h>
#include <string.h>
#import <Foundation/Foundation.h>

// sytueZona es la zona de iOS («Europe/Madrid») y, en `desfase`, sus segundos sobre UTC de
// ahora. iOS guarda la que tenía al arrancar la app: hay que decirle que la mire otra vez.
// Devuelve una copia que se suelta con sytueZonaLibre.
static char *sytueZona(long *desfase) {
	@autoreleasepool {
		[NSTimeZone resetSystemTimeZone];
		NSTimeZone *z = [NSTimeZone systemTimeZone];
		*desfase = (long)[z secondsFromGMT];
		return z.name ? strdup([z.name UTF8String]) : NULL;
	}
}

static void sytueZonaLibre(char *p) { free(p); }
*/
import "C"

import _ "time/tzdata" // iOS no deja leer las suyas

// zonaDelTelefono pregunta a iOS su zona y su desfase de ahora.
func zonaDelTelefono() (nombre string, desfase int) {
	var s C.long
	c := C.sytueZona(&s)
	if c == nil {
		return "", 0
	}
	defer C.sytueZonaLibre(c)
	return C.GoString(c), int(s)
}
