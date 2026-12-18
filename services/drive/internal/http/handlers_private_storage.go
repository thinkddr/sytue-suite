// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type privateStorageService interface {
	PrivateStorageState(context.Context) (store.PrivateStorageState, error)
	BeginPrivateStorageMigration(context.Context, uuid.UUID) (store.PrivateStorageState, error)
	PrivateStorageSourcePage(context.Context, uuid.UUID, store.PrivateSourceCursor, int) (store.PrivateSourcePage, error)
	OpenPrivateStorageSource(context.Context, uuid.UUID, string, string) (store.PrivateSourceBlob, io.ReadCloser, error)
}

func privateStorageAPIError(err error) error {
	err = store.PrivateStorageError(err)
	switch {
	case errors.Is(err, domain.ErrPrivateStorageFrozen):
		return httpx.ErrConflict.WithCode("private_storage_migration_required").WithMessage("Use an E2E-capable client while private storage migration is running.")
	case errors.Is(err, domain.ErrPrivateStorageEpoch):
		return httpx.ErrConflict.WithCode("private_storage_snapshot_changed").WithMessage("The private storage snapshot does not match this migration.")
	default:
		return nil
	}
}

// colaboracionExenta son las escrituras que la puerta deja llegar aunque el Drive de
// quien llama esté en la bóveda (ADR 0091, D7): subir a lo que te comparten, pedir
// edición, concederla y rechazarla, y revocar un share propio. La app de Drive va
// siempre a la bóveda, así que sin esto quien la usa no podía colaborar ni dejar de
// compartir —una salida de privacidad cerrada—. Decide la BD: la valla por elemento
// (0047) deja pasar lo compartido y siempre la revocación, y lo capturado sin
// compartir sigue dando PST01 → 409 por cualquier ruta.
//
// Formas EXACTAS de las rutas de server.go, no prefijos: un prefijo aceptaría rutas
// que no son de nadie. Y sin ruta codificada (RawPath vacía), porque chi enruta por
// RawPath cuando la hay y la comprobación iría sobre otra cadena que la del router.
var colaboracionExentas = []struct {
	metodo string
	ruta   *regexp.Regexp
}{
	{http.MethodPost, regexp.MustCompile(`^/api/v1/shared/[^/]+/files$`)},
	{http.MethodPost, regexp.MustCompile(`^/api/v1/shared/[^/]+/edit-requests$`)},
	{http.MethodPost, regexp.MustCompile(`^/api/v1/shared/[^/]+/edit-requests/[^/]+/grant$`)},
	{http.MethodDelete, regexp.MustCompile(`^/api/v1/shared/[^/]+/edit-requests/[^/]+$`)},
	{http.MethodDelete, regexp.MustCompile(`^/api/v1/shares/[^/]+$`)},
}

func colaboracionExenta(r *http.Request) bool {
	if r.URL.RawPath != "" {
		return false
	}
	for _, exenta := range colaboracionExentas {
		if r.Method == exenta.metodo && exenta.ruta.MatchString(r.URL.Path) {
			return true
		}
	}
	return false
}

// fueraDeLaCapturaService sabe si un elemento de quien llama se quedó fuera de una
// captura sin lo compartido (store.FueraDeLaCaptura).
type fueraDeLaCapturaService interface {
	FueraDeLaCaptura(context.Context, string, uuid.UUID) (bool, error)
}

// duenaExentas son las escrituras de la dueña sobre UN elemento suyo que la puerta
// deja llegar a la base, con el Drive en la bóveda, cuando ese elemento se quedó
// fuera de una captura sin lo compartido (D7, fase 2; 0054): renombrarlo o moverlo
// (PATCH), tirarlo (DELETE), restaurarlo y purgarlo. Lo que no se capturó no está
// en la bóveda, y sin esto se le quedaba de solo lectura —y, al dejar de
// compartirlo, ni en la bóveda ni modificable en el servidor—. La base vuelve a
// decidir con la misma regla: un movimiento a algo que no esté compartido sigue
// vallado, y lo capturado sigue dando PST01 → 409.
//
// Formas EXACTAS, como colaboracionExentas, sin ruta codificada, y con el
// identificador como UUID: lo que no lo es no se consulta.
var duenaExentas = []struct {
	metodo string
	ruta   *regexp.Regexp
}{
	{http.MethodPatch, regexp.MustCompile(`^/api/v1/(files|folders)/([^/]+)$`)},
	{http.MethodDelete, regexp.MustCompile(`^/api/v1/(files|folders)/([^/]+)$`)},
	{http.MethodPost, regexp.MustCompile(`^/api/v1/(files|folders)/([^/]+)/restore$`)},
	{http.MethodDelete, regexp.MustCompile(`^/api/v1/(files|folders)/([^/]+)/purge$`)},
}

// elementoDeLaDuena dice qué elemento toca una escritura de duenaExentas: "file" o
// "folder" y su identificador. ok es false si la petición no es una de ellas.
func elementoDeLaDuena(r *http.Request) (kind string, id uuid.UUID, ok bool) {
	if r.URL.RawPath != "" {
		return "", uuid.Nil, false
	}
	for _, exenta := range duenaExentas {
		if r.Method != exenta.metodo {
			continue
		}
		m := exenta.ruta.FindStringSubmatch(r.URL.Path)
		if m == nil {
			continue
		}
		id, err := uuid.Parse(m[2])
		if err != nil || id == uuid.Nil || id.String() != m[2] {
			return "", uuid.Nil, false
		}
		return strings.TrimSuffix(m[1], "s"), id, true
	}
	return "", uuid.Nil, false
}

// fueraDeLaCaptura dice si la puerta deja llegar a la base esta escritura de la
// dueña sobre algo que no se capturó. Cualquier error es «no»: la puerta sigue
// cerrada, que es lo de antes.
func (h *Handlers) fueraDeLaCaptura(r *http.Request) bool {
	kind, id, ok := elementoDeLaDuena(r)
	if !ok {
		return false
	}
	source, ok := h.migration.(fueraDeLaCapturaService)
	if !ok {
		return false
	}
	fuera, err := source.FueraDeLaCaptura(r.Context(), kind, id)
	return err == nil && fuera
}

func (h *Handlers) guardLegacyStorageWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if h.migration == nil || r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions ||
			path == "/api/v1/private-storage/migration" || path == "/api/v1/private-storage/migration/release" ||
			strings.HasPrefix(path, "/api/v1/cipher/blobs/") ||
			strings.HasPrefix(path, "/api/v1/pq-vault/") ||
			path == "/api/v1/storage" || strings.HasPrefix(path, "/api/v1/storage/") || path == "/api/v1/quota" ||
			colaboracionExenta(r) {
			next.ServeHTTP(w, r)
			return
		}
		state, err := h.migration.PrivateStorageState(r.Context())
		if err != nil {
			httpx.Fail(w, r, toAPIError(err))
			return
		}
		if state.Mode != "legacy" && !h.fueraDeLaCaptura(r) {
			httpx.Fail(w, r, toAPIError(domain.ErrPrivateStorageFrozen))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handlers) privateSourceRequest(w http.ResponseWriter, r *http.Request) bool {
	if h.migration == nil {
		httpx.Fail(w, r, httpx.ErrUnavailable)
		return false
	}
	return storageRequestScope(w, r, "drive")
}

func (h *Handlers) PrivateStorageState(w http.ResponseWriter, r *http.Request) {
	if !h.privateSourceRequest(w, r) {
		return
	}
	state, err := h.migration.PrivateStorageState(r.Context())
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, state)
}

func (h *Handlers) BeginPrivateStorageMigration(w http.ResponseWriter, r *http.Request) {
	if !h.privateSourceRequest(w, r) {
		return
	}
	var input struct {
		Epoch string `json:"epoch"`
	}
	if httpx.DecodeJSONLimit(w, r, &input, 128) != nil || !storage.MigrationEpoch(input.Epoch) {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	epoch, err := uuid.Parse(input.Epoch)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	state, err := h.migration.BeginPrivateStorageMigration(r.Context(), epoch)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, state)
}

func privateSourceEpoch(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	value := chi.URLParam(r, "epoch")
	if !storage.MigrationEpoch(value) {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return uuid.Nil, false
	}
	epoch, err := uuid.Parse(value)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return uuid.Nil, false
	}
	return epoch, true
}

func (h *Handlers) PrivateStorageSourcePage(w http.ResponseWriter, r *http.Request) {
	if !h.privateSourceRequest(w, r) {
		return
	}
	epoch, ok := privateSourceEpoch(w, r)
	if !ok {
		return
	}
	cursor := store.PrivateSourceCursor{}
	if after := r.URL.Query().Get("after"); after != "" {
		if len(after) > 4096 {
			httpx.Fail(w, r, httpx.ErrBadRequest)
			return
		}
		data, err := base64.RawURLEncoding.Strict().DecodeString(after)
		if err != nil || json.Unmarshal(data, &cursor) != nil || !storage.SourceCursorValid(cursor) {
			httpx.Fail(w, r, httpx.ErrBadRequest)
			return
		}
	}
	page, err := h.migration.PrivateStorageSourcePage(r.Context(), epoch, cursor, storage.MaxLegacySourceRows)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, page)
}

func (h *Handlers) PrivateStorageSourceBlob(w http.ResponseWriter, r *http.Request) {
	if !h.privateSourceRequest(w, r) {
		return
	}
	epoch, ok := privateSourceEpoch(w, r)
	if !ok {
		return
	}
	blob, body, err := h.migration.OpenPrivateStorageSource(r.Context(), epoch, chi.URLParam(r, "kind"), chi.URLParam(r, "source"))
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	defer func() { _ = body.Close() }()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(blob.SizeBytes, 10))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, io.LimitReader(body, blob.SizeBytes))
}
