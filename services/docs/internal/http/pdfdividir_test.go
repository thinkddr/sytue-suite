// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// How a document would be split is read over HTTP, and splitting a page into a grid returns the
// pieces as pages.
func TestSplittingADocumentAndItsPagesOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("Uno", "F1", 24)
	writer.NuevaPagina()
	writer.NuevaPagina()
	writer.Texto("Tres", "F1", 24)
	source := writer.Bytes()
	propose := func(division string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		(&Handler{}).pdfEditar(response, formOperationRequest(t, source, map[string]string{"op": "proponer-division", "division": division}, nil))
		return response
	}
	want := `{"partes":[{"desde":0,"hasta":0},{"desde":2,"hasta":2}],"blancas":[1]}`
	if r := propose(`{"por":"blancas"}`); r.Code != http.StatusOK || strings.TrimSpace(r.Body.String()) != want {
		t.Error(r.Code, r.Body)
	}
	for _, bad := range []string{`{"por":"tamano","maximo":1}`, `{"por":"capricho"}`, `{`, ""} {
		if r := propose(bad); r.Code != http.StatusBadRequest {
			t.Error(bad, r.Code, r.Body)
		}
	}

	response := httptest.NewRecorder()
	fields := map[string]string{"op": domain.PageSplit, "columnas": "2", "filas": "3", "paginas": "1,3"}
	(&Handler{}).pdfPages(response, editRequest(t, source, fields, map[string][]byte{}))
	doc, err := domain.LeerPDF(response.Body.Bytes())
	if err != nil || doc.NumPaginas() != 13 {
		t.Fatal(response.Code, err)
	}
}
