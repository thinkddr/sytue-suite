// SPDX-License-Identifier: Apache-2.0
package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// rutasPost son las rutas POST de un router, ordenadas.
func rutasPost(t *testing.T, router chi.Routes) []string {
	t.Helper()
	var out []string
	if err := chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method == http.MethodPost {
			out = append(out, route)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

// cuerpoQueCuenta dice si alguien leyó la petición.
type cuerpoQueCuenta struct {
	*strings.Reader
	lecturas int
}

func (c *cuerpoQueCuenta) Read(p []byte) (int, error) { c.lecturas++; return c.Reader.Read(p) }

// Retirar la entrada privada de un producto (el Hub, ADR 0091) cierra cada ruta de
// aparato que abre Mount, sacadas de la misma lista: una ruta nueva en Mount no se
// queda abierta en el producto retirado. Cada una contesta 410
// private_storage_matrix_retired sin leer el cuerpo.
//
// VISTO EN ROJO (2026-12-06), con cada inversión por separado:
//   - sin montar nada: «las rutas retiradas no son las de Mount: [] contra
//     [/private-storage/ingress/apply /private-storage/ingress/body …]»;
//   - montando los manejadores de Mount: «una ruta de la entrada retirada sigue
//     abierta /private-storage/ingress/apply 401 {"error":{"code":"unauthorized",…}} 0».
func TestMountPrivateIngressRetiredCierraCadaRutaDeMount(t *testing.T) {
	abiertas := chi.NewRouter()
	NewPrivateIngressHandlers(PrivateIngressHTTPConfig{}).Mount(abiertas)
	retiradas := chi.NewRouter()
	MountPrivateIngressRetired(retiradas)
	quiero, tengo := rutasPost(t, abiertas), rutasPost(t, retiradas)
	if len(quiero) == 0 || !slices.Equal(tengo, quiero) {
		t.Fatalf("las rutas retiradas no son las de Mount: %v contra %v", tengo, quiero)
	}
	for _, ruta := range tengo {
		cuerpo := &cuerpoQueCuenta{Reader: strings.NewReader(`{"epoch":"12345678-1234-1234-1234-123456789abc","limit":1}`)}
		w := httptest.NewRecorder()
		retiradas.ServeHTTP(w, httptest.NewRequest(http.MethodPost, ruta, cuerpo))
		var envelope struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if w.Code != http.StatusGone || json.Unmarshal(w.Body.Bytes(), &envelope) != nil || envelope.Error.Code != "private_storage_matrix_retired" || w.Header().Get("Cache-Control") != "no-store" || cuerpo.lecturas != 0 {
			t.Fatal("una ruta de la entrada retirada sigue abierta", ruta, w.Code, w.Body.String(), cuerpo.lecturas)
		}
	}
}
