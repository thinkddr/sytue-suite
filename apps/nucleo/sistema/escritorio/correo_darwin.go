// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreServices
#import <AppKit/AppKit.h>
#import <CoreServices/CoreServices.h>

#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"

// 1 si los abre esta app; 0 si los abre otra; -1 si esta no es un .app que los declare.
static int sytueEnlacesDeCorreo(void) {
	@autoreleasepool {
		NSBundle *app = [NSBundle mainBundle];
		if (![[[app bundleURL] pathExtension] isEqualToString:@"app"] || [app bundleIdentifier] == nil) {
			return -1;
		}
		BOOL declara = NO;
		for (NSDictionary *t in [app objectForInfoDictionaryKey:@"CFBundleURLTypes"]) {
			declara = declara || [[t objectForKey:@"CFBundleURLSchemes"] containsObject:@"mailto"];
		}
		if (!declara) {
			return -1;
		}
		NSString *quien = CFBridgingRelease(LSCopyDefaultHandlerForURLScheme(CFSTR("mailto")));
		return quien != nil && [quien caseInsensitiveCompare:[app bundleIdentifier]] == NSOrderedSame;
	}
}

static int sytuePedirEnlacesDeCorreo(void) {
	@autoreleasepool {
		return (int)LSSetDefaultHandlerForURLScheme(CFSTR("mailto"),
			(__bridge CFStringRef)[[NSBundle mainBundle] bundleIdentifier]);
	}
}
#pragma clang diagnostic pop
*/
import "C"

import "fmt"

// En la Mac App Store no se ofrece: el App Sandbox no deja cambiar la app de otros.
func enlacesDeCorreo(string) (bool, error) {
	if DeTienda {
		return false, ErrNoDisponible
	}
	r := C.sytueEnlacesDeCorreo()
	if r < 0 {
		return false, ErrNoDisponible
	}
	return r == 1, nil
}

func pedirEnlacesDeCorreo(id, _ string) error {
	_, err := enlacesDeCorreo(id)
	if err != nil {
		return err
	}
	if r := C.sytuePedirEnlacesDeCorreo(); r != 0 {
		return fmt.Errorf("escritorio: los enlaces de correo no se han podido poner por defecto (OSStatus %d)", int(r))
	}
	return nil
}
