// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <string.h>
#include <stdint.h>
#import <AppKit/AppKit.h>
#import <objc/runtime.h>

extern void sytueMenuPulsado(int orden, uintptr_t ventana);

// Los números son los de Orden (menu.go).
enum { sytueAjustes, sytueAtajos, sytueDeshacer, sytueRehacer, sytueCortar, sytueCopiar, sytuePegar, sytueSeleccionar };

static void sytueOrden(int orden) { sytueMenuPulsado(orden, (uintptr_t)[NSApp keyWindow]); }

// Los menús que dependen del momento y las entradas que abren algo.
@interface SytueMenu : NSObject <NSMenuDelegate>
@property(nonatomic, copy) NSString *vaciar;
@end

@implementation SytueMenu
- (void)hacer:(NSMenuItem *)i {
	// Deshacer lo que se escribe en un panel del sistema es del campo del panel.
	if ((i.tag == sytueDeshacer || i.tag == sytueRehacer) && [[[NSApp keyWindow] firstResponder] isKindOfClass:[NSText class]]) {
		[NSApp sendAction:NSSelectorFromString(i.tag == sytueDeshacer ? @"undo:" : @"redo:") to:nil from:i];
		return;
	}
	sytueOrden((int)i.tag);
}
- (void)abrir:(NSMenuItem *)i {
	NSURL *u = i.representedObject;
	[[NSWorkspace sharedWorkspace] openURLs:@[u]
	                   withApplicationAtURL:[[NSBundle mainBundle] bundleURL]
	                          configuration:[NSWorkspaceOpenConfiguration configuration]
	                      completionHandler:nil];
}
// «Abrir recientes»: lo que haya al desplegarlo.
- (void)menuNeedsUpdate:(NSMenu *)m {
	[m removeAllItems];
	NSDocumentController *d = [NSDocumentController sharedDocumentController];
	for (NSURL *u in d.recentDocumentURLs) {
		NSMenuItem *i = [m addItemWithTitle:[[NSFileManager defaultManager] displayNameAtPath:u.path] action:@selector(abrir:) keyEquivalent:@""];
		i.target = self;
		i.representedObject = u;
		NSImage *icono = [[NSWorkspace sharedWorkspace] iconForFile:u.path];
		icono.size = NSMakeSize(16, 16);
		i.image = icono;
	}
	if (m.numberOfItems > 0) {
		[m addItem:[NSMenuItem separatorItem]];
	}
	// Sin nada que vaciar, el propio NSDocumentController la apaga.
	[m addItemWithTitle:self.vaciar action:@selector(clearRecentDocuments:) keyEquivalent:@""].target = d;
}
@end

// Los tres son del hilo principal.
static SytueMenu *sytueMenu;
static NSMutableArray<NSMenuItem *> *sytuePuestas; // lo añadido, para quitarlo antes de volver a ponerlo

static NSMenuItem *sytueEntrada(NSString *titulo, SEL accion, NSString *tecla) {
	NSMenuItem *i = [[[NSMenuItem alloc] initWithTitle:(titulo ?: @"") action:accion keyEquivalent:tecla] autorelease];
	return i;
}

static NSMenuItem *sytueNuestra(NSString *titulo, int orden, NSString *tecla) {
	NSMenuItem *i = sytueEntrada(titulo, @selector(hacer:), tecla);
	i.target = sytueMenu;
	i.tag = orden;
	return i;
}

static void sytueInsertar(NSMenu *m, NSMenuItem *i, NSInteger donde) {
	[m insertItem:i atIndex:donde];
	[sytuePuestas addObject:i];
}

// Las de siempre de Edición sin destino: en un panel del sistema las atiende su campo; en una
// ventana de Fyne nadie las conoce y llegan al delegado de la aplicación, que las reenvía.
static void sytueCortarEn(id yo, SEL s, id quien) { (void)yo, (void)s, (void)quien; sytueOrden(sytueCortar); }
static void sytueCopiarEn(id yo, SEL s, id quien) { (void)yo, (void)s, (void)quien; sytueOrden(sytueCopiar); }
static void sytuePegarEn(id yo, SEL s, id quien) { (void)yo, (void)s, (void)quien; sytueOrden(sytuePegar); }
static void sytueSeleccionarEn(id yo, SEL s, id quien) { (void)yo, (void)s, (void)quien; sytueOrden(sytueSeleccionar); }

static NSMenu *sytueArchivo(NSDictionary *t, NSArray<NSDictionary *> *acciones) {
	NSMenu *m = [[[NSMenu alloc] initWithTitle:t[@"archivo"]] autorelease];
	for (NSDictionary *a in acciones) {
		NSURL *u = [NSURL URLWithString:a[@"URL"]];
		if (u != nil) {
			NSMenuItem *i = sytueEntrada(a[@"Titulo"], @selector(abrir:), @"");
			i.target = sytueMenu;
			i.representedObject = u;
			[m addItem:i];
		}
	}
	NSMenu *recientes = [[[NSMenu alloc] initWithTitle:t[@"recientes"]] autorelease];
	sytueMenu.vaciar = t[@"vaciar"];
	recientes.delegate = sytueMenu;
	NSMenuItem *r = sytueEntrada(t[@"recientes"], NULL, @"");
	r.submenu = recientes;
	[m addItem:r];
	[m addItem:[NSMenuItem separatorItem]];
	[m addItem:sytueEntrada(t[@"cerrar"], @selector(performClose:), @"w")];
	return m;
}

static NSMenu *sytueEdicion(NSDictionary *t) {
	NSMenu *m = [[[NSMenu alloc] initWithTitle:t[@"edicion"]] autorelease];
	// Estas dos con destino: `undo:` la coge NSWindow para su propio historial, que está vacío.
	[m addItem:sytueNuestra(t[@"deshacer"], sytueDeshacer, @"z")];
	[m addItem:sytueNuestra(t[@"rehacer"], sytueRehacer, @"Z")]; // en mayúscula, con ⇧
	[m addItem:[NSMenuItem separatorItem]];
	[m addItem:sytueEntrada(t[@"cortar"], @selector(cut:), @"x")];
	[m addItem:sytueEntrada(t[@"copiar"], @selector(copy:), @"c")];
	[m addItem:sytueEntrada(t[@"pegar"], @selector(paste:), @"v")];
	[m addItem:sytueEntrada(t[@"seleccionar"], @selector(selectAll:), @"a")];
	return m;
}

static void sytueTraducir(NSMenu *m, NSDictionary *t) {
	for (NSMenuItem *i in m.itemArray) {
		NSString *titulo = i.action == NULL ? nil : t[NSStringFromSelector(i.action)];
		if (titulo != nil) {
			i.title = titulo;
		}
		if (i.submenu == [NSApp servicesMenu] || i.submenu == [NSApp windowsMenu]) {
			i.title = i.submenu.title = t[i.submenu == [NSApp servicesMenu] ? @"servicios" : @"ventana"];
		}
		[i.submenu numberOfItems] > 0 ? sytueTraducir(i.submenu, t) : (void)0;
	}
}

static void sytuePonerMenuAhora(NSDictionary *t, NSArray *acciones) {
	NSMenu *barra = [NSApp mainMenu];
	if (barra.numberOfItems == 0) {
		return;
	}
	static BOOL metodosAnadidos = NO;
	if (sytueMenu == nil) {
		sytueMenu = [SytueMenu new];
		sytuePuestas = [NSMutableArray new];
	}
	if (!metodosAnadidos && [NSApp delegate] != nil) {
		Class c = [[NSApp delegate] class];
		if (c != Nil) {
			class_addMethod(c, @selector(cut:), (IMP)sytueCortarEn, "v@:@");
			class_addMethod(c, @selector(copy:), (IMP)sytueCopiarEn, "v@:@");
			class_addMethod(c, @selector(paste:), (IMP)sytuePegarEn, "v@:@");
			class_addMethod(c, @selector(selectAll:), (IMP)sytueSeleccionarEn, "v@:@");
			metodosAnadidos = YES;
		}
	}
	for (NSMenuItem *i in sytuePuestas) {
		[i.menu removeItem:i];
	}
	[sytuePuestas removeAllObjects];
	sytueTraducir(barra, t);
	// «Ajustes…» va detrás de «Acerca de», con su raya.
	NSMenu *app = [barra itemAtIndex:0].submenu;
	sytueInsertar(app, [NSMenuItem separatorItem], 1);
	sytueInsertar(app, sytueNuestra(t[@"ajustes"], sytueAjustes, @","), 2);
	// Archivo y Edición, delante de Ventana; Ayuda, la última.
	NSInteger ventana = [barra indexOfItemWithSubmenu:[NSApp windowsMenu]];
	if (ventana < 0) {
		ventana = barra.numberOfItems;
	}
	NSMenuItem *archivo = sytueEntrada(t[@"archivo"], NULL, @""), *edicion = sytueEntrada(t[@"edicion"], NULL, @"");
	archivo.submenu = sytueArchivo(t, acciones);
	edicion.submenu = sytueEdicion(t);
	sytueInsertar(barra, edicion, ventana);
	sytueInsertar(barra, archivo, ventana);
	NSMenu *m = [[[NSMenu alloc] initWithTitle:t[@"ayuda"]] autorelease];
	if ([t[@"atajos"] length] > 0) {
		[m addItem:sytueNuestra(t[@"atajos"], sytueAtajos, @"")];
	}
	NSMenuItem *ayuda = sytueEntrada(t[@"ayuda"], NULL, @"");
	ayuda.submenu = m;
	sytueInsertar(barra, ayuda, barra.numberOfItems);
	[NSApp setHelpMenu:m];
}

static void sytuePonerMenu(_GoString_ json) {
	@autoreleasepool {
		NSData *datos = [NSData dataWithBytes:_GoStringPtr(json) length:_GoStringLen(json)];
		NSDictionary *m = [NSJSONSerialization JSONObjectWithData:datos options:0 error:nil];
		dispatch_async(dispatch_get_main_queue(), ^{
			sytuePonerMenuAhora(m[@"Textos"], m[@"Acciones"]);
		});
	}
}

// Para la prueba: una barra como la de GLFW, y la que queda. Una entrada por línea, con dos
// espacios por nivel y su tecla de ⌘ detrás de una barra: las demás las pone el sistema solo.
// Se crea una vez, como en la app: con una ventana ya abierta, AppKit no cambia de menú Servicios.
static void sytueBarraPrueba(void) {
	static dispatch_once_t una;
	dispatch_once(&una, ^{ dispatch_sync(dispatch_get_main_queue(), ^{
		NSMenu *barra = [[NSMenu new] autorelease], *app = [[NSMenu new] autorelease], *servicios = [[NSMenu new] autorelease];
		[barra addItemWithTitle:@"" action:NULL keyEquivalent:@""].submenu = app;
		[app addItemWithTitle:@"About x" action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""];
		[app addItem:[NSMenuItem separatorItem]];
		[app addItemWithTitle:@"Services" action:NULL keyEquivalent:@""].submenu = servicios;
		[app addItemWithTitle:@"Hide x" action:@selector(hide:) keyEquivalent:@"h"];
		[app addItemWithTitle:@"Hide Others" action:@selector(hideOtherApplications:) keyEquivalent:@""];
		[app addItemWithTitle:@"Show All" action:@selector(unhideAllApplications:) keyEquivalent:@""];
		[app addItemWithTitle:@"Quit x" action:@selector(terminate:) keyEquivalent:@"q"];
		NSMenu *ventana = [[[NSMenu alloc] initWithTitle:@"Window"] autorelease];
		[barra addItemWithTitle:@"" action:NULL keyEquivalent:@""].submenu = ventana;
		[ventana addItemWithTitle:@"Minimize" action:@selector(performMiniaturize:) keyEquivalent:@"m"];
		[ventana addItemWithTitle:@"Zoom" action:@selector(performZoom:) keyEquivalent:@""];
		[ventana addItemWithTitle:@"Bring All to Front" action:@selector(arrangeInFront:) keyEquivalent:@""];
		[ventana addItemWithTitle:@"Enter Full Screen" action:@selector(toggleFullScreen:) keyEquivalent:@"f"];
		[NSApp setMainMenu:barra];
		[NSApp setServicesMenu:servicios];
		[NSApp setWindowsMenu:ventana];
	}); });
}

static void sytueContarMenu(NSMenu *m, NSString *sangria, NSMutableString *s) {
	for (NSMenuItem *i in m.itemArray) {
		if (i.isSeparatorItem) {
			continue;
		}
		[s appendFormat:@"%@%@", sangria, i.title];
		if (i.keyEquivalent.length > 0 && i.keyEquivalentModifierMask == NSEventModifierFlagCommand) {
			[s appendFormat:@"|%@", i.keyEquivalent];
		}
		[s appendString:@"\n"];
		if (i.submenu != nil && i.submenu != [NSApp servicesMenu] && i.submenu.delegate == nil) {
			sytueContarMenu(i.submenu, [sangria stringByAppendingString:@"  "], s);
		}
	}
}

static char *sytueMenuPuesto(void) {
	__block char *r;
	dispatch_sync(dispatch_get_main_queue(), ^{
		@autoreleasepool {
			NSMutableString *s = [NSMutableString string];
			sytueContarMenu([NSApp mainMenu], @"", s);
			r = strdup(s.UTF8String);
		}
	});
	return r;
}

// La tecla como la reparte AppKit: por la barra de menús, con ⌘ (y ⇧ si va en mayúscula).
static int sytuePulsarMenu(char tecla) {
	__block int r;
	dispatch_sync(dispatch_get_main_queue(), ^{
		@autoreleasepool {
			NSString *t = [NSString stringWithFormat:@"%c", tecla];
			NSEventModifierFlags f = NSEventModifierFlagCommand | (tecla >= 'A' && tecla <= 'Z' ? NSEventModifierFlagShift : 0);
			NSEvent *e = [NSEvent keyEventWithType:NSEventTypeKeyDown location:NSZeroPoint modifierFlags:f timestamp:0 windowNumber:0
			                               context:nil characters:t charactersIgnoringModifiers:t isARepeat:NO keyCode:0];
			r = [[NSApp mainMenu] performKeyEquivalent:e];
		}
	});
	return r;
}
*/
import "C"

import (
	"encoding/json"
	"sync/atomic"
)

func hayMenu() bool { return true }

// alMenu atiende las entradas: la del último PonerMenu.
var alMenu atomic.Pointer[func(Orden, uintptr)]

func ponerMenu(m Menu) error {
	if !hayPaquete() {
		m.Acciones = nil // van por enlace a la app instalada, y aquí no la hay
	}
	return menuEnBarra(m)
}

func menuEnBarra(m Menu) error {
	b, err := json.Marshal(struct {
		Textos   map[string]string
		Acciones []AccionRapida
	}{m.Textos, append([]AccionRapida{}, m.Acciones...)}) // sin ninguna, `[]` y no `null`
	if err != nil {
		return err
	}
	alMenu.Store(&m.Hacer)
	C.sytuePonerMenu(string(b))
	return nil
}

func menuPulsado(o Orden, ventana uintptr) {
	if f := alMenu.Load(); f != nil && *f != nil {
		(*f)(o, ventana)
	}
}

// Lo que sigue solo lo usa el guardián (integracion_darwin_test.go).

func barraPrueba() { C.sytueBarraPrueba() }

func menuPuesto() string { return C.GoString(C.sytueMenuPuesto()) }

func pulsarMenu(tecla byte) bool { return C.sytuePulsarMenu(C.char(tecla)) != 0 }
