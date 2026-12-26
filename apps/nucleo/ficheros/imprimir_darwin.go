// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && cgo && !tienda

package ficheros

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework PDFKit
#include <stdint.h>
#import <AppKit/AppKit.h>
#import <PDFKit/PDFKit.h>

// El PDF, si se puede imprimir desde aquí. Con contraseña o con la impresión prohibida por su
// autor, nil: que lo diga el visor.
static PDFDocument *sytuePDFImprimible(_GoString_ ruta) {
	NSString *n = [[[NSString alloc] initWithBytes:_GoStringPtr(ruta) length:_GoStringLen(ruta) encoding:NSUTF8StringEncoding] autorelease];
	PDFDocument *pdf = n == nil ? nil : [[[PDFDocument alloc] initWithURL:[NSURL fileURLWithPath:n]] autorelease];
	if (pdf.pageCount == 0 || pdf.isLocked || !pdf.allowsPrinting) {
		return nil;
	}
	return pdf;
}

static int sytueSePuedeImprimir(_GoString_ ruta) {
	@autoreleasepool {
		return sytuePDFImprimible(ruta) != nil;
	}
}

// 1 si el panel ha salido. Se llama desde una rutina propia; la aplicación y sus ventanas, en
// el hilo principal, que en Fyne vacía su cola en cada vuelta del bucle.
static int sytueImprimir(_GoString_ ruta) {
	if (NSApp == nil) {
		return 0;
	}
	__block int r = 0;
	@autoreleasepool {
		PDFDocument *pdf = sytuePDFImprimible(ruta);
		if (pdf == nil) {
			return 0;
		}
		void (^mostrar)(void) = ^{
			NSWindow *w = [NSApp keyWindow] ?: [NSApp mainWindow];
			if (w == nil || w.attachedSheet != nil) {
				return;
			}
			NSPrintOperation *o = [pdf printOperationForPrintInfo:[NSPrintInfo sharedPrintInfo]
			                                          scalingMode:kPDFPrintPageScaleDownToFit
			                                           autoRotate:YES];
			if (o == nil) {
				return;
			}
			o.jobTitle = pdf.documentURL.lastPathComponent;
			[o runOperationModalForWindow:w delegate:nil didRunSelector:NULL contextInfo:NULL];
			r = 1;
		};
		if ([NSThread isMainThread]) {
			mostrar();
		} else {
			dispatch_sync(dispatch_get_main_queue(), mostrar);
		}
	}
	return r;
}
*/
import "C"

// panelImprimir enseña el panel de impresión con ese PDF y dice si ha podido.
func panelImprimir(ruta string) bool { return C.sytueImprimir(ruta) != 0 }

// sePuedeImprimir es la decisión de panelImprimir, que sin ventana no se llega a tomar. Solo lo
// usa el guardián: cgo no entra en un _test.go.
func sePuedeImprimir(ruta string) bool { return C.sytueSePuedeImprimir(ruta) != 0 }
