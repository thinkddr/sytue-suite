// SPDX-License-Identifier: Apache-2.0
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func TestSoltarFuentePrivadaPideLaEpocaVistaConConfirmacion(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "notes"}
	const epoch = "12345678-1234-4234-8234-123456789abc"
	now := time.Now()
	mode, answer, code := "frozen", http.StatusOK, ""
	var released []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if storage.ValidateRequestScope(r.Header, scope) != nil {
			t.Errorf("sin ámbito: %s %s", r.Method, r.URL.Path)
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/private-storage/migration":
			state := storage.LegacyMigrationState{Scope: scope, Mode: mode}
			if mode != "legacy" {
				state.Epoch, state.StartedAt, state.Rows = epoch, &now, 3
			}
			_ = json.NewEncoder(w).Encode(state)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/private-storage/migration/release":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			released = append(released, body)
			switch answer {
			case http.StatusUnauthorized:
				w.WriteHeader(answer)
				_, _ = w.Write([]byte(`{"error":{"code":"insufficient_user_authentication"}}`))
			case http.StatusConflict:
				w.WriteHeader(answer)
				_, _ = w.Write([]byte(`{"error":{"code":"private_storage_release_stale"}}`))
			case http.StatusServiceUnavailable:
				w.WriteHeader(answer)
				_, _ = w.Write([]byte(`{"error":{"code":"` + code + `"}}`))
			default:
				_, _ = w.Write([]byte(`{"mode":"legacy","released_epoch":"` + epoch + `"}`))
			}
		default:
			t.Errorf("petición %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	answer = http.StatusUnauthorized
	if err := SoltarFuentePrivada(t.Context(), server.URL, nil, scope, epoch); !errors.Is(err, ErrReautenticacion) {
		t.Fatal("sin reautenticación:", err)
	}
	answer = http.StatusConflict
	if err := SoltarFuentePrivada(t.Context(), server.URL, nil, scope, epoch); !errors.Is(err, ErrFuenteCambiada) {
		t.Fatal("época vieja:", err)
	}
	// Una fusión tiene cerrada la organización: su propio error, que la app dice como
	// «se está fusionando», no como un fallo. Otro 503 sigue siendo el fallo de siempre.
	// VISTO EN ROJO (2026-12-13) sin traducir el 503: «fusión en curso: HTTP 503
	// Service Unavailable en …/api/v1/private-storage/migration/release»; y tomando
	// cualquier 503 por una fusión: «un 503 cualquiera no es una fusión: api: se está
	// fusionando la organización».
	answer, code = http.StatusServiceUnavailable, "private_storage_admission_closed"
	if err := SoltarFuentePrivada(t.Context(), server.URL, nil, scope, epoch); !errors.Is(err, ErrFusionEnCurso) {
		t.Fatal("fusión en curso:", err)
	}
	answer, code = http.StatusServiceUnavailable, "unavailable"
	if err := SoltarFuentePrivada(t.Context(), server.URL, nil, scope, epoch); err == nil || errors.Is(err, ErrFusionEnCurso) {
		t.Fatal("un 503 cualquiera no es una fusión:", err)
	}
	answer = http.StatusOK
	if err := SoltarFuentePrivada(t.Context(), server.URL, nil, scope, epoch); err != nil {
		t.Fatal(err)
	}
	last := released[len(released)-1]
	if last["epoch"] != epoch || last["discard_private_writes"] != true {
		t.Fatal("cuerpo", last)
	}
	mode = "legacy"
	before := len(released)
	if err := SoltarFuentePrivada(t.Context(), server.URL, nil, scope, epoch); err != nil || len(released) != before {
		t.Fatal("una fuente legacy no se suelta", err)
	}
	if err := SoltarFuentePrivada(t.Context(), server.URL, nil, scope, "no-es-una-época"); !errors.Is(err, storage.ErrRecord) || len(released) != before {
		t.Fatal("una época vista que no es una época no se manda", err)
	}
}

// Se suelta la época que la persona vio, no la que haya cuando se pide. Si mientras
// tanto otro dispositivo soltó esa época y empezó otra (y escribe en ella), soltar la
// nueva perdía lo escrito sin que nadie lo hubiera visto: ahora no se pide nada, ni
// siquiera la identificación reciente, y quien llama vuelve a mirar. Lo mismo si se vio
// en `legacy` y ya está congelada.
//
// VISTO EN ROJO (2026-12-06): sin comparar la época leída con la vista, «otra época»
// daba «soltó [map[discard_private_writes:true epoch:6ba7b810-9dad-41d1-80b4-00c04fd430c8]]
// sin que nadie la viera (<nil>)».
func TestSoltarFuentePrivadaNoSueltaUnaEpocaQueNoSeVio(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	const vista = "12345678-1234-4234-8234-123456789abc"
	const otra = "6ba7b810-9dad-41d1-80b4-00c04fd430c8"
	now := time.Now()
	var released []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/private-storage/migration":
			_ = json.NewEncoder(w).Encode(storage.LegacyMigrationState{Scope: scope, Mode: "private", Epoch: otra, StartedAt: &now, Rows: 3})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/private-storage/migration/release":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			released = append(released, body)
			_, _ = w.Write([]byte(`{"mode":"legacy","released_epoch":"` + otra + `"}`))
		default:
			t.Errorf("petición %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()
	for nombre, v := range map[string]string{"otra época": vista, "vista en legacy": ""} {
		if err := SoltarFuentePrivada(t.Context(), server.URL, nil, scope, v); !errors.Is(err, ErrFuenteCambiada) || len(released) != 0 {
			t.Fatalf("%s: soltó %v sin que nadie la viera (%v)", nombre, released, err)
		}
	}
	state, err := FuentePrivada(t.Context(), server.URL, nil, scope)
	if err != nil || state.Mode != "private" || state.Epoch != otra {
		t.Fatalf("FuentePrivada = %+v, %v", state, err)
	}
}
