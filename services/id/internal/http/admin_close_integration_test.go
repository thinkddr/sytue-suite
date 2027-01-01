// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"net/http"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// La baja cierra la cuenta entera: quien administra una organización no puede quitarle el
// acceso a otra, ni a la cuenta personal de alguien, por esa vía.
func TestAdminCerrarCuentaSoloSiNoEstaEnOtraOrganizacion(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, admin := l.seedOrgAdmin(t, "acme")
	tok := l.token(t, admin.ID, org.Slug, []string{"admin"})
	cerrar := func(id string) (int, map[string]any, string) {
		rr, out := l.do(t, http.MethodPost, "/api/v1/admin/users/"+id+"/close", tok, map[string]string{"reason": "se va"})
		return rr.Code, out, rr.Body.String()
	}
	estado := func(id string) domain.Status {
		u, err := l.st.GetUserByID(l.ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return u.Status
	}

	for _, caso := range []struct {
		nombre string
		otra   domain.Organization
	}{
		{"empresa", domain.Organization{Slug: "globex", Name: "Globex SL"}},
		{"personal", domain.Organization{Slug: domain.PersonalSlug("personal@acme.test"), Name: "personal@acme.test", Kind: domain.OrgKindPersonal}},
	} {
		persona := l.addMember(t, org, caso.nombre+"@acme.test", domain.RoleMember)
		otra, err := l.st.CreateOrg(l.ctx, nil, caso.otra)
		if err != nil {
			t.Fatal(err)
		}
		if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: otra.ID, UserID: persona.ID, Role: domain.RoleOwner}); err != nil {
			t.Fatal(err)
		}
		status, out, cuerpo := cerrar(persona.ID)
		if status != http.StatusConflict || codigoDeError(out) != "in_other_organization" {
			t.Errorf("%s: status=%d cuerpo=%s, quiero 409 in_other_organization", caso.nombre, status, cuerpo)
		}
		if strings.Contains(cuerpo, otra.Name) || strings.Contains(cuerpo, otra.Slug) {
			t.Errorf("%s: la respuesta dice cuál es la otra organización: %s", caso.nombre, cuerpo)
		}
		if got := estado(persona.ID); got != domain.StatusActive {
			t.Errorf("%s: la cuenta ha quedado %q", caso.nombre, got)
		}
	}

	// Quien solo está aquí sí se puede dar de baja.
	sola := l.addMember(t, org, "sola@acme.test", domain.RoleMember)
	if status, _, cuerpo := cerrar(sola.ID); status != http.StatusOK {
		t.Fatalf("cerrar a quien solo está aquí: status=%d cuerpo=%s", status, cuerpo)
	}
	if got := estado(sola.ID); got != domain.StatusDeleted {
		t.Fatalf("la cuenta ha quedado %q", got)
	}
}
