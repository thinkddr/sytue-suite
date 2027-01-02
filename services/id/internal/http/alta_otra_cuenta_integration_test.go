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
)

// D4: /e2e/passkey/nueva con `sub` (lo pone el candado de una app nativa) no deja dar
// de alta una passkey si el navegador tiene abierta otra cuenta: lo dice y ofrece
// entrar con la de la app. Con la misma cuenta, o sin `sub` (el puente web), el alta
// de siempre.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay. La decisión
// tiene su prueba unitaria vista en rojo (TestElAltaDeOtraCuentaNoDejaAnadirla).
func TestElAltaDeOtraCuentaNoSeDaDeAlta(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ana := l.cuentaSSO(t, "ana-alta@id.test", "corp-alta")
	otra := l.mkUser(t, "otra-alta@id.test", "una-contraseña-123")
	pedir := func(sub string) string {
		t.Helper()
		q := url.Values{"return_to": {"/account"}}
		if sub != "" {
			q.Set("sub", sub)
		}
		req := httptest.NewRequest(http.MethodGet, "/e2e/passkey/nueva?"+q.Encode(), http.NoBody)
		req.AddCookie(l.cookieDeSesion(t, otra.ID))
		rec := httptest.NewRecorder()
		l.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /e2e/passkey/nueva (sub=%q): %d", sub, rec.Code)
		}
		return rec.Body.String()
	}
	if pagina := pedir(ana.ID); strings.Contains(pagina, `id="pk-add"`) || !strings.Contains(pagina, "sub%3D"+ana.ID) {
		t.Fatalf("con la sesión de otra cuenta, el alta para %s se ofrecía o no llevaba a entrar con ella", ana.ID)
	}
	if pagina := pedir(otra.ID); !strings.Contains(pagina, `id="pk-add"`) {
		t.Fatal("con la cuenta de la sesión, el alta de siempre")
	}
	if pagina := pedir(""); !strings.Contains(pagina, `id="pk-add"`) {
		t.Fatal("sin sub (el puente web), el alta de siempre")
	}
}
