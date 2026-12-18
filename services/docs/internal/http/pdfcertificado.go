// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// pdfCertificado atiende POST /api/v1/pdf/certificate: abrir un PDF cifrado con
// certificado (Adobe.PubSec), como Acrobat y Foxit. El certificado llega en los
// mismos campos que en la firma y se usa una vez, aquí: no se guarda.
//
//	file        el PDF
//	pkcs12      .p12/.pfx con el certificado y su clave; clave_p12, su contraseña
//	certificado y clave_priv, o los dos en PEM
//
// Contesta {"clave": "certificado:…"}: la ficha con que se abre ESE documento
// (y ningún otro), que la pantalla manda después en el campo `clave` de cada
// petición, como haría con una contraseña.
func (h *Handler) pdfCertificado(w http.ResponseWriter, r *http.Request) {
	if !h.prepararFormularioPDF(w, r) {
		return
	}
	defer limpiarFormulario(r)

	partes := r.MultipartForm.File["file"]
	if len(partes) != 1 {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Send a single PDF."))
		return
	}
	datos, err := bytesDeParte(partes[0])
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	ficheros := map[string][]byte{}
	for _, campo := range []string{"pkcs12", "certificado", "clave_priv"} {
		if len(r.MultipartForm.File[campo]) == 0 {
			continue
		}
		if ficheros[campo], err = leerFicheroDelFormulario(r, campo); err != nil {
			httpx.Fail(w, r, err)
			return
		}
	}
	ficha, err := domain.UnlockWithCertificate(datos, ficheros, map[string]string{"clave_p12": r.FormValue("clave_p12")})
	if err != nil {
		f := domain.DescribeUnlockError(err, partes[0].Filename)
		httpx.Fail(w, r, httpx.NewError(f.Status, f.Code, f.Message))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, map[string]string{"clave": ficha})
}
