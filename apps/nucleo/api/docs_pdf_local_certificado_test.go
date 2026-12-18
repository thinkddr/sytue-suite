// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// Abrir con certificado en el dispositivo: el `.p12` da la ficha, y la ficha abre el
// documento en las demás operaciones como una contraseña.
func TestLocalAbrirConCertificado(t *testing.T) {
	leer := func(n string) []byte {
		b, err := os.ReadFile("../pdf/testdata/pubsec/" + n)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	doc := PDFFichero{Nombre: "cifrado.pdf", Datos: leer("AES256ExposedMeta.pdf")}
	pdf := motorLocal(t)

	if _, err := pdf.Motor(t.Context(), "/pdf/text", nil, nil, doc); !PDFPideCertificado(err) {
		t.Fatalf("sin certificado: %v", err)
	}
	ficha, err := pdf.FichaDeCertificado(t.Context(), doc, []PDFParte{{Campo: "pkcs12", Nombre: "yo.p12", Datos: leer("PDFBOX-5249.p12")}}, "")
	if err != nil || !strings.HasPrefix(ficha, "certificado:") {
		t.Fatalf("ficha %q: %v", ficha, err)
	}
	r, err := pdf.Motor(t.Context(), "/pdf/text", map[string]string{"clave": ficha}, nil, doc)
	if err != nil || !strings.Contains(string(r.Datos), "exposed Metadata") {
		t.Fatalf("con la ficha: %s %v", r.Datos, err)
	}
	_, err = pdf.FichaDeCertificado(t.Context(), doc, []PDFParte{{Campo: "pkcs12", Nombre: "otro.pfx", Datos: leer("PDFBOX-4421-keystore.pfx")}}, "w!z%C*F-JaNdRgUk")
	var e *Error
	if !errors.As(err, &e) || e.Code() != "pdf_certificate_not_recipient" {
		t.Errorf("certificado ajeno: %v", err)
	}
}
