// SPDX-License-Identifier: Apache-2.0
package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/syphotos/internal/store"
)

// photoPrivateSource es lo que queda de la fuente retenida de Photos para quien ya
// la congeló: el modo, el plan aceptado y las filas y la fuente de la instantánea.
// Soltarla está en server.go (montarSoltarFuente).
//
// Las lecturas no son solo para terminar una copia: una app nativa antigua de
// Photos (de la v3.28 a la v4.0.26) abre su copia ya hecha en Matrix pidiendo el
// modo y el plan aceptado (PlannedSource.State lo pide en cuanto el modo no es
// legacy, al abrir y en cada refresco). Y esa app no tiene «Soltar». Si el plan
// contestara 410, su Photos dejaría de abrir en el momento del despliegue, y solo
// podría salir por la web o actualizando. Nada de esto escribe: la fuente sigue
// congelada hasta que la persona la suelte.
//
// Lo que escribía camino de la congelación (el preflight, aceptar el plan y el
// comienzo) y las lecturas del inventario del preflight contestan 410 (ADR 0091).
type photoPrivateSource interface {
	httpx.PrivateSourcePort
	PlanRouting(context.Context, storage.Scope) (model.SourcePlanRouting, error)
}

type photoSourceHandlers struct {
	guard *httpx.PrivateSourceHandlers
	port  photoPrivateSource
}

func photoSourceError(err error) *httpx.Error {
	switch {
	case errors.Is(err, pg.ErrPrivateStorageScope):
		return httpx.ErrConflict.WithCode("storage_identity_changed")
	case errors.Is(err, store.ErrPrivateSource), errors.Is(err, pg.ErrPrivateSnapshotEpoch):
		return httpx.ErrConflict.WithCode("private_storage_snapshot_changed")
	case errors.Is(err, model.ErrSnapshot), errors.Is(err, model.ErrShared):
		return httpx.ErrConflict.WithCode("private_photos_source_incompatible")
	default:
		return httpx.ErrInternal
	}
}

func mountPhotosPrivateSource(api chi.Router, source photoPrivateSource) {
	// Una interfaz nil sigue siendo nil al convertirla: sin fuente, el guardián
	// contesta 503.
	guard, err := httpx.NewPrivateSourceHandlers(httpx.PrivateSourceHTTPConfig{
		Product: "photos", Port: source, MaxBodyBytes: storage.MaxFileBytes,
		Kind:     func(kind string) bool { return kind == "variant" || model.SourceKind(kind) },
		MapError: photoSourceError,
		Identity: func(ctx context.Context) (httpx.PrivateSourceIdentity, bool) {
			claims, ok := authn.FromContext(ctx)
			return httpx.PrivateSourceIdentity{Tenant: claims.Tenant, Subject: claims.Subject, Delegado: claims.Delegado}, ok
		},
	})
	if err != nil {
		panic(err)
	}
	h := photoSourceHandlers{guard: guard, port: source}
	api.Get("/private-storage/migration", guard.State)
	api.Get("/private-storage/migration/{epoch}/rows", guard.Page)
	api.Get("/private-storage/migration/{epoch}/source/{kind}/{source}", guard.Body)
	api.Get("/private-storage/plan", h.routing)
	// Congelar la fuente, y lo que la preparaba (el preflight y aceptar el plan en
	// Matrix), solo lo pedía el importador de las apps nativas antiguas (ADR 0091):
	// ya no se acepta. El preflight y el plan escribían con la fuente aún en legacy y
	// solo servían para llegar al comienzo; sin él no llevan a ningún sitio.
	for _, retired := range []string{"/private-storage/migration", "/private-storage/preflight", "/private-storage/preflight/paged", "/private-storage/plan"} {
		api.Post(retired, httpx.PrivateStorageMatrixRetired)
	}
	// El inventario del preflight solo se lee con el ticket que daba
	// POST /private-storage/preflight/paged, y solo para aceptar el plan después:
	// los dos contestan 410, así que estas lecturas ya no llevan a ningún sitio. Una
	// app antigua con la fuente congelada no las pide: encuentra su plan aceptado
	// en GET /private-storage/plan y termina en el dispositivo. El inventario sigue
	// en el almacén: el de la época congelada se borra al soltar (migración 0019) y
	// el de las épocas abandonadas antes de aceptarse, cuando se retire (fase C3).
	for _, retired := range []string{
		"/private-storage/preflight/{epoch}/{ticket}/rows",
		"/private-storage/preflight/{epoch}/{ticket}/source/{kind}/{source}",
	} {
		api.Get(retired, httpx.PrivateStorageMatrixRetired)
	}
}

func photoControlFailure(w http.ResponseWriter, r *http.Request, err error) {
	failure := photoSourceError(err)
	// Keep legacy data, object keys and provider error text out of API failures.
	httpx.Fail(w, r, httpx.NewError(failure.Status, failure.Code, http.StatusText(failure.Status)))
}

func (h photoSourceHandlers) routing(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.guard.AuthenticatedScope(w, r)
	if !ok {
		return
	}
	value, err := h.port.PlanRouting(r.Context(), scope)
	if err != nil {
		photoControlFailure(w, r, err)
		return
	}
	if value.Validate(scope) != nil {
		httpx.Fail(w, r, httpx.ErrInternal)
		return
	}
	httpx.JSON(w, r, http.StatusOK, value)
}
