// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

func formOperationRequest(t *testing.T, pdf []byte, fields map[string]string, aux []byte, more ...[]byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	type upload struct {
		field, name string
		data        []byte
	}
	parts := append(make([]upload, 0, 2+len(more)), upload{"file", "form.pdf", pdf}, upload{"datos", "data.xfdf", aux})
	for i, extra := range more {
		parts = append(parts, upload{"file", "more " + strconv.Itoa(i+1) + ".pdf", extra})
	}
	for _, part := range parts {
		if part.data == nil {
			continue
		}
		file, err := form.CreateFormFile(part.field, part.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = file.Write(part.data); err != nil {
			t.Fatal(err)
		}
	}
	for field, value := range fields {
		if err := form.WriteField(field, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/pdf/form", &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	return request.WithContext(authn.Into(request.Context(), authn.Claims{Subject: "owner", Tenant: "acme"}))
}

func TestPDFFormHTTPRoundTripPreservesSharedContract(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("private form original", "F1", 12)
	run := func(raw []byte, fields map[string]string, aux []byte) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		(&Handler{}).pdfFormulario(response, formOperationRequest(t, raw, fields, aux))
		if response.Code != http.StatusOK {
			t.Fatal("form HTTP contract", fields["op"], response.Code, response.Body)
		}
		return response
	}
	created := run(writer.Bytes(), map[string]string{"op": "crear", "campos": `[{"tipo":"texto","nombre":"Name","pagina":0,"rect":[10,10,150,40]}]`}, nil)
	filled := run(created.Body.Bytes(), map[string]string{"op": "rellenar", "valores": `{"Name":"Ana & José"}`}, nil)
	exported := run(filled.Body.Bytes(), map[string]string{"op": "exportar-datos"}, nil)
	if exported.Header().Get("Content-Type") != "application/vnd.adobe.xfdf" {
		t.Fatal("XFDF content type lost")
	}
	imported := run(created.Body.Bytes(), map[string]string{"op": "importar-datos"}, exported.Body.Bytes())
	if imported.Header().Get("X-Sytue-Campos-Importados") != "1" {
		t.Fatal("XFDF import count lost")
	}
	read := run(imported.Body.Bytes(), map[string]string{"op": "leer"}, nil)
	var fields struct {
		Campos []domain.CampoFormulario `json:"campos"`
	}
	if err := json.Unmarshal(read.Body.Bytes(), &fields); err != nil || len(fields.Campos) != 1 || fields.Campos[0].Valor != "Ana & José" {
		t.Fatal("HTTP form data lost", err)
	}
	hidden := run(created.Body.Bytes(), map[string]string{"op": "rellenar", "valores": `{}`, "ocultar": `{"Name":true}`}, nil)
	read = run(hidden.Body.Bytes(), map[string]string{"op": "leer"}, nil)
	fields.Campos = nil
	if err := json.Unmarshal(read.Body.Bytes(), &fields); err != nil || len(fields.Campos) != 1 || len(fields.Campos[0].Ocultos) != 1 {
		t.Fatal("the hidden field is still shown", err)
	}
	run(created.Body.Bytes(), map[string]string{"op": "detectar", "pagina": "1"}, nil)
	fdf := run(filled.Body.Bytes(), map[string]string{"op": "exportar-datos", "formato": "fdf"}, nil)
	if fdf.Header().Get("Content-Type") != "application/vnd.fdf" {
		t.Fatal("the requested FDF format is ignored")
	}
	commented := run(created.Body.Bytes(), map[string]string{"op": "importar-comentarios"},
		[]byte(`<xfdf><annots><text page="0" name="n1" rect="10,10,28,28" title="Eva"><contents>visto</contents></text></annots></xfdf>`))
	if commented.Header().Get("X-Sytue-Comentarios") != `{"nuevos":1,"actualizados":0,"iguales":0,"omitidos":0}` {
		t.Fatal("comment import outcome lost", commented.Header())
	}
	comments := run(commented.Body.Bytes(), map[string]string{"op": "exportar-comentarios", "formato": "fdf"}, nil)
	if comments.Header().Get("Content-Disposition") != `attachment; filename="comentarios.fdf"` {
		t.Fatal("comment export lost its name", comments.Header())
	}
	again := run(commented.Body.Bytes(), map[string]string{"op": "importar-comentarios"}, comments.Body.Bytes())
	if again.Header().Get("X-Sytue-Comentarios") != `{"nuevos":0,"actualizados":0,"iguales":1,"omitidos":0}` {
		t.Fatal("the same comment is imported twice", again.Header())
	}
	changed := run(imported.Body.Bytes(), map[string]string{"op": "cambiar", "campos": `[{"nombre":"Name","sitio":0,"nuevo_nombre":"FullName"}]`}, nil)
	parsed, err := domain.LeerPDF(changed.Body.Bytes())
	if err != nil || len(parsed.CamposDelFormulario()) != 1 || parsed.CamposDelFormulario()[0].Nombre != "FullName" {
		t.Fatal("HTTP field change lost", err)
	}
	flattened := run(imported.Body.Bytes(), map[string]string{"op": "aplanar"}, nil)
	parsed, err = domain.LeerPDF(flattened.Body.Bytes())
	if err != nil || len(parsed.CamposDelFormulario()) != 0 {
		t.Fatal("HTTP flatten retained form fields", err)
	}
}

func TestPDFFormEditsRequireSignatureInvalidationConsent(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "apps", "nucleo", "pdf", "testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range []string{"crear", "aplanar"} {
		fields := map[string]string{"op": operation, "campos": `[{"tipo":"texto","nombre":"New","pagina":0,"rect":[10,10,150,40]}]`}
		response := httptest.NewRecorder()
		(&Handler{}).pdfFormulario(response, formOperationRequest(t, raw, fields, nil))
		if response.Code != http.StatusConflict {
			t.Fatal("signed form changed without confirmation", operation, response.Code)
		}
		fields["invalidar_firmas"] = "true"
		response = httptest.NewRecorder()
		(&Handler{}).pdfFormulario(response, formOperationRequest(t, raw, fields, nil))
		if response.Code != http.StatusOK {
			t.Fatal("explicitly confirmed form edit rejected", operation, response.Code)
		}
	}
}

// Los datos de varios formularios en una hoja, y la hoja de vuelta en formularios. El que no
// se puede abrir se cuenta en el informe y no tumba a los demás.
func TestPDFFormSheetTravelsBothWays(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("form", "F1", 12)
	run := func(raw []byte, fields map[string]string, aux []byte, more ...[]byte) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		(&Handler{}).pdfFormulario(response, formOperationRequest(t, raw, fields, aux, more...))
		return response
	}
	form := run(writer.Bytes(), map[string]string{"op": "crear", "campos": `[{"tipo":"texto","nombre":"Name","pagina":0,"rect":[10,10,150,40]}]`}, nil).Body.Bytes()
	filled := run(form, map[string]string{"op": "rellenar", "valores": `{"Name":"José"}`}, nil).Body.Bytes()

	sheet := run(filled, map[string]string{"op": "reunir", "idioma": "es", "fichero": "Fichero"}, nil, []byte("not a PDF"))
	if sheet.Code != http.StatusOK || sheet.Body.String() != "\ufeffFichero;Name\nform.pdf;José\n" {
		t.Fatalf("sheet = %d %q", sheet.Code, sheet.Body)
	}
	if sheet.Header().Get("Content-Type") != "text/csv; charset=utf-8" || sheet.Header().Get("X-Sytue-Informe") != `{"documentos":1,"campos":1,"omitidos":[{"nombre":"more 1.pdf","motivo":"pdf_not_pdf"}]}` {
		t.Fatal("sheet headers", sheet.Header())
	}

	zipped := run(form, map[string]string{"op": "repartir", "columna": "Name"}, []byte("Name,Other\nAna,1\nEva,2\n"))
	archive, err := zip.NewReader(bytes.NewReader(zipped.Body.Bytes()), int64(zipped.Body.Len()))
	if err != nil || len(archive.File) != 2 || archive.File[0].Name != "Ana.pdf" {
		t.Fatal("filled forms lost", zipped.Code, err)
	}
	if zipped.Header().Get("X-Sytue-Informe") != `{"documentos":2,"campos":1,"filas":2,"sobrantes":["Other"]}` {
		t.Fatal("report lost", zipped.Header())
	}
	if r := run(form, map[string]string{"op": "repartir"}, nil); r.Code != http.StatusBadRequest {
		t.Fatal("a missing sheet is accepted", r.Code)
	}
	if r := run(form, map[string]string{"op": "repartir"}, []byte("Other\n1\n")); r.Code != http.StatusUnprocessableEntity || !strings.Contains(r.Body.String(), "pdf_sheet_no_columns") {
		t.Fatal("a sheet of another form", r.Code, r.Body)
	}
}

// El campo que un formulario no admite viaja en params: es lo que la pantalla
// usa para señalar esa casilla en vez de dar un error del documento entero.
func TestErrorDeDominioLlevaElCampoRechazado(t *testing.T) {
	err := errorDeDominio(&domain.CampoRechazado{Campo: "fecha", Aviso: "Fecha mala"})
	var api *httpx.Error
	if !errors.As(err, &api) || api.Status != http.StatusUnprocessableEntity || api.Code != "pdf_field_invalid" ||
		api.Params["field"] != "fecha" || api.Params["alert"] != "Fecha mala" {
		t.Fatalf("errorDeDominio = %#v", err)
	}
}

func TestPDFFormHTTPExportJSONCSVAndNoFields(t *testing.T) {
	w := pdfsimple.Nuevo()
	w.Texto("sin formulario", "F1", 12)
	plano := w.Bytes()

	// Sin campos devuelve 422 pdf_no_fields (los lotes lo omiten sin abortar).
	res := httptest.NewRecorder()
	(&Handler{}).pdfFormulario(res, formOperationRequest(t, plano, map[string]string{"op": "exportar-datos"}, nil))
	if res.Code != http.StatusUnprocessableEntity || !strings.Contains(res.Body.String(), "pdf_no_fields") {
		t.Fatalf("sin campos: %d %s", res.Code, res.Body)
	}

	// Con un campo relleno: JSON y CSV con cabeceras de descarga.
	creado := httptest.NewRecorder()
	(&Handler{}).pdfFormulario(creado, formOperationRequest(t, plano, map[string]string{
		"op":     "crear",
		"campos": `[{"tipo":"texto","nombre":"Empresa","pagina":0,"rect":[10,10,160,35]}]`,
	}, nil))
	relleno := httptest.NewRecorder()
	(&Handler{}).pdfFormulario(relleno, formOperationRequest(t, creado.Body.Bytes(), map[string]string{
		"op":      "rellenar",
		"valores": `{"Empresa":"Sytue SL"}`,
	}, nil))

	resJSON := httptest.NewRecorder()
	(&Handler{}).pdfFormulario(resJSON, formOperationRequest(t, relleno.Body.Bytes(), map[string]string{"op": "exportar-datos", "formato": "json"}, nil))
	if resJSON.Code != http.StatusOK || resJSON.Header().Get("Content-Type") != "application/json" ||
		!strings.Contains(resJSON.Header().Get("Content-Disposition"), "datos.json") ||
		!strings.Contains(resJSON.Body.String(), `"Empresa":"Sytue SL"`) {
		t.Fatalf("exportar json: %d %v %s", resJSON.Code, resJSON.Header(), resJSON.Body)
	}

	resCSV := httptest.NewRecorder()
	(&Handler{}).pdfFormulario(resCSV, formOperationRequest(t, relleno.Body.Bytes(), map[string]string{"op": "exportar-datos", "formato": "csv"}, nil))
	if resCSV.Code != http.StatusOK || resCSV.Header().Get("Content-Type") != "text/csv; charset=utf-8" ||
		!strings.Contains(resCSV.Header().Get("Content-Disposition"), "datos.csv") ||
		!strings.Contains(resCSV.Body.String(), "Sytue SL") {
		t.Fatalf("exportar csv: %d %v %s", resCSV.Code, resCSV.Header(), resCSV.Body)
	}
}
