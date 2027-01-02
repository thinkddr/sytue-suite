// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <stdint.h>
#import <AppKit/AppKit.h>

// Lo que se comparte: los ficheros, y el texto o, si lo es, el enlace. `json` es {rutas, texto}.
static NSArray *sytueCosas(NSDictionary *d) {
	NSMutableArray *cosas = [NSMutableArray array];
	for (NSString *r in d[@"rutas"]) {
		[cosas addObject:[NSURL fileURLWithPath:r]];
	}
	NSString *texto = d[@"texto"];
	if (texto.length > 0) {
		NSURL *u = [NSURL URLWithString:texto];
		// Con `NSURL` el sistema ofrece lo de los enlaces (y su vista previa); una frase suelta
		// también puede ser una URL válida, así que solo lo es con su https.
		[cosas addObject:([u.scheme isEqualToString:@"https"] && u.host.length > 0 ? (id)u : (id)texto)];
	}
	return cosas;
}

static void sytueCompartir(uintptr_t ventana, _GoString_ json, double x, double y, double ancho, double alto) {
	@autoreleasepool {
		NSData *datos = [NSData dataWithBytes:_GoStringPtr(json) length:_GoStringLen(json)];
		NSArray *cosas = sytueCosas([NSJSONSerialization JSONObjectWithData:datos options:0 error:nil]);
		dispatch_async(dispatch_get_main_queue(), ^{
			// El sistema no lo guarda, y lo necesita hasta que la persona elige.
			static NSSharingServicePicker *selector;
			[selector release];
			selector = [[NSSharingServicePicker alloc] initWithItems:cosas];
			NSView *v = [(NSWindow *)ventana contentView];
			if (v == nil) {
				return;
			}
			NSSize t = v.bounds.size;
			[selector showRelativeToRect:NSMakeRect(x * t.width, y * t.height, ancho * t.width, alto * t.height)
			                      ofView:v
			               preferredEdge:NSRectEdgeMinY];
		});
	}
}

// Para la prueba: qué iría en el menú, por su clase.
static int sytueSonEnlaces(_GoString_ json) {
	@autoreleasepool {
		NSData *datos = [NSData dataWithBytes:_GoStringPtr(json) length:_GoStringLen(json)];
		int n = 0;
		for (id c in sytueCosas([NSJSONSerialization JSONObjectWithData:datos options:0 error:nil])) {
			n += [c isKindOfClass:[NSURL class]] ? 1 : 100;
		}
		return n;
	}
}
*/
import "C"

import "encoding/json"

func puedeCompartir() bool { return true }

func cosas(rutas []string, texto string) (string, error) {
	b, err := json.Marshal(map[string]any{"rutas": append([]string{}, rutas...), "texto": texto})
	return string(b), err
}

func compartir(ventana uintptr, rutas []string, texto string, a Ancla) error {
	c, err := cosas(rutas, texto)
	if err != nil {
		return err
	}
	a = a.desdeAbajo()
	C.sytueCompartir(C.uintptr_t(ventana), c, C.double(a.X), C.double(a.Y), C.double(a.Ancho), C.double(a.Alto))
	return nil
}

// sonEnlaces solo lo usa el guardián (integracion_darwin_test.go): uno por enlace o fichero y
// cien por texto.
func sonEnlaces(rutas []string, texto string) int {
	c, _ := cosas(rutas, texto)
	return int(C.sytueSonEnlaces(c))
}
