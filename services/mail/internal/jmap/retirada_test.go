// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jmap

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/services/mail/internal/retirada"
)

type vistaFija struct {
	vista retirada.Vista
	err   error
	veces int
}

func (v *vistaFija) Vista(_ context.Context, scope storage.Scope) (retirada.Vista, error) {
	v.veces++
	if scope != mailHTTPSourceScope {
		return retirada.Vista{}, errors.New("de otra persona")
	}
	return v.vista, v.err
}

// A la bóveda que importó la fuente entera no le cambia el recuento, que compara con su
// recibo; a la que se estrena después se le dice lo que queda. Las dos saben si la fuente
// se retiró.
//
// VISTO EN ROJO (2026-12-22), dando siempre el recuento reducido: «la que importó: 5
// filas»; y sin las fechas en la respuesta: «no dice cuándo se retiró».
func TestElEstadoDiceQueQuedaDeLaFuente(t *testing.T) {
	dia := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	estado := storage.LegacyMigrationState{Scope: mailHTTPSourceScope, Mode: "frozen", Epoch: mailHTTPSourceEpoch, StartedAt: &dia, Rows: 900, Blobs: 300}
	pedir := func(estado storage.LegacyMigrationState, v *vistaFija) (*httptest.ResponseRecorder, storage.AppMigrationState) {
		api := (&API{privateSource: &privateSourceFixture{state: estado}}).WithRetirada(v)
		w := httptest.NewRecorder()
		api.privateStorageState(w, sourceRequest(t, http.MethodGet, "/api/v1/private-storage/migration", ""))
		var got storage.AppMigrationState
		if w.Code == http.StatusOK {
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Validate(mailHTTPSourceScope) != nil {
				t.Fatal(err, w.Body.String())
			}
		}
		return w, got
	}
	importo := retirada.Vista{Retirada: &dia, Empezada: true, Filas: 5, Cuerpos: 1, Envios: 40}
	estrenada := importo
	estrenada.Reducida = true

	if _, got := pedir(estado, &vistaFija{vista: importo}); got.Rows != 900 || got.Blobs != 300 {
		t.Fatalf("la que importó: %d filas y %d cuerpos", got.Rows, got.Blobs)
	} else if got.SourceRetiredAt == nil || !got.SourceRetiredAt.Equal(dia) || got.SourceRetiresAt != nil {
		t.Fatal("no dice cuándo se retiró", got.SourceRetiredAt, got.SourceRetiresAt)
	}
	if _, got := pedir(estado, &vistaFija{vista: estrenada}); got.Rows != 5 || got.Blobs != 1 {
		t.Fatalf("la estrenada: %d filas y %d cuerpos", got.Rows, got.Blobs)
	}
	if _, got := pedir(estado, &vistaFija{vista: retirada.Vista{SeRetira: &dia}}); got.SourceRetiresAt == nil || got.SourceRetiredAt != nil || got.Rows != 900 {
		t.Fatal("no avisa de cuándo se va a retirar", got)
	}
	// Sin saber qué bóveda pregunta no se da un recuento que puede no ser el suyo.
	if w, _ := pedir(estado, &vistaFija{err: retirada.ErrSinDrive}); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("sin Drive: %d", w.Code)
	}
	// Quien no está en la bóveda no depende de nada de esto.
	v := &vistaFija{err: retirada.ErrSinDrive}
	if w, _ := pedir(storage.LegacyMigrationState{Scope: mailHTTPSourceScope, Mode: "legacy"}, v); w.Code != http.StatusOK || v.veces != 0 {
		t.Fatalf("sin congelar: %d, %d preguntas", w.Code, v.veces)
	}
}

// El total de envíos sigue la misma regla.
//
// VISTO EN ROJO (2026-12-22), sin tocar el total: «importada: 5000; quiero 40».
func TestElTotalDeEnviosDeLaFuenteRetirada(t *testing.T) {
	for nombre, tc := range map[string]struct {
		vista  retirada.Vista
		quiero int64
	}{
		"sin empezar": {retirada.Vista{}, 5000},
		"importada":   {retirada.Vista{Empezada: true, Envios: 40}, 40},
		"estrenada":   {retirada.Vista{Empezada: true, Reducida: true, Envios: 40}, 2},
	} {
		api := (&API{privateSource: &sinTerminarFixture{}}).WithRetirada(&vistaFija{vista: tc.vista})
		w := pedirSinTerminar(t, api, mailHTTPSourceEpoch, nil)
		var got model.EnviosSinTerminar
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Validate(mailHTTPSourceEpoch) != nil || got.Total != tc.quiero || len(got.IDs) != 2 {
			t.Errorf("%s: %d; quiero %d (%v)", nombre, got.Total, tc.quiero, err)
		}
	}
	api := (&API{privateSource: &sinTerminarFixture{}}).WithRetirada(&vistaFija{err: retirada.ErrSinDrive})
	if w := pedirSinTerminar(t, api, mailHTTPSourceEpoch, nil); w.Code != http.StatusServiceUnavailable {
		t.Errorf("sin Drive: %d", w.Code)
	}
}

// Drive pregunta por las retenciones de Mail con el secreto, desde dentro, y solo recibe
// un sí o un no; sin poder mirarlo, un fallo.
//
// VISTO EN ROJO (2026-12-22), montada con SecretoInterno en vez de SoloDesdeDentro: «por
// el Ingress: 200».
func TestRetencionSoloDesdeDentro(t *testing.T) {
	fc := &fakeCompliance{retenido: map[string]bool{"acme/ana": true}}
	a := newAPI(&fakeStore{}, nil, nil)
	a.compliance, a.cfg.HubInternalSecret = fc, "s3creto"
	r := chi.NewRouter()
	a.Mount(r, nil)
	pedir := func(secreto, cuerpo string, cambiar func(*http.Request)) (int, string) {
		req := httptest.NewRequest(http.MethodPost, RutaRetencion, strings.NewReader(cuerpo))
		req.Header.Set("Authorization", "Bearer "+secreto)
		if cambiar != nil {
			cambiar(req)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code, strings.TrimSpace(w.Body.String())
	}
	const ana, bea = `{"tenant":"acme","subject":"ana"}`, `{"tenant":"acme","subject":"bea"}`
	if c, b := pedir("s3creto", ana, nil); c != http.StatusOK || b != `{"held":true}` {
		t.Fatalf("retenida: %d %s", c, b)
	}
	if c, b := pedir("s3creto", bea, nil); c != http.StatusOK || b != `{"held":false}` {
		t.Fatalf("sin retener: %d %s", c, b)
	}
	if c, _ := pedir("otro", ana, nil); c != http.StatusUnauthorized {
		t.Fatalf("con otro secreto: %d", c)
	}
	if c, _ := pedir("s3creto", ana, func(r *http.Request) { r.Header.Set("X-Forwarded-For", "203.0.113.7") }); c != http.StatusNotFound {
		t.Fatalf("por el Ingress: %d", c)
	}
	for _, malo := range []string{`{}`, `{"tenant":"acme"}`, `{"tenant":"NO VALE","subject":"ana"}`} {
		if c, _ := pedir("s3creto", malo, nil); c != http.StatusBadRequest {
			t.Fatalf("%s: %d", malo, c)
		}
	}
	fc.retenidoErr = errors.New("base caída")
	if c, _ := pedir("s3creto", bea, nil); c != http.StatusServiceUnavailable {
		t.Fatalf("sin poder mirarlo: %d", c)
	}
}
