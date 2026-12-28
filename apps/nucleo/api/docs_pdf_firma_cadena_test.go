// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

// TestPedirFirmaEnCadena: con varias personas va `signers`, en su orden, y nunca a la vez
// que `email`, que el servicio rechaza (pdfpedirfirma.go, validar).
func TestPedirFirmaEnCadena(t *testing.T) {
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/folders/root":
			_, _ = io.WriteString(w, `{"id":"raiz"}`)
		case "GET /api/v1/folders/raiz/children":
			_, _ = io.WriteString(w, `{"folders":[],"files":[{"id":"f9","name":"a.pdf"}]}`)
		case "POST /api/v1/pdf/signature-requests":
			cuerpo = nil
			_ = json.NewDecoder(r.Body).Decode(&cuerpo)
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"chain":"c1","requests":[{"id":"p1"},{"id":"p2"}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	p := NewPDF(srv.URL, srv.URL, nil, nil)
	err := p.PedirFirma(t.Context(), "/a.pdf", PDFPedirFirma{
		Firmantes: []string{"irati@acme.eu", "@leire"}, Mensaje: "antes del viernes", CaducaDias: 14, RecordarDias: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]any{
		"file_id": "f9", "path": "/a.pdf", "message": "antes del viernes", "confirm": "",
		"signers":         []any{map[string]any{"email": "irati@acme.eu"}, map[string]any{"email": "@leire"}},
		"expires_in_days": 14.0, "remind_every_days": 3.0,
	}
	if !reflect.DeepEqual(cuerpo, quiero) {
		t.Errorf("se pide %v; quiero %v", cuerpo, quiero)
	}
}

// TestPedidasDe: los casos de `pedidasDe` de la web: cada cadena junta y en orden aunque la
// segunda persona ya tenga otra ruta, lo de otro fichero fuera, y lo más reciente antes.
func TestPedidasDe(t *testing.T) {
	dia := func(d int) time.Time { return time.Date(2026, 9, d, 10, 0, 0, 0, time.UTC) }
	ps := PDFPeticionesFirma{Pedidas: []PDFPeticionFirma{
		{ID: "suelta", Ruta: "/a.pdf", Creada: dia(1)},
		{ID: "b2", Ruta: "/a (firmado).pdf", Cadena: "c", Turno: 1, Creada: dia(3)},
		{ID: "b1", Ruta: "/a.pdf", Cadena: "c", Creada: dia(3)},
		{ID: "otra", Ruta: "/b.pdf", Creada: dia(4)},
		{ID: "d1", Ruta: "/b.pdf", Cadena: "d", Creada: dia(5)},
		{ID: "d2", Ruta: "/a.pdf", Cadena: "d", Turno: 1, Creada: dia(5)},
	}}
	grupos := ps.PedidasDe("/a.pdf")
	ids := make([][]string, 0, len(grupos))
	for _, g := range grupos {
		var x []string
		for _, p := range g {
			x = append(x, p.ID)
		}
		ids = append(ids, x)
	}
	if quiero := [][]string{{"b1", "b2"}, {"suelta"}}; !reflect.DeepEqual(ids, quiero) {
		t.Errorf("grupos = %v; quiero %v", ids, quiero)
	}
}
