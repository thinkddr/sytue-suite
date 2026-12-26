// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

#import <ScreenCaptureKit/ScreenCaptureKit.h>
#import <CoreGraphics/CoreGraphics.h>
#include <stdatomic.h>
#include <stdlib.h>
#include <string.h>
#include "camara_darwin.h"

// La pantalla de macOS con ScreenCaptureKit (macOS 14+): una captura por llamada, que
// es lo que pide la llamada a 5 fotogramas por segundo. CGDisplayCreateImage, la de
// siempre, ya no está en el SDK de macOS 15. En macOS 13 (el mínimo) no hay
// SCScreenshotManager: sin pantalla, no un selector desconocido.
int sytuePantallaPermiso(void) {
	if (@available(macOS 14.0, *)) {
		if (CGPreflightScreenCaptureAccess()) return 1;
		// Enseña el aviso del sistema la primera vez; el permiso vale al volver a abrir la app.
		return CGRequestScreenCaptureAccess() ? 1 : 0;
	}
	return -1;
}

// captura es lo que comparten quien pide y la respuesta de ScreenCaptureKit, que puede
// llegar DESPUÉS de que quien pide se canse de esperar: la respuesta pinta en memoria de
// C, nunca en la de Go (antes escribía en el búfer y en las variables de Go ya soltadas),
// y suelta la captura el último de los dos.
typedef struct {
	atomic_int refs;
	uint8_t *pix;
	int ancho, alto, r;
} captura;

static void soltar(captura *c) {
	if (atomic_fetch_sub(&c->refs, 1) == 1) {
		free(c->pix);
		free(c);
	}
}

// pintar deja img en RGBA en c->pix.
static void pintar(captura *c, CGImageRef img) {
	size_t w = CGImageGetWidth(img), h = CGImageGetHeight(img);
	c->pix = malloc(w * h * 4);
	if (c->pix == NULL) return;
	CGColorSpaceRef cs = CGColorSpaceCreateDeviceRGB();
	CGContextRef ctx = CGBitmapContextCreate(c->pix, w, h, 8, w * 4, cs,
	                                         kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big);
	CGColorSpaceRelease(cs);
	if (ctx == NULL) return;
	CGContextDrawImage(ctx, CGRectMake(0, 0, w, h), img);
	CGContextRelease(ctx);
	c->ancho = (int)w;
	c->alto = (int)h;
	c->r = 0;
}

int sytuePantallaCapturar(uint8_t *dst, int cap, int *ancho, int *alto) {
	if (@available(macOS 14.0, *)) {
		captura *c = calloc(1, sizeof *c);
		if (c == NULL) return -1;
		c->r = -1;
		atomic_init(&c->refs, 2); // quien pide y la respuesta
		dispatch_semaphore_t listo = dispatch_semaphore_create(0);
		[SCShareableContent getShareableContentWithCompletionHandler:^(SCShareableContent *sc, NSError *e) {
			if (sc == nil || sc.displays.count == 0) {
				c->r = e != nil ? -2 : -1;
				dispatch_semaphore_signal(listo);
				soltar(c);
				return;
			}
			SCDisplay *d = sc.displays.firstObject;
			SCContentFilter *f = [[SCContentFilter alloc] initWithDisplay:d excludingWindows:@[]];
			SCStreamConfiguration *cfg = [SCStreamConfiguration new];
			cfg.width = d.width;
			cfg.height = d.height;
			cfg.showsCursor = YES;
			[SCScreenshotManager captureImageWithFilter:f configuration:cfg completionHandler:^(CGImageRef img, NSError *e2) {
				if (img != NULL) pintar(c, img);
				else c->r = e2 != nil ? -2 : -1;
				dispatch_semaphore_signal(listo);
				soltar(c);
			}];
		}];
		int r = -1;
		if (dispatch_semaphore_wait(listo, dispatch_time(DISPATCH_TIME_NOW, 5 * NSEC_PER_SEC)) == 0) {
			r = c->r;
			if (r == 0) {
				*ancho = c->ancho;
				*alto = c->alto;
				size_t n = (size_t)c->ancho * c->alto * 4;
				if (n <= (size_t)cap) memcpy(dst, c->pix, n);
				else r = -3;
			}
		}
		soltar(c);
		return r;
	}
	return -1;
}
