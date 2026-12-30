// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package baseshttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/connectors"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/bases/internal/domain"
	"git.sytue.eu/sytue/one/services/bases/internal/origenes"
)

// Orígenes de datos externos y tablas alimentadas (ADR 0103). Los orígenes son del
// propietario de la base, que nunca es de fuera; actualizar una tabla lo puede pedir quien
// edita. Las credenciales entran y no salen: la respuesta solo dice si las hay.
func (h *Handlers) montarOrigenes(r chi.Router) {
	r.Get("/bases/{id}/sources", h.listarOrigenes)
	r.Post("/bases/{id}/sources", h.crearOrigen)
	r.Patch("/sources/{sid}", h.actualizarOrigen)
	r.Delete("/sources/{sid}", h.borrarOrigen)
	r.Post("/sources/{sid}/preview", h.muestraDeOrigen)
	r.Post("/sources/{sid}/tables", h.crearTablaAlimentada)
	r.Get("/tables/{tid}/feed", h.obtenerAlimentacion)
	r.Patch("/tables/{tid}/feed", h.cambiarAlimentacion)
	r.Delete("/tables/{tid}/feed", h.desligar)
	r.Post("/tables/{tid}/refresh", h.refrescar)
}

// errorOrigen traduce los fallos de ir a buscar los datos. El mensaje de una entrada mal
// escrita es apto para quien la escribió; de lo que diga el origen no se enseña nada, que
// puede llevar nombres de máquinas o trozos de la consulta.
func errorOrigen(err error) error {
	codigo := origenes.Codigo(err)
	switch codigo {
	case "invalid":
		if errors.Is(err, connectors.ErrInvalid) {
			_, detalle, _ := strings.Cut(err.Error(), "entrada inválida: ")
			return httpx.ErrUnprocessable.WithCode("invalid_input").WithMessage(detalle)
		}
	case "blocked":
		return httpx.ErrUnprocessable.WithCode("source_blocked").WithMessage("Ese destino no está permitido.")
	case "credentials":
		return httpx.NewError(http.StatusServiceUnavailable, "source_credentials", "La credencial del origen no se puede guardar ni leer.")
	case "not_allowed":
		return httpx.ErrForbidden.WithCode("source_not_allowed").WithMessage("No puedes consultar esa aplicación conectada.")
	case "upstream":
		return httpx.NewError(http.StatusBadGateway, "source_failed", "El origen de datos ha devuelto un error.")
	case "timeout":
		return httpx.NewError(http.StatusGatewayTimeout, "source_timeout", "El origen de datos ha tardado demasiado.")
	}
	return errorAPI(err)
}

// salir prepara una petición que va a un origen: el freno por organización, más tiempo para
// contestar que el resto de la API y la sesión de quien pide, que es con lo que se lee una
// aplicación conectada. false = ya ha contestado.
//
// `ctx` es el de la petición, y el que se devuelve cuelga de él: si quien pide se va, se deja
// de esperar al origen.
func (h *Handlers) salir(ctx context.Context, w http.ResponseWriter, r *http.Request, a domain.Actor) (context.Context, bool) {
	if h.Origenes == nil {
		httpx.Fail(w, r, httpx.NewError(http.StatusServiceUnavailable, "sources_unavailable", "Los orígenes de datos no están disponibles."))
		return nil, false
	}
	if res, err := h.limiteOrigenes.Allow(ctx, a.Tenant); err == nil && !res.Allowed {
		w.Header().Set("Retry-After", strconv.Itoa(int(res.RetryAfter.Seconds())+1))
		httpx.Fail(w, r, httpx.ErrTooManyRequests)
		return nil, false
	}
	// Sin soporte (en un test), queda el límite del servidor.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(origenes.EsperaAMano + 30*time.Second))
	_, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	return connectors.WithUserToken(ctx, strings.TrimSpace(token)), true
}

// peticionDe lee el actor, el id de la ruta y el cuerpo.
func peticionDe[T any](w http.ResponseWriter, r *http.Request, param string) (a domain.Actor, rid string, in T, ok bool) {
	a, err := actor(r)
	rid, err2 := id(r, param)
	if err = firstErr(err, err2); err == nil && r.Method != http.MethodGet && r.Method != http.MethodDelete {
		err = httpx.DecodeJSON(w, r, &in)
	}
	if err != nil {
		httpx.Fail(w, r, err)
		return a, "", in, false
	}
	return a, rid, in, true
}

func (h *Handlers) responder(w http.ResponseWriter, r *http.Request, estado int, v any, err error) {
	if err != nil {
		httpx.Fail(w, r, errorOrigen(err))
		return
	}
	httpx.JSON(w, r, estado, v)
}

func (h *Handlers) listarOrigenes(w http.ResponseWriter, r *http.Request) {
	a, bid, _, ok := peticionDe[struct{}](w, r, "id")
	if !ok {
		return
	}
	os, err := h.Store.ListarOrigenes(r.Context(), a, bid)
	h.responder(w, r, http.StatusOK, map[string]any{"sources": os}, err)
}

func (h *Handlers) crearOrigen(w http.ResponseWriter, r *http.Request) {
	a, bid, in, ok := peticionDe[origenes.Entrada](w, r, "id")
	if !ok {
		return
	}
	ctx, ok := h.salir(r.Context(), w, r, a)
	if !ok {
		return
	}
	o, err := h.Origenes.Crear(ctx, a, bid, in)
	h.responder(w, r, http.StatusCreated, o, err)
}

func (h *Handlers) actualizarOrigen(w http.ResponseWriter, r *http.Request) {
	a, sid, in, ok := peticionDe[origenes.Entrada](w, r, "sid")
	if !ok {
		return
	}
	ctx, ok := h.salir(r.Context(), w, r, a)
	if !ok {
		return
	}
	o, err := h.Origenes.Cambiar(ctx, a, sid, in)
	h.responder(w, r, http.StatusOK, o, err)
}

func (h *Handlers) borrarOrigen(w http.ResponseWriter, r *http.Request) {
	a, sid, _, ok := peticionDe[struct{}](w, r, "sid")
	if ok {
		h.hecho(w, r, h.Store.BorrarOrigen(r.Context(), a, sid))
	}
}

func (h *Handlers) muestraDeOrigen(w http.ResponseWriter, r *http.Request) {
	a, sid, in, ok := peticionDe[struct {
		Spec json.RawMessage `json:"spec"`
	}](w, r, "sid")
	if !ok {
		return
	}
	ctx, ok := h.salir(r.Context(), w, r, a)
	if !ok {
		return
	}
	res, err := h.Origenes.Muestra(ctx, a, sid, in.Spec)
	h.responder(w, r, http.StatusOK, res, err)
}

func (h *Handlers) crearTablaAlimentada(w http.ResponseWriter, r *http.Request) {
	a, sid, in, ok := peticionDe[origenes.Pedido](w, r, "sid")
	if !ok {
		return
	}
	ctx, ok := h.salir(r.Context(), w, r, a)
	if !ok {
		return
	}
	t, res, err := h.Origenes.CrearTabla(ctx, a, sid, in)
	h.responder(w, r, http.StatusCreated, map[string]any{"table": t, "refresh": res}, err)
}

func (h *Handlers) obtenerAlimentacion(w http.ResponseWriter, r *http.Request) {
	a, tid, _, ok := peticionDe[struct{}](w, r, "tid")
	if !ok {
		return
	}
	f, err := h.Store.ObtenerAlimentacion(r.Context(), a, tid)
	h.responder(w, r, http.StatusOK, f, err)
}

func (h *Handlers) cambiarAlimentacion(w http.ResponseWriter, r *http.Request) {
	a, tid, in, ok := peticionDe[origenes.Pedido](w, r, "tid")
	if !ok {
		return
	}
	ctx, ok := h.salir(r.Context(), w, r, a)
	if !ok {
		return
	}
	f, err := h.Origenes.CambiarTabla(ctx, a, tid, in)
	h.responder(w, r, http.StatusOK, f, err)
}

func (h *Handlers) desligar(w http.ResponseWriter, r *http.Request) {
	a, tid, _, ok := peticionDe[struct{}](w, r, "tid")
	if ok {
		h.hecho(w, r, h.Store.Desligar(r.Context(), a, tid))
	}
}

func (h *Handlers) refrescar(w http.ResponseWriter, r *http.Request) {
	a, err := actor(r)
	tid, err2 := id(r, "tid")
	if err = firstErr(err, err2); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	ctx, ok := h.salir(r.Context(), w, r, a)
	if !ok {
		return
	}
	res, err := h.Origenes.Refrescar(ctx, a, tid)
	h.responder(w, r, http.StatusOK, res, err)
}
