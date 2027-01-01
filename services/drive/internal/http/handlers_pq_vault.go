// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/logsafe"
	"git.sytue.eu/sytue/one/platform/pkg/soltarfuente"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/service"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type pqVaultService interface {
	GetPQVault(context.Context, string) (service.PQVaultState, error)
	PutPQVaultKey(context.Context, string, recoverywrap.PQVaultWrapper, bool, *service.PQVaultExpect) (service.PQVaultState, error)
	ClaimPQVaultCopy(context.Context, string, service.PQVaultCopyClaim) (service.PQVaultState, error)
	ReleasePQVaultCopy(context.Context, string, string) (service.PQVaultState, error)
	AppendPQVaultRecord(context.Context, string, string, string, json.RawMessage) (service.PQVaultRecord, error)
	ErasePQVault(context.Context, string, service.PQVaultErase) (service.PQVaultErased, error)
	GetPQVaultRecord(context.Context, string, string, string) (service.PQVaultRecord, error)
	ListPQVaultRecords(context.Context, string, string, int64, int) (service.PQVaultRecordPage, error)
	FindPQVaultRecord(context.Context, string, string, string) (service.PQVaultRecord, error)
}

func (h *Handlers) pqVaultScope(w http.ResponseWriter, r *http.Request) (string, bool) {
	if h.pqVault == nil {
		httpx.Fail(w, r, httpx.ErrUnavailable)
		return "", false
	}
	product := chi.URLParam(r, "product")
	if !storageRequestScope(w, r, product) {
		return "", false
	}
	return product, true
}

func (h *Handlers) GetPQVaultKeys(w http.ResponseWriter, r *http.Request) {
	product, ok := h.pqVaultScope(w, r)
	if !ok {
		return
	}
	state, err := h.pqVault.GetPQVault(r.Context(), product)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, state)
}

func (h *Handlers) PutPQVaultKey(w http.ResponseWriter, r *http.Request) {
	product, ok := h.pqVaultScope(w, r)
	if !ok {
		return
	}
	var req struct {
		Wrapper   recoverywrap.PQVaultWrapper `json:"wrapper"`
		SetActive bool                        `json:"set_active"`
		Reset     bool                        `json:"reset"`
		// Expect es lo que el cliente vio al decidir vaciar. Los clientes de ahora
		// siempre lo mandan; los nativos ya instalados (v3.22 y anteriores), no.
		Expect *service.PQVaultExpect `json:"expect"`
		// CopyID es la marca de copia con la que vacía quien copia (ADR 0086).
		CopyID string `json:"copy_id"`
		// Release suelta la fuente del Drive en la misma transacción que vacía
		// (ADR 0091, D17): la época que la persona vio y su confirmación, como en
		// POST /private-storage/migration/release. Solo al vaciar el Drive con lo
		// visto de la bóveda. Las apps publicadas (v4.0.26 y anteriores) siguen
		// soltando por esa ruta y vaciando después, y eso sigue igual.
		Release *httpx.PrivateStorageReleaseRequest `json:"release"`
	}
	if httpx.DecodeJSONLimit(w, r, &req, 16<<10) != nil || (!req.Reset && req.Expect != nil) ||
		(req.Release != nil && (!req.Reset || req.Expect == nil || product != "drive")) {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	var reset *service.PQVaultExpect
	switch {
	case req.Reset && req.Expect != nil:
		reset = req.Expect
	case req.Reset:
		// Un cliente nativo de antes (v3.22 y anteriores) vacía sin decir qué vio:
		// se le vacía como entonces, sin comparar, pero nunca con la marca de copia
		// activa de otro. Queda en el registro para saber cuándo retirarlo.
		reset = &service.PQVaultExpect{Unchecked: true}
		log.From(r.Context()).Warn("pq-vault: vaciado sin expect (cliente anterior)", "product", logsafe.Text(product))
	}
	// Antes de tocar nada, lo mismo que pide soltar a secas: la persona sin
	// delegación, la confirmación y una identificación reciente (soltarfuente).
	var permiso soltarfuente.Permiso
	if req.Release != nil {
		if h.migration == nil {
			httpx.Fail(w, r, httpx.ErrUnavailable)
			return
		}
		if permiso, ok = soltarfuente.Autorizar(w, r, product, *req.Release); !ok {
			return
		}
		reset.Release = &service.PQVaultRelease{Scope: permiso.Scope, Release: permiso.Release}
	}
	ctx := r.Context()
	if req.CopyID != "" {
		ctx = store.WithPQVaultCopy(ctx, req.CopyID)
	}
	state, err := h.pqVault.PutPQVaultKey(ctx, product, req.Wrapper, req.SetActive, reset)
	if err != nil {
		if failure := soltarfuente.ErrorDeSoltar(err); req.Release != nil && failure != nil {
			httpx.Fail(w, r, failure)
			return
		}
		httpx.Fail(w, r, conRetencion(err))
		return
	}
	if req.Release != nil {
		soltarfuente.Soltada(ctx, h.avisar, log.From(ctx), permiso)
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, state)
}

// PutPQVaultCopy pone o renueva la marca «copia en curso» de la bóveda (ADR
// 0086): la pone el cliente nativo antes de copiar en ella el Drive de Matrix.
func (h *Handlers) PutPQVaultCopy(w http.ResponseWriter, r *http.Request) {
	product, ok := h.pqVaultScope(w, r)
	if !ok {
		return
	}
	var req struct {
		ID         string `json:"id"`
		Holder     string `json:"holder"`
		Kind       string `json:"kind"`
		Epoch      string `json:"epoch"`
		TTLSeconds int64  `json:"ttl_seconds"`
	}
	if httpx.DecodeJSONLimit(w, r, &req, 4<<10) != nil || req.TTLSeconds <= 0 || req.TTLSeconds > int64(service.MaxPQVaultCopyTTL/time.Second) {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	state, err := h.pqVault.ClaimPQVaultCopy(r.Context(), product, service.PQVaultCopyClaim{
		ID: req.ID, Holder: req.Holder, Kind: req.Kind, Epoch: req.Epoch, TTL: time.Duration(req.TTLSeconds) * time.Second,
	})
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, state)
}

// DeletePQVaultCopy retira la marca `?id=`: quien copia al terminar, o la persona
// que la cancela desde otro cliente. No borra ningún registro.
func (h *Handlers) DeletePQVaultCopy(w http.ResponseWriter, r *http.Request) {
	product, ok := h.pqVaultScope(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	if len(q) != 1 || len(q["id"]) != 1 {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	state, err := h.pqVault.ReleasePQVaultCopy(r.Context(), product, q.Get("id"))
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, state)
}

// pqVaultAPIError traduce los rechazos de la bóveda que el cliente tiene que
// distinguir: la bóveda cambió desde que la leyó, u otro dispositivo copia en ella.
func pqVaultAPIError(err error) error {
	switch {
	case errors.Is(err, domain.ErrPQVaultChanged):
		return httpx.ErrConflict.WithCode("pq_vault_changed").WithMessage("The vault changed since it was read. Nothing was removed.")
	case errors.Is(err, domain.ErrPQVaultCopyInProgress):
		return httpx.ErrConflict.WithCode("pq_vault_copy_in_progress").WithMessage("Another device is copying into this vault.")
	default:
		return nil
	}
}

func (h *Handlers) AppendPQVaultRecord(w http.ResponseWriter, r *http.Request) {
	product, ok := h.pqVaultScope(w, r)
	if !ok {
		return
	}
	var req struct {
		VaultID       string          `json:"vault_id"`
		TransactionID string          `json:"transaction_id"`
		Payload       json.RawMessage `json:"payload"`
		CopyID        string          `json:"copy_id"`
		Blobs         []string        `json:"blobs"`
	}
	if httpx.DecodeJSONLimit(w, r, &req, service.MaxPQVaultRecordBytes+2048) != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	ctx := r.Context()
	if req.CopyID != "" {
		ctx = store.WithPQVaultCopy(ctx, req.CopyID)
	}
	if len(req.Blobs) > 0 {
		ctx = store.WithPQVaultCitedBlobs(ctx, req.Blobs)
	}
	rec, err := h.pqVault.AppendPQVaultRecord(ctx, product, req.VaultID, req.TransactionID, req.Payload)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusCreated, rec)
}

// conRetencion es toAPIError con el código de la retención legal, al borrar o vaciar: el
// mismo rechazo que al borrar un trozo, pero el cliente tiene que distinguirlo de una
// bóveda que ha cambiado, que se reintenta.
func conRetencion(err error) error {
	failure := toAPIError(err)
	if held, ok := errors.AsType[*httpx.Error](failure); ok && errors.Is(err, domain.ErrLegalHold) {
		return held.WithCode("legal_hold")
	}
	return failure
}

// ErasePQVault borra de verdad en la bóveda: publica los commits que dejan los objetos
// como eliminados y se lleva su contenido, solo si la bóveda sigue como la vio el
// cliente. No lleva marca de copia: con una activa, de quien sea, no se borra.
func (h *Handlers) ErasePQVault(w http.ResponseWriter, r *http.Request) {
	product, ok := h.pqVaultScope(w, r)
	if !ok {
		return
	}
	var req service.PQVaultErase
	if err := httpx.DecodeJSONLimit(w, r, &req, service.MaxPQVaultEraseBytes); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	out, err := h.pqVault.ErasePQVault(r.Context(), product, req)
	if err != nil {
		httpx.Fail(w, r, conRetencion(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, out)
}

func (h *Handlers) ListPQVaultRecords(w http.ResponseWriter, r *http.Request) {
	product, ok := h.pqVaultScope(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	vaultID := q.Get("vault_id")
	if q.Has("transaction_id") {
		h.findPQVaultRecord(w, r, product, vaultID, q)
		return
	}
	var beforeSeq int64
	if raw := q.Get("cursor"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			httpx.Fail(w, r, httpx.ErrBadRequest)
			return
		}
		beforeSeq = v
	}
	var minSeq int64
	if raw := q.Get("min_seq"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			httpx.Fail(w, r, httpx.ErrBadRequest)
			return
		}
		minSeq = v
	}
	limit := 50
	if raw := q.Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 100 {
			httpx.Fail(w, r, httpx.ErrBadRequest)
			return
		}
		limit = v
	}
	var (
		page service.PQVaultRecordPage
		err  error
	)
	if minSeq > 0 {
		if ranged, ok := h.pqVault.(interface {
			ListPQVaultRecordsRange(context.Context, string, string, int64, int64, int) (service.PQVaultRecordPage, error)
		}); ok {
			page, err = ranged.ListPQVaultRecordsRange(r.Context(), product, vaultID, beforeSeq, minSeq, limit)
		} else {
			page, err = h.pqVault.ListPQVaultRecords(r.Context(), product, vaultID, beforeSeq, limit)
		}
	} else {
		page, err = h.pqVault.ListPQVaultRecords(r.Context(), product, vaultID, beforeSeq, limit)
	}
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, page)
}

// findPQVaultRecord contesta `GET records?vault_id=…&transaction_id=…` con una
// página de cero o un registro: el guardado con ese identificador.
func (h *Handlers) findPQVaultRecord(w http.ResponseWriter, r *http.Request, product, vaultID string, q url.Values) {
	if len(q) != 2 {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	page := service.PQVaultRecordPage{Entries: []service.PQVaultRecord{}}
	rec, err := h.pqVault.FindPQVaultRecord(r.Context(), product, vaultID, q.Get("transaction_id"))
	switch {
	case err == nil:
		page.Entries = append(page.Entries, rec)
	case errors.Is(err, domain.ErrNotFound):
	default:
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, page)
}

func (h *Handlers) GetPQVaultRecord(w http.ResponseWriter, r *http.Request) {
	product, ok := h.pqVaultScope(w, r)
	if !ok {
		return
	}
	vaultID := r.URL.Query().Get("vault_id")
	eventID := chi.URLParam(r, "event_id")
	rec, err := h.pqVault.GetPQVaultRecord(r.Context(), product, vaultID, eventID)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, rec)
}
