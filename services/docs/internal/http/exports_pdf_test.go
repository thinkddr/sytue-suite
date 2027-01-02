// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// El PDF sale accesible por defecto y con «accessible:false» sale el simple de siempre.
func TestElPDFSaleAccesiblePorDefecto(t *testing.T) {
	doc := &domain.Document{Kind: domain.KindDocument, Title: "Informe"}
	state := domain.NewState()
	no, si := false, true
	for _, c := range []struct {
		nombre     string
		accessible *bool
		etiquetado bool
	}{
		{"sin indicar", nil, true},
		{"true", &si, true},
		{"false", &no, false},
	} {
		var req createExportReq
		if err := json.Unmarshal([]byte(`{"format":"pdf"}`), &req); err != nil {
			t.Fatal(err)
		}
		req.Accessible = c.accessible
		data, ct, ext, informe, err := materializarExport(doc, state, req, nil, "el", time.Now())
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		cuerpo := string(data)
		if ct != "application/pdf" || ext != "pdf" || !strings.HasPrefix(cuerpo, "%PDF-") {
			t.Errorf("%s: no es un PDF (%s, %s)", c.nombre, ct, ext)
		}
		if got := strings.Contains(cuerpo, "/StructTreeRoot") && strings.Contains(cuerpo, "<pdfuaid:part>1</pdfuaid:part>"); got != c.etiquetado {
			t.Errorf("%s: etiquetado = %v, quería %v", c.nombre, got, c.etiquetado)
		}
		if (informe != nil) != c.etiquetado {
			t.Errorf("%s: informe = %v", c.nombre, informe)
		}
		if c.etiquetado && !strings.Contains(cuerpo, "/Lang (el)") {
			t.Errorf("%s: el idioma de la petición no llega al /Lang", c.nombre)
		}
	}
	// Otros formatos no cambian.
	data, ct, _, informe, err := materializarExport(doc, state, createExportReq{Format: domain.FormatHTML}, nil, "es", time.Now())
	if err != nil || informe != nil || !strings.HasPrefix(ct, "text/html") || len(data) == 0 {
		t.Errorf("HTML: %v %v %s", err, informe, ct)
	}
}

// Con un reparto salen varias diapositivas por página; solo lo tiene el PDF de una presentación.
func TestElPDFDeUnaPresentacionSeReparte(t *testing.T) {
	doc := &domain.Document{Kind: domain.KindPresentation, Title: "Charla"}
	state := domain.NewState()
	for _, c := range []struct {
		reparto domain.RepartoPDF
		caja    string
	}{{"", "[0 0 960.00 540.00]"}, {"6", "[0 0 595.28 841.89]"}, {domain.RepartoNotas, "[0 0 595.28 841.89]"}} {
		data, ct, ext, informe, err := materializarExport(doc, state, createExportReq{Format: domain.FormatPDF, Layout: c.reparto}, nil, "es", time.Now())
		if err != nil || ct != "application/pdf" || ext != "pdf" || informe == nil {
			t.Fatalf("%q: %v %s %s", c.reparto, err, ct, ext)
		}
		if !strings.Contains(string(data), "/MediaBox "+c.caja) {
			t.Errorf("%q: la página no mide %s", c.reparto, c.caja)
		}
	}
	for _, c := range []struct {
		kind domain.Kind
		req  createExportReq
		vale bool
	}{
		{domain.KindPresentation, createExportReq{Format: domain.FormatPDF, Layout: "9"}, true},
		{domain.KindPresentation, createExportReq{Format: domain.FormatPDF, Layout: "5"}, false},
		{domain.KindPresentation, createExportReq{Format: domain.FormatPDF, Hidden: true}, true},
		{domain.KindPresentation, createExportReq{Format: domain.FormatPDF, Layout: "5", Hidden: true}, false},
		{domain.KindPresentation, createExportReq{Format: domain.FormatODF, Hidden: true}, false},
		{domain.KindDocument, createExportReq{Format: domain.FormatPDF, Hidden: true}, false},
		{domain.KindPresentation, createExportReq{Format: domain.FormatOOXML, Layout: "9"}, false},
		{domain.KindDocument, createExportReq{Format: domain.FormatPDF, Layout: "9"}, false},
		{domain.KindDocument, createExportReq{Format: domain.FormatOOXML}, true},
	} {
		if repartoValido(c.kind, c.req) != c.vale {
			t.Errorf("%s %+v: vale = %v", c.kind, c.req, !c.vale)
		}
	}
}

// Un export servido desde el propio servicio se descarga, no se pinta: el HTML exportado
// es el del editor, sin sanear, y pintarlo aquí sería ejecutarlo en este origen.
func TestUnExportSeDescargaYNoSePinta(t *testing.T) {
	h := http.Header{}
	cabecerasDeExportacion(h, "text/html; charset=utf-8")
	if got := h.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := h.Get("Content-Disposition"); !strings.HasPrefix(got, "attachment") {
		t.Errorf("Content-Disposition = %q, esperaba attachment", got)
	}
	if got := h.Get("Content-Security-Policy"); !strings.Contains(got, "sandbox") {
		t.Errorf("Content-Security-Policy = %q, esperaba sandbox", got)
	}
	if got := h.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
}

// La hora que se imprime es la de quien lo pide, no la del servidor.
func TestLaHoraEsLaDeQuienPide(t *testing.T) {
	for _, c := range []struct {
		consulta string
		quiero   int
	}{{"?utc_offset=120", 120 * 60}, {"?utc_offset=-210", -210 * 60}} {
		if _, got := horaDeQuienPide(httptest.NewRequest(http.MethodPost, "/exports"+c.consulta, http.NoBody)).Zone(); got != c.quiero {
			t.Errorf("%s: %d s, quiero %d", c.consulta, got, c.quiero)
		}
	}
	_, local := time.Now().Zone()
	for _, consulta := range []string{"", "?utc_offset=x", "?utc_offset=99999"} {
		if _, got := horaDeQuienPide(httptest.NewRequest(http.MethodPost, "/exports"+consulta, http.NoBody)).Zone(); got != local {
			t.Errorf("%q: %d s, quiero los del servidor", consulta, got)
		}
	}
}

// Una selección es un rango de una hoja, y solo de una hoja.
func TestSeImprimeSoloLaSeleccion(t *testing.T) {
	var req createExportReq
	if err := json.Unmarshal([]byte(`{"format":"pdf","selection":{"sheet":0,"range":"B2:C3"}}`), &req); err != nil {
		t.Fatal(err)
	}
	hoja := &domain.Document{Kind: domain.KindSpreadsheet, Title: "Cuentas"}
	data, ct, _, _, err := materializarExport(hoja, domain.NewState(), req, nil, "es", time.Now())
	if !errors.Is(err, domain.ErrInvalidFormat) {
		t.Errorf("un libro sin esa hoja: %d octetos de %q, %v", len(data), ct, err)
	}
	state := domain.NewState()
	libro, _ := json.Marshal(`{"active":0,"sheets":[{"name":"Uno","cells":{"A1":"primera","B2":"segunda"}}]}`)
	if _, err := state.Apply(domain.Op{Kind: domain.OpSet, Key: "doc:sheet", Value: libro, Dot: domain.Dot{Actor: "A", Counter: 1}, Lamport: 1}); err != nil {
		t.Fatal(err)
	}
	if data, ct, _, _, err = materializarExport(hoja, state, req, nil, "es", time.Now()); err != nil || ct != "application/pdf" || len(data) == 0 {
		t.Errorf("la selección: %d octetos de %q, %v", len(data), ct, err)
	}
	texto := &domain.Document{Kind: domain.KindDocument, Title: "Informe"}
	if _, _, _, _, err := materializarExport(texto, domain.NewState(), req, nil, "es", time.Now()); !errors.Is(err, domain.ErrInvalidFormat) {
		t.Errorf("de un documento: %v", err)
	}
}
