// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"net/http"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// El directorio de una organización manda en ella y no en las demás: su DELETE cierra la
// cuenta de quien solo está aquí, y a quien está también en otra organización, o tiene
// cuenta personal, solo se le quita de esta. Para el directorio es lo mismo: 204, y después
// la persona ya no existe.
func TestSCIMBorrarNoCierraLaCuentaDeOtraOrganizacion(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: itSCIMOrg, Name: "SCIM Org"})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	for _, caso := range []struct {
		nombre string
		otra   domain.Organization
		estado domain.Status
		accion string
	}{
		{
			"empresa",
			domain.Organization{Slug: "globex", Name: "Globex SL"},
			domain.StatusActive, "scim.member.removed",
		},
		{
			"personal",
			domain.Organization{Slug: domain.PersonalSlug("personal@scim.test"), Name: "personal@scim.test", Kind: domain.OrgKindPersonal},
			domain.StatusActive, "scim.member.removed",
		},
		{"sola", domain.Organization{}, domain.StatusDeleted, "scim.user.deleted"},
	} {
		persona := l.addMember(t, org, caso.nombre+"@scim.test", domain.RoleMember)
		var otra domain.Organization
		if caso.otra.Slug != "" {
			if otra, err = l.st.CreateOrg(l.ctx, nil, caso.otra); err != nil {
				t.Fatal(err)
			}
			if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: otra.ID, UserID: persona.ID, Role: domain.RoleOwner}); err != nil {
				t.Fatal(err)
			}
		}
		l.liveSession(t, org, persona.ID, "sesion-"+caso.nombre)

		if rr, _ := l.do(t, http.MethodDelete, "/scim/v2/Users/"+persona.ID, itSCIMToken, nil); rr.Code != http.StatusNoContent {
			t.Fatalf("%s: DELETE = %d %s", caso.nombre, rr.Code, rr.Body)
		}
		if s, _ := l.estado(t, persona.ID); s != string(caso.estado) {
			t.Errorf("%s: la cuenta ha quedado %q; quiero %q", caso.nombre, s, caso.estado)
		}
		if n := l.cuenta(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND revoked_at IS NULL`, persona.ID); n != 0 {
			t.Errorf("%s: quedan %d sesiones abiertas", caso.nombre, n)
		}
		var auditadas int
		if err := l.st.DB().QueryRow(l.ctx, `SELECT count(*) FROM audit_log WHERE action = $1 AND target = $2 AND org_id = $3`,
			caso.accion, persona.ID, org.ID).Scan(&auditadas); err != nil || auditadas != 1 {
			t.Errorf("%s: %d entradas %s en la auditoría de la organización (%v); quiero 1", caso.nombre, auditadas, caso.accion, err)
		}
		if otra.ID == "" {
			continue
		}
		if _, err := l.st.GetMembership(l.ctx, org.ID, persona.ID); err == nil {
			t.Errorf("%s: sigue siendo miembro de la organización del directorio", caso.nombre)
		}
		if m, err := l.st.GetMembership(l.ctx, otra.ID, persona.ID); err != nil || m.Role != domain.RoleOwner {
			t.Errorf("%s: su otra organización ha cambiado: %+v (%v)", caso.nombre, m, err)
		}
		if rr, _ := l.do(t, http.MethodGet, "/scim/v2/Users/"+persona.ID, itSCIMToken, nil); rr.Code != http.StatusNotFound {
			t.Errorf("%s: el directorio la sigue viendo: %d", caso.nombre, rr.Code)
		}
	}
}
