// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Lo que un PDF haría solo se lista y se quita, y del fichero que sale el guion ha desaparecido.
func TestPDFActionsOverHTTP(t *testing.T) {
	raw := bytes.Replace(pdfCon("uno"), []byte("/Type /Catalog"), []byte("/Type /Catalog /OpenAction << /S /JavaScript /JS (app.launchURL\\('https://example.org'\\)) >>"), 1)
	run := func(pdf []byte, fields map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		(&Handler{}).pdfEditar(response, editRequest(t, pdf, fields, map[string][]byte{}))
		return response
	}
	var hay struct {
		Acciones []struct {
			ID, Tipo, Evento, Codigo string
			Sola                     bool
			Hace                     []string
		}
		Total int
	}
	list := func(pdf []byte) {
		t.Helper()
		response := run(pdf, map[string]string{"op": "acciones"})
		if response.Code != http.StatusOK {
			t.Fatal(response.Code, response.Body)
		}
		hay.Acciones = nil
		if err := json.Unmarshal(response.Body.Bytes(), &hay); err != nil {
			t.Fatal(err)
		}
	}
	list(raw)
	if hay.Total != 1 || len(hay.Acciones) != 1 || hay.Acciones[0].Tipo != "JavaScript" || hay.Acciones[0].Evento != "abrir" ||
		!hay.Acciones[0].Sola || strings.Join(hay.Acciones[0].Hace, " ") != "fuera" || !strings.HasPrefix(hay.Acciones[0].Codigo, "app.launchURL(") {
		t.Fatalf("%+v", hay)
	}
	change, err := json.Marshal(map[string][]string{"ids": {hay.Acciones[0].ID}})
	if err != nil {
		t.Fatal(err)
	}
	clean := run(raw, map[string]string{"op": "quitar-acciones", "cambio": string(change)})
	if clean.Code != http.StatusOK || !strings.Contains(clean.Header().Get("Content-Disposition"), "sin-acciones.pdf") || bytes.Contains(clean.Body.Bytes(), []byte("launchURL")) {
		t.Fatal(clean.Code, clean.Header(), clean.Body.Len())
	}
	list(clean.Body.Bytes())
	if hay.Total != 0 {
		t.Errorf("quedan %+v", hay)
	}
	for _, c := range []struct {
		cambio, codigo string
		estado         int
	}{
		{string(change), "pdf_actions_changed", http.StatusConflict},
		{`{"tipos":["*"]}`, "pdf_actions_none", http.StatusUnprocessableEntity},
		{`{`, "", http.StatusBadRequest},
	} {
		if bad := run(clean.Body.Bytes(), map[string]string{"op": "quitar-acciones", "cambio": c.cambio}); bad.Code != c.estado || !strings.Contains(bad.Body.String(), c.codigo) {
			t.Errorf("%s: %d %s", c.cambio, bad.Code, bad.Body)
		}
	}
}
