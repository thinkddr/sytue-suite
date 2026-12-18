// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package chathttp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/service"
)

// vallaCerrada es el servicio mientras una fusión tiene cerrada la organización:
// cada escritura en una tabla matrix_* bajo la valla de admisión (Rooms 0069 a
// 0081) sale con el PST03 de scope_admission_v1.sql, tal cual o envuelto. Las
// rutas de almacenamiento ya devuelven su error en productoRetirado; falta la de
// abrir Rooms.
type vallaCerrada struct{ productoRetirado }

func (f *vallaCerrada) BootstrapMatrix(context.Context, string, string) (service.MatrixBootstrap, error) {
	return service.MatrixBootstrap{}, f.err
}

// Abrir Rooms la primera vez anota la sala de borradores (matrix_draft_rooms); el
// arranque de un producto, su sala (matrix_storage_rooms); y leer la autoridad de
// la bóveda del correo puede escribir el traspaso (matrix_storage_vault_handovers).
// Las tres tablas están bajo la valla, y las tres rutas son de la persona, no de
// otro servicio. Con la organización cerrada por una fusión no ha fallado nada:
// basta con esperar, y se contesta el mismo 503 que Drive y Mail, que las apps ya
// enseñan sin tono de error.
//
// VISTO EN ROJO (2026-12-14): sin el caso en toAPIError, «GET /matrix/bootstrap: 500
// {"error":{"code":"internal",...}}», y el mismo 500 en el arranque de Mail y en la
// autoridad de Mail, con el PST03 tal cual y envuelto.
func TestEscribirBajoLaVallaDuranteUnaFusionEsEsperar(t *testing.T) {
	cerrada := &pgconn.PgError{Code: "PST03", Message: "scope admission closed or retired"}
	for _, err := range []error{cerrada, fmt.Errorf("rooms: anotar la sala: %w", cerrada)} {
		f := &vallaCerrada{productoRetirado{err: err}}
		comprobar := func(nombre string, res *httptest.ResponseRecorder) {
			t.Helper()
			if res.Code != http.StatusServiceUnavailable || !strings.Contains(res.Body.String(), `"code":"private_storage_admission_closed"`) {
				t.Errorf("%v: %s: %d %s; quiero 503 private_storage_admission_closed", err, nombre, res.Code, res.Body.String())
			}
		}

		borradores := httptest.NewRecorder()
		(&Handlers{svc: f}).MatrixBootstrap(borradores, req(http.MethodGet, "/matrix/bootstrap", "", claims(), nil))
		comprobar("GET /matrix/bootstrap", borradores)

		arranque := httptest.NewRecorder()
		(&Handlers{svc: f}).MatrixStorageBootstrap(arranque, req(http.MethodGet, "/matrix/storage/bootstrap?product=mail", "", claims(), nil))
		comprobar("GET /matrix/storage/bootstrap?product=mail", arranque)

		router := chi.NewRouter()
		router.Get("/matrix/storage/{product}/authority", storageAuthorityHandlers{svc: f}.get)
		identity := claims()
		identity.Subject, identity.Tenant = "owner", "acme"
		pedido := req(http.MethodGet, "/matrix/storage/mail/authority", "", identity, nil)
		pedido = pedido.WithContext(tenancy.Into(pedido.Context(), tenancy.Tenant{Slug: "acme"}))
		pin, errPin := storage.EncodeScopeHeader(storage.Scope{Tenant: "acme", Subject: "owner", Product: "mail"})
		if errPin != nil {
			t.Fatal(errPin)
		}
		pedido.Header.Set(storage.ScopeHeader, pin)
		autoridad := httptest.NewRecorder()
		router.ServeHTTP(autoridad, pedido)
		comprobar("GET /matrix/storage/mail/authority", autoridad)
	}
}

// Los demás PST03 de la valla (historia, pareja, generación) no son una fusión en
// curso de la que esperar a que acabe: siguen siendo un fallo interno.
//
// VISTO EN ROJO (2026-12-14): traduciendo cualquier PST03 a la fusión en curso
// (`failure.Code == "PST03"` en vez de pg.IsPrivateStorageAdmissionClosed), «scope
// admission pair mismatch» salía como 503 private_storage_admission_closed.
func TestOtraVallaDeRoomsSigueSiendoUnFallo(t *testing.T) {
	var got *httpx.Error
	if !errors.As(toAPIError(&pgconn.PgError{Code: "PST03", Message: "scope admission pair mismatch"}), &got) || got.Status != http.StatusInternalServerError {
		t.Fatalf("otra valla: %+v; quiero 500", got)
	}
}
