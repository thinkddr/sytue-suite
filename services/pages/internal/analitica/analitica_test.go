// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analitica

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var (
	desde = time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	hasta = time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)
)

func servidor(t *testing.T, cuerpo string, visto *http.Request) *Cliente {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*visto = *r
		_, _ = w.Write([]byte(cuerpo))
	}))
	t.Cleanup(srv.Close)
	return Nuevo(srv.URL, "secreto-de-prueba")
}

func TestResumenPideElPeriodoYLeeElDesglose(t *testing.T) {
	var visto http.Request
	c := servidor(t, `{"totals":{"pageviews":7,"visitors":3},"from":"2026-09-01","to":"2026-09-30",
		"points":[{"at":"2026-09-02T00:00:00Z","pageviews":7,"visitors":3}],
		"pages":[{"value":"/carta/","pageviews":7,"visitors":3}],"sources":null}`, &visto)
	r, err := c.Resumen(t.Context(), "acme", "sitio-1", desde, hasta)
	if err != nil {
		t.Fatal(err)
	}
	if q := visto.URL.Query(); q.Get("from") != "2026-09-01" || q.Get("to") != "2026-09-30" {
		t.Errorf("periodo pedido: %s", visto.URL.RawQuery)
	}
	if visto.Header.Get("X-Sytue-Tenant") != "acme" {
		t.Error("la petición no lleva la organización")
	}
	if r.From != "2026-09-01" || len(r.Points) != 1 || r.Pages[0].Value != "/carta/" {
		t.Errorf("respuesta leída: %+v", r)
	}
}

// Un Analytics sin actualizar contesta solo los totales: tienen que llegar, y sin periodo.
func TestResumenDeUnServicioAnterior(t *testing.T) {
	var visto http.Request
	c := servidor(t, `{"totals":{"pageviews":7,"visitors":3},"visitors_are_daily_sum":true}`, &visto)
	r, err := c.Resumen(t.Context(), "acme", "sitio-1", desde, hasta)
	if err != nil || r.Totals.Pageviews != 7 || r.From != "" {
		t.Errorf("resumen %+v, error %v", r, err)
	}
}

func TestResumenSinAltaOSinServicio(t *testing.T) {
	r, err := Nuevo("http://127.0.0.1:1", "x").Resumen(t.Context(), "acme", "", desde, hasta)
	if err != nil || r.From != "2026-09-01" {
		t.Errorf("un sitio sin publicar tiene cero visitas: %+v, %v", r, err)
	}
	// Sin servicio no se sabe cuántas visitas hay: contestar cero sería mentir.
	if _, err := Nuevo("", "").Resumen(t.Context(), "acme", "sitio-1", desde, hasta); err == nil {
		t.Error("sin servicio configurado tiene que fallar")
	}
}
