// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/service"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type estadoFijo struct {
	err  error
	como string
}

func (e *estadoFijo) EstadoParaMail(ctx context.Context, scope storage.Scope) (service.EstadoParaMail, error) {
	t, _ := tenancy.From(ctx)
	e.como = t.Slug + "/" + store.OwnerFrom(ctx)
	return service.EstadoParaMail{VaultID: "!pqv_A", Held: true}, e.err
}

// Mail exige los tres campos en la respuesta: que ninguno se omita al ir a cero.
func TestEstadoBovedaInterno(t *testing.T) {
	pedir := func(svc estadoDeBoveda, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		estadoBoveda(svc)(w, httptest.NewRequest(http.MethodPost, RutaEstadoBoveda, strings.NewReader(body)))
		return w
	}
	const cuerpo = `{"scope":{"tenant":"acme","subject":"alice","product":"mail"}}`
	bien := &estadoFijo{}
	if w := pedir(bien, cuerpo); w.Code != http.StatusOK || bien.como != "acme/alice" ||
		strings.TrimSpace(w.Body.String()) != `{"vault_id":"!pqv_A","copying":false,"held":true}` {
		t.Fatalf("%d %s, como %s", w.Code, w.Body.String(), bien.como)
	}
	if w := pedir(&estadoFijo{err: errors.New("base caída")}, cuerpo); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("fallo de la base: %d", w.Code)
	}
	for _, malo := range []string{`{"scope":{}}`, strings.Replace(cuerpo, "mail", "drive", 1), strings.Replace(cuerpo, "acme", "NO VALE", 1)} {
		if w := pedir(&estadoFijo{}, malo); w.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d", malo, w.Code)
		}
	}
}

// Al vaciar, los mismos códigos que al borrar: la app dice por qué no se puede.
//
// VISTO EN ROJO (2026-12-22), con toAPIError en vez de conRetencion al vaciar: «409
// conflict; quiero 409 legal_hold».
func TestVaciarConRetencionConSuCodigo(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrLegalHold, http.StatusConflict, "legal_hold"},
		{domain.ErrRetencionDesconocida, http.StatusServiceUnavailable, "legal_hold_unknown"},
	} {
		h := &Handlers{pqVault: &bovedaConMarca{err: tc.err}}
		w := pedirBoveda(t, h.PutPQVaultKey, http.MethodPut, "/api/v1/pq-vault/mail/keys", `{"wrapper":{},"set_active":true,"reset":true,"expect":{"vault_id":"!pqv_a","version":7}}`)
		if w.Code != tc.status || codigo(t, w) != tc.code {
			t.Errorf("vaciar: %d %s; quiero %d %s", w.Code, codigo(t, w), tc.status, tc.code)
		}
		w = pedirBoveda(t, h.ErasePQVault, http.MethodPost, rutaDeBorrado, `{"vault_id":"!pqv_a","version":7}`)
		if w.Code != tc.status || codigo(t, w) != tc.code {
			t.Errorf("borrar: %d %s; quiero %d %s", w.Code, codigo(t, w), tc.status, tc.code)
		}
	}
}
