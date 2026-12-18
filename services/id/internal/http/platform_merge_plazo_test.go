// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// Segunda revisión de D2, hallazgo 7: las tres peticiones que calculan el informe de
// fusión (verlo, pedirla, aprobarla) tienen el plazo largo, y las rutas que nombra
// plazoDelInformeDeFusion son las que el router registra de verdad: si alguien las
// mueve, una cadena escrita a mano dejaría de coincidir sin que nada fallase, y la
// organización grande volvería a no poder fusionarse.
//
// VISTO EN ROJO (2026-12-07): sin plazoDelInformeDeFusion, las tres peticiones se
// quedaban en los 30 s de siempre.
func TestElInformeDeFusionTienePlazoLargoEnSusRutasDeVerdad(t *testing.T) {
	rutas := map[string]bool{}
	routes, ok := (&Server{}).Router().(chi.Routes)
	if !ok {
		t.Fatal("el router no es de chi")
	}
	if err := chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		rutas[method+" "+strings.TrimSuffix(route, "/")] = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	largas := []struct{ metodo, patron, ruta string }{
		{http.MethodGet, "/api/v1/platform/merges/preflight", "/api/v1/platform/merges/preflight?source_org_id=a&target_org_id=b"},
		{http.MethodPost, "/api/v1/platform/merges", "/api/v1/platform/merges"},
		{http.MethodPost, "/api/v1/platform/approvals/{id}/approve", "/api/v1/platform/approvals/0b7c6a0e-1f1a-4c1e-9d55-2a1f0e6e9a10/approve"},
	}
	for _, l := range largas {
		if !rutas[l.metodo+" "+l.patron] {
			t.Errorf("el router ya no registra %s %s", l.metodo, l.patron)
		}
		if got := plazoDelInformeDeFusion(httptest.NewRequest(l.metodo, l.ruta, http.NoBody)); got != plazoInformeDeFusion {
			t.Errorf("%s %s: plazo %s, quiero %s", l.metodo, l.ruta, got, plazoInformeDeFusion)
		}
	}
	for _, corta := range []struct{ metodo, ruta string }{
		{http.MethodGet, "/api/v1/platform/merges"},
		{http.MethodPost, "/api/v1/platform/approvals/x/reject"},
		{http.MethodPost, "/api/v1/platform/merges/x/resume"},
	} {
		if got := plazoDelInformeDeFusion(httptest.NewRequest(corta.metodo, corta.ruta, http.NoBody)); got != 0 {
			t.Errorf("%s %s: plazo %s, quiero el de siempre", corta.metodo, corta.ruta, got)
		}
	}
}
