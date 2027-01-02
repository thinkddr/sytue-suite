// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && cgo

// gocritic lee este fichero ya pasado por cgo y da avisos de otro código, como en
// carrete/carrete_apple.go: se silencia en el fichero, y el resto de linters sí lo miran.
//
//nolint:gocritic // cgo: los avisos no son de este fichero, ver arriba
package ajpeg

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework ImageIO -framework CoreGraphics
#import <Foundation/Foundation.h>
#import <ImageIO/ImageIO.h>
#include <stdlib.h>
#include <string.h>

// Pasa la foto de `origen` (HEIC, WebP, AVIF, RAW) a JPEG en `destino` con ImageIO, que
// lleva con ella sus propiedades: EXIF, GPS y la orientación (los píxeles no se giran).
// Es lo que hace el iPhone al pasar fotos a un ordenador. NULL si ha ido bien.
static char *sytue_ajpeg(const char *origen, const char *destino) {
	@autoreleasepool {
		NSString *rutaDe = origen ? [NSString stringWithUTF8String:origen] : nil;
		NSString *rutaA = destino ? [NSString stringWithUTF8String:destino] : nil;
		if (!rutaDe || !rutaA) return strdup("ruta no válida");
		NSURL *de = [NSURL fileURLWithPath:rutaDe];
		NSURL *a = [NSURL fileURLWithPath:rutaA];
		CGImageSourceRef src = CGImageSourceCreateWithURL((__bridge CFURLRef)de, NULL);
		if (!src) return strdup("no se puede abrir la foto");
		if (CGImageSourceGetCount(src) == 0) {
			CFRelease(src);
			return strdup("la foto no tiene imagen");
		}
		CGImageDestinationRef dst = CGImageDestinationCreateWithURL((__bridge CFURLRef)a, CFSTR("public.jpeg"), 1, NULL);
		if (!dst) {
			CFRelease(src);
			return strdup("no se puede escribir el JPEG");
		}
		NSDictionary *opciones = @{(__bridge NSString *)kCGImageDestinationLossyCompressionQuality: @0.92};
		CGImageDestinationAddImageFromSource(dst, src, 0, (__bridge CFDictionaryRef)opciones);
		bool ok = CGImageDestinationFinalize(dst);
		CFRelease(dst);
		CFRelease(src);
		return ok ? NULL : strdup("no se ha podido escribir el JPEG");
	}
}
*/
import "C"

import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"
)

const disponible = true

func convertir(ruta string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "sytue-convertida-*")
	if err != nil {
		return "", func() {}, err
	}
	limpiar := func() { _ = os.RemoveAll(dir) }
	destino := filepath.Join(dir, "foto.jpg")
	o, d := C.CString(ruta), C.CString(destino)
	defer C.free(unsafe.Pointer(o))
	defer C.free(unsafe.Pointer(d))
	if motivo := C.sytue_ajpeg(o, d); motivo != nil {
		defer C.free(unsafe.Pointer(motivo))
		return "", limpiar, errors.New("ajpeg: " + C.GoString(motivo))
	}
	return destino, limpiar, nil
}
