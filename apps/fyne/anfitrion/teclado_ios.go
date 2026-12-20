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

static void sytue_actualizar_alto_teclado(NSNotification *note) {
	NSDictionary *info = note.userInfo;
	CGRect endFrame = [[info objectForKey:UIKeyboardFrameEndUserInfoKey] CGRectValue];
	CGRect screenBounds = [UIScreen mainScreen].bounds;
	float solape = (float)(screenBounds.size.height - endFrame.origin.y);
	if (solape <= 0.0f || endFrame.size.height <= 0.0f) {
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
