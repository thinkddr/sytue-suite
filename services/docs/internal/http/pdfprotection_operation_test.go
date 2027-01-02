// SPDX-License-Identifier: Apache-2.0
package http

import (
	"bytes"
	"encoding/pem"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/platform/pkg/pkcs12"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

func TestPDFProtectionHTTPMetadataReturnsOneCompleteDocument(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("unchanged original", "F1", 12)
	response := httptest.NewRecorder()
	(&Handler{}).pdfProteger(response, formOperationRequest(t, writer.Bytes(), map[string]string{"op": "metadatos", "metadatos": `{"titulo":"Corrected title"}`}, nil))
	if response.Code != http.StatusOK || response.Header().Get("Content-Length") != strconv.Itoa(response.Body.Len()) || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("HTTP metadata response framing changed", response.Code, response.Header())
	}
	parsed, err := domain.LeerPDF(response.Body.Bytes())
	if err != nil || parsed.Huella().Titulo != "Corrected title" {
		t.Fatal("HTTP metadata did not retain the shared edit", err)
	}
}

func TestPDFProtectionHTTPCertificateProtectionFieldAndPart(t *testing.T) {
	p12, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "apps", "nucleo", "pkcs12", "testdata", "moderno.p12"))
	if err != nil {
		t.Fatal(err)
	}
	chain, _, err := pkcs12.Leer(p12, "secreta")
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: chain[0].Raw})

	w := pdfsimple.Nuevo()
	w.Texto("solo destinatario", "F1", 12)
	raw := w.Bytes()

	// 1. Por campo de texto `certificados`.
	resCampo := httptest.NewRecorder()
	(&Handler{}).pdfProteger(resCampo, formOperationRequest(t, raw, map[string]string{
		"op":           "proteger-certificado",
		"certificados": string(certPEM),
		"permisos":     "imprimir",
	}, nil))
	if resCampo.Code != http.StatusOK {
		t.Fatalf("por campo: %d %s", resCampo.Code, resCampo.Body)
	}
	if _, err := domain.LeerPDF(resCampo.Body.Bytes()); !errors.Is(err, domain.ErrPDFCertificadoNecesario) {
		t.Fatalf("por campo sin certificado: %v", err)
	}

	// 2. Por fichero multipart `certificado`.
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	partPDF, err := form.CreateFormFile("file", "doc.pdf")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = partPDF.Write(raw)
	partCert, err := form.CreateFormFile("certificado", "dest.pem")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = partCert.Write(certPEM)
	_ = form.WriteField("op", "proteger-certificado")
	_ = form.WriteField("permisos", "imprimir")
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pdf/protect", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req = req.WithContext(authn.Into(req.Context(), authn.Claims{Subject: "owner", Tenant: "acme"}))
	resParte := httptest.NewRecorder()
	(&Handler{}).pdfProteger(resParte, req)
	if resParte.Code != http.StatusOK {
		t.Fatalf("por parte: %d %s", resParte.Code, resParte.Body)
	}
	ficha, err := domain.FichaDeCertificadoPDF(resParte.Body.Bytes(), domain.CertificadoApertura{PKCS12: p12, ClaveDelPKCS12: "secreta"})
	if err != nil {
		t.Fatalf("FichaDeCertificadoPDF: %v", err)
	}
	if doc, err := domain.LeerPDFConClave(resParte.Body.Bytes(), ficha); err != nil {
		t.Fatalf("abrir con clave del destinatario: %v", err)
	} else if txt, err := doc.TextoPlano(0); err != nil || txt != "solo destinatario" {
		t.Errorf("texto descifrado = %q (%v)", txt, err)
	}
}
