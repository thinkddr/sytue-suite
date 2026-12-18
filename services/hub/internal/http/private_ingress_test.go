// SPDX-License-Identifier: Apache-2.0
package hubhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/auditlog"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// La entrada privada de avisos del Hub está retirada (ADR 0091). Confirmar una
// entrega borraba la copia del aviso en el servidor, y al soltar la fuente ese
// aviso ya no volvía: solo quedaba en el Matrix de una app antigua. Ahora cada
// ruta de aparato (las de Mail y Calendar, sacadas de la misma lista) se monta
// siempre en /api/v1 y contesta 410 private_storage_matrix_retired, con la
// identidad y el ámbito en regla y una petición de pendientes válida.
//
// VISTO EN ROJO (2026-12-06), antes del corte:
//   - con Deps sin cola, como en las pruebas: «el Hub no monta la ruta de aparato
//     /api/v1/private-storage/ingress/apply»;
//   - con la cola montada, como en producción: «la entrada del Hub sigue abierta
//     /api/v1/private-storage/ingress/pending 500
//     {"error":{"code":"private_ingress_invalid_response",…}} y llegó a la cola 1 veces».
func TestHubPrivateIngressRetirada(t *testing.T) {
	router, ok := NewRouter(Deps{Traza: auditlog.NuevoRegistro(nil, nil)}).(chi.Routes)
	if !ok {
		t.Fatal("el router no es un chi.Routes")
	}
	montadas := map[string]http.Handler{}
	if err := chi.Walk(router, func(method, route string, handler http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method == http.MethodPost {
			montadas[route] = handler
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	referencia := chi.NewRouter()
	httpx.NewPrivateIngressHandlers(httpx.PrivateIngressHTTPConfig{}).Mount(referencia)
	var rutas []string
	if err := chi.Walk(referencia, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		rutas = append(rutas, "/api/v1"+route)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(rutas)
	if len(rutas) == 0 {
		t.Fatal("la entrada compartida no tiene rutas")
	}
	for _, ruta := range rutas {
		handler, ok := montadas[ruta]
		if !ok {
			t.Fatal("el Hub no monta la ruta de aparato", ruta)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, hubIngressRequest(t, ruta))
		if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), `"private_storage_matrix_retired"`) {
			t.Fatal("la entrada del Hub sigue abierta", ruta, w.Code, w.Body.String())
		}
	}
}

func hubIngressRequest(t *testing.T, ruta string) *http.Request {
	t.Helper()
	ctx := authn.Into(tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"}), authn.Claims{Tenant: "acme", Subject: "alice"})
	r := httptest.NewRequest(http.MethodPost, ruta, strings.NewReader(`{"epoch":"12345678-1234-1234-1234-123456789abc","limit":1}`)).WithContext(ctx)
	header, err := storage.EncodeScopeHeader(hubSourceScope)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set(storage.ScopeHeader, header)
	return r
}
