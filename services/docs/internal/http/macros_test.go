// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/model/xlsmtest"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
)

// TestDevolverMacros: el .xlsm sale con las suyas; si falta una hoja que tenía código, 422, y sin las
// dos partes o sin sesión no hay nada que hacer.
func TestDevolverMacros(t *testing.T) {
	original := xlsmtest.Zip(xlsmtest.Partes())
	for _, c := range []struct {
		nombre   string
		claims   *authn.Claims
		original []byte
		libro    []byte
		quiero   int
	}{
		{"sin sesión", nil, original, xlsmtest.Exportado("Hoja1", "Hoja2"), http.StatusUnauthorized},
		{"entero", ownerClaims(), original, xlsmtest.Exportado("Hoja1", "Hoja2"), http.StatusOK},
		{"sin una hoja", ownerClaims(), original, xlsmtest.Exportado("Hoja1"), http.StatusUnprocessableEntity},
		{"sin el original", ownerClaims(), nil, xlsmtest.Exportado("Hoja1", "Hoja2"), http.StatusBadRequest},
		{"no es un libro", ownerClaims(), original, []byte("x"), http.StatusUnprocessableEntity},
	} {
		var cuerpo bytes.Buffer
		mw := multipart.NewWriter(&cuerpo)
		for campo, datos := range map[string][]byte{"file": c.libro, "original": c.original} {
			if datos != nil {
				fw, _ := mw.CreateFormFile(campo, "ventas.xlsm")
				_, _ = fw.Write(datos)
			}
		}
		_ = mw.Close()
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/macros", &cuerpo)
		r.Header.Set("Content-Type", mw.FormDataContentType())
		if c.claims != nil {
			r = r.WithContext(authn.Into(r.Context(), *c.claims))
		}
		rec := httptest.NewRecorder()
		newHandler(&fakeStore{}).devolverMacros(rec, r)
		if rec.Code != c.quiero {
			t.Errorf("%s: %d, quiero %d: %s", c.nombre, rec.Code, c.quiero, rec.Body)
			continue
		}
		if c.quiero == http.StatusOK && (!xlsmtest.ConSusMacros(rec.Body.Bytes()) ||
			rec.Header().Get("Content-Type") != "application/vnd.ms-excel.sheet.macroEnabled.12") {
			t.Errorf("%s: sin sus macros (%s)", c.nombre, rec.Header().Get("Content-Type"))
		}
	}
}
