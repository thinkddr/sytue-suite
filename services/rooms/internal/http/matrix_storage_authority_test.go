// SPDX-License-Identifier: Apache-2.0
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

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/config"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

type authorityServiceFixture struct {
	calls int
	scope storage.Scope
}

func (f *authorityServiceFixture) MatrixStorageAuthority(_ context.Context, actor, product string) (matrixproof.Authority, error) {
	f.calls++
	f.scope = storage.Scope{Tenant: "acme", Subject: actor, Product: product}
	return matrixproof.Authority{Version: 1, Scope: f.scope}, nil
}

func (f *authorityServiceFixture) MatrixRootChallenge(_ context.Context, actor, product, _ string, _ storage.PublicationTarget) (matrixproof.RootChallenge, error) {
	f.calls++
	f.scope = storage.Scope{Tenant: "acme", Subject: actor, Product: product}
	return matrixproof.RootChallenge{}, nil
}

func (f *authorityServiceFixture) MatrixRootChangeChallenge(context.Context, string, string, string, string, storage.PublicationTarget) (matrixproof.RootChallenge, error) {
	f.calls++
	return matrixproof.RootChallenge{}, nil
}

func (f *authorityServiceFixture) ConfirmMatrixRoot(_ context.Context, _, _ string, _ matrixproof.SignedAction) (matrixproof.Authority, error) {
	f.calls++
	return matrixproof.Authority{}, nil
}

func (f *authorityServiceFixture) VerifyMatrixStorageAction(context.Context, string, string, matrixproof.Action, matrixproof.SignedAction) (matrixproof.Authorization, error) {
	f.calls++
	return matrixproof.Authorization{}, nil
}

// La retirada de Matrix del correo (ADR 0087, entrega 5) tiene su propio estado
// en la API, distinto de «cuenta nueva»: los clientes enseñan solo el traspaso.
func TestStorageAuthorityHTTPMatrixRetirada(t *testing.T) {
	cases := map[error]string{
		domain.ErrMatrixStorageRetired:                         "storage_matrix_retired",
		matrixproof.ErrRootEnrollment:                          "storage_root_enrollment_required",
		domain.ErrMatrixUnavailable:                            "encrypted_messaging_unavailable",
		fmt.Errorf("leer: %w", domain.ErrMatrixStorageRetired): "storage_matrix_retired",
	}
	for err, code := range cases {
		var failure *httpx.Error
		if !errors.As(authorityHTTPError(err), &failure) || failure.Code != code {
			t.Fatalf("%v: %+v, quería %s", err, failure, code)
		}
		if code == "storage_matrix_retired" && failure.Status != http.StatusConflict {
			t.Fatalf("la retirada no es un 409: %d", failure.Status)
		}
	}
}

// autoridadQueFalla es el servicio cuando la lectura de la autoridad falla.
type autoridadQueFalla struct {
	authorityServiceFixture
	err error
}

func (f *autoridadQueFalla) MatrixStorageAuthority(context.Context, string, string) (matrixproof.Authority, error) {
	return matrixproof.Authority{}, f.err
}

// Al leer la autoridad, «sin acceso» tiene su propio código, para que el cliente
// lo explique en vez de quedarse en la duda con «Reintentar»: Sytue ID no da la
// cuenta por activa en una organización activa (o hay una fusión de cuentas en
// curso). Una prueba que no verifica sigue siendo un 403 sin ese código: no es la
// cuenta.
//
// VISTO EN ROJO (2026-12-06): «chat: no eres miembro o tu rol no lo permite: 403
// {"error":{"code":"forbidden","message":"You do not have permission to perform
// this action."}}».
func TestStorageAuthorityHTTPSinAcceso(t *testing.T) {
	leer := func(err error) *httptest.ResponseRecorder {
		router := chi.NewRouter()
		router.Get("/matrix/storage/{product}/authority", storageAuthorityHandlers{svc: &autoridadQueFalla{err: err}}.get)
		identity := claims()
		identity.Subject, identity.Tenant = "owner", "acme"
		request := req(http.MethodGet, "/matrix/storage/mail/authority", "", identity, nil)
		request = request.WithContext(tenancy.Into(request.Context(), tenancy.Tenant{Slug: "acme"}))
		header, err := storage.EncodeScopeHeader(storage.Scope{Tenant: "acme", Subject: "owner", Product: "mail"})
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set(storage.ScopeHeader, header)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	for _, err := range []error{domain.ErrForbidden, domain.ErrMatrixIdentityDenied, fmt.Errorf("leer: %w", domain.ErrForbidden)} {
		response := leer(err)
		if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), `"code":"storage_access_denied"`) {
			t.Fatalf("%v: %d %s", err, response.Code, response.Body.String())
		}
	}
	if response := leer(matrixproof.ErrUnverified); response.Code != http.StatusForbidden || strings.Contains(response.Body.String(), "storage_access_denied") {
		t.Fatalf("una prueba que no verifica pasa por «sin acceso»: %d %s", response.Code, response.Body.String())
	}
}

func TestStorageAuthorityHTTPUsesVerifiedOwnerAndRejectsDelegation(t *testing.T) {
	for _, fault := range []string{"valid", "delegated", "missing", "foreign-header", "invalid-product"} {
		t.Run(fault, func(t *testing.T) {
			f := &authorityServiceFixture{}
			handler := storageAuthorityHandlers{svc: f}
			router := chi.NewRouter()
			router.Get("/matrix/storage/{product}/authority", handler.get)
			identity := claims()
			identity.Subject = "owner"
			identity.Tenant = "acme"
			path := "/matrix/storage/mail/authority"
			switch fault {
			case "delegated":
				identity.Delegado = true
			case "missing":
				identity = nil
			case "invalid-product":
				path = "/matrix/storage/unknown/authority"
			}
			request := req(http.MethodGet, path, "", identity, nil)
			request = request.WithContext(tenancy.Into(request.Context(), tenancy.Tenant{Slug: "acme"}))
			header, err := storage.EncodeScopeHeader(storage.Scope{Tenant: "acme", Subject: "owner", Product: "mail"})
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set(storage.ScopeHeader, header)
			if fault == "foreign-header" {
				scope := storage.Scope{Tenant: "acme", Subject: "other", Product: "mail"}
				header, err := storage.EncodeScopeHeader(scope)
				if err != nil {
					t.Fatal(err)
				}
				request.Header.Set(storage.ScopeHeader, header)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if fault == "valid" {
				if response.Code != http.StatusOK || f.calls != 1 || f.scope.Subject != "owner" || f.scope.Product != "mail" {
					t.Fatal("lost caller identity", response.Code, f.calls)
				}
			} else if response.Code < 400 || f.calls != 0 {
				t.Fatal("unverified identity reached authority", fault, response.Code, f.calls)
			}
			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("authority response can be cached")
			}
		})
	}
}

func TestInternalStorageAuthorityRouteRequiresExistingSharedSecret(t *testing.T) {
	for _, tc := range []struct {
		configured, auth string
		want             int
	}{{"", "", http.StatusNotFound}, {"synthetic-internal", "", http.StatusUnauthorized}, {"synthetic-internal", "Bearer wrong", http.StatusUnauthorized}, {"synthetic-internal", "Bearer synthetic-internal", http.StatusBadRequest}} {
		for _, path := range []string{"/internal/storage-authority/verify", "/internal/storage-authority/state", "/internal/storage-authority/receipt", "/internal/storage-authority/device-fence", "/internal/storage-authority/device-fence/state"} {
			router := NewRouter(Deps{Cfg: config.Config{InternalSecret: tc.configured}})
			request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
			request.Header.Set("Authorization", tc.auth)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.want {
				t.Fatal("internal authority gate", response.Code, tc.want)
			}
		}
	}
}
