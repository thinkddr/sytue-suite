// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin

package escritorio

// Los avisos con clic de macOS e iOS: el mismo `UNUserNotificationCenter` en los dos, y
// por eso un solo fichero (en Go, `ios` implica `darwin`). La insignia sí es de cada uno:
// el Dock en macOS (escritorio_darwin.go) y el número del icono en iOS
// (escritorio_ios.go).

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation -framework UserNotifications
#include <stdlib.h>
#include <TargetConditionals.h>
#import <Foundation/Foundation.h>
#import <UserNotifications/UserNotifications.h>

extern void sytueAvisoPulsado(char *enlace, char *accion, char *texto);

// sytueLibre suelta una cadena de C.CString. Está aquí para que el Go no importe
// `unsafe`: gocritic toma `import "C"` y `unsafe` por el mismo paquete dos veces.
static void sytueLibre(char *p) { free(p); }

// Lo que se pide al preguntar: en iOS también el número del icono, que allí va con el
// mismo permiso; en macOS el Dock no lo necesita.
#if TARGET_OS_IPHONE
static const UNAuthorizationOptions sytuePermisos = UNAuthorizationOptionAlert | UNAuthorizationOptionBadge;
#else
static const UNAuthorizationOptions sytuePermisos = UNAuthorizationOptionAlert;
#endif

// El delegado es lo que entrega el clic: sin él, pulsar el aviso solo trae la app al
// frente. En el `userInfo` va el ENLACE del aviso entero —clave y destino—, y es lo
// único que vuelve a Go: con la app viva vale la clave; con la app recién abierta por el
// clic, el destino. Si lo que se ha pulsado es un botón, también su identificador y lo que
// la persona haya escrito en él. Descartar el aviso (la «x») no es ninguna de las dos cosas.
//
// No implementa `willPresentNotification`, a propósito: sin ese método, con la app
// delante el aviso no se enseña, que es lo que hacía el de Fyne y lo que hace cualquier
// app del Mac —la ventana ya lo dice—.
@interface SytueDelegadoAvisos : NSObject <UNUserNotificationCenterDelegate>
@end

@implementation SytueDelegadoAvisos
- (void)userNotificationCenter:(UNUserNotificationCenter *)centro
    didReceiveNotificationResponse:(UNNotificationResponse *)respuesta
             withCompletionHandler:(void (^)(void))listo {
	id enlace = respuesta.notification.request.content.userInfo[@"sytue"];
	NSString *accion = respuesta.actionIdentifier;
	if ([enlace isKindOfClass:[NSString class]] && ![accion isEqualToString:UNNotificationDismissActionIdentifier]) {
		NSString *texto = @"";
		if ([respuesta isKindOfClass:[UNTextInputNotificationResponse class]]) {
			texto = [(UNTextInputNotificationResponse *)respuesta userText] ?: @"";
		}
		if ([accion isEqualToString:UNNotificationDefaultActionIdentifier]) {
			accion = @"";
		}
		sytueAvisoPulsado((char *)[enlace UTF8String], (char *)[accion UTF8String], (char *)[texto UTF8String]);
	}
	listo();
}
@end

// sytueCentro es el centro de avisos con el delegado ya puesto, o nil sin identificador
// de paquete —un `go run`, un binario suelto, las pruebas—: ahí
// `currentNotificationCenter` ABORTA el proceso, así que ni se toca.
static UNUserNotificationCenter *sytueCentro(void) {
	if ([[NSBundle mainBundle] bundleIdentifier] == nil) {
		return nil;
	}
	static SytueDelegadoAvisos *delegado;
	static dispatch_once_t una;
	UNUserNotificationCenter *centro = [UNUserNotificationCenter currentNotificationCenter];
	dispatch_once(&una, ^{
		delegado = [SytueDelegadoAvisos new];
		centro.delegate = delegado;
	});
	return centro;
}

// sytuePrepararAvisos pone el delegado AL ARRANCAR. Un aviso pulsado con la app cerrada
// la abre, y el sistema solo le entrega ese clic si el delegado está puesto antes de que
// acabe `applicationDidFinishLaunching`; con el primer aviso ya sería tarde.
static void sytuePrepararAvisos(void) {
	@autoreleasepool {
		sytueCentro();
	}
}

static int sytueHayAvisos(void) { return [[NSBundle mainBundle] bundleIdentifier] != nil; }

static NSString *sytueCampo(NSDictionary *d, NSString *clave) {
	id v = d[clave];
	return [v isKindOfClass:[NSString class]] ? v : @"";
}

// sytueCategoria son los botones de un aviso como los pide el sistema: una categoría que se
// registra aparte y que el aviso nombra. El nombre y los botones los decide categoriaDe
// (avisos_acciones_apple.go); sin botones, nil.
static UNNotificationCategory *sytueCategoria(NSString *nombre, NSString *json) {
	NSArray *botones = [NSJSONSerialization JSONObjectWithData:[json dataUsingEncoding:NSUTF8StringEncoding] options:0 error:nil];
	if (nombre.length == 0 || ![botones isKindOfClass:[NSArray class]]) {
		return nil;
	}
	NSMutableArray<UNNotificationAction *> *acciones = [NSMutableArray array];
	for (NSDictionary *b in botones) {
		// Con el equipo bloqueado (iOS los enseña ahí) se pide desbloquear: archivar o contestar
		// por otra persona no puede valer con coger su teléfono de la mesa.
		UNNotificationActionOptions o = UNNotificationActionOptionAuthenticationRequired;
		if ([b[@"abre"] boolValue]) {
			o |= UNNotificationActionOptionForeground;
		}
		NSString *ident = sytueCampo(b, @"id"), *titulo = sytueCampo(b, @"titulo");
		if ([b[@"texto"] boolValue]) {
			[acciones addObject:[UNTextInputNotificationAction actionWithIdentifier:ident
			                                                                  title:titulo
			                                                                options:o
			                                                   textInputButtonTitle:titulo
			                                                   textInputPlaceholder:sytueCampo(b, @"sugerencia")]];
		} else {
			[acciones addObject:[UNNotificationAction actionWithIdentifier:ident title:titulo options:o]];
		}
	}
	return [UNNotificationCategory categoryWithIdentifier:nombre actions:acciones intentIdentifiers:@[] options:UNNotificationCategoryOptionNone];
}

// sytueConCategoria registra la categoría y DESPUÉS sigue: un aviso que llega antes que la
// suya sale sin botones. `setNotificationCategories:` quita las que no se le dan, así que se
// juntan las que el sistema ya tiene —las de avisos de antes de reabrir la app— con las de
// este proceso, que pueden no haberle llegado todavía.
static void sytueConCategoria(UNUserNotificationCenter *centro, UNNotificationCategory *categoria, void (^seguir)(void)) {
	static NSMutableSet<UNNotificationCategory *> *nuestras;
	static dispatch_once_t una;
	dispatch_once(&una, ^{ nuestras = [NSMutableSet new]; });
	if (categoria == nil) {
		seguir();
		return;
	}
	[centro getNotificationCategoriesWithCompletionHandler:^(NSSet<UNNotificationCategory *> *hay) {
		@synchronized(nuestras) {
			// Por el nombre: el mismo son los mismos botones.
			if (![[hay valueForKey:@"identifier"] containsObject:categoria.identifier]) {
				[nuestras addObject:categoria];
				[centro setNotificationCategories:[nuestras setByAddingObjectsFromSet:hay]];
			}
		}
		seguir();
	}];
}

// sytueAvisar enseña el aviso con su enlace y sus botones y devuelve 0 si no se puede. La
// primera vez el sistema pregunta si se permiten avisos; si se dice que no, no sale nada y
// no hay a quién avisar.
static int sytueAvisar(const char *enlace, const char *titulo, const char *cuerpo, const char *categoria, const char *botones) {
	@autoreleasepool {
		UNUserNotificationCenter *centro = sytueCentro();
		if (centro == nil) {
			return 0;
		}
		NSString *e = [NSString stringWithUTF8String:enlace];
		UNMutableNotificationContent *c = [[UNMutableNotificationContent new] autorelease];
		c.title = [NSString stringWithUTF8String:titulo] ?: @"";
		c.body = [NSString stringWithUTF8String:cuerpo] ?: @"";
		c.userInfo = @{@"sytue" : e};
		UNNotificationCategory *cat = sytueCategoria([NSString stringWithUTF8String:categoria], [NSString stringWithUTF8String:botones]);
		if (cat != nil) {
			c.categoryIdentifier = cat.identifier;
		}
		UNNotificationRequest *pedido = [UNNotificationRequest requestWithIdentifier:[[NSUUID UUID] UUIDString]
		                                                                     content:c
		                                                                     trigger:nil];
		[centro requestAuthorizationWithOptions:sytuePermisos
		                      completionHandler:^(BOOL permitido, NSError *error) {
			@autoreleasepool {
				if (permitido) {
					sytueConCategoria(centro, cat, ^{
						[centro addNotificationRequest:pedido withCompletionHandler:nil];
					});
				} else {
					NSLog(@"sytue: sin permiso para avisos: %@", error);
				}
			}
		}];
	}
	return 1;
}
// sytuePedirPermiso pregunta si se permiten avisos sin poner ninguno (en iOS, al entrar).
// No es `static`: la llama escritorio_ios.go desde su propio preámbulo.
void sytuePedirPermiso(void) {
	@autoreleasepool {
		UNUserNotificationCenter *centro = sytueCentro();
		[centro requestAuthorizationWithOptions:sytuePermisos completionHandler:^(BOOL p, NSError *e) {}];
	}
}
*/
import "C"

import "cmp"

// El delegado se pone al cargar el paquete, antes de que el toolkit arranque la
// aplicación: es la única forma de llegar antes del fin de
// `applicationDidFinishLaunching` (macOS) o de `application:didFinishLaunchingWithOptions:`
// (iOS) sea cual sea el orden del `main` de cada app.
func init() { C.sytuePrepararAvisos() }

// accionesDeAviso: con la app empaquetada, sí, y escribir en ellos también. Sin paquete no
// hay centro de avisos, y sale el del toolkit, que no lleva botones.
func accionesDeAviso() (botones, texto bool) {
	hay := C.sytueHayAvisos() != 0
	return hay, hay
}

// avisar lo enseña por `UNUserNotificationCenter` con el delegado de arriba, que
// devuelve el enlace a [Pulsado] al hacer clic.
func avisar(a Aviso) error {
	enlace := EnlaceDeAviso(cmp.Or(a.Esquema, "sytue"), apuntar(a), a.Destino)
	categoria, botones := categoriaDe(a.Acciones)
	e, titulo, cuerpo := C.CString(enlace), C.CString(a.Titulo), C.CString(a.Cuerpo)
	cat, bot := C.CString(categoria), C.CString(botones)
	defer C.sytueLibre(e)
	defer C.sytueLibre(titulo)
	defer C.sytueLibre(cuerpo)
	defer C.sytueLibre(cat)
	defer C.sytueLibre(bot)
	if C.sytueAvisar(e, titulo, cuerpo, cat, bot) == 0 {
		return ErrNoDisponible
	}
	return nil
}
