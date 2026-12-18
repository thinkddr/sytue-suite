// SPDX-License-Identifier: Apache-2.0
package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRouteTimeoutKeepsDefaultAndCallerCancellation(t *testing.T) {
	r := NewRouter(RouterOptions{
		RequestTimeout: time.Minute,
		RequestTimeoutFor: func(r *http.Request) time.Duration {
			if r.URL.Path == "/onboarding" {
				return 2 * time.Minute
			}
			return -1 // An accidental negative override cannot remove the default.
		},
	})
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		deadline, ok := req.Context().Deadline()
		if !ok {
			t.Error("request has no deadline")
		}
		want := time.Minute
		if req.URL.Path == "/onboarding" {
			want *= 2
		}
		if remaining := time.Until(deadline); remaining < want-time.Second || remaining > want {
			t.Errorf("%s deadline = %s, want %s", req.URL.Path, remaining, want)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	for _, path := range []string{"/ordinary", "/onboarding"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		if rec.Code != http.StatusNoContent {
			t.Fatalf("%s: %d", path, rec.Code)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/onboarding", http.NoBody).WithContext(ctx)
	requestTimeout(time.Minute, func(*http.Request) time.Duration { return 2 * time.Minute })(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
		if req.Context().Err() != context.Canceled {
			t.Error("onboarding lost caller cancellation")
		}
	})).ServeHTTP(httptest.NewRecorder(), req)
}

// Un plazo ampliado por ruta tiene que llegar al cliente: el WriteTimeout del
// servidor cerraba la conexión antes, y la respuesta se perdía aunque el handler
// tuviera tiempo de sobra. Pasaba con el informe de fusión (segunda revisión de D2).
//
// VISTO EN ROJO (2026-12-07): sin ampliar el plazo de escritura, el cliente recibía
// EOF en la ruta larga.
func TestRouteTimeoutAlsoExtendsTheWriteDeadline(t *testing.T) {
	r := NewRouter(RouterOptions{
		RequestTimeout: 100 * time.Millisecond,
		RequestTimeoutFor: func(r *http.Request) time.Duration {
			if r.URL.Path == "/informe" {
				return 5 * time.Second
			}
			return 0
		},
	})
	r.Get("/informe", func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(400 * time.Millisecond)
		_, _ = w.Write([]byte("informe"))
	})
	srv := httptest.NewUnstartedServer(r)
	srv.Config.WriteTimeout = 200 * time.Millisecond
	srv.Start()
	defer srv.Close()
	res, err := srv.Client().Get(srv.URL + "/informe")
	if err != nil {
		t.Fatalf("la respuesta larga se cortó en el WriteTimeout del servidor: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
}
