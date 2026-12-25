// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package service

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

type ida func(*http.Request) (*http.Response, error)

func (f ida) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Un canal muerto no deja sin aviso a los demás, y al reintentar solo se repite el suyo.
func TestUnCanalMuertoNoTapaLosDemas(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenancy.Into(t.Context(), tenancy.Tenant{Slug: "acme"})
	for _, host := range []string{"uno", "muerto", "dos"} {
		if _, err := st.CreateAlertPolicy(ctx, store.NewAlertPolicyRecord{
			Event: domain.AlertEventSpendThreshold, ChannelURL: "https://" + host + ".ejemplo.eu/clave", Enabled: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	var sent []string
	n := &DeployNotifier{st: st, client: &http.Client{Transport: ida(func(r *http.Request) (*http.Response, error) {
		sent = append(sent, r.URL.Hostname())
		if strings.HasPrefix(r.URL.Hostname(), "muerto") {
			return nil, errors.New("sin respuesta")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}}
	ev := events.Event{
		ID: uuid.NewString(), Tenant: "acme", Type: store.EventSpendThreshold,
		Payload: []byte(`{"threshold_pct":80,"spend_eur":8,"limit_eur":10}`),
	}
	err := n.routeAlerts(context.Background(), ev)
	if err == nil || strings.Contains(err.Error(), "clave") {
		t.Errorf("error = %v: tiene que fallar —para que se reintente— sin decir la URL", err)
	}
	slices.Sort(sent)
	if want := []string{"dos.ejemplo.eu", "muerto.ejemplo.eu", "uno.ejemplo.eu"}; !slices.Equal(sent, want) {
		t.Fatalf("se avisó a %v", sent)
	}
	sent = nil
	_ = n.routeAlerts(context.Background(), ev)
	if want := []string{"muerto.ejemplo.eu"}; !slices.Equal(sent, want) {
		t.Errorf("el reintento avisó a %v", sent)
	}
}
