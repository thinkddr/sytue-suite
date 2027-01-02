// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type memoryCipherBlobs struct {
	blob              domain.CipherBlob
	tombstone         bool
	createErr         error
	commitBeforeError bool
	completed         bool
	cited             []string
	touched           int
}

func (m *memoryCipherBlobs) CipherBlob(context.Context, string, string) (domain.CipherBlob, error) {
	if m.blob.ID == "" || m.tombstone {
		return domain.CipherBlob{}, domain.ErrNotFound
	}
	return m.blob, nil
}

func (m *memoryCipherBlobs) CreateCipherBlob(_ context.Context, b domain.CipherBlob) (domain.CipherBlob, error) {
	if m.createErr != nil {
		if m.commitBeforeError {
			m.blob = b
		}
		return domain.CipherBlob{}, m.createErr
	}
	m.blob = b
	return b, nil
}

func (m *memoryCipherBlobs) DeleteCipherBlob(context.Context, string, string) (domain.CipherBlob, error) {
	m.tombstone = true
	return m.blob, nil
}

func (m *memoryCipherBlobs) CompleteCipherBlobDelete(context.Context, domain.CipherBlob) error {
	m.completed = true
	return nil
}

func (m *memoryCipherBlobs) CompleteCipherBlobsDelete(_ context.Context, _ string, blobs []domain.CipherBlob) (int, error) {
	m.completed = true
	return len(blobs), nil
}

func (m *memoryCipherBlobs) CiteCipherBlobs(_ context.Context, _ string, ids []string) (int, error) {
	m.cited = append(m.cited, ids...)
	m.blob.Uncited = false
	return len(ids), nil
}

func (m *memoryCipherBlobs) TouchUncitedCipherBlob(_ context.Context, _, _ string) error {
	m.touched++
	return nil
}

func (*memoryCipherBlobs) BarrerCifradosBorrados(context.Context, time.Time, int, func(context.Context, string, store.CifradoBorrado) error) (store.ResultadoDeCifrados, error) {
	return store.ResultadoDeCifrados{}, nil
}

func (*memoryCipherBlobs) BarrerCifradosSinCitar(context.Context, time.Time, int, func(context.Context, store.CifradoBorrado) error, func(context.Context, string, store.CifradoBorrado) error) (store.ResultadoDeCifrados, error) {
	return store.ResultadoDeCifrados{}, nil
}

func TestCipherBlobRetriesCompensationsAndIndependentBlockLimit(t *testing.T) {
	ctx := store.WithOwner(tenantCtx(t), "alice")
	id := strings.Repeat("A", 26)
	blobs := &fakeBlobs{}
	records := &memoryCipherBlobs{}
	s := newSvc(&fakeStore{quota: domain.Quota{LimitBytes: 1 << 20}}, blobs, nil)
	s.cipher = records
	// Ordinary Drive uploads are capped at 100 in this fixture. Suite ciphertext
	// blocks have their own fixed bound, regardless of that UI setting.
	ciphertext := strings.Repeat("opaque", 100)
	saved, err := s.PutCipherBlob(ctx, "mail", id, int64(len(ciphertext)), strings.NewReader(ciphertext))
	if err != nil || saved.ID != id || string(blobs.putBody) != ciphertext {
		t.Fatal("cipher block did not reach storage", err)
	}
	blobs.getBody = ciphertext
	if _, err = s.PutCipherBlob(ctx, "mail", id, int64(len(ciphertext)), strings.NewReader(ciphertext)); err != nil {
		t.Fatal("lost receipt could not be retried", err)
	}
	if _, err = s.PutCipherBlob(ctx, "mail", id, int64(len(ciphertext)), strings.NewReader(strings.Repeat("x", len(ciphertext)))); !errors.Is(err, domain.ErrConflict) {
		t.Fatal("same ID accepted different ciphertext", err)
	}
	records.blob = domain.CipherBlob{}
	records.createErr = domain.ErrQuotaExceeded
	if _, err = s.PutCipherBlob(ctx, "mail", id, 3, strings.NewReader("abc")); !errors.Is(err, domain.ErrQuotaExceeded) || len(blobs.delKeys) != 0 {
		t.Fatal("failed commit should retain the upload reservation", err)
	}
	records.createErr = nil
	if _, err = s.PutCipherBlob(ctx, "mail", id, 2, strings.NewReader("abc")); !errors.Is(err, ErrUploadSizeMismatch) || len(blobs.delKeys) != 1 {
		t.Fatal("declared length silently truncated ciphertext", err)
	}
	if _, err = s.PutCipherBlob(tenantCtx(t), "mail", id, 3, strings.NewReader("abc")); !errors.Is(err, domain.ErrPermission) {
		t.Fatal("unidentified upload", err)
	}
}

func TestCipherBlobLostCommitResponsePreservesCommittedCiphertext(t *testing.T) {
	ctx := store.WithOwner(tenantCtx(t), "alice")
	id := strings.Repeat("A", 26)
	blobs := &fakeBlobs{}
	records := &memoryCipherBlobs{createErr: errBoom, commitBeforeError: true}
	s := newSvc(&fakeStore{quota: domain.Quota{LimitBytes: 1 << 20}}, blobs, nil)
	s.cipher = records

	if _, err := s.PutCipherBlob(ctx, "mail", id, 3, strings.NewReader("abc")); !errors.Is(err, errBoom) {
		t.Fatal("lost commit response should be reported", err)
	}
	if records.blob.ID != id || len(blobs.delKeys) != 0 {
		t.Fatal("uncertain commit deleted ciphertext referenced by the committed row")
	}
	blobs.getBody = "abc"
	records.createErr = nil
	if saved, err := s.PutCipherBlob(ctx, "mail", id, 3, strings.NewReader("abc")); err != nil || saved.StorageKey != records.blob.StorageKey || len(blobs.delKeys) != 0 {
		t.Fatal("retry could not recover the committed block", err)
	}
}

func TestCipherBlobDeletionRetainsRoutingUntilProviderConfirms(t *testing.T) {
	ctx := store.WithOwner(tenantCtx(t), "alice")
	records := &memoryCipherBlobs{blob: domain.CipherBlob{StorageKey: "ext/old-object"}}
	blobs := &fakeBlobs{delErr: errBoom}
	s := newSvc(&fakeStore{}, blobs, nil)
	s.cipher = records
	s.mail, _ = mailDePrueba(t, 200, `{"held":false}`)
	if err := s.DeleteCipherBlob(ctx, "mail", strings.Repeat("A", 26)); !errors.Is(err, errBoom) || !records.tombstone || records.completed {
		t.Fatal("provider failure lost deletion state", err)
	}
	blobs.delErr = objectstore.ErrNotFound
	if err := s.DeleteCipherBlob(ctx, "mail", strings.Repeat("A", 26)); err != nil || !records.completed {
		t.Fatal("idempotent provider deletion failed", err)
	}
}

func TestCipherBlobUncitedStageTouchAndPromotion(t *testing.T) {
	baseCtx := store.WithOwner(tenantCtx(t), "alice")
	stagedCtx := store.WithCipherUncited(baseCtx)
	id := strings.Repeat("B", 26)
	blobs := &fakeBlobs{}
	records := &memoryCipherBlobs{}
	s := newSvc(&fakeStore{quota: domain.Quota{LimitBytes: 1 << 20}}, blobs, nil)
	s.cipher = records

	saved, err := s.PutCipherBlob(stagedCtx, "drive", id, 6, strings.NewReader("opaque"))
	if err != nil || !saved.Uncited || !records.blob.Uncited {
		t.Fatalf("provisional upload should mark blob uncited: saved=%+v err=%v", saved, err)
	}

	// Retrying with the provisional flag refreshes the grace timestamp without promoting.
	blobs.getBody = "opaque"
	retried, err := s.PutCipherBlob(stagedCtx, "drive", id, 6, strings.NewReader("opaque"))
	if err != nil || !retried.Uncited || records.touched != 1 || len(records.cited) != 0 {
		t.Fatalf("provisional retry should touch uncited blob: retried=%+v touched=%d cited=%v err=%v", retried, records.touched, records.cited, err)
	}

	// Retrying without the provisional flag promotes it to cited so it is never swept.
	promoted, err := s.PutCipherBlob(baseCtx, "drive", id, 6, strings.NewReader("opaque"))
	if err != nil || promoted.Uncited || records.blob.Uncited || len(records.cited) != 1 || records.cited[0] != id {
		t.Fatalf("normal retry should promote uncited blob: promoted=%+v cited=%v err=%v", promoted, records.cited, err)
	}

	// Once cited, a provisional retry never downgrades it back to uncited.
	again, err := s.PutCipherBlob(stagedCtx, "drive", id, 6, strings.NewReader("opaque"))
	if err != nil || again.Uncited || records.touched != 1 {
		t.Fatalf("cited blob must never revert to uncited: again=%+v touched=%d err=%v", again, records.touched, err)
	}
}
