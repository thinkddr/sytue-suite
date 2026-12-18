// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package idauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/authn/authntest"
)

// Quien envía por un cliente de correo también tiene idioma, y los avisos de la
// cola de salida se le escriben en él (ADR 0087, D22). El MSA solo lo puede saber
// por aquí: con token, del claim `locale` firmado por Sytue ID; con contraseña de
// aplicación, de lo que conteste Sytue ID al verificarla.
//
// VISTO EN ROJO (2026-12-14), dejando a mano `Locale` sin rellenar en los dos
// `return Identidad{...}` de Identificar: «con token: idioma "", se esperaba "de"» y
// «con contraseña de aplicación: idioma "", se esperaba "fr"».
func TestIdentificarDiceElIdiomaDeQuienEntra(t *testing.T) {
	ctx := context.Background()
	e := authntest.Nuevo(t)
	v, err := authn.NewVerifier(ctx, authn.VerifierConfig{Issuer: e.Issuer, JWKSURL: e.JWKSURL, Audience: "sytue-mail"})
	if err != nil {
		t.Fatalf("verificador: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in["password"] != "abcd-efgh-ijkl-mnpq-rstu" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"subject": "sub-bea", "tenant": "acme", "email": "bea@example.org",
			"mailbox": "Bea@acme.sytue.eu", "locale": "fr",
		})
	}))
	defer srv.Close()
	a := New(v).WithAppPasswords(srv.URL, "s3cr3t")

	t.Run("con token", func(t *testing.T) {
		token := e.Token(t, "sub-ana", []string{"sytue-mail"}, map[string]any{
			"scope": "openid email mail", "tenant": "acme",
			"email": "ana@example.org", "mailbox": "Ana@acme.sytue.eu", "locale": "de",
		})
		id, err := a.Identificar(ctx, "ana@acme.sytue.eu", token)
		if err != nil {
			t.Fatalf("Identificar: %v", err)
		}
		if id.Locale != "de" {
			t.Errorf("con token: idioma %q, se esperaba \"de\"", id.Locale)
		}
		if quiere := (Identidad{Subject: "sub-ana", Tenant: "acme", Address: "ana@acme.sytue.eu", Locale: "de"}); id != quiere {
			t.Errorf("con token: %+v, se esperaba %+v", id, quiere)
		}
	})

	t.Run("con contraseña de aplicación", func(t *testing.T) {
		id, err := a.Identificar(ctx, "bea@acme.sytue.eu", "abcd-efgh-ijkl-mnpq-rstu")
		if err != nil {
			t.Fatalf("Identificar: %v", err)
		}
		if id.Locale != "fr" {
			t.Errorf("con contraseña de aplicación: idioma %q, se esperaba \"fr\"", id.Locale)
		}
		if quiere := (Identidad{Subject: "sub-bea", Tenant: "acme", Address: "bea@acme.sytue.eu", Locale: "fr"}); id != quiere {
			t.Errorf("con contraseña de aplicación: %+v, se esperaba %+v", id, quiere)
		}
	})

	t.Run("IMAP sigue igual", func(t *testing.T) {
		sub, ten, dir, err := a.Authenticate(ctx, "bea@acme.sytue.eu", "abcd-efgh-ijkl-mnpq-rstu")
		if err != nil || sub != "sub-bea" || ten != "acme" || dir != "bea@acme.sytue.eu" {
			t.Fatalf("Authenticate = %q %q %q %v", sub, ten, dir, err)
		}
		if _, _, _, err := a.Authenticate(ctx, "bea@acme.sytue.eu", "otra"); err == nil {
			t.Fatal("una contraseña rechazada por Sytue ID debe ser un error")
		}
	})
}
