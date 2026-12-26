// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// editRequest es un POST a /pdf/edit con el PDF en `file`, los campos y, si los hay,
// los ficheros de la operación por su campo.
func editRequest(t *testing.T, pdf []byte, fields map[string]string, files map[string][]byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	files["file"] = pdf
	for field, data := range files {
		part, err := form.CreateFormFile(field, field)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write(data); err != nil {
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
	request := httptest.NewRequest(http.MethodPost, "/api/v1/pdf/edit", &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	return request.WithContext(authn.Into(request.Context(), authn.Claims{Subject: "owner", Tenant: "acme"}))
}

// Adjuntar lee el fichero de la parte `adjunto` (la que dice EditOperationFile) y
// quitarlo lo borra; en un documento firmado, los dos piden la confirmación.
func TestPDFAttachmentsOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("attachments", "F1", 12)
	source := writer.Bytes()
	run := func(raw []byte, fields map[string]string, files map[string][]byte) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		(&Handler{}).pdfEditar(response, editRequest(t, raw, fields, files))
		return response
	}
	added := run(source, map[string]string{"op": "adjuntar", "nombre": "notas.txt", "descripcion": "Las notas"},
		map[string][]byte{"adjunto": []byte("hola")})
	if added.Code != http.StatusOK {
		t.Fatal("adjuntar", added.Code, added.Body)
	}
	parsed, err := domain.LeerPDF(added.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if list := parsed.AdjuntosDelDocumento(); len(list) != 1 || list[0].Nombre != "notas.txt" || list[0].Descripcion != "Las notas" {
		t.Fatalf("adjuntos = %+v", list)
	}
	// El clip de una página va donde se ha pulsado, a nombre de quien lo pone.
	pinned := run(source, map[string]string{"op": "adjuntar", "nombre": "clip.txt", "pagina": "1", "x": "200", "y": "300", "autor": "Ana"},
		map[string][]byte{"adjunto": []byte("hola")})
	if pinned.Code != http.StatusOK {
		t.Fatal("adjuntar en la página", pinned.Code, pinned.Body)
	}
	if parsed, err = domain.LeerPDF(pinned.Body.Bytes()); err != nil {
		t.Fatal(err)
	}
	if clips := parsed.AnotacionesDelDocumento(); len(clips) != 1 || clips[0].Autor != "Ana" || clips[0].Rect[0] != 200 || clips[0].Rect[3] != 300 {
		t.Fatalf("el clip = %+v", clips)
	}
	// Como `imagen`, el fichero no es el que lee esta operación.
	if wrong := run(source, map[string]string{"op": "adjuntar", "nombre": "x.txt"},
		map[string][]byte{"imagen": []byte("hola")}); wrong.Code != http.StatusBadRequest {
		t.Fatal("adjuntar sin la parte adjunto", wrong.Code)
	}
	removed := run(added.Body.Bytes(), map[string]string{"op": "quitar-adjunto", "nombre": "notas.txt", "cual": "0"}, map[string][]byte{})
	if removed.Code != http.StatusOK || bytes.Contains(removed.Body.Bytes(), []byte("notas.txt")) {
		t.Fatal("quitar-adjunto", removed.Code)
	}

	signed, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "apps", "nucleo", "pdf", "testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{"op": "adjuntar", "nombre": "a.txt"}
	if r := run(signed, fields, map[string][]byte{"adjunto": []byte("A")}); r.Code != http.StatusConflict {
		t.Fatal("a signed document changed without confirmation", r.Code)
	}
	fields["invalidar_firmas"] = "true"
	r := run(signed, fields, map[string][]byte{"adjunto": []byte("A")})
	if r.Code != http.StatusOK || !bytes.HasPrefix(r.Body.Bytes(), signed) {
		t.Fatal("confirmed, the attachment goes appended", r.Code)
	}
}

// El sonido de una página se lista al abrir el documento y se saca por su identificador: como
// una descarga, diga lo que diga el documento, y ya con la cabecera de un WAV.
func TestPDFMultimediaOverHTTP(t *testing.T) {
	doc := []byte("%PDF-1.7\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 100 100] >>\nendobj\n" +
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /Annots [<< /Type /Annot /Subtype /Sound /Rect [0 0 9 9] /Sound 4 0 R >>] >>\nendobj\n" +
		"4 0 obj\n<< /Type /Sound /R 8000 /Length 4 >>\nstream\nabcd\nendstream\nendobj\ntrailer\n<< /Root 1 0 R >>")
	response := httptest.NewRecorder()
	(&Handler{}).pdfContenido(response, editRequest(t, doc, map[string]string{}, map[string][]byte{}))
	var contenido struct {
		Multimedia []domain.Multimedia `json:"multimedia"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &contenido); err != nil || len(contenido.Multimedia) != 1 {
		t.Fatal("contenido", err, response.Body)
	}
	m := contenido.Multimedia[0]
	if m.Nombre != "audio.wav" || !m.Reproducible {
		t.Errorf("multimedia = %+v", m)
	}
	sacar := func(id string) *httptest.ResponseRecorder {
		r := httptest.NewRecorder()
		(&Handler{}).pdfAdjunto(r, editRequest(t, doc, map[string]string{"multimedia": id}, map[string][]byte{}))
		return r
	}
	r := sacar(m.ID)
	if r.Code != http.StatusOK || !strings.HasPrefix(r.Body.String(), "RIFF") || !strings.HasSuffix(r.Body.String(), "abcd") {
		t.Errorf("sale %d %q", r.Code, r.Body)
	}
	if h := r.Header(); h.Get("Content-Type") != "application/octet-stream" || h.Get("X-Content-Type-Options") != "nosniff" ||
		h.Get("Content-Disposition") != `attachment; filename="audio.wav"` {
		t.Errorf("cabeceras = %v", h)
	}
	if r := sacar("0.7"); r.Code != http.StatusNotFound {
		t.Errorf("uno que no está: %d", r.Code)
	}
}

// Un vídeo se pone con la parte `adjunto`, se mueve y se quita por su identificador; lo que no
// es multimedia tiene su código.
func TestPDFMediaIsPlacedOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("media", "F1", 12)
	run := func(raw []byte, fields map[string]string, files map[string][]byte) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		(&Handler{}).pdfEditar(response, editRequest(t, raw, fields, files))
		return response
	}
	placed := func(r *httptest.ResponseRecorder) []domain.Multimedia {
		t.Helper()
		if r.Code != http.StatusOK || !strings.Contains(r.Header().Get("Content-Disposition"), "multimedia.pdf") {
			t.Fatal(r.Code, r.Header(), r.Body)
		}
		doc, err := domain.LeerPDF(r.Body.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		return doc.MultimediaDelDocumento()
	}
	fields := map[string]string{"op": "poner-multimedia", "pagina": "1", "rect": "[10,10,110,60]", "nombre": "clase.mp4"}
	video := map[string][]byte{"adjunto": []byte("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom")}
	added := run(writer.Bytes(), fields, video)
	media := placed(added)
	if len(media) != 1 || media[0].Nombre != "clase.mp4" || media[0].Rect != [4]float64{10, 10, 110, 60} {
		t.Fatalf("%+v", media)
	}
	moved := run(added.Body.Bytes(), map[string]string{"op": "cambiar-multimedia", "multimedia": media[0].ID, "rect": "[20,20,90,90]"}, map[string][]byte{})
	if media = placed(moved); len(media) != 1 || media[0].Rect != [4]float64{20, 20, 90, 90} {
		t.Fatalf("%+v", media)
	}
	if media = placed(run(moved.Body.Bytes(), map[string]string{"op": "quitar-multimedia", "multimedia": media[0].ID}, map[string][]byte{})); len(media) != 0 {
		t.Fatalf("%+v", media)
	}
	if r := run(writer.Bytes(), fields, map[string][]byte{"adjunto": []byte("hola")}); r.Code != http.StatusUnprocessableEntity || !strings.Contains(r.Body.String(), "pdf_media_unknown") {
		t.Fatal(r.Code, r.Body)
	}
}
