// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package carrete

import (
	"os"
	"strings"
	"testing"
)

// TestCarreteAppleSincronizaMonitorDeRed fija que sytue_carrete_medida usa atómicos C11
// y @autoreleasepool para evitar carreras de datos y señales duplicadas de semáforo si
// nw_path_monitor dispara más de una vez antes de cancelarse.
func TestCarreteAppleSincronizaMonitorDeRed(t *testing.T) {
	crudo, err := os.ReadFile("carrete_apple.go")
	if err != nil {
		t.Fatal(err)
	}
	texto := string(crudo)
	for _, requerido := range []string{
		"#include <stdatomic.h>",
		"__block _Atomic int medida",
		"atomic_exchange(&avisado, 1)",
		"atomic_load(&medida)",
	} {
		if !strings.Contains(texto, requerido) {
			t.Errorf("carrete_apple.go debe contener %q", requerido)
		}
	}
}

// El runner Linux no enlaza PhotoKit. writeDataForAssetResource devuelve void
// y no se puede usar su resultado para cancelar la descarga.
func TestCarreteApplePeticionCancelable(t *testing.T) {
	crudo, err := os.ReadFile("carrete_apple.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, fragmento := range []string{
		"PHAssetResourceDataRequestID req = [manager requestDataForAssetResource:",
		"dataReceivedHandler:",
		"[manager cancelDataRequest:req]",
	} {
		if !strings.Contains(string(crudo), fragmento) {
			t.Errorf("falta la operación de PhotoKit %q", fragmento)
		}
	}
}
