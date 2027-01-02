// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build ios && cgo

package anfitrion

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework UIKit -framework Foundation
#import <UIKit/UIKit.h>
#include <stdatomic.h>

static _Atomic float sytue_alto_teclado_ios = 0.0f;
static _Atomic int sytue_teclado_iniciado = 0;

static UIWindow *sytue_ventana_teclado(void) {
	UIWindow *primera = nil;
	for (UIScene *s in [UIApplication sharedApplication].connectedScenes) {
		if (![s isKindOfClass:[UIWindowScene class]]) continue;
		UIWindowScene *ws = (UIWindowScene *)s;
		for (UIWindow *w in ws.windows) {
			if (w.isKeyWindow) return w;
			if (!primera && !w.hidden) primera = w;
		}
	}
	return primera;
}

static void sytue_actualizar_alto_teclado(NSNotification *note) {
	NSDictionary *info = note.userInfo;
	CGRect endFrame = [[info objectForKey:UIKeyboardFrameEndUserInfoKey] CGRectValue];
	if (endFrame.size.height <= 0.0f) {
		atomic_store(&sytue_alto_teclado_ios, 0.0f);
		return;
	}
	UIWindow *w = sytue_ventana_teclado();
	float solape = 0.0f;
	if (w != nil) {
		CGRect local = [w convertRect:endFrame fromView:nil];
		CGRect inter = CGRectIntersection(w.bounds, local);
		if (!CGRectIsNull(inter) && !CGRectIsEmpty(inter)) {
			// Solo contar el teclado anclado al borde inferior (ignora flotantes que no tocan abajo).
			if (CGRectGetMaxY(local) >= CGRectGetMaxY(w.bounds) - 1.0) {
				solape = (float)inter.size.height;
			}
		}
	} else {
		CGRect screenBounds = [UIScreen mainScreen].bounds;
		solape = (float)(screenBounds.size.height - endFrame.origin.y);
	}
	if (solape <= 0.0f) {
		atomic_store(&sytue_alto_teclado_ios, 0.0f);
	} else {
		atomic_store(&sytue_alto_teclado_ios, solape);
	}
}

static void sytue_iniciar_teclado(void) {
	int esperado = 0;
	if (!atomic_compare_exchange_strong(&sytue_teclado_iniciado, &esperado, 1)) return;
	NSNotificationCenter *nc = [NSNotificationCenter defaultCenter];
	NSOperationQueue *mq = [NSOperationQueue mainQueue];
	[nc addObserverForName:UIKeyboardWillChangeFrameNotification
	                object:nil
	                 queue:mq
	            usingBlock:^(NSNotification *note) {
		sytue_actualizar_alto_teclado(note);
	}];
	[nc addObserverForName:UIKeyboardDidChangeFrameNotification
	                object:nil
	                 queue:mq
	            usingBlock:^(NSNotification *note) {
		sytue_actualizar_alto_teclado(note);
	}];
	[nc addObserverForName:UIKeyboardWillHideNotification
	                object:nil
	                 queue:mq
	            usingBlock:^(NSNotification *note) {
		atomic_store(&sytue_alto_teclado_ios, 0.0f);
	}];
}

__attribute__((constructor))
static void sytue_preparar_teclado_ios(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		sytue_iniciar_teclado();
	});
}

static float sytue_obtener_alto_teclado_ios(void) {
	if (!atomic_load(&sytue_teclado_iniciado)) {
		@autoreleasepool {
			if ([NSThread isMainThread]) {
				sytue_iniciar_teclado();
			} else {
				// Nunca dispatch_sync: si la UI está dentro de drawloop() esperando a Go,
				// bloquear aquí sobre la cola principal produciría un interbloqueo (0x8badf00d).
				dispatch_async(dispatch_get_main_queue(), ^{
					sytue_iniciar_teclado();
				});
			}
		}
	}
	return atomic_load(&sytue_alto_teclado_ios);
}
*/
import "C"

// AltoTeclado devuelve los puntos que tapa el teclado en iOS.
func AltoTeclado() float32 {
	return float32(C.sytue_obtener_alto_teclado_ios())
}
