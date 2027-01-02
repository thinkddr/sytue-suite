// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// SIN la etiqueta `conjunto` (Sytue One y Sytue Mail en las tiendas de Apple): ninguno lleva
// Photos dentro, pero Cast usa la caché de imágenes de apps/photos y arrastraría PhotoKit, y
// App Store Connect rechaza un binario que lo enlaza sin NSPhotoLibraryUsageDescription.
// Lo vigila TestEmpaquetarPhotoKitVaConSuPermiso (tools/pruebasfyne).

//go:build darwin && cgo && !conjunto

// gocritic lee este fichero ya pasado por cgo y da avisos de otro código, como en
// auth/llavero_apple.go: se silencia en el fichero, y el resto de linters sí lo miran.
//
//nolint:gocritic // cgo: los avisos no son de este fichero, ver arriba
package carrete

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework Photos -framework Network
#import <Foundation/Foundation.h>
#import <Photos/Photos.h>
#import <Network/Network.h>
#include <stdatomic.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// Lo que PhotoKit dice del acceso, en los números de Permiso: 0 sin preguntar, 1 todo,
// 2 limitado, 3 denegado o restringido (control parental, MDM).
static int sytue_carrete_traducir(PHAuthorizationStatus s) {
	switch (s) {
	case PHAuthorizationStatusAuthorized: return 1;
	case PHAuthorizationStatusLimited: return 2;
	case PHAuthorizationStatusNotDetermined: return 0;
	default: return 3;
	}
}

// 1 si el Info.plist explica para qué se leen las fotos. Sin esa clave, iOS y macOS MATAN
// la app al pedir el permiso: pasa con un binario sin empaquetar (`go run`) o con un
// empaquetado que no lleva `fototeca = "si"`. Ahí la galería no se ofrece.
static int sytue_carrete_declarado(void) {
	@autoreleasepool {
		id v = [[NSBundle mainBundle] objectForInfoDictionaryKey:@"NSPhotoLibraryUsageDescription"];
		return [v isKindOfClass:[NSString class]] && [(NSString *)v length] > 0 ? 1 : 0;
	}
}

static int sytue_carrete_estado(void) {
	return sytue_carrete_traducir([PHPhotoLibrary authorizationStatusForAccessLevel:PHAccessLevelReadWrite]);
}

// Pide el acceso de lectura y escritura y ESPERA la respuesta. Se llama desde una
// goroutine, nunca desde el hilo principal: el diálogo lo pinta el sistema en el suyo.
static int sytue_carrete_pedir(void) {
	dispatch_semaphore_t listo = dispatch_semaphore_create(0);
	__block PHAuthorizationStatus r = PHAuthorizationStatusNotDetermined;
	[PHPhotoLibrary requestAuthorizationForAccessLevel:PHAccessLevelReadWrite handler:^(PHAuthorizationStatus s) {
		r = s;
		dispatch_semaphore_signal(listo);
	}];
	dispatch_semaphore_wait(listo, DISPATCH_TIME_FOREVER);
	return sytue_carrete_traducir(r);
}

// Con solo «añadir» (NSPhotoLibraryAddUsageDescription) basta para guardar.
static int sytue_carrete_pedir_anadir(void) {
	PHAuthorizationStatus s = [PHPhotoLibrary authorizationStatusForAccessLevel:PHAccessLevelAddOnly];
	if (s != PHAuthorizationStatusNotDetermined) {
		return sytue_carrete_traducir(s);
	}
	dispatch_semaphore_t listo = dispatch_semaphore_create(0);
	__block PHAuthorizationStatus r = PHAuthorizationStatusNotDetermined;
	[PHPhotoLibrary requestAuthorizationForAccessLevel:PHAccessLevelAddOnly handler:^(PHAuthorizationStatus st) {
		r = st;
		dispatch_semaphore_signal(listo);
	}];
	dispatch_semaphore_wait(listo, DISPATCH_TIME_FOREVER);
	return sytue_carrete_traducir(r);
}

static char *sytue_carrete_copia(NSString *s) {
	const char *u = s.UTF8String;
	return strdup(u ? u : "");
}

static NSString *sytue_carrete_limpio(NSString *s) {
	if (!s) return @"";
	s = [s stringByReplacingOccurrencesOfString:@"\t" withString:@" "];
	s = [s stringByReplacingOccurrencesOfString:@"\n" withString:@" "];
	return [s stringByReplacingOccurrencesOfString:@"\r" withString:@" "];
}

// El álbum de Sytue («Sytue Photos»), o nil si no está o no se ve (acceso limitado).
static PHAssetCollection *sytue_carrete_album(const char *titulo) {
	PHFetchOptions *o = [PHFetchOptions new];
	o.predicate = [NSPredicate predicateWithFormat:@"localizedTitle == %@", [NSString stringWithUTF8String:titulo]];
	return [PHAssetCollection fetchAssetCollectionsWithType:PHAssetCollectionTypeAlbum
	                                                subtype:PHAssetCollectionSubtypeAlbumRegular
	                                                options:o].firstObject;
}

// El recurso ORIGINAL de una foto o un vídeo: el de la cámara, sin las ediciones de
// Fotos encima.
static PHAssetResource *sytue_carrete_original(PHAsset *a) {
	BOOL video = a.mediaType == PHAssetMediaTypeVideo;
	PHAssetResourceType quiero = video ? PHAssetResourceTypeVideo : PHAssetResourceTypePhoto;
	PHAssetResourceType editado = video ? PHAssetResourceTypeFullSizeVideo : PHAssetResourceTypeFullSizePhoto;
	NSArray<PHAssetResource *> *rs = [PHAssetResource assetResourcesForAsset:a];
	for (PHAssetResource *r in rs) {
		if (r.type == quiero) return r;
	}
	for (PHAssetResource *r in rs) {
		if (r.type == editado) return r;
	}
	return rs.firstObject;
}

// Las fotos y los vídeos, del más antiguo al más reciente, uno por línea:
// «id\tnombre\t\tmilisegundos\t-1» y, en un vídeo, detrás «\tv\tduración\tancho\talto»
// (la duración en milisegundos), sin los del álbum de Sytue. El tipo va vacío (Go lo saca
// del nombre) y el tamaño no se sabe sin leer el recurso.
static char *sytue_carrete_listar(const char *propio) {
	@autoreleasepool {
		NSMutableSet<NSString *> *saltar = [NSMutableSet set];
		PHAssetCollection *album = sytue_carrete_album(propio);
		if (album) {
			PHFetchResult<PHAsset *> *suyas = [PHAsset fetchAssetsInAssetCollection:album options:nil];
			[suyas enumerateObjectsUsingBlock:^(PHAsset *a, NSUInteger i, BOOL *fin) {
				[saltar addObject:a.localIdentifier];
			}];
		}
		PHFetchOptions *o = [PHFetchOptions new];
		o.predicate = [NSPredicate predicateWithFormat:@"mediaType == %d OR mediaType == %d",
		                                               (int)PHAssetMediaTypeImage, (int)PHAssetMediaTypeVideo];
		o.sortDescriptors = @[ [NSSortDescriptor sortDescriptorWithKey:@"creationDate" ascending:YES] ];
		PHFetchResult<PHAsset *> *todas = [PHAsset fetchAssetsWithOptions:o];
		NSMutableString *s = [NSMutableString string];
		[todas enumerateObjectsUsingBlock:^(PHAsset *a, NSUInteger i, BOOL *fin) {
			@autoreleasepool {
				if ([saltar containsObject:a.localIdentifier]) return;
				PHAssetResource *r = sytue_carrete_original(a);
				NSDate *f = a.creationDate ?: a.modificationDate;
				NSString *video = @"";
				if (a.mediaType == PHAssetMediaTypeVideo) {
					video = [NSString stringWithFormat:@"\tv\t%lld\t%lu\t%lu",
					                                   (long long)(a.duration > 0 ? a.duration * 1000.0 : 0),
					                                   (unsigned long)a.pixelWidth, (unsigned long)a.pixelHeight];
				}
				[s appendFormat:@"%@\t%@\t\t%lld\t-1%@\n", a.localIdentifier,
				               sytue_carrete_limpio(r.originalFilename),
				               (long long)(f ? f.timeIntervalSince1970 * 1000.0 : 0), video];
			}
		}];
		return sytue_carrete_copia(s);
	}
}

// Escribe el original de `id` en `destino`, que NO debe existir. Lo baja de iCloud si
// hace falta (la «optimización de almacenamiento» deja en el teléfono solo una copia
// reducida). Devuelve NULL si ha ido bien, o el motivo (que libera quien llama).
static void sytue_carrete_marcar_cancelado(int *cancelado) {
	if (cancelado) __atomic_store_n(cancelado, 1, __ATOMIC_RELEASE);
}

static char *sytue_carrete_copiar(const char *id, const char *destino, int *cancelado) {
	@autoreleasepool {
		// stringWithUTF8String: da nil con UTF-8 inválido, y un nil en @[...] o en
		// fileURLWithPath: lanza una excepción que tira la app.
		NSString *ident = id ? [NSString stringWithUTF8String:id] : nil;
		NSString *ruta = destino ? [NSString stringWithUTF8String:destino] : nil;
		if (!ident || !ruta) return strdup("identificador o ruta no válidos");
		PHAsset *a = [PHAsset fetchAssetsWithLocalIdentifiers:@[ ident ] options:nil].firstObject;
		if (!a) return strdup("la foto ya no está en la galería");
		PHAssetResource *r = sytue_carrete_original(a);
		if (!r) return strdup("la foto no tiene original");
		PHAssetResourceRequestOptions *o = [PHAssetResourceRequestOptions new];
		o.networkAccessAllowed = YES;
		dispatch_semaphore_t listo = dispatch_semaphore_create(0);
		__block NSString *motivo = nil;
		// writeDataForAssetResource devuelve void. La variante por bloques permite
		// cancelar la descarga sin cargar el vídeo entero en memoria.
		const char *nombre = ruta.fileSystemRepresentation;
		FILE *archivo = nombre ? fopen(nombre, "wx") : NULL;
		if (!archivo) return strdup("no se pudo crear el fichero de destino");
		PHAssetResourceManager *manager = [PHAssetResourceManager defaultManager];
		PHAssetResourceDataRequestID req = [manager requestDataForAssetResource:r options:o
			dataReceivedHandler:^(NSData *datos) {
				if (!motivo && fwrite(datos.bytes, 1, datos.length, archivo) != datos.length)
					motivo = @"no se pudo escribir el original";
			} completionHandler:^(NSError *e) {
				if (fclose(archivo) && !motivo) motivo = @"no se pudo cerrar el original";
				if (e && !motivo) motivo = e.localizedDescription ?: @"error de PhotoKit";
				dispatch_semaphore_signal(listo);
			}];
		while (dispatch_semaphore_wait(listo, dispatch_time(DISPATCH_TIME_NOW, 200 * (int64_t)NSEC_PER_MSEC))) {
			if (cancelado && __atomic_load_n(cancelado, __ATOMIC_ACQUIRE)) {
				[manager cancelDataRequest:req];
				// El descriptor pertenece al callback. Se puede retirar el
				// temporal aunque PhotoKit aún esté terminando la escritura.
				return strdup("cancelado");
			}
		}
		return motivo ? sytue_carrete_copia(motivo) : NULL;
	}
}

// 1 si la red de ahora es «cara» (datos móviles, el punto de acceso de un iPhone) o
// está en «Modo de datos reducidos». Lo dice el primer aviso del monitor de rutas; sin
// él en dos segundos, se da por cara: no se gastan datos por no saber.
static int sytue_carrete_medida(void) {
	@autoreleasepool {
		nw_path_monitor_t m = nw_path_monitor_create();
		dispatch_queue_t q = dispatch_queue_create("eu.sytue.carrete.red", DISPATCH_QUEUE_SERIAL);
		dispatch_semaphore_t listo = dispatch_semaphore_create(0);
		__block _Atomic int medida = 1;
		__block _Atomic int avisado = 0;
		nw_path_monitor_set_queue(m, q);
		nw_path_monitor_set_update_handler(m, ^(nw_path_t camino) {
			if (atomic_exchange(&avisado, 1) == 0) {
				atomic_store(&medida, (nw_path_is_expensive(camino) || nw_path_is_constrained(camino)) ? 1 : 0);
				dispatch_semaphore_signal(listo);
			}
		});
		nw_path_monitor_start(m);
		long esperado = dispatch_semaphore_wait(listo, dispatch_time(DISPATCH_TIME_NOW, 2 * (int64_t)NSEC_PER_SEC));
		nw_path_monitor_cancel(m);
		return esperado == 0 ? atomic_load(&medida) : 1;
	}
}

// Añade el fichero `ruta` a la fototeca con el nombre `nombre` y, si se puede, al álbum
// de Sytue. Devuelve el localIdentifier nuevo, o "" (y el motivo en *error).
static char *sytue_carrete_guardar(const char *ruta, const char *nombre, const char *propio, int esVideo, char **error) {
	@autoreleasepool {
		*error = NULL;
		if (sytue_carrete_estado() == 0 && sytue_carrete_pedir_anadir() == 3) {
			*error = strdup("sin permiso para añadir a Fotos");
			return strdup("");
		}
		NSString *camino = ruta ? [NSString stringWithUTF8String:ruta] : nil;
		if (!camino) {
			*error = strdup("ruta no válida");
			return strdup("");
		}
		NSURL *url = [NSURL fileURLWithPath:camino];
		NSString *n = nombre ? [NSString stringWithUTF8String:nombre] : nil;
		__block NSString *nuevo = nil;
		NSError *e = nil;
		PHAssetResourceType tipo = esVideo ? PHAssetResourceTypeVideo : PHAssetResourceTypePhoto;
		BOOL ok = [[PHPhotoLibrary sharedPhotoLibrary] performChangesAndWait:^{
			PHAssetCreationRequest *p = [PHAssetCreationRequest creationRequestForAsset];
			PHAssetResourceCreationOptions *o = [PHAssetResourceCreationOptions new];
			o.originalFilename = n;
			[p addResourceWithType:tipo fileURL:url options:o];
			nuevo = p.placeholderForCreatedAsset.localIdentifier;
		} error:&e];
		if (!ok || !nuevo) {
			*error = sytue_carrete_copia(e.localizedDescription ?: @"Fotos no ha aceptado la imagen");
			return strdup("");
		}
		// El álbum, aparte: con acceso limitado o de solo añadir no se puede, y eso no
		// deshace lo guardado.
		if (sytue_carrete_estado() == 1) {
			NSString *titulo = [NSString stringWithUTF8String:propio];
			PHAssetCollection *album = sytue_carrete_album(propio);
			PHAsset *a = [PHAsset fetchAssetsWithLocalIdentifiers:@[ nuevo ] options:nil].firstObject;
			if (a) {
				[[PHPhotoLibrary sharedPhotoLibrary] performChangesAndWait:^{
					PHAssetCollectionChangeRequest *c = album
					    ? [PHAssetCollectionChangeRequest changeRequestForAssetCollection:album]
					    : [PHAssetCollectionChangeRequest creationRequestForAssetCollectionWithTitle:titulo];
					[c addAssets:@[ a ]];
				} error:nil];
			}
		}
		return sytue_carrete_copia(nuevo);
	}
}
*/
import "C"

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"git.sytue.eu/sytue/one/apps/nucleo/ajpeg"
)

// # iOS y macOS: PhotoKit
//
// La fototeca de la app Fotos, la misma API en los dos, y el monitor de rutas de
// Network para saber si la red es de pago. El texto con que se pide permiso
// (NSPhotoLibraryUsageDescription y NSPhotoLibraryAddUsageDescription) y, en macOS, el
// derecho `personal-information.photos-library` los pone `empaquetar.sh` SOLO en las
// apps con `fototeca = "si"`: sin la clave del Info.plist, el sistema mata la app al
// pedir el permiso.

// disponible: con la clave del Info.plist (sytue_carrete_declarado), que no cambia
// mientras corre el proceso.
func disponible() bool {
	declarado.Do(func() { conClave = C.sytue_carrete_declarado() != 0 })
	return conClave
}

var (
	declarado sync.Once
	conClave  bool
)

func estadoPermiso() Permiso { return Permiso(C.sytue_carrete_estado()) }

func pedirPermiso(ctx context.Context) (Permiso, error) {
	listo := make(chan Permiso, 1)
	go func() { listo <- Permiso(C.sytue_carrete_pedir()) }()
	select {
	case p := <-listo:
		return p, nil
	case <-ctx.Done():
		return SinPreguntar, ctx.Err()
	}
}

func cadenaPropia() *C.char { return C.CString(AlbumPropio) }

func listar(ctx context.Context) ([]Elemento, error) {
	propio := cadenaPropia()
	defer C.free(unsafe.Pointer(propio))
	s := C.sytue_carrete_listar(propio)
	defer C.free(unsafe.Pointer(s))
	return deLineas(ctx, C.GoString(s))
}

func abrir(ctx context.Context, e Elemento) (string, func(), error) {
	// PhotoKit no escribe encima de un fichero que ya existe: una carpeta temporal propia
	// y el nombre original dentro, que conserva la extensión (HEIC, JPG, DNG).
	dir, err := os.MkdirTemp("", "sytue-carrete-*")
	if err != nil {
		return "", func() {}, err
	}
	limpiar := func() { _ = os.RemoveAll(dir) }
	ruta := filepath.Join(dir, limpiarNombre(e.Nombre))
	id, destino := C.CString(e.ID), C.CString(ruta)
	defer C.free(unsafe.Pointer(id))
	defer C.free(unsafe.Pointer(destino))
	cancelado := (*C.int)(C.calloc(1, C.sizeof_int))
	defer C.free(unsafe.Pointer(cancelado))
	hecho := make(chan struct{})
	fin := make(chan struct{})
	defer func() {
		close(hecho)
		<-fin
	}()
	go func() {
		defer close(fin)
		select {
		case <-ctx.Done():
			C.sytue_carrete_marcar_cancelado(cancelado)
		case <-hecho:
		}
	}()
	if motivo := C.sytue_carrete_copiar(id, destino, cancelado); motivo != nil {
		defer C.free(unsafe.Pointer(motivo))
		if ctx.Err() != nil {
			return "", limpiar, ctx.Err()
		}
		return "", limpiar, errors.New("carrete: " + C.GoString(motivo))
	}
	if err := ctx.Err(); err != nil {
		return "", limpiar, err
	}
	return ruta, limpiar, nil
}

// convertir es de su propio paquete: no necesita PhotoKit, y quien solo quiere convertir una
// foto no tiene por qué enlazarlo.
func convertir(ctx context.Context, ruta string) (string, func(), error) {
	return ajpeg.Convertir(ctx, ruta)
}

func redMedida() bool { return C.sytue_carrete_medida() != 0 }

func guardar(_ context.Context, ruta, nombre string) (string, error) {
	r, n, propio := C.CString(ruta), C.CString(nombre), cadenaPropia()
	defer C.free(unsafe.Pointer(r))
	defer C.free(unsafe.Pointer(n))
	defer C.free(unsafe.Pointer(propio))
	esVideo := C.int(0)
	if strings.HasPrefix(TipoDe(nombre), "video/") || strings.HasPrefix(TipoDe(ruta), "video/") {
		esVideo = 1
	}
	var motivo *C.char
	id := C.sytue_carrete_guardar(r, n, propio, esVideo, &motivo)
	defer C.free(unsafe.Pointer(id))
	if motivo != nil {
		defer C.free(unsafe.Pointer(motivo))
		return "", errors.New("carrete: " + C.GoString(motivo))
	}
	return C.GoString(id), nil
}
