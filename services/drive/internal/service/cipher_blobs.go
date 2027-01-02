// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type cipherBlobStore interface {
	CipherBlob(context.Context, string, string) (domain.CipherBlob, error)
	CreateCipherBlob(context.Context, domain.CipherBlob) (domain.CipherBlob, error)
	DeleteCipherBlob(context.Context, string, string) (domain.CipherBlob, error)
	CompleteCipherBlobDelete(context.Context, domain.CipherBlob) error
	CompleteCipherBlobsDelete(context.Context, string, []domain.CipherBlob) (int, error)
	CiteCipherBlobs(context.Context, string, []string) (int, error)
	TouchUncitedCipherBlob(context.Context, string, string) error
	BarrerCifradosBorrados(context.Context, time.Time, int, func(context.Context, string, store.CifradoBorrado) error) (store.ResultadoDeCifrados, error)
	BarrerCifradosSinCitar(context.Context, time.Time, int, func(context.Context, store.CifradoBorrado) error, func(context.Context, string, store.CifradoBorrado) error) (store.ResultadoDeCifrados, error)
}

var (
	ErrCipherBlobMissing  = errors.New("service: committed ciphertext missing from provider")
	ErrCipherBlobCorrupt  = errors.New("service: committed ciphertext differs from receipt")
	ErrCipherBlobProvider = errors.New("service: unable to verify committed ciphertext")
)

// PutCipherBlob never receives a key or private manifest. The existing router
// chooses the connected provider and pins the stored key exactly as for Drive.
// A repeated ID acknowledges only identical ciphertext, never a replacement.
func (s *Service) PutCipherBlob(ctx context.Context, product, id string, size int64, body io.Reader) (domain.CipherBlob, error) {
	if s.cipher == nil || store.OwnerFrom(ctx) == "" {
		return domain.CipherBlob{}, domain.ErrPermission
	}
	if !storage.Product(product) || !storage.BlobID(id) || size < 0 || size > storage.MaxCipherBlockBytes || body == nil {
		return domain.CipherBlob{}, domain.ErrInvalidName
	}
	t, err := tenancy.From(ctx)
	if err != nil {
		return domain.CipherBlob{}, err
	}
	uncited := store.CipherUncitedFrom(ctx)
	limited := io.LimitReader(body, size+1)
	prior, err := s.cipher.CipherBlob(ctx, product, id)
	if err == nil {
		return s.retryCipherBlob(ctx, t, product, prior, size, limited, uncited)
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.CipherBlob{}, err
	}
	if _, err := s.store.EnsureQuota(ctx, s.cfg.DefaultQuotaBytes); err != nil {
		return domain.CipherBlob{}, err
	}
	key, err := s.claveDeBlob(ctx, t, uuid.New(), id)
	if err != nil {
		return domain.CipherBlob{}, err
	}
	// Reuse the suite's durable upload reservations. A crash or cancelled request
	// leaves an opaque key for the existing collector, rather than an untracked
	// object. The request ends before the reservation can be collected.
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := s.store.ReservarSubida(ctx, key, size, time.Now().Add(5*time.Minute), !store.EsExterno(key)); err != nil {
		return domain.CipherBlob{}, err
	}
	// The name is opaque and the provider does not need the person's identity.
	key, actual, digest, err := s.putBlobLimited(ctx, t, key, "application/octet-stream", "", limited, storage.MaxCipherBlockBytes)
	if err != nil {
		return domain.CipherBlob{}, err
	}
	if actual != size {
		s.soltarBlob(ctx, t, key)
		return domain.CipherBlob{}, ErrUploadSizeMismatch
	}
	blob := domain.CipherBlob{ID: id, Product: product, SizeBytes: actual, SHA256: digest, StorageKey: key, OwnerSub: store.OwnerFrom(ctx), Uncited: uncited}
	return s.commitCipherBlob(ctx, t, blob)
}

func (s *Service) retryCipherBlob(ctx context.Context, t tenancy.Tenant, product string, prior domain.CipherBlob, size int64, body io.Reader, uncited bool) (domain.CipherBlob, error) {
	if _, err := verifyCipherRetry(prior, size, body); err != nil {
		return domain.CipherBlob{}, err
	}
	if err := s.verifyStoredCipher(ctx, t, prior); err != nil {
		return domain.CipherBlob{}, err
	}
	if !prior.Uncited {
		return prior, nil
	}
	if !uncited {
		if _, err := s.cipher.CiteCipherBlobs(ctx, product, []string{prior.ID}); err != nil {
			return domain.CipherBlob{}, err
		}
		prior.Uncited = false
		return prior, nil
	}
	if err := s.cipher.TouchUncitedCipherBlob(ctx, product, prior.ID); err != nil {
		return domain.CipherBlob{}, err
	}
	return prior, nil
}

func (s *Service) commitCipherBlob(ctx context.Context, t tenancy.Tenant, blob domain.CipherBlob) (domain.CipherBlob, error) {
	saved, err := s.cipher.CreateCipherBlob(ctx, blob)
	// A failed COMMIT response does not prove the transaction rolled back. Its
	// insert consumes the upload reservation atomically, so deleting here could
	// destroy a committed block. An uncommitted upload keeps its reservation for
	// the existing expired-upload collector instead.
	if errors.Is(err, domain.ErrConflict) {
		prior, readErr := s.cipher.CipherBlob(ctx, blob.Product, blob.ID)
		if readErr == nil && prior.SizeBytes == blob.SizeBytes && prior.SHA256 == blob.SHA256 {
			if err := s.verifyStoredCipher(ctx, t, prior); err != nil {
				return domain.CipherBlob{}, err
			}
			return prior, nil
		}
	}
	return saved, err
}

// A repeated PUT acknowledges a provider copy only after streaming its exact
// ciphertext. This costs one block read on retries; it does not repair loss or
// guarantee that a provider cannot lose the object after this check.
func (s *Service) verifyStoredCipher(ctx context.Context, t tenancy.Tenant, blob domain.CipherBlob) error {
	if !blob.Valid(blob.Product, blob.ID) || blob.StorageKey == "" {
		return ErrCipherBlobCorrupt
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := s.openRawCipher(ctx, t, blob.StorageKey)
	if err != nil {
		if body != nil {
			_ = body.Close()
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, objectstore.ErrNotFound) {
			return ErrCipherBlobMissing
		}
		return fmt.Errorf("%w: %w", ErrCipherBlobProvider, err)
	}
	if body == nil {
		return ErrCipherBlobProvider
	}
	h := sha256.New()
	n, readErr := io.Copy(h, io.LimitReader(cipherContextReader{ctx: ctx, reader: body}, blob.SizeBytes+1))
	closeErr := body.Close()
	if err := ctx.Err(); err != nil {
		return err
	}
	if n == 0 && errors.Is(readErr, objectstore.ErrNotFound) && closeErr == nil {
		return ErrCipherBlobMissing
	}
	if err := errors.Join(readErr, closeErr); err != nil {
		return fmt.Errorf("%w: %w", ErrCipherBlobProvider, err)
	}
	if n != blob.SizeBytes || hex.EncodeToString(h.Sum(nil)) != blob.SHA256 {
		return ErrCipherBlobCorrupt
	}
	return nil
}

func (s *Service) openRawCipher(ctx context.Context, t tenancy.Tenant, key string) (io.ReadCloser, error) {
	raw, ok := s.blobs.(objectstore.RawBlobReader)
	if !ok {
		return nil, objectstore.ErrRawUnsupported
	}
	return raw.GetRaw(ctx, t, key)
}

type cipherContextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r cipherContextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

func verifyCipherRetry(prior domain.CipherBlob, size int64, body io.Reader) (domain.CipherBlob, error) {
	h := sha256.New()
	n, err := io.Copy(h, body)
	if err != nil {
		return domain.CipherBlob{}, err
	}
	if n != size || prior.SizeBytes != size || prior.SHA256 != hex.EncodeToString(h.Sum(nil)) {
		return domain.CipherBlob{}, domain.ErrConflict
	}
	return prior, nil
}

func (s *Service) CipherBlob(ctx context.Context, product, id string) (domain.CipherBlob, error) {
	if s.cipher == nil {
		return domain.CipherBlob{}, domain.ErrNotFound
	}
	return s.cipher.CipherBlob(ctx, product, id)
}

func (s *Service) OpenCipherBlob(ctx context.Context, product, id string) (domain.CipherBlob, io.ReadCloser, error) {
	blob, err := s.CipherBlob(ctx, product, id)
	if err != nil {
		return blob, nil, err
	}
	t, err := tenancy.From(ctx)
	if err != nil {
		return blob, nil, err
	}
	stream, err := s.openRawCipher(ctx, t, blob.StorageKey)
	if errors.Is(err, objectstore.ErrNotFound) {
		return blob, nil, domain.ErrNotFound
	}
	return blob, stream, err
}

func (s *Service) DeleteCipherBlob(ctx context.Context, product, id string) error {
	if s.cipher == nil {
		return domain.ErrNotFound
	}
	if err := s.sinRetencionEnMail(ctx, product); err != nil {
		return err
	}
	blob, err := s.cipher.DeleteCipherBlob(ctx, product, id)
	if err != nil {
		return err
	}
	t, err := tenancy.From(ctx)
	if err != nil {
		return err
	}
	if err := s.borrarObjeto(ctx, t, blob.StorageKey); err != nil {
		return err
	}
	return s.cipher.CompleteCipherBlobDelete(ctx, blob)
}

// borrarObjeto borra un objeto del almacén; que ya no esté es haberlo borrado.
func (s *Service) borrarObjeto(ctx context.Context, t tenancy.Tenant, clave string) error {
	if err := s.blobs.Delete(ctx, t, clave); err != nil && !errors.Is(err, objectstore.ErrNotFound) {
		return err
	}
	return nil
}
