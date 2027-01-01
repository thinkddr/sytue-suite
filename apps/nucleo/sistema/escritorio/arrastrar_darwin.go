// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework UniformTypeIdentifiers
#include <stdint.h>
#include <stdlib.h>
#import <AppKit/AppKit.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>

extern char *sytueEscribirPromesa(int promesa, char *destino);

// Un movimiento o un botón soltado que no han pasado, para la ventana de GLFW.
static NSEvent *sytueRaton(NSWindow *w, NSEventType tipo) {
	return [NSEvent mouseEventWithType:tipo
	                          location:[w mouseLocationOutsideOfEventStream]
	                     modifierFlags:0
	                         timestamp:[NSApp currentEvent].timestamp
	                      windowNumber:w.windowNumber
	                           context:nil
	                       eventNumber:0
	                        clickCount:1
	                          pressure:(tipo == NSEventTypeLeftMouseUp ? 0 : 1)];
}

// Quien arrastra: dice que se COPIA y nada más (un «mover» le diría al Finder que puede borrar
// el original), escribe lo prometido cuando se suelta y avisa a la ventana de que el botón ya
// no está apretado.
@interface SytueArrastre : NSObject <NSDraggingSource, NSFilePromiseProviderDelegate>
@property(nonatomic, retain) NSView *vista;
@end

@implementation SytueArrastre
- (NSDragOperation)draggingSession:(NSDraggingSession *)s sourceOperationMaskForDraggingContext:(NSDraggingContext)c {
	(void)s;
	// En la propia app no: soltarlo de vuelta lo subiría otra vez.
	return c == NSDraggingContextOutsideApplication ? NSDragOperationCopy : NSDragOperationNone;
}
- (void)draggingSession:(NSDraggingSession *)s endedAtPoint:(NSPoint)p operation:(NSDragOperation)o {
	(void)s, (void)p, (void)o;
	// El botón se lo ha quedado el arrastre: sin esto GLFW no lo ve soltado, y la app seguiría
	// arrastrando con el ratón suelto. Bajo MRC se retiene `v` antes de vaciar `self.vista`.
	NSView *v = [self.vista retain];
	self.vista = nil;
	if (v == nil) {
		return;
	}
	dispatch_async(dispatch_get_main_queue(), ^{
		if (v.window != nil) {
			[v mouseUp:sytueRaton(v.window, NSEventTypeLeftMouseUp)];
		}
		[v release];
	});
}
- (NSString *)filePromiseProvider:(NSFilePromiseProvider *)f fileNameForType:(NSString *)tipo {
	(void)tipo;
	return f.userInfo[@"nombre"];
}
// Sin una cola propia lo pide en la principal, y una descarga pararía la interfaz.
- (NSOperationQueue *)operationQueueForFilePromiseProvider:(NSFilePromiseProvider *)f {
	(void)f;
	static NSOperationQueue *cola;
	static dispatch_once_t una;
	dispatch_once(&una, ^{
		cola = [NSOperationQueue new];
		cola.maxConcurrentOperationCount = 4;
	});
	return cola;
}
- (void)filePromiseProvider:(NSFilePromiseProvider *)f writePromiseToURL:(NSURL *)u completionHandler:(void (^)(NSError *))listo {
	char *fallo = sytueEscribirPromesa([f.userInfo[@"promesa"] intValue], (char *)u.fileSystemRepresentation);
	NSError *e = nil;
	if (fallo != NULL) {
		e = [NSError errorWithDomain:NSCocoaErrorDomain code:NSFileWriteUnknownError
		                    userInfo:@{NSLocalizedDescriptionKey : [NSString stringWithUTF8String:fallo] ?: @""}];
		free(fallo);
	}
	listo(e);
}
@end

// `delegate` es débil en el sistema, y el destino puede pedir lo prometido cuando el arrastre
// ya ha acabado: uno para todo el proceso, que no guarda nada de ninguno.
static SytueArrastre *sytueArrastre;

// 0, hecho; 1, no hay ventana o botón apretado de los que tirar. En el hilo principal, que es
// el de la interfaz de Fyne. Vuelve enseguida: el arrastre lo lleva AppKit en ese mismo
// bucle de sucesos, y esperarlo aquí dejaría parada la ventana.
static int sytueArrastrar(uintptr_t ventana, _GoString_ json) {
	@autoreleasepool {
		if (![NSThread isMainThread] || ([NSEvent pressedMouseButtons] & 1) == 0) {
			return 1;
		}
		NSWindow *w = (NSWindow *)ventana;
		NSView *vista = [w contentView];
		// Uno nuevo y no `[NSApp currentEvent]`: Fyne puede haber juntado varios movimientos, y el
		// de ahora ser otra cosa.
		NSEvent *e = sytueRaton(w, NSEventTypeLeftMouseDragged);
		if (vista == nil || e == nil) {
			return 1;
		}
		if (sytueArrastre == nil) {
			sytueArrastre = [SytueArrastre new];
		}
		NSData *datos = [NSData dataWithBytes:_GoStringPtr(json) length:_GoStringLen(json)];
		NSPoint p = [vista convertPoint:e.locationInWindow fromView:nil];
		NSMutableArray<NSDraggingItem *> *items = [NSMutableArray array];
		for (NSDictionary *f in [NSJSONSerialization JSONObjectWithData:datos options:0 error:nil]) {
			NSString *ruta = f[@"ruta"], *nombre = f[@"nombre"];
			UTType *tipo = [UTType typeWithFilenameExtension:nombre.pathExtension];
			// Tiene que ser de datos: con otra cosa AppKit lanza una excepción.
			if (tipo == nil || ![tipo conformsToType:UTTypeData]) {
				tipo = UTTypeData;
			}
			id<NSPasteboardWriting> escritor;
			NSImage *icono;
			if (ruta.length > 0) {
				escritor = [NSURL fileURLWithPath:ruta];
				icono = [[NSWorkspace sharedWorkspace] iconForFile:ruta];
			} else {
				NSFilePromiseProvider *promesa = [[[NSFilePromiseProvider alloc] initWithFileType:tipo.identifier
				                                                                         delegate:sytueArrastre] autorelease];
				promesa.userInfo = f;
				escritor = promesa;
				icono = [[NSWorkspace sharedWorkspace] iconForContentType:tipo];
			}
			NSDraggingItem *i = [[[NSDraggingItem alloc] initWithPasteboardWriter:escritor] autorelease];
			[i setDraggingFrame:NSMakeRect(p.x - 16, p.y - 16, 32, 32) contents:icono];
			[items addObject:i];
		}
		if (items.count == 0) {
			return 1;
		}
		sytueArrastre.vista = vista;
		[vista beginDraggingSessionWithItems:items event:e source:sytueArrastre];
		return 0;
	}
}
*/
import "C"

import (
	"encoding/json"
	"sync"
)

// Las promesas del último arrastre, por su número. El destino puede pedirlas después de
// soltar, así que no se olvidan al acabar sino al empezar otro.
var (
	promesasMu    sync.Mutex
	promesas      = map[int]FicheroFuera{}
	promesaNumero int
)

func puedeArrastrarFuera(bool) bool { return true }

func arrastrarFuera(ventana uintptr, f []FicheroFuera) error {
	datos, err := json.Marshal(prometer(f))
	if err != nil {
		return err
	}
	if C.sytueArrastrar(C.uintptr_t(ventana), string(datos)) != 0 {
		return ErrNoDisponible
	}
	return nil
}

// arrastrado es un fichero como lo lee sytueArrastrar: por su ruta si ya está en el disco y,
// si no, por el número de su promesa.
type arrastrado struct {
	Nombre  string `json:"nombre"`
	Ruta    string `json:"ruta,omitempty"`
	Promesa int    `json:"promesa,omitempty"`
}

func prometer(f []FicheroFuera) []arrastrado {
	promesasMu.Lock()
	defer promesasMu.Unlock()
	clear(promesas)
	r := make([]arrastrado, len(f))
	for i, x := range f {
		r[i] = arrastrado{Nombre: x.nombreFuera(), Ruta: x.Ruta}
		if x.Ruta == "" {
			promesaNumero++ // no se repite: una promesa vieja no puede escribir un fichero nuevo
			promesas[promesaNumero] = x
			r[i].Promesa = promesaNumero
		}
	}
	return r
}

// cumplir escribe lo prometido donde se ha soltado.
func cumplir(promesa int, destino string) error {
	promesasMu.Lock()
	f, ok := promesas[promesa]
	promesasMu.Unlock()
	if !ok {
		return ErrNoDisponible
	}
	return f.escribirFuera(destino)
}
