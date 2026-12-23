// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analyticshttp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/analytics/internal/config"
)

// El rango del resumen interno se valida ANTES de consultar nada: el almacén de esta prueba es
// nulo, así que un rango malo que llegase a la consulta no daría un 400, daría un pánico.
func TestElResumenInternoLimitaElRango(t *testing.T) {
	r := NewAPIRouter(APIDeps{Cfg: config.Config{PagesSecret: "secreto-de-prueba"}})
	for _, consulta := range []string{
		"from=2026-02-01&to=2026-01-01",
		"from=2020-01-01&to=2026-01-01",
		"from=ayer",
		"from=2026-01-01&to=2026-13-40",
	} {
		req := httptest.NewRequest(http.MethodGet,
			"/internal/v1/sites/0190c5a2-0000-7000-8000-000000000001/summary?"+consulta, http.NoBody)
		req.Header.Set("Authorization", "Bearer secreto-de-prueba")
		req.Header.Set("X-Sytue-Tenant", "acme")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid_range") {
			t.Errorf("%s: %d %s", consulta, w.Code, w.Body.String())
		}
	}
}
