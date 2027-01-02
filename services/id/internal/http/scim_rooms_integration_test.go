// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Desaprovisionar por SCIM con Rooms caído sigue fallando cerrado (ADR 0091,
// enmienda del 2026-12-07), y el directorio lo sabe: un error SCIM 503 con la
// causa y Retry-After, no el 500 genérico de antes. La cuenta sigue activa. Las
// tres formas en que Entra y Okta desaprovisionan: DELETE, y PATCH o PUT con
// active=false.
func TestSCIMDesaprovisionarConRoomsCaidoDiceLaCausa(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	// Con el guardián, la compensación del intento fallido va al outbox.
	if err := events.Migrate(l.dbOwnerDSN); err != nil {
		t.Fatal(err)
	}
	if _, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: itSCIMOrg, Name: "SCIM Org"}); err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	id := l.scimCreateUser(t, "se-va@scim.test")
	l.st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(context.Context, store.MatrixAccessChange) error {
		return fmt.Errorf("%w: sin respuesta", store.ErrRoomsNoContesta)
	}})

	inactivo := false
	for _, c := range []struct {
		nombre, metodo string
		cuerpo         any
	}{
		{"DELETE", http.MethodDelete, nil},
		{"PATCH active=false", http.MethodPatch, map[string]any{
			"schemas":    []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
			"Operations": []any{map[string]any{"op": "replace", "path": "active", "value": false}},
		}},
		{"PUT active=false", http.MethodPut, map[string]any{
			"schemas":  []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
			"userName": "se-va@scim.test", "active": &inactivo,
		}},
	} {
		rr, out := l.do(t, c.metodo, "/scim/v2/Users/"+id, itSCIMToken, c.cuerpo)
		if rr.Code != http.StatusServiceUnavailable || rr.Header().Get("Retry-After") == "" {
			t.Fatalf("%s con Rooms caído: %d (Retry-After=%q) %s; quiero 503 con Retry-After", c.nombre, rr.Code, rr.Header().Get("Retry-After"), rr.Body)
		}
		if out["status"] != "503" || out["detail"] == "" {
			t.Fatalf("%s: no es un error SCIM con la causa: %v", c.nombre, out)
		}
		if s, _ := l.estado(t, id); s != "active" {
			t.Fatalf("%s sin que Rooms confirmara dejó la cuenta %q", c.nombre, s)
		}
	}
}
