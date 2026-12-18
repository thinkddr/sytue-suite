// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"encoding/json"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// La verificación de una contraseña de aplicación dice en qué idioma lee la
// persona: Sytue Mail lo apunta al enviar por SMTP para escribirle en él los avisos
// de su cola (ADR 0087, D22). Sin idioma guardado, el campo no sale: es opcional y
// quien no lo lea sigue igual.
//
// VISTO EN ROJO (2026-12-14), quitando a mano `Locale: d.user.Locale` de
// respuestaDeAppPassword: la respuesta no lleva el idioma de la persona:
// {"subject":"u-1","org_id":"o-1","tenant":"acme","email":"ana@example.org","mailbox":"ana@acme.sytue.eu"}.
func TestLaVerificacionDeAppPasswordDiceElIdioma(t *testing.T) {
	d := dueno{
		user:  domain.User{ID: "u-1", Email: "ana@example.org", Locale: "de"},
		org:   domain.Organization{ID: "o-1", Slug: "acme"},
		buzon: "ana@acme.sytue.eu",
	}
	cuerpo, err := json.Marshal(respuestaDeAppPassword(d))
	if err != nil {
		t.Fatal(err)
	}
	var leido map[string]string
	if err := json.Unmarshal(cuerpo, &leido); err != nil {
		t.Fatal(err)
	}
	if leido["locale"] != "de" {
		t.Fatalf("la respuesta no lleva el idioma de la persona: %s", cuerpo)
	}
	if leido["subject"] != "u-1" || leido["tenant"] != "acme" || leido["mailbox"] != "ana@acme.sytue.eu" {
		t.Fatalf("la respuesta cambió lo que ya decía: %s", cuerpo)
	}

	d.user.Locale = ""
	cuerpo, err = json.Marshal(respuestaDeAppPassword(d))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cuerpo), `"locale"`) {
		t.Fatalf("sin idioma guardado, el campo sale igual: %s", cuerpo)
	}
}
