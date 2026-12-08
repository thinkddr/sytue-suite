// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package chathttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/service"
)

// productoRetirado es el servicio cuando el producto dejó Matrix (ADR 0091).
type productoRetirado struct {
	fakeService
	err error
}

func (f *productoRetirado) BootstrapMatrixStorageForIdentity(context.Context, string, string, storage.IdentityVersion) (service.MatrixBootstrap, error) {
	return service.MatrixBootstrap{}, f.err
}

func (f *productoRetirado) MatrixStorageAuthority(context.Context, string, string) (matrixproof.Authority, error) {
	return matrixproof.Authority{}, f.err
}

func (f *productoRetirado) MatrixRootChallenge(context.Context, string, string, string, storage.PublicationTarget) (matrixproof.RootChallenge, error) {
	return matrixproof.RootChallenge{}, f.err
}

func (f *productoRetirado) MatrixRootChangeChallenge(context.Context, string, string, string, string, storage.PublicationTarget) (matrixproof.RootChallenge, error) {
	return matrixproof.RootChallenge{}, f.err
}

func (f *productoRetirado) ConfirmMatrixRoot(context.Context, string, string, matrixproof.SignedAction) (matrixproof.Authority, error) {
	return matrixproof.Authority{}, f.err
}

func (f *productoRetirado) VerifyMatrixStorageAction(context.Context, string, string, matrixproof.Action, matrixproof.SignedAction) (matrixproof.Authorization, error) {
	return matrixproof.Authorization{}, f.err
}

func (f *productoRetirado) VerifyMatrixStorageReceipt(context.Context, string, string, storage.PublicationTarget, storage.Reference) error {
	return f.err
}

func (f *productoRetirado) MatrixStorageMigration(context.Context, string, string) (storage.IdentityCutoverState, error) {
	return storage.IdentityCutoverState{}, f.err
}

func (f *productoRetirado) StartMatrixNativeForConsumer(context.Context, string, string, string, string, string, storage.IdentityVersion) (service.MatrixNativeStart, error) {
	return service.MatrixNativeStart{}, f.err
}

// Un producto que dejó Matrix recibe el 410 `private_storage_matrix_retired`, el
// mismo que el comienzo de la copia en los servicios de registros: la operación ya
// no existe y reintentar no sirve. Vale para la app (autoridad, arranque) y para
// las rutas internas: en el recibo del Hub, cualquier cosa que no sea 204 deja el
// aviso en el servidor. La retirada de Mail por la bóveda sigue con su 409.
//
// VISTO EN ROJO (2026-12-06): «GET /matrix/storage/calendar/authority: 500
// {"error":{"code":"internal","message":"Internal server error."}}», y el mismo 500
// en el arranque de drive, el login nativo de notes, el corte de calendar y el
// recibo interno del Hub.
func TestProductoRetiradoContesta410(t *testing.T) {
	f := &productoRetirado{err: domain.ErrMatrixStorageProductRetired}
	comprobar := func(nombre string, res *httptest.ResponseRecorder) {
		t.Helper()
		if res.Code != http.StatusGone || !strings.Contains(res.Body.String(), `"code":"private_storage_matrix_retired"`) {
			t.Errorf("%s: %d %s", nombre, res.Code, res.Body.String())
		}
	}

	autoridad := func(product string, svc storageAuthorityService) *httptest.ResponseRecorder {
		router := chi.NewRouter()
		router.Get("/matrix/storage/{product}/authority", storageAuthorityHandlers{svc: svc}.get)
		identity := claims()
		identity.Subject, identity.Tenant = "owner", "acme"
		request := req(http.MethodGet, "/matrix/storage/"+product+"/authority", "", identity, nil)
		request = request.WithContext(tenancy.Into(request.Context(), tenancy.Tenant{Slug: "acme"}))
		header, err := storage.EncodeScopeHeader(storage.Scope{Tenant: "acme", Subject: "owner", Product: product})
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set(storage.ScopeHeader, header)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	comprobar("GET /matrix/storage/calendar/authority", autoridad("calendar", f))

	arranque := httptest.NewRecorder()
	(&Handlers{svc: f}).MatrixStorageBootstrap(arranque, req(http.MethodGet, "/matrix/storage/bootstrap?product=drive", "", claims(), nil))
	comprobar("GET /matrix/storage/bootstrap?product=drive", arranque)

	nativo := httptest.NewRecorder()
	(&Handlers{svc: f}).MatrixNativeStart(nativo, req(http.MethodPost, "/matrix/native/start", `{"product":"notes","identity_version":2}`, claims(), nil))
	comprobar("POST /matrix/native/start (notes)", nativo)

	corte := httptest.NewRecorder()
	pedido := req(http.MethodGet, "/matrix/storage/calendar/migration", "", claims(), map[string]string{"product": "calendar"})
	pedido = pedido.WithContext(tenancy.Into(pedido.Context(), tenancy.Tenant{Slug: "acme"}))
	pin, err := storage.EncodeScopeHeader(storage.Scope{Tenant: "acme", Subject: claims().Subject, Product: "calendar"})
	if err != nil {
		t.Fatal(err)
	}
	pedido.Header.Set(storage.ScopeHeader, pin)
	(&Handlers{svc: f}).MatrixStorageMigration(corte, pedido)
	comprobar("GET /matrix/storage/calendar/migration", corte)

	recibo := httptest.NewRecorder()
	cuerpo := `{"scope":{"tenant":"acme","subject":"owner","product":"hub"},"target":{"room_id":"!privada:matrix.test","device_id":"DISPOSITIVO"},"receipt":{"room_id":"!privada:matrix.test","event_id":"$evento"}}`
	storageAuthorityHandlers{svc: f}.receiptInternal(recibo, req(http.MethodPost, "/internal/storage-authority/receipt", cuerpo, nil, nil))
	comprobar("POST /internal/storage-authority/receipt (hub)", recibo)

	// La retirada de Mail por la bóveda (ADR 0087) no cambia: 409 con su mensaje.
	mail := autoridad("mail", &productoRetirado{err: domain.ErrMatrixStorageRetired})
	if mail.Code != http.StatusConflict || !strings.Contains(mail.Body.String(), `"code":"storage_matrix_retired"`) || !strings.Contains(mail.Body.String(), "Mail no longer opens") {
		t.Errorf("la retirada de Mail cambió: %d %s", mail.Code, mail.Body.String())
	}
}
