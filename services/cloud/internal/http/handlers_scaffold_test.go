// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cloudhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
)

type fakeScaffold struct {
	fakeSvc
	state, code, sub string
	err              error
}

func (f *fakeScaffold) StartScaffold(context.Context, service.ScaffoldIntent) (string, error) {
	return "", nil
}

func (f *fakeScaffold) FinishScaffold(_ context.Context, state, code, sub string) (service.TemplateApplied, string, error) {
	f.state, f.code, f.sub = state, code, sub
	return service.TemplateApplied{Project: domain.Project{Slug: "web"}}, "secreto-del-webhook", f.err
}

func (f *fakeScaffold) ForgeEnabled() bool { return true }

// Lo que trae el navegador de la forja llega por el panel, en el cuerpo y con la sesión de
// la persona, y la respuesta dice a qué proyecto llevarla. A dónde exactamente lo sabe el
// panel: aquí se redirigía a la raíz del host, donde no hay panel.
func TestForgeCallback(t *testing.T) {
	vuelve := func(f *fakeScaffold, cuerpo string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		(&Handlers{svc: f}).ForgeCallback(rr, req(http.MethodPost, "/forge/callback", "", cuerpo))
		return rr
	}
	f := &fakeScaffold{}
	rr := vuelve(f, `{"state":"emitido","code":"abc"}`)
	if rr.Code != http.StatusOK || strings.TrimSpace(rr.Body.String()) != `{"project":"web"}` {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	if f.state != "emitido" || f.code != "abc" || f.sub != "user-1" {
		t.Fatalf("al servicio le llega state=%q code=%q sub=%q", f.state, f.code, f.sub)
	}
	for _, cuerpo := range []string{`{"state":"emitido"}`, `{"code":"abc"}`} {
		f = &fakeScaffold{}
		if rr = vuelve(f, cuerpo); rr.Code != http.StatusBadRequest || f.sub != "" {
			t.Fatalf("%s: code=%d", cuerpo, rr.Code)
		}
	}
	if rr = vuelve(&fakeScaffold{err: domain.ErrPermission}, `{"state":"de-otra-persona","code":"abc"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("el state de otra persona: %d", rr.Code)
	}
}
