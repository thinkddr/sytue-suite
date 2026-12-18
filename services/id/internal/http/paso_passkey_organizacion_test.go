// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// El formulario del paso del segundo factor ofrece también la passkey. Si se usa,
// la sesión sale en la organización de la continuación: quien trabajaba en su
// segunda organización salía en la primera, y el código se emitía para otro
// tenant. Solo vale la continuación de esta misma persona y viva en este
// navegador; si no, se resuelve como en el login (la primera membresía).
//
// VISTO EN ROJO (2026-12-13): con orgDeLaContinuacion devolviendo siempre
// ("", false), como antes, «la continuación de esta persona no decide: "" false,
// quiero org-b».
func TestElPasoConPasskeyConservaLaOrganizacion(t *testing.T) {
	ahora := time.Now()
	const ua = "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0"
	cont := domain.MFAContinuation{UserID: "persona-1", OrgID: "org-b", UserAgent: ua, ExpiresAt: ahora.Add(4 * time.Minute)}

	if org, ok := orgDeLaContinuacion(cont, true, "persona-1", ua, ahora); !ok || org != "org-b" {
		t.Errorf("la continuación de esta persona no decide: %q %v, quiero org-b", org, ok)
	}
	caducada := cont
	caducada.ExpiresAt = ahora.Add(-time.Second)
	for nombre, c := range map[string]struct {
		cont   domain.MFAContinuation
		ok     bool
		userID string
		ua     string
	}{
		"sin continuación":  {domain.MFAContinuation{}, false, "persona-1", ua},
		"de otra persona":   {cont, true, "persona-2", ua},
		"caducada":          {caducada, true, "persona-1", ua},
		"de otro navegador": {cont, true, "persona-1", "Mozilla/5.0 (Macintosh; Intel Mac OS X 15_1) AppleWebKit/605.1.15 Safari/605.1.15"},
	} {
		if org, ok := orgDeLaContinuacion(c.cont, c.ok, c.userID, c.ua, ahora); ok {
			t.Errorf("%s: la continuación decidió la organización (%q)", nombre, org)
		}
	}
}
