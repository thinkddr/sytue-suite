//go:build integration

// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// TestElEnlaceDelPerfilValeUnaVez — el enlace que la app del iPhone abre en Safari da el
// perfil con su contraseña de aplicación UNA vez: la segunda descarga, o un token
// inventado, no dan nada. Es la única credencial que lleva Safari.
func TestElEnlaceDelPerfilValeUnaVez(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	l.srv.cfg.MailIMAPAddr, l.srv.cfg.MailSMTPAddr = "imap.id.test:993", "smtp.id.test:465"
	l.srv.cfg.CalDAVURL, l.srv.cfg.CardDAVURL = "https://calendar.id.test/dav", "https://contacts.id.test/dav"
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "apple-profile", Name: "Apple"})
	if err != nil {
		t.Fatal(err)
	}
	u := l.addMember(t, org, "perfil@id.test", domain.RoleMember)
	tok := l.token(t, u.ID, org.Slug, nil)

	rr, out := l.do(t, http.MethodPost, "/api/v1/me/apple-profile/link", tok, map[string]string{"label": "iPhone de Ada"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("enlace: status=%d cuerpo=%s", rr.Code, rr.Body)
	}
	enlace, _ := out["url"].(string)
	i := strings.Index(enlace, "/account/apple-profile/")
	if i < 0 {
		t.Fatalf("el enlace no apunta al perfil: %q", enlace)
	}
	ruta := enlace[i:]

	bajar := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, ruta, http.NoBody)
		w := httptest.NewRecorder()
		l.mux.ServeHTTP(w, r)
		return w
	}
	primera := bajar()
	if primera.Code != http.StatusOK || !strings.Contains(primera.Body.String(), "<key>IncomingPassword</key>") {
		t.Fatalf("primera descarga: status=%d, con contraseña dentro=%v", primera.Code, strings.Contains(primera.Body.String(), "IncomingPassword"))
	}
	if segunda := bajar(); segunda.Code != http.StatusGone {
		t.Fatalf("la segunda descarga del mismo enlace dio %d; quiero 410", segunda.Code)
	}

	// La contraseña creada sale en Mi cuenta con la etiqueta del enlace.
	_, out = l.do(t, http.MethodGet, "/api/v1/me/app-passwords", tok, nil)
	vs, _ := out["app_passwords"].([]any)
	if len(vs) != 1 || vs[0].(map[string]any)["label"] != "iPhone de Ada" {
		t.Fatalf("contraseñas tras el canje: %v", vs)
	}

	r := httptest.NewRequest(http.MethodGet, "/account/apple-profile/inventado", http.NoBody)
	w := httptest.NewRecorder()
	l.mux.ServeHTTP(w, r)
	if w.Code != http.StatusGone {
		t.Fatalf("un token inventado dio %d; quiero 410", w.Code)
	}
}

// TestElEnlaceSinEtiquetaLaPoneAlCanjearEnElIdiomaDelPerfil — la app no manda
// etiqueta (ni Accept-Language) al pedir el enlace, así que la de por defecto se
// pone al canjearlo, en el idioma del perfil: el de Safari si es uno del catálogo
// y, si no, el guardado en la cuenta. Recorre el camino entero: enlace sin
// etiqueta, canje y contraseña de aplicación con la etiqueta en ese idioma.
//
// Es de integración (necesita Postgres): escrita y compilada, no vista en rojo.
func TestElEnlaceSinEtiquetaLaPoneAlCanjearEnElIdiomaDelPerfil(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	l.srv.cfg.MailIMAPAddr, l.srv.cfg.MailSMTPAddr = "imap.id.test:993", "smtp.id.test:465"
	l.srv.cfg.CalDAVURL, l.srv.cfg.CardDAVURL = "https://calendar.id.test/dav", "https://contacts.id.test/dav"
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "apple-profile-idioma", Name: "Apple"})
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre, correo, accept, quiero string
	}{
		// Safari en francés: el idioma del dispositivo que lo instala.
		{"Safari en francés", "perfil-fr@id.test", "fr-FR,fr;q=0.9", "fr"},
		// Safari en catalán, que el catálogo no tiene: el de la cuenta (mkUser la
		// crea sin idioma y la base le pone el castellano), no el inglés de reserva.
		{"Safari en un idioma sin catálogo", "perfil-ca@id.test", "ca-ES,ca;q=0.9", "es"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			u := l.addMember(t, org, c.correo, domain.RoleMember)
			tok := l.token(t, u.ID, org.Slug, nil)
			rr, out := l.do(t, http.MethodPost, "/api/v1/me/apple-profile/link", tok, map[string]string{})
			if rr.Code != http.StatusCreated {
				t.Fatalf("enlace: status=%d cuerpo=%s", rr.Code, rr.Body)
			}
			enlace, _ := out["url"].(string)
			i := strings.Index(enlace, "/account/apple-profile/")
			if i < 0 {
				t.Fatalf("el enlace no apunta al perfil: %q", enlace)
			}
			r := httptest.NewRequest(http.MethodGet, enlace[i:], http.NoBody)
			r.Header.Set("Accept-Language", c.accept)
			w := httptest.NewRecorder()
			l.mux.ServeHTTP(w, r)
			if w.Code != http.StatusOK {
				t.Fatalf("canje: status=%d", w.Code)
			}
			if texto := html.EscapeString(i18n.T(c.quiero, "apple_profile.description_key")); !strings.Contains(w.Body.String(), texto) {
				t.Errorf("el perfil no lleva la descripción en %s: falta %q", c.quiero, texto)
			}

			_, out = l.do(t, http.MethodGet, "/api/v1/me/app-passwords", tok, nil)
			vs, _ := out["app_passwords"].([]any)
			quiero := i18n.T(c.quiero, "apple_profile.default_label")
			if len(vs) != 1 || vs[0].(map[string]any)["label"] != quiero {
				t.Fatalf("contraseñas tras el canje: %v; quiero una con la etiqueta %q", vs, quiero)
			}
		})
	}
}
