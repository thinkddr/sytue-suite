// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package baseshttp

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/bases/internal/domain"
	"git.sytue.eu/sytue/one/services/bases/internal/store"
)

// plazoDePagina es lo que puede tardar en contestarse una página entera de un informe: por
// debajo del límite de escritura del servidor, para que dé tiempo a decir que no.
const plazoDePagina = 25 * time.Second

// Los informes cuelgan de su base en la ruta, y con ella se resuelve la organización de quien
// viene de fuera (parametrosDeRecurso).
func (h *Handlers) montarInformes(r chi.Router) {
	r.Get("/bases/{id}/reports", h.listarInformes)
	r.Post("/bases/{id}/reports", h.crearInforme)
	r.Get("/bases/{id}/reports/{iid}", h.obtenerInforme)
	r.Patch("/bases/{id}/reports/{iid}", h.actualizarInforme)
	r.Delete("/bases/{id}/reports/{iid}", h.borrarInforme)
	r.Post("/bases/{id}/query", h.preguntar)
}

func contestar(w http.ResponseWriter, r *http.Request, estado int, v any, err error) {
	if err != nil {
		httpx.Fail(w, r, errorAPI(err))
		return
	}
	httpx.JSON(w, r, estado, v)
}

func (h *Handlers) listarInformes(w http.ResponseWriter, r *http.Request) {
	a, bid, _, ok := peticionDe[struct{}](w, r, "id")
	if !ok {
		return
	}
	is, err := h.Store.ListarInformes(r.Context(), a, bid)
	contestar(w, r, http.StatusOK, map[string]any{"reports": is}, err)
}

func (h *Handlers) crearInforme(w http.ResponseWriter, r *http.Request) {
	a, bid, in, ok := peticionDe[struct {
		Name    string         `json:"name"`
		Content domain.Informe `json:"content"`
	}](w, r, "id")
	if !ok {
		return
	}
	i, err := h.Store.CrearInforme(r.Context(), a, bid, in.Name, in.Content)
	contestar(w, r, http.StatusCreated, i, err)
}

func (h *Handlers) obtenerInforme(w http.ResponseWriter, r *http.Request) {
	a, bid, _, ok := peticionDe[struct{}](w, r, "id")
	if !ok {
		return
	}
	iid, err := id(r, "iid")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	i, err := h.Store.ObtenerInforme(r.Context(), a, bid, iid)
	contestar(w, r, http.StatusOK, i, err)
}

func (h *Handlers) actualizarInforme(w http.ResponseWriter, r *http.Request) {
	a, bid, in, ok := peticionDe[store.CambioDeInforme](w, r, "id")
	if !ok {
		return
	}
	iid, err := id(r, "iid")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	f, err := h.Store.ActualizarInforme(r.Context(), a, bid, iid, in)
	contestar(w, r, http.StatusOK, f, err)
}

func (h *Handlers) borrarInforme(w http.ResponseWriter, r *http.Request) {
	a, bid, _, ok := peticionDe[struct{}](w, r, "id")
	if !ok {
		return
	}
	iid, err := id(r, "iid")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	h.hecho(w, r, h.Store.BorrarInforme(r.Context(), a, bid, iid))
}

// preguntar contesta los objetos de una página. Es una lectura, aunque vaya por POST: las
// preguntas no caben en una dirección.
func (h *Handlers) preguntar(w http.ResponseWriter, r *http.Request) {
	a, bid, in, ok := peticionDe[struct {
		Queries []domain.Pregunta `json:"queries"`
		Today   string            `json:"today"`
	}](w, r, "id")
	if !ok {
		return
	}
	hoy, ok := hoyDe(url.Values{"today": {in.Today}})
	if !ok {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	ctx, fin := context.WithTimeout(r.Context(), plazoDePagina)
	defer fin()
	res, err := h.Store.Preguntar(ctx, a, bid, hoy.Format(time.DateOnly), in.Queries)
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = store.ErrConsultaLenta
	}
	contestar(w, r, http.StatusOK, map[string]any{"results": res}, err)
}
