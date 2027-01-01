// SPDX-License-Identifier: Apache-2.0

//go:build integration

package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/soltarfuente"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/oidc"
)

// El «soltar» de la consola, de punta a punta con bases reales: 404 antes de
// revelar nada, 400 con Mail, 401 sin identidad reciente, 409 con un miembro o
// con el interruptor apagado, 403 a un admin con lo de un owner dado de baja, y
// un resultado por producto en el que la clase de la organización se suelta y
// Drive no (la persona sigue viva y puede volver). La persona, que ya no es de
// acme pero sí de beta, recibe el aviso en la campana de beta.
func TestSoltarDeAdministracion(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	bases := l.conBasesDeFuentes(t)
	llegan := make(chan hubnotify.Notification, 8)
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var n hubnotify.Notification
		_ = json.NewDecoder(r.Body).Decode(&n)
		llegan <- n
		w.WriteHeader(http.StatusCreated)
	}))
	defer hub.Close()
	l.srv.hub = clienteHub(Config{HubBaseURL: hub.URL, HubInternalSecret: "s"})
	l.srv.cfg.ReleaseDepartedSources = true
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	beta, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "beta", Name: "Beta"})
	if err != nil {
		t.Fatal(err)
	}
	admin := l.mkUser(t, "admin@acme.test", "")
	if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: admin.ID, Role: domain.RoleAdmin}); err != nil {
		t.Fatal(err)
	}
	adminTok := l.token(t, admin.ID, org.Slug, []string{"admin"})
	miembro := l.mkUser(t, "miembro@acme.test", "")
	if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: miembro.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	ex := l.mkUser(t, "ex@acme.test", "")
	if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: beta.ID, UserID: ex.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	// Un owner de acme cerrado ayer: aún se puede restaurar y conserva su rol.
	ownerCerrado := l.mkUser(t, "owner@acme.test", "")
	if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: ownerCerrado.ID, Role: domain.RoleOwner}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.st.CloseUser(ctx, nil, ownerCerrado.ID, admin.ID, "baja"); err != nil {
		t.Fatal(err)
	}
	const cal, drv = "calendar_private_storage_states", "drive_private_storage_states"
	epocaMiembro := congelarFuente(t, bases.calendar, cal, "acme", miembro.ID)
	epocaCal := congelarFuente(t, bases.calendar, cal, "acme", ex.ID)
	epocaDrive := congelarFuente(t, bases.drive, drv, "acme", ex.ID)
	epocaOwner := congelarFuente(t, bases.calendar, cal, "acme", ownerCerrado.ID)
	const ruta = "/api/v1/admin/retained-sources/release"
	cuerpo := func(subject string, items ...[2]string) map[string]any {
		lista := make([]map[string]string, 0, len(items))
		for _, it := range items {
			lista = append(lista, map[string]string{"product": it[0], "epoch": it[1]})
		}
		return map[string]any{"subject": subject, "items": lista, "discard_private_writes": true}
	}
	codigo := func(m map[string]any) string {
		e, _ := m["error"].(map[string]any)
		c, _ := e["code"].(string)
		return c
	}

	t.Run("404 antes de revelar nada", func(t *testing.T) {
		for _, subject := range []string{uuid.NewString(), l.mkUser(t, "otra@acme.test", "").ID} {
			rr, _ := l.do(t, http.MethodPost, ruta, adminTok, cuerpo(subject, [2]string{"calendar", epocaCal}))
			if rr.Code != http.StatusNotFound {
				t.Fatalf("sin filas: %d %s", rr.Code, rr.Body)
			}
			if rr, _ := l.do(t, http.MethodGet, "/api/v1/admin/retained-sources?subject="+subject, adminTok, nil); rr.Code != http.StatusNotFound {
				t.Fatalf("GET sin filas: %d", rr.Code)
			}
		}
	})

	t.Run("400 con Mail", func(t *testing.T) {
		rr, m := l.do(t, http.MethodPost, ruta, adminTok, cuerpo(ex.ID, [2]string{"mail", epocaCal}))
		if rr.Code != http.StatusBadRequest || codigo(m) != "retained_source_mail" {
			t.Fatalf("mail: %d %s", rr.Code, rr.Body)
		}
	})

	t.Run("401 sin identidad reciente", func(t *testing.T) {
		raw, err := l.iss.IssueAccessToken(oidc.TokenClaims{
			Subject: admin.ID, Audience: "sytue-console", Scope: "openid", Tenant: "acme", Roles: []string{"admin"},
			AuthTime: time.Now().Add(-time.Hour).UTC(), AMR: []string{"pwd", "otp"},
		}, time.Now().UTC())
		if err != nil {
			t.Fatal(err)
		}
		rr, m := l.do(t, http.MethodPost, ruta, raw, cuerpo(ex.ID, [2]string{"calendar", epocaCal}))
		if rr.Code != http.StatusUnauthorized || codigo(m) != "insufficient_user_authentication" {
			t.Fatalf("sin step-up: %d %s", rr.Code, rr.Body)
		}
		if m := modoDeFuente(t, bases.calendar, cal, "acme", ex.ID); m != "frozen" {
			t.Fatalf("sin step-up se soltó: %s", m)
		}
	})

	t.Run("409 con un miembro", func(t *testing.T) {
		rr, m := l.do(t, http.MethodPost, ruta, adminTok, cuerpo(miembro.ID, [2]string{"calendar", epocaMiembro}))
		if rr.Code != http.StatusConflict || codigo(m) != "retained_source_not_releasable" {
			t.Fatalf("miembro: %d %s", rr.Code, rr.Body)
		}
		if m := modoDeFuente(t, bases.calendar, cal, "acme", miembro.ID); m != "frozen" {
			t.Fatalf("se soltó la fuente de un miembro: %s", m)
		}
	})

	salidas := map[string]*salidaVista{}
	listado := func(t *testing.T) map[string]map[string]bool {
		t.Helper()
		rr, m := l.do(t, http.MethodGet, "/api/v1/admin/retained-sources", adminTok, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("listado: %d %s", rr.Code, rr.Body)
		}
		var out struct {
			People []personaRetenidaVista `json:"people"`
			More   bool                   `json:"more"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			t.Fatal(err, m)
		}
		soltable := map[string]map[string]bool{}
		for _, p := range out.People {
			salidas[p.Subject] = p.Departure
			soltable[p.Subject] = map[string]bool{}
			for _, f := range p.Sources {
				soltable[p.Subject][f.Product] = f.Releasable
			}
		}
		if out.More || len(out.People) != 2 || soltable[miembro.ID] != nil {
			t.Fatalf("listado: %+v; quiero al ex miembro y al owner cerrado, sin el miembro", out)
		}
		return soltable
	}

	t.Run("el listado", func(t *testing.T) {
		soltable := listado(t)
		if !soltable[ex.ID]["calendar"] || soltable[ex.ID]["drive"] {
			t.Fatalf("soltables: %v; quiero calendar sí y drive no", soltable[ex.ID])
		}
		if soltable[ownerCerrado.ID]["calendar"] {
			t.Fatal("a un admin se le ofrece soltar lo de un owner")
		}
		// Nunca fue miembro de acme aquí, así que no hay salida anotada: la gracia
		// se cuenta desde que se anotan, y se le ofrece soltar igual (la consola no
		// la espera) diciendo hasta cuándo recuperaría lo suyo si volviera.
		if d := salidas[ex.ID]; d == nil || d.At != nil || d.Before == nil || !d.GraceUntil.After(time.Now()) {
			t.Fatalf("salida del ex miembro: %+v", d)
		}
		if d := salidas[ownerCerrado.ID]; d != nil {
			t.Fatalf("un owner cerrado no es un ex miembro: %+v", d)
		}
	})

	t.Run("403 a un admin con lo de un owner", func(t *testing.T) {
		rr, m := l.do(t, http.MethodPost, ruta, adminTok, cuerpo(ownerCerrado.ID, [2]string{"calendar", epocaOwner}))
		if rr.Code != http.StatusForbidden || codigo(m) != "retained_source_owner_only" {
			t.Fatalf("owner: %d %s", rr.Code, rr.Body)
		}
		if m := modoDeFuente(t, bases.calendar, cal, "acme", ownerCerrado.ID); m != "frozen" {
			t.Fatalf("un admin soltó lo de un owner: %s", m)
		}
	})

	t.Run("apagado no suelta y lista sin marcar", func(t *testing.T) {
		l.srv.cfg.ReleaseDepartedSources = false
		defer func() { l.srv.cfg.ReleaseDepartedSources = true }()
		rr, m := l.do(t, http.MethodPost, ruta, adminTok, cuerpo(ex.ID, [2]string{"calendar", epocaCal}))
		if rr.Code != http.StatusConflict || codigo(m) != "retained_source_release_disabled" {
			t.Fatalf("apagado: %d %s", rr.Code, rr.Body)
		}
		if soltable := listado(t); soltable[ex.ID]["calendar"] {
			t.Fatal("apagado, el listado ofrece soltar")
		}
	})

	t.Run("resultado por producto", func(t *testing.T) {
		rr, _ := l.do(t, http.MethodPost, ruta, adminTok, cuerpo(ex.ID, [2]string{"calendar", epocaCal}, [2]string{"drive", epocaDrive}, [2]string{"notes", uuid.NewString()}))
		if rr.Code != http.StatusOK {
			t.Fatalf("soltar: %d %s", rr.Code, rr.Body)
		}
		var out struct {
			Results []resultadoSoltar `json:"results"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, r := range out.Results {
			got[r.Product] = r.Result
		}
		if got["calendar"] != "released" || got["drive"] != "not_releasable" || got["notes"] != "stale" {
			t.Fatalf("resultados: %v", got)
		}
		if m := modoDeFuente(t, bases.calendar, cal, "acme", ex.ID); m != "legacy" {
			t.Fatalf("calendar: %s", m)
		}
		if m := modoDeFuente(t, bases.drive, drv, "acme", ex.ID); m != "frozen" {
			t.Fatalf("drive de una persona viva: %s", m)
		}
		var raw []byte
		if err := bases.calendar.PoolSinRLS(t).QueryRow(context.Background(),
			`SELECT releases->-1 FROM calendar_private_storage_states WHERE tenant='acme' AND owner_sub=$1`, ex.ID).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var entrada map[string]any
		if err := json.Unmarshal(raw, &entrada); err != nil {
			t.Fatal(err)
		}
		if entrada["reason"] != "admin" || entrada["actor"] != admin.ID || entrada["auth_time"] == nil || entrada["amr"] == nil {
			t.Fatalf("la entrada de releases no dice quién soltó: %v", entrada)
		}
		const auditadas = `SELECT count(*) FROM audit_log WHERE action='org.retained_source.released' AND org_id=$1`
		if n := l.cuenta(t, auditadas, org.ID); n != 1 {
			t.Fatalf("auditoría: %d; quiero 1", n)
		}
		// El aviso, en la campana de beta: de acme ya no es miembro.
		select {
		case n := <-llegan:
			if n.Tenant != "beta" || n.Subject != ex.ID || n.Type != soltarfuente.TipoAvisoAdministracion || n.Source != "calendar" {
				t.Fatalf("aviso %+v; quiero released_by_admin de calendar en beta", n)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("la persona no recibió el aviso de la suelta")
		}
		// Repetirla con la misma época ya no suelta nada: stale.
		rr, _ = l.do(t, http.MethodPost, ruta, adminTok, cuerpo(ex.ID, [2]string{"calendar", epocaCal}, [2]string{"drive", epocaDrive}))
		if rr.Code != http.StatusOK {
			t.Fatalf("repetir: %d %s", rr.Code, rr.Body)
		}
	})
}
