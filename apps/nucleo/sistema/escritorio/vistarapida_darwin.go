// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework QuickLookUI
#include <stdint.h>
#import <AppKit/AppKit.h>
#import <QuickLookUI/QuickLookUI.h>

extern void sytueVistaCerrada(void);

// El panel no se le da a quien lo abre: busca quién lo gobierna por la cadena de respondedores
// (la ventana, la aplicación y lo que venga detrás). Las ventanas son de GLFW, así que este se
// cuelga detrás de la aplicación, donde no hay nadie.
@interface SytueVistaRapida : NSResponder <QLPreviewPanelDataSource, QLPreviewPanelDelegate>
@property(nonatomic, copy) NSArray<NSURL *> *ficheros;
@property(nonatomic) NSInteger cual;
@end

@implementation SytueVistaRapida
- (BOOL)acceptsPreviewPanelControl:(QLPreviewPanel *)panel {
	(void)panel;
	return self.ficheros.count > 0;
}
- (void)beginPreviewPanelControl:(QLPreviewPanel *)panel {
	panel.dataSource = self;
	panel.delegate = self;
	[panel reloadData];
	panel.currentPreviewItemIndex = self.cual;
}
- (void)endPreviewPanelControl:(QLPreviewPanel *)panel {
	self.cual = MAX(panel.currentPreviewItemIndex, 0); // vuelve por donde iba
	panel.dataSource = nil;
	panel.delegate = nil;
	sytueVistaCerrada();
}
- (NSInteger)numberOfPreviewItemsInPreviewPanel:(QLPreviewPanel *)panel {
	(void)panel;
	return (NSInteger)self.ficheros.count;
}
- (id<QLPreviewItem>)previewPanel:(QLPreviewPanel *)panel previewItemAtIndex:(NSInteger)i {
	(void)panel;
	return i >= 0 && i < (NSInteger)self.ficheros.count ? self.ficheros[i] : nil;
}
@end

static SytueVistaRapida *sytueVista; // solo en el hilo principal

// `rutas` va en JSON. Con `enseñar` a cero lo deja preparado y no abre nada: es lo que mira la
// prueba.
static void sytueVistaRapida(_GoString_ rutas, int cual, int ensenyar) {
	@autoreleasepool {
		NSData *datos = [NSData dataWithBytes:_GoStringPtr(rutas) length:_GoStringLen(rutas)];
		NSMutableArray<NSURL *> *f = [NSMutableArray array];
		for (NSString *r in [NSJSONSerialization JSONObjectWithData:datos options:0 error:nil]) {
			[f addObject:[NSURL fileURLWithPath:r]];
		}
		dispatch_async(dispatch_get_main_queue(), ^{
			if (sytueVista == nil) {
				sytueVista = [SytueVistaRapida new];
				sytueVista.nextResponder = [NSApp nextResponder];
				[NSApp setNextResponder:sytueVista];
			}
			sytueVista.ficheros = f;
			sytueVista.cual = cual;
			if (!ensenyar) {
				return;
			}
			QLPreviewPanel *panel = [QLPreviewPanel sharedPreviewPanel];
			if (panel.isVisible && panel.currentController == sytueVista) {
				[panel reloadData];
				panel.currentPreviewItemIndex = cual;
				return;
			}
			[panel updateController];
			[panel makeKeyAndOrderFront:nil];
		});
	}
}

// Para la prueba: cuántos ficheros daría el que está detrás de la aplicación, o -1 si el panel
// no lo encontraría o no lo aceptaría.
static int sytueVistaPreparada(void) {
	__block int r = -1;
	dispatch_sync(dispatch_get_main_queue(), ^{
		for (NSResponder *x = NSApp; x != nil; x = x.nextResponder) {
			if ([x respondsToSelector:@selector(acceptsPreviewPanelControl:)] && [x acceptsPreviewPanelControl:nil]) {
				r = (int)[(SytueVistaRapida *)x numberOfPreviewItemsInPreviewPanel:nil];
				return;
			}
		}
	});
	return r;
}
*/
import "C"

import "encoding/json"

func hayVistaRapida() bool { return true }

func vistaRapida(rutas []string, cual int) error { return vistaDe(rutas, cual, true) }

func vistaDe(rutas []string, cual int, ensenyar bool) error {
	b, err := json.Marshal(rutas)
	if err == nil {
		C.sytueVistaRapida(string(b), C.int(cual), bool2int(ensenyar))
	}
	return err
}

// vistaPreparada solo la usa el guardián (integracion_darwin_test.go).
func vistaPreparada() int { return int(C.sytueVistaPreparada()) }
