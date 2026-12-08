// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// «Añadir LTV» por la puerta: con la revocación en línea apagada no se pregunta a
// nadie y se dice qué falta; encendida, la respuesta del emisor queda DENTRO y la
// verificación sin red ya la encuentra.
func TestValidacionLargoPlazoPorLaPuerta(t *testing.T) {
	soloLoopback(t)
	o := nuevoRespondedorOCSP(t)
	pdf := o.firmado(t, o.srv.URL+"/ocsp")

	ltv := func(h *Handler, campos map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		h.pdfValidacion(rec, multipartFirma(t, "ane", "/api/v1/pdf/ltv", campos, pdf, nil))
		return rec
	}

	h := &Handler{firmas: &firmasEnMemoria{}}
	apagada := ltv(h, nil)
	if apagada.Code != http.StatusOK || o.veces.Load() != 0 {
		t.Fatalf("apagada: %d, %d preguntas: %s", apagada.Code, o.veces.Load(), apagada.Body)
	}
	if g := apagada.Header(); g.Get("X-Sytue-Ltv-En-Linea") != "false" || g.Get("X-Sytue-Ltv-Sin-Revocacion") != "1" ||
		g.Get("X-Sytue-Ltv-Firmas") != "1" {
		t.Errorf("cabeceras apagada: %v", g)
	}

	h.revocacion = revocacionEnLinea([]int{o.puerto(t)})
	encendida := ltv(h, nil)
	if encendida.Code != http.StatusOK || o.veces.Load() != 1 {
		t.Fatalf("encendida: %d, %d preguntas: %s", encendida.Code, o.veces.Load(), encendida.Body)
	}
	if g := encendida.Header(); g.Get("X-Sytue-Ltv-Preguntados") != "1" || g.Get("X-Sytue-Ltv-Sin-Revocacion") != "0" ||
		g.Get("X-Sytue-Ltv-Sellado") != "false" {
		t.Errorf("cabeceras encendida: %v", g)
	}
	h.revocacion = nil
	f := verificarPorLaPuerta(t, h, encendida.Body.Bytes()).Firmas[0]
	if f.Revocacion != domain.RevocacionVigente || f.RevocacionOrigen != "incrustada" {
		t.Errorf("tras LTV, sin red: revocación %q de %q", f.Revocacion, f.RevocacionOrigen)
	}

	// Sellar sin autoridad configurada se dice, no se anexa sin sello a escondidas.
	if rec := ltv(h, map[string]string{"sellar": "1"}); rec.Code != http.StatusNotFound {
		t.Errorf("sellar sin autoridad: %d %s", rec.Code, rec.Body)
	}

	// Un PDF sin firmas no tiene a qué añadirle validación.
	w := pdfsimple.Nuevo()
	w.Texto("sin firmar", "F1", 12)
	rec := httptest.NewRecorder()
	h.pdfValidacion(rec, multipartFirma(t, "ane", "/api/v1/pdf/ltv", nil, w.Bytes(), nil))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("sin firmas: %d %s", rec.Code, rec.Body)
	}
}
