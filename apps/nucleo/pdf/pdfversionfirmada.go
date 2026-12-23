// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "net/http"

// El documento como estaba al firmarlo: lo que se añade después va detrás, y quitándolo queda lo
// que se firmó.

// errVersionFirmada es pedir la de una firma que no está, o que no dice hasta dónde llega.
var errVersionFirmada = &OperationFailure{
	Status: http.StatusUnprocessableEntity, Code: "pdf_signed_version",
	Message: "The version that was signed cannot be read from this PDF.",
}

// VersionFirmada es el documento que se firmó con la firma n, contada desde cero como en
// VerificarFirmas.
func (d *PDFDoc) VersionFirmada(n int) (*PDFDoc, error) {
	campos := d.camposDeFirma()
	if n < 0 || n >= len(campos) {
		return nil, errVersionFirmada
	}
	r, err := d.rangoDeFirma(campos[n])
	if err != nil {
		return nil, errVersionFirmada
	}
	antes, err := d.releer(d.buf[:r.fin])
	if err != nil {
		return nil, errVersionFirmada
	}
	return antes, nil
}

// versionPedida es la del campo `firma` de una petición, que cuenta desde uno.
func (d *PDFDoc) versionPedida(s string) (*PDFDoc, error) {
	n, err := ParseOptionalInteger(s, 1, maxFirmasVerificadas)
	if err != nil {
		return nil, err
	}
	return d.VersionFirmada(n - 1)
}
