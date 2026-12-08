// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"net/http"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// localCertificate es «abrir con certificado» en el dispositivo (`/pdf/certificate`),
// como la ruta del servicio: ni el PDF ni el `.p12` ni su contraseña salen del equipo.
func (p *PDF) localCertificate(ctx context.Context, fields map[string]string, parts []PDFParte, docs ...PDFFichero) (PDFRespuesta, error) {
	if err := p.authorizeLocalPDF(ctx); err != nil {
		return PDFRespuesta{}, err
	}
	if len(docs) != 1 {
		return PDFRespuesta{}, localPDFError(http.StatusBadRequest, "bad_request", "Send a single PDF.")
	}
	if err := validateLocalPDFInputs(docs); err != nil {
		return PDFRespuesta{}, err
	}
	files, err := collectPDFSignFiles(parts, docs)
	if err != nil {
		return PDFRespuesta{}, err
	}
	if !validCertSigningFiles(files) {
		return PDFRespuesta{}, localPDFError(http.StatusBadRequest, "bad_request",
			`The certificate is missing ("pkcs12", or "certificado" and "clave_priv").`)
	}
	ficha, err := localpdf.UnlockWithCertificate(docs[0].Datos, files, fields)
	if err != nil {
		return PDFRespuesta{}, localFailure(localpdf.DescribeUnlockError(err, docs[0].Nombre))
	}
	out, err := json.Marshal(map[string]string{"clave": ficha})
	if err != nil {
		return PDFRespuesta{}, err
	}
	return localPDFResponse("application/json", out), nil
}

// FichaDeCertificado abre con el certificado de la persona un PDF cifrado para él
// (Adobe.PubSec) y devuelve la ficha que, desde entonces, va como `clave` en cada
// operación sobre ese documento, como iría su contraseña. partes son el `.p12`
// (campo `pkcs12`) o los dos PEM (`certificado` y `clave_priv`); claveP12, la
// contraseña del `.p12`.
func (p *PDF) FichaDeCertificado(ctx context.Context, doc PDFFichero, partes []PDFParte, claveP12 string) (string, error) {
	r, err := p.Motor(ctx, "/pdf/certificate", map[string]string{"clave_p12": claveP12}, partes, doc)
	if err != nil {
		return "", err
	}
	var cuerpo struct {
		Clave string `json:"clave"`
	}
	if err := json.Unmarshal(r.Datos, &cuerpo); err != nil {
		return "", err
	}
	return cuerpo.Clave, nil
}
