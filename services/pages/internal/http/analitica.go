// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pageshttp

import (
	"net/http"
	"strconv"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// maxDiasAnalitica es el periodo más largo que ofrece el panel; Analytics pone
// además su propio tope al rango.
const maxDiasAnalitica = 365

// periodoAnalitica convierte ?days=N en los N días que terminan hoy (UTC, como
// los agregados). Sin el parámetro, los 30 de siempre.
func periodoAnalitica(days string, ahora time.Time) (desde, hasta time.Time, err error) {
	n := 30
	if days != "" {
		n, err = strconv.Atoi(days)
		if err != nil || n < 1 || n > maxDiasAnalitica {
			return desde, hasta, httpx.ErrBadRequest.WithCode("invalid_range").
				WithMessage("The period must be between 1 and {max} days.").
				WithParams(map[string]any{"max": maxDiasAnalitica})
		}
	}
	hasta = ahora.UTC().Truncate(24 * time.Hour)
	return hasta.AddDate(0, 0, 1-n), hasta, nil
}

// montarAnalitica registra el panel de analítica de un sitio (§6.3, §12).
func montarAnalitica(g grupos, h *Handlers) {
	g.api.Get("/sites/{id}/analytics/summary", func(w http.ResponseWriter, r *http.Request) {
		id, err := idSitio(r)
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		desde, hasta, err := periodoAnalitica(r.URL.Query().Get("days"), time.Now())
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		sitio, err := h.Store.SitioCompleto(r.Context(), id)
		if err != nil {
			httpx.Fail(w, r, errorAPI(err))
			return
		}
		if h.Analitica == nil {
			httpx.Fail(w, r, httpx.ErrUnavailable.WithCode("analytics_unavailable"))
			return
		}
		tenant, _ := tenancy.From(r.Context())
		resumen, err := h.Analitica.Resumen(r.Context(), tenant.Slug, sitio.AnalyticsSiteID, desde, hasta)
		if err != nil {
			httpx.Fail(w, r, httpx.ErrUnavailable.WithCode("analytics_unavailable"))
			return
		}
		httpx.JSON(w, r, http.StatusOK, resumen)
	})
}
