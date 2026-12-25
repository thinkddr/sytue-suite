// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
)

func TestPlazoDe(t *testing.T) {
	for _, c := range []struct {
		metodo, ruta string
		quiero       time.Duration
	}{
		{http.MethodPost, "/api/v1/pdf/ocr", plazoDeUnPDF},
		{http.MethodPost, "/api/v1/pdf/edit", plazoDeUnPDF},
		{http.MethodPost, "/api/v1/import", plazoDeUnPDF},
		{http.MethodGet, "/api/v1/pdf/tools", 0},
		{http.MethodPost, "/api/v1/documents", 0},
		{http.MethodPost, "/api/v1/documents/7/comments/import", 0},
	} {
		if hay := PlazoDe(httptest.NewRequestWithContext(t.Context(), c.metodo, c.ruta, nil)); hay != c.quiero {
			t.Errorf("%s %s: %v y tenía que ser %v", c.metodo, c.ruta, hay, c.quiero)
		}
	}
}

// El plazo tiene que llegar a la petición de verdad, por delante del que tienen las demás.
func TestElPlazoDeUnPDFLlega(t *testing.T) {
	r := httpx.NewRouter(httpx.RouterOptions{RequestTimeout: 30 * time.Second, RequestTimeoutFor: PlazoDe})
	var queda time.Duration
	r.Post("/api/v1/pdf/ocr", func(_ http.ResponseWriter, r *http.Request) {
		hasta, _ := r.Context().Deadline()
		queda = time.Until(hasta)
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/pdf/ocr", nil))
	if queda < plazoDeUnPDF-time.Minute || queda > plazoDeUnPDF {
		t.Errorf("le quedan %v", queda)
	}
}
