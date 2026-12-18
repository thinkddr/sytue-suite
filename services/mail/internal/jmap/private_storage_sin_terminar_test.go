// SPDX-License-Identifier: Apache-2.0
package jmap

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// sinTerminarFixture es la captura vista por el handler: apunta de quién y de qué época
// se le preguntó.
type sinTerminarFixture struct {
	privateSourceFixture
	owner string
	epoch uuid.UUID
	err   error
}

func (f *sinTerminarFixture) PrivateStorageUnfinishedOutbound(_ context.Context, owner string, epoch uuid.UUID) (model.EnviosSinTerminar, error) {
	f.calls++
	f.owner, f.epoch = owner, epoch
	if f.err != nil {
		return model.EnviosSinTerminar{}, f.err
	}
	return model.EnviosSinTerminar{Epoch: epoch.String(), Total: 5000, IDs: []string{"a", "b"}}, nil
}

func pedirSinTerminar(t *testing.T, api *API, epoch string, cambiar func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	r := sourceRequest(t, http.MethodGet, "/api/v1/private-storage/migration/"+epoch+"/unfinished-outbound", "")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("epoch", epoch)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	if cambiar != nil {
		cambiar(r)
	}
	w := httptest.NewRecorder()
	api.privateStorageUnfinishedOutbound(w, r)
	return w
}

// «Del servidor, sin enviar» pregunta qué envíos de la captura no estaban terminados.
// Se contesta de la captura de quien tiene la sesión, nunca de otro: el dueño sale de la
// sesión, y un ámbito que no es el suyo se rechaza antes de mirar nada.
//
// VISTO EN ROJO (2026-12-13), sin comprobar el ámbito de la petición (solo el dueño de la
// sesión): «con el ámbito de otra persona contestó 200 y se miró 1 vez», y lo mismo sin
// ámbito.
func TestSinTerminarSoloDeLaCapturaDeQuienPregunta(t *testing.T) {
	source := &sinTerminarFixture{}
	api := &API{privateSource: source}
	w := pedirSinTerminar(t, api, mailHTTPSourceEpoch, nil)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Body.String())
	}
	var value model.EnviosSinTerminar
	if err := json.Unmarshal(w.Body.Bytes(), &value); err != nil || value.Validate(mailHTTPSourceEpoch) != nil || value.Total != 5000 || len(value.IDs) != 2 {
		t.Fatal("respuesta", value, err)
	}
	if source.owner != "user-1" || source.epoch.String() != mailHTTPSourceEpoch {
		t.Fatal("se preguntó por otra captura:", source.owner, source.epoch)
	}
	otra := mailHTTPSourceScope
	otra.Subject = "user-2"
	for nombre, cambiar := range map[string]func(*http.Request){
		"el ámbito de otra persona": func(r *http.Request) {
			header, _ := storage.EncodeScopeHeader(otra)
			r.Header.Set(storage.ScopeHeader, header)
		},
		"sin ámbito": func(r *http.Request) { r.Header.Del(storage.ScopeHeader) },
	} {
		source.calls = 0
		if w := pedirSinTerminar(t, api, mailHTTPSourceEpoch, cambiar); w.Code < 400 || source.calls != 0 {
			t.Errorf("con %s contestó %d y se miró %d vez", nombre, w.Code, source.calls)
		}
	}
	source.calls = 0
	if w := pedirSinTerminar(t, api, "no-es-una-época", nil); w.Code != http.StatusBadRequest || source.calls != 0 {
		t.Error("una época que no vale:", w.Code, source.calls)
	}
}

// Una época que no es la congelada (otra captura, o la cuenta ya no está congelada) es
// el mismo 409 que da la lectura de la fuente: el núcleo lee todo, como sin esto.
//
// VISTO EN ROJO (2026-12-13), devolviendo el error tal cual: «500, se esperaba 409
// private_storage_snapshot_changed».
func TestSinTerminarDeOtraEpocaEsElConflictoDeLaFuente(t *testing.T) {
	api := &API{privateSource: &sinTerminarFixture{err: store.ErrPrivateStorageEpoch}}
	w := pedirSinTerminar(t, api, mailHTTPSourceEpoch, nil)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "private_storage_snapshot_changed") {
		t.Fatalf("%d, se esperaba 409 private_storage_snapshot_changed: %s", w.Code, w.Body.String())
	}
}

// La ruta está montada donde la pide el núcleo (api.Mail.PrivateStorageUnfinishedOutbound)
// y pasa la guarda de lo congelado: la pide justo una cuenta congelada.
//
// VISTO EN ROJO (2026-12-13), sin montarla: «no está la ruta GET
// /api/v1/private-storage/migration/{epoch}/unfinished-outbound».
func TestSinTerminarEstaMontadaYPasaLaGuarda(t *testing.T) {
	a := newAPI(&fakeStore{}, nil, nil)
	r := chi.NewRouter()
	a.Mount(r, nil)
	const ruta = "/api/v1/private-storage/migration/{epoch}/unfinished-outbound"
	montada := false
	_ = chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		montada = montada || method == http.MethodGet && route == ruta
		return nil
	})
	if !montada {
		t.Fatal("no está la ruta GET " + ruta)
	}
	if !legacyMailControlPath("/api/v1/private-storage/migration/" + mailHTTPSourceEpoch + "/unfinished-outbound") {
		t.Fatal("la guarda de lo congelado la cierra")
	}
}
