// SPDX-License-Identifier: Apache-2.0
package api

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
)

type ArchivoFormulario struct {
	Campo  string
	Nombre string
	Datos  []byte
}

// El llamante comprueba el límite propio de cada servicio.
func formularioArchivos(ruta string, campos url.Values, todas []ArchivoFormulario) (Request, error) {
	total := 0
	for _, d := range todas {
		total += len(d.Datos)
	}
	var cuerpo bytes.Buffer
	cuerpo.Grow(total + 1024)
	w := multipart.NewWriter(&cuerpo)
	for _, d := range todas {
		parte, err := w.CreateFormFile(d.Campo, d.Nombre)
		if err != nil {
			return Request{}, err
		}
		if _, err := parte.Write(d.Datos); err != nil {
			return Request{}, err
		}
	}
	for k, vs := range campos {
		for _, v := range vs {
			if err := w.WriteField(k, v); err != nil {
				return Request{}, err
			}
		}
	}
	if err := w.Close(); err != nil {
		return Request{}, fmt.Errorf("api: cerrar el formulario: %w", err)
	}
	return Request{
		Method: http.MethodPost, Path: ruta, Body: cuerpo.Bytes(),
		Header: http.Header{"Content-Type": {w.FormDataContentType()}},
	}, nil
}
