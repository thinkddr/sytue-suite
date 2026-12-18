// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendarhttp

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
)

// Calendar ya no monta su entrada privada cifrada (ADR 0091): nunca tuvo productor
// —solo el Hub y Mail encolan con pg.PlanPrivateIngress—, nunca tuvo cliente
// —Calendars.PrivateIngress() no lo llama nadie, y la web solo genera mail.ingress.*—
// y su comienzo siempre se negó, así que no hubo época que recibir. Lo único que
// hacía montada era dejar inscribir en `legacy` claves de ingesta que no servían
// para nada.
//
// Se mira en el ENRUTADO, sin ejecutar nada: con el router entero una petición sin
// token se queda en el 401 de RequireAuth antes de llegar al enrutado de /api/v1, y
// firmar un token de prueba obligaría a copiar aquí la plomería de authn. Que una
// ruta no case con ningún método es el 404 que verá quien la pida autenticado.
//
// La lista de rutas no se copia: se pide a httpx montándola en un router aparte, así
// que una ruta que httpx añada mañana también entra en la comprobación.
//
// VISTO EN ROJO (2026-12-06): «Calendar sigue montando su entrada privada: [POST
// /api/v1/private-storage/ingress/apply POST /api/v1/private-storage/ingress/body POST
// /api/v1/private-storage/ingress/challenge POST /api/v1/private-storage/ingress/enrollment
// POST /api/v1/private-storage/ingress/handoff/body POST
// /api/v1/private-storage/ingress/inspect POST /api/v1/private-storage/ingress/pending POST
// /api/v1/private-storage/ingress/revalidate]».
func TestCalendarYaNoMontaLaEntradaPrivada(t *testing.T) {
	ingreso := chi.NewRouter()
	httpx.NewPrivateIngressHandlers(httpx.PrivateIngressHTTPConfig{}).Mount(ingreso)
	type ruta struct{ metodo, patron string }
	var deIngreso []ruta
	_ = chi.Walk(ingreso, func(metodo, patron string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		deIngreso = append(deIngreso, ruta{metodo, "/api/v1" + patron})
		return nil
	})
	if len(deIngreso) == 0 {
		t.Fatal("httpx ya no monta ninguna ruta de entrada privada: esta prueba no comprueba nada, hay que reescribirla")
	}

	calendar, ok := NewRouter(Deps{}).(chi.Router)
	if !ok {
		t.Fatal("NewRouter ya no devuelve un router de chi: esta prueba mira el enrutado, hay que reescribirla")
	}
	// Lo que se queda: leer el modo de la fuente. Si esto no casara, el router
	// estaría roto y el resto de la prueba saldría en verde por accidente.
	if !calendar.Match(chi.NewRouteContext(), http.MethodGet, "/api/v1/private-storage/migration") {
		t.Fatal("Calendar dejó de montar la lectura del modo de su fuente, que se queda")
	}

	montadas := map[string]bool{}
	for _, r := range deIngreso {
		if calendar.Match(chi.NewRouteContext(), r.metodo, r.patron) {
			montadas[r.metodo+" "+r.patron] = true
		}
	}
	// Ni con otro método: una ruta que casara con otro daría 405, no 404.
	_ = chi.Walk(calendar, func(metodo, patron string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(patron, "/api/v1/private-storage/ingress/") {
			montadas[metodo+" "+patron] = true
		}
		return nil
	})
	if len(montadas) > 0 {
		t.Fatalf("Calendar sigue montando su entrada privada: %v", slices.Sorted(maps.Keys(montadas)))
	}
}
