// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <stdlib.h>
#include <string.h>
#import <AppKit/AppKit.h>

static void sytueApuntarReciente(_GoString_ ruta) {
	@autoreleasepool {
		NSString *r = [[[NSString alloc] initWithBytes:_GoStringPtr(ruta) length:_GoStringLen(ruta) encoding:NSUTF8StringEncoding] autorelease];
		if (r == nil) {
			return;
		}
		NSURL *u = [NSURL fileURLWithPath:r isDirectory:NO];
		dispatch_async(dispatch_get_main_queue(), ^{
			[[NSDocumentController sharedDocumentController] noteNewRecentDocumentURL:u];
		});
	}
}

// Una ruta por línea, de la más nueva a la más vieja (es como las da el sistema). Quien llama
// la libera.
static char *sytueRecientes(void) {
	__block char *r = NULL;
	void (^leer)(void) = ^{
		@autoreleasepool {
			NSMutableString *s = [NSMutableString string];
			for (NSURL *u in [[NSDocumentController sharedDocumentController] recentDocumentURLs]) {
				if (u.isFileURL && [u.path rangeOfString:@"\n"].location == NSNotFound) {
					[s appendFormat:@"%@\n", u.path];
				}
			}
			r = strdup(s.UTF8String);
		}
	};
	if ([NSThread isMainThread]) {
		leer();
	} else {
		dispatch_sync(dispatch_get_main_queue(), leer);
	}
	return r;
}

static void sytueOlvidarRecientes(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		[[NSDocumentController sharedDocumentController] clearRecentDocuments:nil];
	});
}

static void sytueLibreRecientes(char *p) { free(p); }
*/
import "C"

import "strings"

// Los guarda NSDocumentController a nombre del paquete: son los del menú del Dock y los de
// Archivo ▸ Abrir recientes. Cuántos, lo dice el sistema.
func apuntarReciente(ruta, _ string) error {
	if !hayPaquete() {
		return ErrNoDisponible
	}
	C.sytueApuntarReciente(ruta)
	return nil
}

func recientes() []string {
	if !hayPaquete() {
		return nil
	}
	c := C.sytueRecientes()
	defer C.sytueLibreRecientes(c)
	return strings.FieldsFunc(C.GoString(c), func(r rune) bool { return r == '\n' })
}

func olvidarRecientes() error {
	if !hayPaquete() {
		return ErrNoDisponible
	}
	C.sytueOlvidarRecientes()
	return nil
}
