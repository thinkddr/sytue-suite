// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <stdint.h>
#import <AppKit/AppKit.h>

// El Dock no tiene barra de progreso: se le da una vista que pinta el icono de la app y la
// barra encima. El número de no leídos (`badgeLabel`) lo pone el Dock por encima de ella.
@interface SytueIconoConBarra : NSView {
@public
	double fraccion;
}
@end

@implementation SytueIconoConBarra
- (void)drawRect:(NSRect)sucio {
	(void)sucio;
	NSRect todo = self.bounds;
	[[NSApp applicationIconImage] drawInRect:todo fromRect:NSZeroRect operation:NSCompositingOperationSourceOver fraction:1];
	CGFloat alto = todo.size.height * 0.1, margen = todo.size.width * 0.1;
	NSRect hueco = NSMakeRect(margen, margen, todo.size.width - 2 * margen, alto);
	[[NSColor colorWithWhite:0 alpha:0.75] setFill];
	[[NSBezierPath bezierPathWithRoundedRect:hueco xRadius:alto / 2 yRadius:alto / 2] fill];
	NSRect lleno = NSInsetRect(hueco, 2, 2);
	// Nunca más estrecha que alta: al 1 % un óvalo de punta no se lee como una barra.
	lleno.size.width = MAX(lleno.size.width * fraccion, lleno.size.height);
	[[NSColor whiteColor] setFill];
	[[NSBezierPath bezierPathWithRoundedRect:lleno xRadius:lleno.size.height / 2 yRadius:lleno.size.height / 2] fill];
}
@end

// El Dock solo se toca desde el hilo principal. Negativa, quita la barra.
static void sytueProgreso(double fraccion) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSDockTile *dock = [NSApp dockTile];
		if (fraccion < 0) {
			dock.contentView = nil;
		} else {
			SytueIconoConBarra *v = (SytueIconoConBarra *)dock.contentView;
			if (![v isKindOfClass:[SytueIconoConBarra class]]) {
				v = [[[SytueIconoConBarra alloc] initWithFrame:NSMakeRect(0, 0, dock.size.width, dock.size.height)] autorelease];
				dock.contentView = v;
			}
			v->fraccion = fraccion;
		}
		[dock display];
	});
}

// Para la prueba: cuánta barra está pintada (en tanto por uno del ancho del hueco), o -1 sin
// barra. Pinta la vista en una imagen y cuenta lo blanco en la línea de en medio.
static double sytueBarraPintada(void) {
	__block double r = -1;
	dispatch_sync(dispatch_get_main_queue(), ^{
		@autoreleasepool {
			NSView *v = [NSApp dockTile].contentView;
			if (![v isKindOfClass:[SytueIconoConBarra class]]) {
				return;
			}
			NSBitmapImageRep *b = [v bitmapImageRepForCachingDisplayInRect:v.bounds];
			[v cacheDisplayInRect:v.bounds toBitmapImageRep:b];
			NSInteger ancho = b.pixelsWide, y = b.pixelsHigh - (NSInteger)(b.pixelsHigh * 0.15), blancos = 0;
			for (NSInteger x = 0; x < ancho; x++) {
				NSColor *c = [[b colorAtX:x y:y] colorUsingColorSpace:[NSColorSpace deviceRGBColorSpace]];
				if (c.alphaComponent > 0.9 && c.redComponent > 0.9 && c.greenComponent > 0.9 && c.blueComponent > 0.9) {
					blancos++;
				}
			}
			r = blancos / (ancho * 0.8);
		}
	});
	return r;
}
*/
import "C"

// fijarVentana: aquí el icono es de la app y no de la ventana.
func fijarVentana(uintptr) {}

func progreso(_ string, fraccion float64) error {
	C.sytueProgreso(C.double(fraccion))
	return nil
}

// barraPintada solo la usa el guardián (integracion_darwin_test.go): cgo no entra en un
// `_test.go`.
func barraPintada() float64 { return float64(C.sytueBarraPintada()) }
