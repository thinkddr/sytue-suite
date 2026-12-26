// SPDX-License-Identifier: Apache-2.0
package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// De los títulos de un documento salen los marcadores, de ellos la página de índice, y con lo que
// se abre y en qué se va el espacio se leen y se escriben por la misma ruta que el resto.
func TestPDFOutlineFromHeadingsOverHTTP(t *testing.T) {
	signed, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "apps", "nucleo", "pdf", "testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	writer := pdfsimple.Nuevo()
	writer.Texto("Capítulo primero", "F1", 24)
	for range 12 {
		writer.Texto("Una línea corriente del cuerpo, que no es ningún título.", "F1", 11)
	}
	source := writer.Bytes()
	edit := func(raw []byte, fields map[string]string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		(&Handler{}).pdfEditar(response, formOperationRequest(t, raw, fields, nil))
		return response
	}
	pages := func(raw []byte, fields map[string]string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		(&Handler{}).pdfPages(response, editRequest(t, raw, fields, map[string][]byte{}))
		return response
	}

	var proposed domain.MarcadoresPropuestos
	response := edit(source, map[string]string{"op": "proponer-indice"})
	if err := json.Unmarshal(response.Body.Bytes(), &proposed); err != nil || response.Code != http.StatusOK {
		t.Fatal(response.Code, response.Body, err)
	}
	if len(proposed.Marcadores) != 1 || proposed.Marcadores[0].Titulo != "Capítulo primero" || proposed.Leidas != 1 {
		t.Fatalf("%+v", proposed)
	}
	if r := pages(source, map[string]string{"op": domain.PageOfContents}); r.Code != http.StatusBadRequest {
		t.Fatal("an index page without bookmarks", r.Code, r.Body)
	}
	bookmarks, _ := json.Marshal(proposed.Marcadores)
	outlined := edit(source, map[string]string{"op": "indice", "marcadores": string(bookmarks)})
	withPage := pages(outlined.Body.Bytes(), map[string]string{"op": domain.PageOfContents, "titulo": "Índice"})
	if withPage.Code != http.StatusOK {
		t.Fatal(withPage.Code, withPage.Body)
	}
	doc, err := domain.LeerPDF(withPage.Body.Bytes())
	if err != nil || doc.NumPaginas() != 2 {
		t.Fatal("index page", err)
	}

	var space domain.EspacioDelDocumento
	response = edit(source, map[string]string{"op": "espacio"})
	if err := json.Unmarshal(response.Body.Bytes(), &space); err != nil || space.Total != len(source) || space.Contenido == 0 {
		t.Fatal(response.Code, response.Body, err)
	}

	opening := map[string]string{"op": "apertura", "apertura": `{"pagina":0,"zoom":"ancho","panel":"marcadores"}`}
	opened := edit(source, opening)
	if doc, err = domain.LeerPDF(opened.Body.Bytes()); err != nil {
		t.Fatal(opened.Code, err)
	}
	if v, _ := domain.Summary(doc, 0)["apertura"].(domain.VistaInicial); v.Zoom != "ancho" || v.Panel != "marcadores" {
		t.Fatalf("%+v", v)
	}
	// Lo firmado se pregunta antes, y con el sí se anexa.
	if r := edit(signed, opening); r.Code != http.StatusConflict {
		t.Fatal("a signed document changed without confirmation", r.Code)
	}
	opening["invalidar_firmas"] = "true"
	if r := edit(signed, opening); r.Code != http.StatusOK || !bytes.HasPrefix(r.Body.Bytes(), signed) {
		t.Fatal("confirmed, the opening view goes appended", r.Code)
	}
	if r := pages(signed, map[string]string{"op": domain.PageOfContents}); r.Code != http.StatusConflict {
		t.Fatal("a signed document got an index page without confirmation", r.Code, r.Body)
	}
}
