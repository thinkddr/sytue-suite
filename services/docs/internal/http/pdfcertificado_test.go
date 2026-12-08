// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/platform/pkg/pkcs12"
)

// Los ficheros de prueba de PDFBox que usa también el motor (ver
// apps/nucleo/pdf/pdfpubsec_test.go).
const pubsec = "../../../../apps/nucleo/pdf/testdata/pubsec/"

func peticionCertificado(t *testing.T, pdf, p12 []byte, clave string) *http.Request {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	p, _ := w.CreateFormFile("file", "cifrado.pdf")
	_, _ = p.Write(pdf)
	if p12 != nil {
		p, _ = w.CreateFormFile("pkcs12", "yo.p12")
		_, _ = p.Write(p12)
	}
	_ = w.WriteField("clave_p12", clave)
	_ = w.Close()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/pdf/certificate", &b)
	r.Header.Set("Content-Type", w.FormDataContentType())
	return r.WithContext(authn.Into(r.Context(), authn.Claims{Subject: "ane", Tenant: "acme"}))
}

// Abrir con certificado por la puerta: el certificado da la ficha, y la ficha
// abre el documento en las demás rutas como lo haría una contraseña.
func TestAbrirConCertificadoPorLaPuerta(t *testing.T) {
	leer := func(n string) []byte {
		b, err := os.ReadFile(pubsec + n)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	pdf := leer("AES256ExposedMeta.pdf")
	h := &Handler{}

	// Sin certificado, el documento pide uno (no una contraseña).
	rec := httptest.NewRecorder()
	h.pdfTexto(rec, multipartFirma(t, "ane", "/api/v1/pdf/text", nil, pdf, nil))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "pdf_certificate_required") {
		t.Fatalf("sin certificado: %d %s", rec.Code, rec.Body)
	}

	rec = httptest.NewRecorder()
	h.pdfCertificado(rec, peticionCertificado(t, pdf, leer("PDFBOX-5249.p12"), ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("abrir: %d %s", rec.Code, rec.Body)
	}
	var r struct {
		Clave string `json:"clave"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || !strings.HasPrefix(r.Clave, "certificado:") {
		t.Fatalf("respuesta %s: %v", rec.Body, err)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("la ficha se puede cachear")
	}

	rec = httptest.NewRecorder()
	h.pdfTexto(rec, multipartFirma(t, "ane", "/api/v1/pdf/text", map[string]string{"clave": r.Clave}, pdf, nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "exposed Metadata") {
		t.Fatalf("con la ficha: %d %s", rec.Code, rec.Body)
	}

	// Con un certificado que no es destinatario, se dice eso.
	rec = httptest.NewRecorder()
	h.pdfCertificado(rec, peticionCertificado(t, pdf, leer("PDFBOX-4421-keystore.pfx"), "w!z%C*F-JaNdRgUk"))
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "pdf_certificate_not_recipient") {
		t.Errorf("certificado ajeno: %d %s", rec.Code, rec.Body)
	}
	// Y sin certificado, que falta.
	rec = httptest.NewRecorder()
	h.pdfCertificado(rec, peticionCertificado(t, pdf, nil, ""))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("sin certificado: %d %s", rec.Code, rec.Body)
	}
}

// Proteger con certificado por la puerta: los destinatarios llegan en PEM en el
// campo `certificados`, y lo protegido se abre después por /pdf/certificate con
// el .p12 de uno de ellos.
func TestProtegerConCertificadoPorLaPuerta(t *testing.T) {
	p12, err := os.ReadFile(pubsec + "PDFBOX-5249.p12")
	if err != nil {
		t.Fatal(err)
	}
	cadena, _, err := pkcs12.Leer(p12, "")
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cadena[0].Raw})
	w := pdfsimple.Nuevo()
	w.Texto("contrato confidencial", "F1", 12)
	h := &Handler{}

	rec := httptest.NewRecorder()
	h.pdfProteger(rec, multipartFirma(t, "ane", "/api/v1/pdf/protect", map[string]string{
		"op": "proteger", "certificados": string(certPEM), "permisos": "imprimir,copiar",
	}, w.Bytes(), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("proteger: %d %s", rec.Code, rec.Body)
	}
	protegido := rec.Body.Bytes()

	rec = httptest.NewRecorder()
	h.pdfCertificado(rec, peticionCertificado(t, protegido, p12, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("abrir: %d %s", rec.Code, rec.Body)
	}
	var r struct {
		Clave string `json:"clave"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	h.pdfTexto(rec, multipartFirma(t, "ane", "/api/v1/pdf/text", map[string]string{"clave": r.Clave}, protegido, nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "contrato confidencial") {
		t.Fatalf("con la ficha: %d %s", rec.Code, rec.Body)
	}

	// Contraseña Y certificados a la vez no: son dos protecciones distintas.
	rec = httptest.NewRecorder()
	h.pdfProteger(rec, multipartFirma(t, "ane", "/api/v1/pdf/protect", map[string]string{
		"op": "proteger", "certificados": string(certPEM), "usuario": "x",
	}, w.Bytes(), nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("contraseña y certificados: %d %s", rec.Code, rec.Body)
	}
}
