// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
package syerphttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/syerp/internal/permisos"
	"git.sytue.eu/sytue/one/services/syerp/internal/store"
)

func (h *Handlers) CobrarTPV(w http.ResponseWriter, r *http.Request) {
	for _, modulo := range []string{"tpv", "facturacion"} {
		if !h.puede(r.Context(), modulo, permisos.Usuario) || !h.puedeVerbo(r.Context(), modulo, permisos.Crear) {
			httpx.Fail(w, r, errSinPermiso)
			return
		}
	}
	for _, modulo := range []string{"productos", "contactos"} {
		if !h.puede(r.Context(), modulo, permisos.Lectura) {
			httpx.Fail(w, r, errSinPermiso)
			return
		}
	}
	if !h.puedeVerbo(r.Context(), "facturacion", permisos.Pagar) {
		httpx.Fail(w, r, errSinVerbo(permisos.Pagar))
		return
	}
	if !h.puedeVerbo(r.Context(), "facturacion", permisos.Asentar) {
		httpx.Fail(w, r, errSinVerbo(permisos.Asentar))
		return
	}
	var in store.CobroTPV
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	out, err := h.store.CobrarTPV(r.Context(), h.cat, in, sub(r))
	if err != nil {
		httpx.Fail(w, r, errorDeEscritura(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, out)
}

// CerrarTPV cierra una caja con el efectivo contado. Pide lo mismo que abrirla: crear en
// el punto de venta.
func (h *Handlers) CerrarTPV(w http.ResponseWriter, r *http.Request) {
	if !h.puede(r.Context(), "tpv", permisos.Usuario) || !h.puedeVerbo(r.Context(), "tpv", permisos.Crear) {
		httpx.Fail(w, r, errSinPermiso)
		return
	}
	var in store.CierreTPV
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	m, _ := h.cat.Modelo("sesion_tpv")
	out, err := h.store.CerrarTPV(r.Context(), m, in, sub(r))
	if err != nil {
		httpx.Fail(w, r, errorDeEscritura(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, out)
}

func (h *Handlers) ConvertirVenta(w http.ResponseWriter, r *http.Request) {
	modelo := chi.URLParam(r, "modelo")
	destino := "ventas"
	if modelo == "pedido_venta" {
		destino = "facturacion"
	} else if modelo != "presupuesto" {
		httpx.Fail(w, r, errAccionInvalida)
		return
	}
	if !h.puedeVerbo(r.Context(), "ventas", permisos.Crear) || !h.puede(r.Context(), destino, permisos.Usuario) || !h.puedeVerbo(r.Context(), destino, permisos.Crear) {
		httpx.Fail(w, r, errSinPermiso)
		return
	}
	out, err := h.store.ConvertirVenta(r.Context(), h.cat, modelo, chi.URLParam(r, "id"), sub(r))
	if err != nil {
		httpx.Fail(w, r, errorDeEscritura(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, out)
}

func (h *Handlers) PresupuestoTPV(w http.ResponseWriter, r *http.Request) {
	if !h.puede(r.Context(), "ventas", permisos.Usuario) || !h.puedeVerbo(r.Context(), "ventas", permisos.Crear) || !h.puede(r.Context(), "productos", permisos.Lectura) || !h.puede(r.Context(), "contactos", permisos.Lectura) {
		httpx.Fail(w, r, errSinPermiso)
		return
	}
	var in store.CobroTPV
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	out, err := h.store.PresupuestoTPV(r.Context(), h.cat, in, sub(r))
	if err != nil {
		httpx.Fail(w, r, errorDeEscritura(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, out)
}

// Rectificar crea el borrador que rectifica una factura emitida. `fecha` es el día de
// quien la pide.
func (h *Handlers) Rectificar(w http.ResponseWriter, r *http.Request) {
	m := h.modeloDe(w, r)
	if m == nil {
		return
	}
	if m.Clave != "factura_venta" {
		httpx.Fail(w, r, httpx.NewError(http.StatusBadRequest, "accion_invalida", "Only issued customer invoices can be corrected."))
		return
	}
	var in struct {
		Fecha string `json:"fecha"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	out, err := h.store.Rectificar(r.Context(), h.cat, chi.URLParam(r, "id"), in.Fecha, sub(r))
	if err != nil {
		httpx.Fail(w, r, errorDeEscritura(err))
		return
	}
	httpx.JSON(w, r, http.StatusCreated, out)
}
