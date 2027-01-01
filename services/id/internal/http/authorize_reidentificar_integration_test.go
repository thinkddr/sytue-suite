// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// La reidentificación entera, contra PostgreSQL real y con el formulario de
// verdad: sesión vieja → /authorize con `max_age=0` (lo que pide la web con
// `reauth=1` al soltar una fuente o vaciar la bóveda) → /login/ → la vuelta, con
// la sesión recién abierta, emite el código. Antes la vuelta llevaba `max_age=0`
// y mandaba otra vez a /login/: la persona tecleaba la contraseña sin salir nunca.
// TestReidentificarseConMaxAgeCeroNoEsUnBucle lo cubre sin base de datos.
func TestReidentificarseConMaxAgeCeroEmiteElCodigo(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "reauth", Name: "Reauth"})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	u := caOrgUser(t, l, org, "reauth@id.test")

	raw, err := domain.GenerateToken(32)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	now := time.Now()
	if _, err := l.st.InsertSession(l.ctx, nil, domain.Session{
		TokenHash: domain.HashToken(raw), UserID: u.ID, OrgID: org.ID,
		AuthTime: now.Add(-time.Hour), AMR: []string{"pwd"}, UserAgent: "test", ExpiresAt: now.Add(time.Hour),
	}); err != nil {
		t.Fatalf("InsertSession: %v", err)
	}
	vieja := &http.Cookie{Name: sessionCookieName, Value: raw}

	authorize := func(uri string, sess *http.Cookie) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, uri, http.NoBody)
		req.AddCookie(sess)
		rec := httptest.NewRecorder()
		l.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusFound {
			t.Fatalf("/authorize código=%d body=%s", rec.Code, rec.Body.String())
		}
		return rec.Header().Get("Location")
	}
	pedida := "/oauth2/authorize?" + url.Values{
		"client_id":             {"sytue-contacts"},
		"redirect_uri":          {"https://contacts.sytue.eu/contacts/auth/callback"},
		"response_type":         {"code"},
		"scope":                 {"openid profile email offline_access"},
		"state":                 {"st-1"},
		"code_challenge":        {"E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"},
		"code_challenge_method": {"S256"},
		"max_age":               {"0"},
	}.Encode()

	loc := authorize(pedida, vieja)
	login, err := url.Parse(loc)
	if err != nil || login.Path != "/login/" {
		t.Fatalf("sesión de hace una hora con max_age=0: Location=%q, quiero /login/", loc)
	}
	vuelta := login.Query().Get("return_to")

	rr := l.postForm(t, "/login/", url.Values{
		"email": {u.Email}, "password": {"login-secret-123"}, "return_to": {vuelta},
	})
	nueva := cookieNamed(rr.Result().Cookies(), sessionCookieName)
	if rr.Code != http.StatusFound || nueva == nil || rr.Header().Get("Location") != vuelta {
		t.Fatalf("login: status=%d Location=%q; quiero sesión y la vuelta %q", rr.Code, rr.Header().Get("Location"), vuelta)
	}

	if loc := authorize(vuelta, nueva); !strings.Contains(loc, "code=") {
		t.Fatalf("tras identificarse, la vuelta %q lleva a %q: quiero el código, no otro login", vuelta, loc)
	}
}
