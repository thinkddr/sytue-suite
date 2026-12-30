// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hubnotify

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func sinEsperas(t *testing.T) {
	t.Helper()
	antes := esperasDeEntrega
	esperasDeEntrega = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { esperasDeEntrega = antes })
}

func hubQue(t *testing.T, contesta func(intento int64, n Notification) int) (*Client, *atomic.Int64) {
	t.Helper()
	var veces atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var n Notification
		_ = json.NewDecoder(r.Body).Decode(&n)
		w.WriteHeader(contesta(veces.Add(1), n))
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL, "secreto"), &veces
}

func avisoDePrueba(titulo string) Notification {
	return Notification{Tenant: "acme", Subject: "ada", Source: "calendar", Type: "calendar.reminder.due", Title: titulo}
}

func TestEntregarReintentaLoQueSePuedeArreglar(t *testing.T) {
	sinEsperas(t)
	c, veces := hubQue(t, func(intento int64, _ Notification) int {
		if intento < 3 {
			return http.StatusBadGateway
		}
		return http.StatusCreated
	})
	if err := c.Entregar(t.Context(), avisoDePrueba("a")); err != nil || veces.Load() != 3 {
		t.Fatalf("err = %v tras %d intentos, quiero nil tras 3", err, veces.Load())
	}

	c, veces = hubQue(t, func(int64, Notification) int { return http.StatusBadRequest })
	if err := c.Entregar(t.Context(), avisoDePrueba("a")); !errors.Is(err, ErrRechazado) || veces.Load() != 1 {
		t.Fatalf("err = %v tras %d intentos, quiero ErrRechazado al primero", err, veces.Load())
	}
}

func TestEntregarTodosDevuelveSoloLoQueMereceRepetir(t *testing.T) {
	sinEsperas(t)
	c, _ := hubQue(t, func(_ int64, n Notification) int {
		switch n.Title {
		case "mal":
			return http.StatusUnprocessableEntity
		case "caído":
			return http.StatusServiceUnavailable
		}
		return http.StatusCreated
	})
	if p := c.EntregarTodos(t.Context(), []Notification{avisoDePrueba("bien"), avisoDePrueba("mal")}); len(p) != 0 {
		t.Fatalf("pendientes = %v, quiero ninguno", p)
	}
	if p := c.EntregarTodos(t.Context(), []Notification{avisoDePrueba("caído")}); !slices.Equal(p, []int{0}) {
		t.Fatalf("pendientes = %v, quiero [0]", p)
	}
}

// Con el Hub caído, un lote grande no cuesta los reintentos de cada aviso.
func TestEntregarTodosNoInsisteConElHubCaido(t *testing.T) {
	sinEsperas(t)
	c, veces := hubQue(t, func(int64, Notification) int { return http.StatusServiceUnavailable })
	avisos := make([]Notification, 200)
	for i := range avisos {
		avisos[i] = avisoDePrueba("a")
	}
	if p := c.EntregarTodos(t.Context(), avisos); len(p) != len(avisos) || !slices.IsSorted(p) {
		t.Fatalf("pendientes = %d, quiero %d y en orden", len(p), len(avisos))
	}
	if n := veces.Load(); n > 100 {
		t.Errorf("%d peticiones a un Hub caído", n)
	}
}
