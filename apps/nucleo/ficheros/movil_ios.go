// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build ios && cgo

package ficheros

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework UIKit -framework Foundation -framework MobileCoreServices -framework CoreGraphics -framework PhotosUI -framework UniformTypeIdentifiers
#import <UIKit/UIKit.h>
#import <MobileCoreServices/MobileCoreServices.h>
#import <PhotosUI/PhotosUI.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <stdlib.h>
#include <string.h>

extern void sytue_elegir_ios_retorno(char *rutas);

static UIViewController* sytue_top_view_controller(void) {
	UIWindow *keyWindow = nil;
	for (UIScene *scene in [UIApplication sharedApplication].connectedScenes) {
		if (![scene isKindOfClass:[UIWindowScene class]]) continue;
		for (UIWindow *w in ((UIWindowScene *)scene).windows) {
			if (w.isKeyWindow) { keyWindow = w; break; }
			if (!keyWindow) keyWindow = w;
		}
		if (keyWindow.isKeyWindow) break;
	}
	UIViewController *root = keyWindow.rootViewController;
	while (root.presentedViewController && !root.presentedViewController.isBeingDismissed) {
		root = root.presentedViewController;
	}
	return root;
}

// sytue_presentar presenta `vc` sobre lo de arriba. Si lo de arriba se está cerrando (el
// aviso que acaba de dar paso al selector), espera a que acabe: UIKit no presenta sobre un
// controlador que aún presenta otro, y quien esperaba el selector esperaba para siempre.
// Si aun así no se presenta, llama a `fallo` para que la espera acabe con «nada elegido».
static void sytue_presentar(UIViewController *vc, void (^fallo)(void), int intentos) {
	UIViewController *root = sytue_top_view_controller();
	if (!root) {
		if (fallo) fallo();
		return;
	}
	UIViewController *saliendo = root.presentedViewController;
	if (saliendo && saliendo.isBeingDismissed && intentos > 0) {
		id<UIViewControllerTransitionCoordinator> tc = saliendo.transitionCoordinator;
		if (tc) {
			[tc animateAlongsideTransition:nil completion:^(id<UIViewControllerTransitionCoordinatorContext> ctx) {
				sytue_presentar(vc, fallo, intentos - 1);
			}];
		} else {
			dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(300 * NSEC_PER_MSEC)), dispatch_get_main_queue(), ^{
				sytue_presentar(vc, fallo, intentos - 1);
			});
		}
		return;
	}
	[root presentViewController:vc animated:YES completion:nil];
	if (root.presentedViewController != vc && vc.presentingViewController == nil && fallo) {
		fallo();
	}
}

static int sytue_imprimir_ios(const char *ruta) {
	if (!ruta) return -1;
	@autoreleasepool {
		NSString *path = [NSString stringWithUTF8String:ruta];
		if (!path) return -1;
		NSURL *url = [NSURL fileURLWithPath:path];
		__block int posible = 0;
		void (^lanzar)(void) = ^{
			if (![UIPrintInteractionController canPrintURL:url]) {
				return;
			}
			posible = 1;
			UIPrintInteractionController *pic = [UIPrintInteractionController sharedPrintController];
			UIPrintInfo *printInfo = [UIPrintInfo printInfo];
			printInfo.outputType = UIPrintInfoOutputGeneral;
			printInfo.jobName = [url lastPathComponent];
			pic.printInfo = printInfo;
			pic.printingItem = url;

			UIViewController *root = sytue_top_view_controller();
			if (!root) return;
			if ([UIDevice currentDevice].userInterfaceIdiom == UIUserInterfaceIdiomPad) {
				CGRect b = root.view.bounds;
				CGRect rect = CGRectMake(CGRectGetMidX(b), CGRectGetMidY(b), 1, 1);
				[pic presentFromRect:rect inView:root.view animated:YES completionHandler:nil];
			} else {
				[pic presentAnimated:YES completionHandler:nil];
			}
		};
		if ([NSThread isMainThread]) {
			lanzar();
		} else {
			dispatch_sync(dispatch_get_main_queue(), lanzar);
		}
		return posible ? 0 : -1;
	}
}

static UIDocumentInteractionController *sytue_retained_doc = nil;

@interface SytueDocDelegate : NSObject <UIDocumentInteractionControllerDelegate>
@end

@implementation SytueDocDelegate
- (void)documentInteractionControllerDidDismissOpenInMenu:(UIDocumentInteractionController *)controller {
	if (sytue_retained_doc == controller) {
		sytue_retained_doc = nil;
	}
}
- (void)documentInteractionControllerDidDismissOptionsMenu:(UIDocumentInteractionController *)controller {
	if (sytue_retained_doc == controller) {
		sytue_retained_doc = nil;
	}
}
@end

static SytueDocDelegate *sytue_doc_del = nil;

static int sytue_abrir_ios(const char *ruta, int compartir) {
	if (!ruta) return -1;
	@autoreleasepool {
		NSString *path = [NSString stringWithUTF8String:ruta];
		if (!path) return -1;
		NSURL *url = [NSURL fileURLWithPath:path];
		dispatch_async(dispatch_get_main_queue(), ^{
			UIViewController *root = sytue_top_view_controller();
			if (!root) return;

			UIView *v = root.view;
			CGRect rect = CGRectMake(CGRectGetMidX(v.bounds), CGRectGetMidY(v.bounds), 1, 1);

			if (!compartir) {
				sytue_retained_doc = [UIDocumentInteractionController interactionControllerWithURL:url];
				if (!sytue_doc_del) {
					sytue_doc_del = [[SytueDocDelegate alloc] init];
				}
				sytue_retained_doc.delegate = sytue_doc_del;
				if ([sytue_retained_doc presentOpenInMenuFromRect:rect inView:v animated:YES]) {
					return;
				}
				sytue_retained_doc = nil;
			}

			UIActivityViewController *avc = [[UIActivityViewController alloc] initWithActivityItems:@[url] applicationActivities:nil];
			if (avc.popoverPresentationController) {
				avc.popoverPresentationController.sourceView = v;
				avc.popoverPresentationController.sourceRect = rect;
			}
			sytue_presentar(avc, nil, 3);
		});
		return 0;
	}
}

// sytue_leer_fichero_ios lee `ruta` sin pasar de `maximo` bytes: mira el tamaño antes
// de leer (un vídeo de varios GiB no se carga para descartarlo: Jetsam mata la app) y
// lo mapea si se puede. Con *longitud = -1, el fichero pasa del tope y no se ha leído.
static void* sytue_leer_fichero_ios(const char *ruta, long long maximo, int *longitud) {
	if (!ruta || !longitud) {
		if (longitud) *longitud = 0;
		return NULL;
	}
	@autoreleasepool {
		NSString *path = [NSString stringWithUTF8String:ruta];
		if (!path) {
			*longitud = 0;
			return NULL;
		}
		NSURL *url = nil;
		if ([path hasPrefix:@"file://"]) {
			url = [NSURL URLWithString:path];
		} else {
			url = [NSURL fileURLWithPath:path];
		}
		if (!url) {
			*longitud = 0;
			return NULL;
		}
		BOOL secured = NO;
		@try {
			secured = [url startAccessingSecurityScopedResource];
		} @catch (NSException *e) {
			secured = NO;
		}
		NSNumber *tamano = nil;
		if ([url getResourceValue:&tamano forKey:NSURLFileSizeKey error:nil] && tamano &&
			tamano.longLongValue > maximo) {
			if (secured) {
				[url stopAccessingSecurityScopedResource];
			}
			*longitud = -1;
			return NULL;
		}
		NSError *err = nil;
		NSData *datos = [NSData dataWithContentsOfURL:url options:NSDataReadingMappedIfSafe error:&err];
		if (secured) {
			[url stopAccessingSecurityScopedResource];
		}
		if (datos && (long long)datos.length > maximo) {
			*longitud = -1;
			return NULL;
		}
		if (!datos) {
			*longitud = -2;
			return NULL;
		}
		if (datos.length == 0) {
			*longitud = 0;
			return NULL;
		}
		void *buf = malloc(datos.length);
		if (!buf) {
			*longitud = -2;
			return NULL;
		}
		memcpy(buf, datos.bytes, datos.length);
		*longitud = (int)datos.length;
		return buf;
	}
}

@interface SytuePickerDelegate : NSObject <UIDocumentPickerDelegate>
@property (nonatomic, copy) void (^onDone)(NSArray<NSString *> *paths);
@end

@implementation SytuePickerDelegate
- (void)documentPicker:(UIDocumentPickerViewController *)controller didPickDocumentsAtURLs:(NSArray<NSURL *> *)urls {
	NSMutableArray<NSString *> *paths = [NSMutableArray array];
	NSString *tmpDir = [NSTemporaryDirectory() stringByAppendingPathComponent:[[NSUUID UUID] UUIDString]];
	[[NSFileManager defaultManager] createDirectoryAtPath:tmpDir withIntermediateDirectories:YES attributes:nil error:nil];

	NSUInteger idx = 0;
	for (NSURL *url in urls) {
		BOOL secured = NO;
		@try {
			secured = [url startAccessingSecurityScopedResource];
		} @catch (NSException *e) {
			secured = NO;
		}
		NSString *itemDir = [tmpDir stringByAppendingPathComponent:[NSString stringWithFormat:@"%lu", (unsigned long)idx++]];
		[[NSFileManager defaultManager] createDirectoryAtPath:itemDir withIntermediateDirectories:YES attributes:nil error:nil];
		NSString *destPath = [itemDir stringByAppendingPathComponent:[url lastPathComponent]];
		NSURL *destURL = [NSURL fileURLWithPath:destPath];
		NSError *copyErr = nil;
		[[NSFileManager defaultManager] copyItemAtURL:url toURL:destURL error:&copyErr];
		if (secured) {
			[url stopAccessingSecurityScopedResource];
		}
		if (!copyErr && [[NSFileManager defaultManager] fileExistsAtPath:destPath]) {
			[paths addObject:destPath];
		}
	}
	if (self.onDone) {
		void (^cb)(NSArray<NSString *> *) = self.onDone;
		self.onDone = nil;
		cb(paths);
	}
}

- (void)documentPickerWasCancelled:(UIDocumentPickerViewController *)controller {
	if (self.onDone) {
		void (^cb)(NSArray<NSString *> *) = self.onDone;
		self.onDone = nil;
		cb(@[]);
	}
}
@end

static SytuePickerDelegate *sytue_picker_del = nil;

static void sytue_elegir_ios(const char *exts_csv) {
	@autoreleasepool {
		// Copiar exts_csv antes del dispatch_async para no depender del ciclo de vida del puntero C.
		NSString *csvCopy = (exts_csv && strlen(exts_csv) > 0) ? [NSString stringWithUTF8String:exts_csv] : nil;
		dispatch_async(dispatch_get_main_queue(), ^{
			UIViewController *root = sytue_top_view_controller();
			if (!root) {
				sytue_elegir_ios_retorno(NULL);
				return;
			}

			NSMutableArray *docTypes = [NSMutableArray array];
			if (csvCopy.length > 0) {
				for (NSString *ext in [csvCopy componentsSeparatedByString:@","]) {
					NSString *e = [ext stringByTrimmingCharactersInSet:[NSCharacterSet whitespaceAndNewlineCharacterSet]];
					if ([e hasPrefix:@"."]) e = [e substringFromIndex:1];
					if (e.length > 0) {
						CFStringRef uti = UTTypeCreatePreferredIdentifierForTag(kUTTagClassFilenameExtension, (__bridge CFStringRef)e, NULL);
						if (uti) {
							[docTypes addObject:(__bridge_transfer NSString *)uti];
						}
					}
				}
			}
			if (docTypes.count == 0) {
				[docTypes addObject:@"public.data"];
				[docTypes addObject:@"public.content"];
			}

			UIDocumentPickerViewController *picker = [[UIDocumentPickerViewController alloc]
				initWithDocumentTypes:docTypes inMode:UIDocumentPickerModeImport];
			picker.allowsMultipleSelection = YES;

			sytue_picker_del = [[SytuePickerDelegate alloc] init];
			sytue_picker_del.onDone = ^(NSArray<NSString *> *paths) {
				NSString *joined = [paths componentsJoinedByString:@"\n"];
				sytue_elegir_ios_retorno((char *)[joined UTF8String]);
				sytue_picker_del = nil;
			};
			picker.delegate = sytue_picker_del;

			sytue_presentar(picker, ^{
				sytue_picker_del = nil;
				sytue_elegir_ios_retorno(NULL);
			}, 3);
		});
	}
}

// EL SELECTOR DE FOTOS (PHPicker): el de la app Fotos, con sus álbumes, y no el de
// «Archivos». No pide permiso a la fototeca: la persona elige y el sistema da copias. Cada
// foto se copia a una carpeta propia dentro de la temporal, con su nombre original
// («IMG_0001.HEIC»), porque el fichero que da el sistema desaparece al volver del aviso.
// Con `sytue_fotos_videos` ofrece también los vídeos (Photos los importa) y los copia igual.
static BOOL sytue_fotos_videos = NO;

@interface SytueFotosDelegate : NSObject <PHPickerViewControllerDelegate>
@end

@implementation SytueFotosDelegate
- (void)picker:(PHPickerViewController *)picker didFinishPicking:(NSArray<PHPickerResult *> *)results {
	[picker dismissViewControllerAnimated:YES completion:nil];
	NSString *tmpDir = [NSTemporaryDirectory() stringByAppendingPathComponent:[[NSUUID UUID] UUIDString]];
	NSMutableArray<NSString *> *paths = [NSMutableArray array];
	dispatch_group_t grupo = dispatch_group_create();
	NSUInteger n = 0;
	for (PHPickerResult *r in results) {
		NSItemProvider *p = r.itemProvider;
		NSString *tipo = nil;
		for (NSString *t in p.registeredTypeIdentifiers) {
			UTType *u = [UTType typeWithIdentifier:t];
			if (u && ([u conformsToType:UTTypeImage] || (sytue_fotos_videos && [u conformsToType:UTTypeMovie]))) {
				tipo = t;
				break;
			}
		}
		if (!tipo) continue;
		NSString *sub = [tmpDir stringByAppendingPathComponent:[NSString stringWithFormat:@"%lu", (unsigned long)n++]];
		NSString *sugerido = p.suggestedName;
		dispatch_group_enter(grupo);
		[p loadFileRepresentationForTypeIdentifier:tipo completionHandler:^(NSURL *url, NSError *error) {
			@autoreleasepool {
				if (url) {
					NSString *nombre = url.lastPathComponent;
					if (sugerido.length > 0 && url.pathExtension.length > 0) {
						nombre = [sugerido stringByAppendingPathExtension:url.pathExtension];
					}
					NSFileManager *fm = [NSFileManager defaultManager];
					[fm createDirectoryAtPath:sub withIntermediateDirectories:YES attributes:nil error:nil];
					NSString *dest = [sub stringByAppendingPathComponent:nombre];
					if ([fm copyItemAtURL:url toURL:[NSURL fileURLWithPath:dest] error:nil]) {
						@synchronized (paths) {
							[paths addObject:dest];
						}
					}
				}
				dispatch_group_leave(grupo);
			}
		}];
	}
	dispatch_group_notify(grupo, dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
		@autoreleasepool {
			NSString *joined = nil;
			@synchronized (paths) {
				joined = [paths componentsJoinedByString:@"\n"];
			}
			sytue_elegir_ios_retorno((char *)[joined UTF8String]);
		}
	});
}
@end

static SytueFotosDelegate *sytue_fotos_del = nil;

static void sytue_elegir_fotos_ios(int videos) {
	@autoreleasepool {
		BOOL incluirVideos = videos != 0;
		dispatch_async(dispatch_get_main_queue(), ^{
			sytue_fotos_videos = incluirVideos;
			UIViewController *root = sytue_top_view_controller();
			if (!root) {
				sytue_elegir_ios_retorno(NULL);
				return;
			}
			PHPickerConfiguration *conf = [[PHPickerConfiguration alloc] init];
			conf.filter = sytue_fotos_videos
				? [PHPickerFilter anyFilterMatchingSubfilters:@[[PHPickerFilter imagesFilter], [PHPickerFilter videosFilter]]]
				: [PHPickerFilter imagesFilter];
			conf.selectionLimit = 0; // sin tope, como `multiple`
			// El original (HEIC, RAW), no una conversión a JPEG.
			conf.preferredAssetRepresentationMode = PHPickerConfigurationAssetRepresentationModeCurrent;
			PHPickerViewController *picker = [[PHPickerViewController alloc] initWithConfiguration:conf];
			if (!sytue_fotos_del) {
				sytue_fotos_del = [[SytueFotosDelegate alloc] init];
			}
			picker.delegate = sytue_fotos_del;
			sytue_presentar(picker, ^{
				sytue_elegir_ios_retorno(NULL);
			}, 3);
		});
	}
}
*/
import "C"

import (
	"errors"
	"math"
	"strings"
	"sync"
	"unsafe"
)

var (
	elegirMu    sync.Mutex
	elegirCanal chan []string
)

func elegirMovilNativo(extensiones []string) ([]string, error) {
	elegirMu.Lock()
	ch := make(chan []string, 1)
	elegirCanal = ch
	elegirMu.Unlock()

	csv := strings.Join(extensiones, ",")
	ccsv := C.CString(csv)
	defer C.free(unsafe.Pointer(ccsv))
	C.sytue_elegir_ios(ccsv)
	rutas := <-ch
	return rutas, nil
}

// elegirFotosNativo es [EnFotos] en iOS: el selector de la app Fotos, con los vídeos si
// alguna de las extensiones es de vídeo ([ConVideos]). Comparte el canal con el de
// documentos (los dos vuelven por `sytue_elegir_ios_retorno`), y por eso no se pueden
// abrir dos a la vez.
func elegirFotosNativo(extensiones []string) ([]string, error) {
	elegirMu.Lock()
	ch := make(chan []string, 1)
	elegirCanal = ch
	elegirMu.Unlock()
	videos := C.int(0)
	if ConVideos(extensiones) {
		videos = 1
	}
	C.sytue_elegir_fotos_ios(videos)
	return <-ch, nil
}

func imprimirMovil(ruta string) error {
	cr := C.CString(ruta)
	defer C.free(unsafe.Pointer(cr))
	if C.sytue_imprimir_ios(cr) != 0 {
		return errors.New("no se puede imprimir este fichero")
	}
	return nil
}

func abrirMovil(ruta string) error {
	cr := C.CString(ruta)
	defer C.free(unsafe.Pointer(cr))
	if C.sytue_abrir_ios(cr, 0) != 0 {
		return errors.New("no se pudo abrir el fichero")
	}
	return nil
}

func revelarMovil(ruta string) error {
	cr := C.CString(ruta)
	defer C.free(unsafe.Pointer(cr))
	if C.sytue_abrir_ios(cr, 1) != 0 {
		return errors.New("no se pudo compartir el fichero")
	}
	return nil
}

func leerFicheroMovil(ruta string, tope int64) ([]byte, error) {
	// C.GoBytes lleva la longitud en un int de C: más de 2 GiB no cabe.
	if tope <= 0 || tope > math.MaxInt32 {
		tope = math.MaxInt32
	}
	cr := C.CString(ruta)
	defer C.free(unsafe.Pointer(cr))
	var longitud C.int
	ptr := C.sytue_leer_fichero_ios(cr, C.longlong(tope), &longitud)
	if longitud == -1 {
		return nil, ErrDemasiadoGrande
	}
	if longitud < 0 {
		return nil, errors.New("ficheros: no se pudo leer el fichero en iOS")
	}
	if longitud == 0 {
		return []byte{}, nil
	}
	if ptr == nil {
		return nil, errors.New("ficheros: no se pudo leer el fichero en iOS")
	}
	defer C.free(ptr)
	return C.GoBytes(ptr, longitud), nil
}

func leerLocalSeguro(ruta string, tope int64) ([]byte, error) {
	return leerFicheroMovil(ruta, tope)
}

func init() {
	EnElMovil = elegirMovilNativo
	EnFotos = elegirFotosNativo
}
