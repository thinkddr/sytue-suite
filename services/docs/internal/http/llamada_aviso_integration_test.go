// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	docsdb "git.sytue.eu/sytue/one/services/docs/db"
	"git.sytue.eu/sytue/one/services/docs/internal/collab"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
	"git.sytue.eu/sytue/one/services/docs/internal/store"
)

// Dos réplicas de Docs sobre la misma base: la llamada que se vuelve a abrir en la otra
// dentro de la ventana no repite el aviso, y pasada la ventana sí avisa. Antes la
// ventana vivía en memoria por réplica, y cada una avisaba a todos otra vez.
func TestElAvisoDeLlamadaNoSeRepiteEnOtraReplica(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, docsdb.Migrations, docsdb.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	doc, _, err := st.CreateDocument(ctx, domain.CreateDocumentParams{Kind: domain.KindDocument, Title: "Plan", OwnerSub: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertPermission(ctx, doc.ID, domain.Permission{
		PrincipalKind: domain.PrincipalUser, PrincipalID: "bea", Role: domain.RoleEditor, GrantedBy: "owner",
	}); err != nil {
		t.Fatal(err)
	}

	avisos := make(chan hubnotify.Notification, 8)
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var n hubnotify.Notification
		_ = json.NewDecoder(r.Body).Decode(&n)
		avisos <- n
		w.WriteHeader(http.StatusCreated)
	}))
	defer hub.Close()

	replica := func() *Handler {
		hd := &Handler{
			svc: domain.NewService(st), store: st, hub: collab.NewHub(nil),
			presence: collab.NewPresenceRegistry(), inline: 256 * 1024,
			avisosLlamada: cuboDeAvisosDeLlamada(st),
		}
		hd.hubNotifier, hd.publicURL = hubnotify.New(hub.URL, "s"), "https://docs.sytue.eu"
		return hd
	}
	llamar := func(hd *Handler) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/documents/"+doc.ID+"/call-notice", http.NoBody)
		rctx := authn.Into(tenancy.Into(r.Context(), tenancy.Tenant{Slug: "acme"}), authn.Claims{Subject: "bea", Tenant: "acme", Name: "Bea"})
		rc := chi.NewRouteContext()
		rc.URLParams.Add("id", doc.ID)
		w := httptest.NewRecorder()
		hd.avisarLlamada(w, r.WithContext(context.WithValue(rctx, chi.RouteCtxKey, rc)))
		if w.Code != http.StatusAccepted {
			t.Fatalf("llamar => %d, quiero 202", w.Code)
		}
	}
	avisa := func() bool {
		select {
		case n := <-avisos:
			if n.Subject != "owner" || n.Type != "docs.call" {
				t.Fatalf("aviso = %+v", n)
			}
			return true
		case <-time.After(500 * time.Millisecond):
			return false
		}
	}

	a, b := replica(), replica()
	llamar(a)
	if !avisa() {
		t.Fatal("la primera llamada no avisó al dueño")
	}
	// Se cuelga y se vuelve a abrir, y el balanceador la manda a la otra réplica.
	llamar(b)
	llamar(a)
	if avisa() {
		t.Fatal("dentro de la ventana, otra réplica volvió a avisar")
	}
	// Pasa la ventana (y las llamadas de dentro no la alargaron).
	if _, err := h.Pool.Exec(context.Background(), `UPDATE platform_rate_limits
		SET updated_at = updated_at - $1 * interval '1 second'`, ventanaAvisoLlamada.Seconds()); err != nil {
		t.Fatal(err)
	}
	llamar(b)
	if !avisa() {
		t.Fatal("pasada la ventana no volvió a avisar")
	}
}
