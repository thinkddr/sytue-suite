// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jmap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/authn/authntest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// El envío por la API llega a la cola con los claims que puso el middleware de
// verdad (RequireAuth sobre un token firmado), no con unos puestos a mano: de ellos
// lee delivery.recordarIdioma el idioma de los avisos de la cola (ADR 0087, D22), y
// las demás pruebas de este paquete los inyectan con authCtx, que es justo lo que
// no comprueba que el middleware los ponga ni que el handler pase su contexto.
//
// VISTO EN ROJO (2026-12-14), de dos maneras: llamando a mano a SubmitRaw con
// context.Background() en sendMessage, «el envío llegó a la cola sin claims»; y
// quitando a mano la lectura del claim `locale` en authn (verifier.go), «idioma ""
// en la cola, se esperaba "de"».
func TestElEnvioPorLaAPILlegaALaColaConLosClaimsDelMiddleware(t *testing.T) {
	ctx := context.Background()
	e := authntest.Nuevo(t)
	v, err := authn.NewVerifier(ctx, authn.VerifierConfig{Issuer: e.Issuer, JWKSURL: e.JWKSURL, Audience: "sytue-mail"})
	if err != nil {
		t.Fatalf("verificador: %v", err)
	}
	ana := domain.Account{ID: uuid.New(), Subject: "sub-ana", Address: "ana@acme.sytue.eu"}
	out := &fakeOutbound{}
	a := newAPI(&fakeStore{bySubject: ana, acc: ana}, nil, out)
	r := chi.NewRouter()
	a.Mount(r, v)

	token := e.Token(t, "sub-ana", []string{"sytue-mail"}, map[string]any{
		"tenant": "acme", "scope": "openid email mail",
		"email": "ana@example.org", "mailbox": "ana@acme.sytue.eu", "locale": "de",
	})
	peticion := httptest.NewRequest(http.MethodPost, "/api/v1/send",
		strings.NewReader(`{"recipients":["bob@example.com"],"raw":"From: ana@acme.sytue.eu\r\n\r\nhola"}`))
	peticion.Header.Set("Authorization", "Bearer "+token)
	peticion.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /api/v1/send: %d %s", rec.Code, rec.Body)
	}

	if out.lastCtx == nil {
		t.Fatal("el envío no llegó a la cola")
	}
	c, ok := authn.FromContext(out.lastCtx)
	if !ok {
		t.Fatal("el envío llegó a la cola sin claims")
	}
	if c.Subject != "sub-ana" {
		t.Errorf("sub %q en la cola, se esperaba sub-ana", c.Subject)
	}
	if c.Locale != "de" {
		t.Errorf("idioma %q en la cola, se esperaba \"de\"", c.Locale)
	}
	if tn, err := tenancy.From(out.lastCtx); err != nil || tn.Slug != "acme" {
		t.Errorf("tenant en la cola = %+v, %v; se esperaba acme", tn, err)
	}
}
