// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	officemodel "git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los medios de un documento hablan el cable del servicio (services/docs/internal/http/medios.go) y
// lo que llega se comprueba otra vez: un servicio que contesta una página no da un audio.
func TestMediosDeUnDocumento(t *testing.T) {
	voz, err := officemodel.NuevoMedio([]byte("\x00\x00\x00\x20ftypM4A \x00\x00\x00\x00voz"))
	if err != nil {
		t.Fatal(err)
	}
	respuesta := string(voz.Data)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /api/v1/documents/d1/media":
			if b, _ := io.ReadAll(r.Body); !bytes.Equal(b, voz.Data) {
				t.Errorf("subido %q", b)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"media":{"id":"`+voz.ID+`","type":"audio/mp4"}}`)
		case "GET /api/v1/documents/d1/media/" + voz.ID:
			_, _ = io.WriteString(w, respuesta)
		default:
			t.Errorf("petición inesperada: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()
	d, ctx := NewDocs(srv.URL, nil, nil), t.Context()
	if err := d.SubirMedios(ctx, "d1", []officemodel.Medio{voz}); err != nil {
		t.Fatal(err)
	}
	if m, err := d.Medio(ctx, "d1", voz.ID); err != nil || m.ID != voz.ID || m.Type != "audio/mp4" {
		t.Errorf("%+v %v", m, err)
	}
	respuesta = "<!doctype html><title>Entrar</title>"
	if _, err := d.Medio(ctx, "d1", voz.ID); !errors.Is(err, officemodel.ErrMedioNoValido) {
		t.Errorf("una página pasa por un audio: %v", err)
	}
	if _, err := d.Medio(ctx, "d1", "../../otro"); !errors.Is(err, officemodel.ErrNotFound) {
		t.Errorf("sale de la ruta: %v", err)
	}
	if p := NewPrivateDocs(); p.GuardaMedios() || !errors.Is(p.SubirMedio(ctx, "d1", voz), ErrPrivateDataOnly) {
		t.Error("sin almacén no puede guardarlos")
	}
}
