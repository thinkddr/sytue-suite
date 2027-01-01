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

// Lo que se pide al preguntar: enseñarlos y que suenen, que solo lo hace un recordatorio
// (un teléfono boca abajo no se mira); en iOS también el número del icono, que allí va con
// el mismo permiso. En macOS el Dock no lo necesita.
#if TARGET_OS_IPHONE
static const UNAuthorizationOptions sytuePermisos = UNAuthorizationOptionAlert | UNAuthorizationOptionSound | UNAuthorizationOptionBadge;
#else
static const UNAuthorizationOptions sytuePermisos = UNAuthorizationOptionAlert | UNAuthorizationOptionSound;
#endif

// sytuePosponer es el identificador del botón «Posponer» de un aviso PROGRAMADO: lo hace el
// delegado, sin Go, porque iOS arranca la app solo para eso.
static NSString *const sytuePosponer = @"sytue.posponer";

// El delegado es lo que entrega el clic: sin él, pulsar el aviso solo trae la app al
// frente. En el `userInfo` va el ENLACE del aviso entero —clave y destino—, y es lo
// único que vuelve a Go: con la app viva vale la clave; con la app recién abierta por el
// clic, el destino. Si lo que se ha pulsado es un botón, también su identificador y lo que
// la persona haya escrito en él. Descartar el aviso (la «x») no es ninguna de las dos cosas.
//
// En macOS no implementa `willPresentNotification`, a propósito: sin ese método, con la app
// delante el aviso no se enseña, que es lo que hacía el de Fyne y lo que hace cualquier
// app del Mac —la ventana ya lo dice—. En iOS sí: allí el flujo del Hub solo vive con la
// app delante, así que sin él un iPhone no enseñaba NINGÚN aviso.
@interface SytueDelegadoAvisos : NSObject <UNUserNotificationCenterDelegate>
@end

@implementation SytueDelegadoAvisos
- (void)userNotificationCenter:(UNUserNotificationCenter *)centro
    didReceiveNotificationResponse:(UNNotificationResponse *)respuesta
             withCompletionHandler:(void (^)(void))listo {
	id enlace = respuesta.notification.request.content.userInfo[@"sytue"];
	NSString *accion = respuesta.actionIdentifier;
	if ([accion isEqualToString:sytuePosponer]) {
		id minutos = respuesta.notification.request.content.userInfo[@"minutos"];
		NSTimeInterval espera = [minutos isKindOfClass:[NSNumber class]] ? [minutos doubleValue] * 60 : 600;
		UNNotificationRequest *otra = [UNNotificationRequest
			requestWithIdentifier:respuesta.notification.request.identifier
			              content:respuesta.notification.request.content
			              trigger:[UNTimeIntervalNotificationTrigger triggerWithTimeInterval:MAX(espera, 60) repeats:NO]];
		[centro addNotificationRequest:otra withCompletionHandler:^(NSError *error) { listo(); }];
		return;
	}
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
#if TARGET_OS_IPHONE
- (void)userNotificationCenter:(UNUserNotificationCenter *)centro
       willPresentNotification:(UNNotification *)aviso
         withCompletionHandler:(void (^)(UNNotificationPresentationOptions))listo {
	UNNotificationPresentationOptions o = aviso.request.content.sound != nil ? UNNotificationPresentationOptionSound : 0;
	if (@available(iOS 14.0, *)) {
		o |= UNNotificationPresentationOptionBanner | UNNotificationPresentationOptionList;
	} else {
		o |= UNNotificationPresentationOptionAlert;
	}
	listo(o);
}
#endif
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
// no hay a quién avisar. Con `cuando` (segundos desde 1970) lo deja para esa hora, con la app
// cerrada también, y `minutos` es lo que retrasa su «Posponer». `clave` lo identifica: otro
// con la misma ocupa su sitio.
static int sytueAvisar(const char *clave, const char *canal, int alta, const char *enlace, const char *titulo, const char *cuerpo,
		const char *categoria, const char *botones, double cuando, int minutos) {
	@autoreleasepool {
		UNUserNotificationCenter *centro = sytueCentro();
		if (centro == nil) {
			return 0;
		}
		NSString *e = [NSString stringWithUTF8String:enlace] ?: @"";
		UNMutableNotificationContent *c = [[UNMutableNotificationContent new] autorelease];
		c.title = [NSString stringWithUTF8String:titulo] ?: @"";
		c.body = [NSString stringWithUTF8String:cuerpo] ?: @"";
		c.userInfo = minutos > 0 ? @{@"sytue" : e, @"minutos" : @(minutos)} : @{@"sytue" : e};
		c.threadIdentifier = [NSString stringWithUTF8String:canal] ?: @"";
		if (alta) {
			c.sound = [UNNotificationSound defaultSound];
		}
		UNNotificationCategory *cat = sytueCategoria([NSString stringWithUTF8String:categoria], [NSString stringWithUTF8String:botones]);
		if (cat != nil) {
			c.categoryIdentifier = cat.identifier;
		}
		UNNotificationTrigger *hora = nil;
		if (cuando > 0) {
			// Un instante, no una hora de pared: en UTC, para que cambiar de zona no lo mueva.
			NSCalendar *utc = [[[NSCalendar alloc] initWithCalendarIdentifier:NSCalendarIdentifierGregorian] autorelease];
			utc.timeZone = [NSTimeZone timeZoneWithAbbreviation:@"UTC"];
			NSDateComponents *partes = [utc components:NSCalendarUnitYear | NSCalendarUnitMonth | NSCalendarUnitDay |
			                                           NSCalendarUnitHour | NSCalendarUnitMinute | NSCalendarUnitSecond
			                                  fromDate:[NSDate dateWithTimeIntervalSince1970:cuando]];
			partes.calendar = utc;
			partes.timeZone = utc.timeZone;
			hora = [UNCalendarNotificationTrigger triggerWithDateMatchingComponents:partes repeats:NO];
		}
		NSString *ident = [NSString stringWithUTF8String:clave] ?: @"";
		UNNotificationRequest *pedido = [UNNotificationRequest requestWithIdentifier:ident.length > 0 ? ident : [[NSUUID UUID] UUIDString]
		                                                                     content:c
		                                                                     trigger:hora];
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

// sytueRetirar quita los avisos de esas claves (separadas por comas): los que ya se
// enseñaron o, con `pendientes`, los que esperan su hora.
static void sytueRetirar(const char *claves, int pendientes) {
	@autoreleasepool {
		UNUserNotificationCenter *centro = sytueCentro();
		if (centro == nil) {
			return;
		}
		NSString *texto = [NSString stringWithUTF8String:claves] ?: @"";
		NSArray<NSString *> *lista = [texto componentsSeparatedByString:@","];
		if (pendientes) {
			[centro removePendingNotificationRequestsWithIdentifiers:lista];
		} else {
			[centro removeDeliveredNotificationsWithIdentifiers:lista];
		}
	}
}

// sytuePermitidos: 1 si la persona los permite, 2 si no, 0 si no se sabe (aún no se le ha
// preguntado, no hay paquete o el sistema no contesta en dos segundos).
static int sytuePermitidos(void) {
	__block int r = 0;
	@autoreleasepool {
		UNUserNotificationCenter *centro = sytueCentro();
		if (centro == nil) {
			return 0;
		}
		dispatch_group_t espera = dispatch_group_create();
		dispatch_group_enter(espera);
		[centro getNotificationSettingsWithCompletionHandler:^(UNNotificationSettings *a) {
			if (a.authorizationStatus == UNAuthorizationStatusDenied) {
				r = 2;
			} else if (a.authorizationStatus != UNAuthorizationStatusNotDetermined) {
				r = 1;
			}
			dispatch_group_leave(espera);
		}];
		// Bajo MRC el bloque tiene su propio retain sobre `espera`; siempre se suelta el
		// nuestro aunque venza el plazo, para no fugar el dispatch_group_t.
		long tarde = dispatch_group_wait(espera, dispatch_time(DISPATCH_TIME_NOW, 2 * NSEC_PER_SEC));
		dispatch_release(espera);
		if (tarde != 0) {
			return 0;
		}
	}
	return r;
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

import (
	"cmp"
	"strings"
)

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
	return ponerApple(a.Clave, a.Canal, enlace, a.Titulo, a.Cuerpo, a.Acciones, 0, 0)
}

// ponerApple es el aviso, ya o para `cuando` (segundos desde 1970).
func ponerApple(clave string, canal Canal, enlace, titulo, cuerpo string, acciones []Accion, cuando float64, minutos int) error {
	categoria, botones := categoriaDe(acciones)
	textos := []*C.char{
		C.CString(clave), C.CString(canal.ID), C.CString(enlace), C.CString(titulo), C.CString(cuerpo),
		C.CString(categoria), C.CString(botones),
	}
	defer func() {
		for _, t := range textos {
			C.sytueLibre(t)
		}
	}()
	alta := C.int(0)
	if canal.Alta {
		alta = 1
	}
	if C.sytueAvisar(textos[0], textos[1], alta, textos[2], textos[3], textos[4], textos[5], textos[6], C.double(cuando), C.int(minutos)) == 0 {
		return ErrNoDisponible
	}
	return nil
}

func programar(p Programado) error {
	var botones []Accion
	if p.Posponer != "" {
		botones = []Accion{{ID: accionPosponerApple, Titulo: p.Posponer}}
	}
	return ponerApple(p.Clave, p.Canal, p.Enlace, p.Titulo, p.Cuerpo, botones, float64(p.Cuando.Unix()), p.Minutos)
}

// accionPosponerApple es `sytuePosponer` del delegado.
const accionPosponerApple = "sytue.posponer"

func retirar(_ string, claves []string) error { return retirarApple(claves, 0) }

func desprogramar(_ string, claves []string) error { return retirarApple(claves, 1) }

// retirarApple: las claves son hexadecimales ([clavesLimpias]), así que la coma no se
// confunde con ninguna.
func retirarApple(claves []string, pendientes C.int) error {
	c := C.CString(strings.Join(claves, ","))
	defer C.sytueLibre(c)
	C.sytueRetirar(c, pendientes)
	return nil
}

func permisoDeAvisos() Permiso {
	switch C.sytuePermitidos() {
	case 1:
		return PermisoDado
	case 2:
		return PermisoNegado
	}
	return PermisoDesconocido
}
