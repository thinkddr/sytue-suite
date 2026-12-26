// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <string.h>
#import <AppKit/AppKit.h>

extern void sytueServicio(char *servicio, char *texto, char *rutas);

// Un método por servicio: `NSMessage` del Info.plist es la primera parte de su nombre.
@interface SytueServicios : NSObject
@end

@implementation SytueServicios
- (void)dar:(NSString *)servicio de:(NSPasteboard *)p {
	NSMutableArray<NSString *> *rutas = [NSMutableArray array];
	for (NSURL *u in [p readObjectsForClasses:@[[NSURL class]] options:@{NSPasteboardURLReadingFileURLsOnlyKey : @YES}]) {
		[rutas addObject:u.path];
	}
	// Sobre ficheros, el texto es su ruta: no es lo que la persona ha elegido.
	NSString *texto = rutas.count > 0 ? @"" : [p stringForType:NSPasteboardTypeString];
	NSData *json = [NSJSONSerialization dataWithJSONObject:rutas options:0 error:nil];
	NSString *r = [[[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding] autorelease];
	sytueServicio((char *)servicio.UTF8String, (char *)(texto ?: @"").UTF8String, (char *)r.UTF8String);
}
- (void)nota:(NSPasteboard *)p userData:(NSString *)d error:(NSString **)e { (void)d, (void)e; [self dar:@"nota" de:p]; }
- (void)correo:(NSPasteboard *)p userData:(NSString *)d error:(NSString **)e { (void)d, (void)e; [self dar:@"correo" de:p]; }
- (void)adjuntar:(NSPasteboard *)p userData:(NSString *)d error:(NSString **)e { (void)d, (void)e; [self dar:@"adjuntar" de:p]; }
- (void)subir:(NSPasteboard *)p userData:(NSString *)d error:(NSString **)e { (void)d, (void)e; [self dar:@"subir" de:p]; }
@end

static void sytueOfrecerServicios(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if ([NSApp servicesProvider] == nil) {
			[NSApp setServicesProvider:[SytueServicios new]];
		}
	});
}

// Para la prueba: pedir un servicio como lo pide el sistema, por el nombre de su `NSMessage`,
// con un portapapeles propio que se tira al acabar. 0 si no existe.
static int sytuePedirServicio(_GoString_ mensaje, _GoString_ texto, _GoString_ ruta) {
	@autoreleasepool {
		SytueServicios *s = [[SytueServicios new] autorelease];
		NSString *n = [[[NSString alloc] initWithBytes:_GoStringPtr(mensaje) length:_GoStringLen(mensaje) encoding:NSUTF8StringEncoding] autorelease];
		SEL sel = NSSelectorFromString([n stringByAppendingString:@":userData:error:"]);
		if (![s respondsToSelector:sel]) {
			return 0;
		}
		NSPasteboard *p = [NSPasteboard pasteboardWithUniqueName];
		[p clearContents];
		if (_GoStringLen(ruta) > 0) {
			NSString *r = [[[NSString alloc] initWithBytes:_GoStringPtr(ruta) length:_GoStringLen(ruta) encoding:NSUTF8StringEncoding] autorelease];
			[p writeObjects:@[[NSURL fileURLWithPath:r]]];
		} else {
			[p setString:[[[NSString alloc] initWithBytes:_GoStringPtr(texto) length:_GoStringLen(texto) encoding:NSUTF8StringEncoding] autorelease]
			     forType:NSPasteboardTypeString];
		}
		((void (*)(id, SEL, NSPasteboard *, NSString *, NSString **))[s methodForSelector:sel])(s, sel, p, nil, NULL);
		[p releaseGlobally];
		return 1;
	}
}
*/
import "C"

import (
	"encoding/json"
	"sync/atomic"
)

var quienSirve atomic.Pointer[func(servicio, texto string, rutas []string)]

func alServicio(f func(servicio, texto string, rutas []string)) {
	quienSirve.Store(&f)
	if hayPaquete() {
		C.sytueOfrecerServicios()
	}
}

func servir(servicio, texto, rutas string) {
	f := quienSirve.Load()
	var r []string
	if f == nil || json.Unmarshal([]byte(rutas), &r) != nil {
		return
	}
	go (*f)(servicio, texto, r)
}

// pedirServicio solo lo usa el guardián (integracion_darwin_test.go).
func pedirServicio(mensaje, texto, ruta string) bool {
	return C.sytuePedirServicio(mensaje, texto, ruta) != 0
}
