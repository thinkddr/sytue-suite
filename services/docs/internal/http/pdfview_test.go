// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
)

func TestPDFRenderLeeComoSeDibuja(t *testing.T) {
	for _, c := range []struct {
		campo, valor string
		quiere       int
	}{
		{"anotaciones", "solo-pagina", http.StatusOK},
		{"anotaciones", "otra-cosa", http.StatusBadRequest},
		{"lineas", "finas", http.StatusOK},
		{"lineas", "otra-cosa", http.StatusBadRequest},
	} {
		w := httptest.NewRecorder()
		(&Handler{}).pdfRender(w, multipartFirma(t, "owner", "/api/v1/pdf/render", map[string]string{c.campo: c.valor}, pdfsimple.Nuevo().Bytes(), nil))
		if w.Code != c.quiere {
			t.Errorf("con %s=%q responde %d: %s", c.campo, c.valor, w.Code, w.Body)
		}
	}
}

func TestPDFRenderRejectsNonFiniteScale(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("private render", "F1", 12)
	for _, scale := range []string{"NaN", "+Inf", "-Inf"} {
		response := httptest.NewRecorder()
		(&Handler{}).pdfRender(response, multipartFirma(t, "owner", "/api/v1/pdf/render", map[string]string{"escala": scale}, writer.Bytes(), nil))
		if response.Code != http.StatusBadRequest {
			t.Fatalf("nonfinite render scale %s accepted with status %d", scale, response.Code)
		}
	}
}
