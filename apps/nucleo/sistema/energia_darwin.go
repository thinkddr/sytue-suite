// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && cgo

package sistema

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation
#include <stdint.h>
#import <Foundation/Foundation.h>

static int sytueBajoConsumo(void) {
	if (@available(macOS 12.0, *)) {
		return [NSProcessInfo processInfo].lowPowerModeEnabled;
	}
	return 0;
}
*/
import "C"

// ahorroDeEnergia es el «Modo de bajo consumo» de Ajustes → Batería.
func ahorroDeEnergia() bool { return C.sytueBajoConsumo() != 0 }
