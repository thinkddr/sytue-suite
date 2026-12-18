// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aihttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwt"

	provider "git.sytue.eu/sytue/one/apps/nucleo/ia/proveedor"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/authn/authntest"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/ai/internal/config"
)

// TestAssist_EndToEnd ejerce la cadena COMPLETA y real: JWKS + JWT firmado ->
// verificador de authn -> RequireAuth -> rate-limit -> handler -> proveedor
// Scaleway/OpenAI-compatible (upstream simulado) -> { text }. No hay stubs de nuestro propio
// código: solo se simulan las dependencias externas (JWKS y el LLM).
func TestAssist_EndToEnd(t *testing.T) {
	const aud = "sytue-docs"

	// --- 1) Clave RSA + JWKS servido (como Sytue ID): el de authntest --------
	emisor := authntest.Nuevo(t)

	// --- 2) Verificador real de authn contra ese JWKS ------------------------
	verifier, err := authn.NewVerifier(context.Background(), authn.VerifierConfig{
		Issuer:    emisor.Issuer,
		JWKSURL:   emisor.JWKSURL,
		Audiences: []string{aud},
	})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	// --- 3) Upstream Scaleway simulado + proveedor real ----------------------
	scalewaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("ruta upstream = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"RESULTADO IA"},"finish_reason":"stop"}]}`))
	}))
	defer scalewaySrv.Close()

	prov, err := provider.New(provider.Config{
		Provider: "scaleway", APIKey: "k-secreta", Model: "mistral-small-3.2-24b-instruct-2506",
		BaseURL: scalewaySrv.URL, MaxTokens: 512, Timeout: 5 * time.Second,
		HTTPClient: scalewaySrv.Client(),
	})
	if err != nil {
		t.Fatalf("provider.New: %v", err)
	}

	// --- 4) Router REAL con rate-limit por usuario/tenant --------------------
	cfg := config.Config{
		Provider: "scaleway", Model: "mistral-small-3.2-24b-instruct-2506", Timeout: 5 * time.Second,
		MaxInstructionBytes: 8 * 1024, MaxContextBytes: 256 * 1024,
	}
	cfg.Version = "test"
	router := NewRouter(Deps{
		Cfg: cfg, Verifier: verifier, Provider: prov,
		Limiter: httpx.NewTokenBucket(10, 5),
	})

	// --- 5) JWT firmado (como el access token de la sesión que reenvía el BFF) -
	// authntest lo emite ahora y válido una hora, con su kid en la cabecera.
	signed := emisor.Token(t, "user-1", []string{aud}, map[string]any{
		"tenant":         "acme",
		jwt.NotBeforeKey: time.Now(),
	})

	// --- 6a) Salud (sin auth) -------------------------------------------------
	{
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", http.NoBody))
		if rec.Code != http.StatusOK {
			t.Fatalf("/healthz status = %d", rec.Code)
		}
	}

	// --- 6b) Sin token -> 401 -------------------------------------------------
	{
		req := httptest.NewRequest(http.MethodPost, "/api/v1/assist",
			strings.NewReader(`{"action":"x","instruction":"y","context":"","kind":"docx"}`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("sin token: status = %d, want 401", rec.Code)
		}
	}

	// --- 6c) Con token válido -> 200 { text } --------------------------------
	{
		req := httptest.NewRequest(http.MethodPost, "/api/v1/assist",
			strings.NewReader(`{"action":"reescribir","instruction":"hazlo formal","context":"hola mundo","kind":"docx"}`))
		req.Header.Set("Authorization", "Bearer "+signed)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("con token: status = %d, body=%s", rec.Code, rec.Body.String())
		}
		var out struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("json: %v; body=%s", err, rec.Body.String())
		}
		if out.Text != "RESULTADO IA" {
			t.Errorf("text = %q, want RESULTADO IA", out.Text)
		}
	}
}
