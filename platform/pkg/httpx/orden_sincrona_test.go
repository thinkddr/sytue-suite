// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Solo una orden marcada por quien la manda cuenta como sin decidir. Sin la
// cabecera, o con cualquier otro valor, es una orden decidida: un receptor que
// tomara por síncrona una orden del outbox desharía una revocación ya decidida y
// dejaría la puerta abierta hasta el siguiente reintento.
//
// VISTO EN ROJO (2026-12-13): con EsOrdenSincrona comparando `!= ""`, «con valor
// "0" se lee como síncrona» y lo mismo con "true" y "no".
func TestSoloLaOrdenMarcadaEsSincrona(t *testing.T) {
	marcada := httptest.NewRequest(http.MethodPost, "/internal/matrix/account-access", http.NoBody)
	MarcarOrdenSincrona(marcada)
	if !EsOrdenSincrona(marcada) {
		t.Fatal("la orden marcada no se lee como síncrona")
	}
	if sin := httptest.NewRequest(http.MethodPost, "/internal/matrix/account-access", http.NoBody); EsOrdenSincrona(sin) {
		t.Fatal("una orden sin la cabecera se lee como síncrona")
	}
	for _, valor := range []string{"0", "true", "no", ""} {
		r := httptest.NewRequest(http.MethodPost, "/internal/matrix/account-access", http.NoBody)
		r.Header.Set(CabeceraOrdenSincrona, valor)
		if EsOrdenSincrona(r) {
			t.Errorf("con valor %q se lee como síncrona", valor)
		}
	}
}
