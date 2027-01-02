// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"errors"
	"net/http"
	"strconv"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// devolverMacros es el último paso de guardar un libro encima de su .xlsm. El documento no lleva las
// macros, que siguen en el fichero: quien guarda manda el libro recién exportado («file») y el
// fichero tal como está («original») y recibe el .xlsm con las suyas (domain.ConMacrosDe).
//
// Es una conversión pura, como importDocument: ni se guarda nada ni se ejecuta ni se lee una macro.
// 422 si no se pueden conservar: entonces no hay que escribir el fichero.
func (h *Handler) devolverMacros(w http.ResponseWriter, r *http.Request) {
	if _, ok := subjectFrom(r); !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	if !leerFormulario(w, r, 2*domain.MaxImportBytes, `Send the workbook in the "file" field and the .xlsm in the "original" field.`) {
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	var partes [2][]byte
	for i, campo := range []string{"original", "file"} {
		datos, err := leerFicheroDelFormularioHasta(r, campo, domain.MaxImportBytes)
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		partes[i] = datos
	}
	salida, err := domain.ConMacrosDe(partes[0], partes[1])
	if errors.Is(err, domain.ErrMacros) {
		httpx.Fail(w, r, httpx.ErrUnprocessable.WithMessage("The macros of the file cannot be kept.").Wrap(err))
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.ms-excel.sheet.macroEnabled.12")
	w.Header().Set("Content-Length", strconv.Itoa(len(salida)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="libro.xlsm"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(salida)
}
