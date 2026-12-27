// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

func TestPendingUploadsIncludeFileSizeAndDistinguishSameName(t *testing.T) {
	f := newCatalogTransferFixture(t)
	ctx := t.Context()

	reqSmall := uploadRequest{Folder: "folder-a", Name: "acta.pdf", ContentType: "application/pdf", SizeBytes: 128}
	reqLarge := uploadRequest{Folder: "folder-b", Name: "acta.pdf", ContentType: "application/pdf", SizeBytes: 4096}
	reqEmpty := uploadRequest{Folder: "folder-a", Name: "vacio.txt", ContentType: "text/plain", SizeBytes: 0}

	writeUpload := func(req uploadRequest, stagedSize int64) string {
		t.Helper()
		key := "upload_" + req.identity()
		work := rowWork{
			V:          1,
			Scope:      readerScope,
			SourceKind: "file",
			SourceID:   "file-" + key,
			Creation: &creationIntent{
				InputSHA256: req.identity(),
				Item: summary{
					Kind:        itemKind,
					SourceKind:  "file",
					SourceID:    "file-" + key,
					ParentID:    req.Folder,
					Name:        req.Name,
					ContentType: req.ContentType,
					SizeBytes:   req.SizeBytes,
				},
				Staged: &offline.StagedFile{
					ID:        "staged-" + key,
					SizeBytes: stagedSize,
					SHA256:    digest([]byte(key)),
				},
			},
		}
		if err := f.journal.Write(f.target.owner(), migrationNamespace, key, work); err != nil {
			t.Fatal(err)
		}
		return key
	}

	keySmall := writeUpload(reqSmall, 128)
	keyLarge := writeUpload(reqLarge, 4096)
	keyEmpty := writeUpload(reqEmpty, 0)

	// Non-upload entries and other owners must not leak into PendingUploads.
	if err := f.journal.Write(f.target.owner(), migrationNamespace, "mutation_other", rowWork{V: 1, Scope: readerScope}); err != nil {
		t.Fatal(err)
	}
	if err := f.journal.Write("other-owner", migrationNamespace, keySmall, rowWork{V: 1, Scope: readerScope}); err != nil {
		t.Fatal(err)
	}

	// Readable even after Drain (no session write lease needed).
	if err := f.target.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := f.target.PendingUploads(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d pending uploads, want 3: %+v", len(got), got)
	}
	byID := make(map[string]PendingUpload, len(got))
	for _, entry := range got {
		byID[entry.ID] = entry
	}
	if p := byID[keySmall]; p.Folder != "folder-a" || p.Name != "acta.pdf" || p.ContentType != "application/pdf" || p.SizeBytes != 128 || !p.SizeKnown {
		t.Fatalf("small upload mismatch: %+v", p)
	}
	if p := byID[keyLarge]; p.Folder != "folder-b" || p.Name != "acta.pdf" || p.SizeBytes != 4096 || !p.SizeKnown {
		t.Fatalf("large upload mismatch: %+v", p)
	}
	if p := byID[keyEmpty]; p.Folder != "folder-a" || p.Name != "vacio.txt" || p.SizeBytes != 0 || !p.SizeKnown {
		t.Fatalf("zero-byte upload must report SizeKnown=true: %+v", p)
	}

	// UploadRetained distinguishes same-name files by size and folder.
	if retained, err := f.target.UploadRetained(ctx, "folder-a", "acta.pdf", "application/pdf", 128, nil); err != nil || !retained {
		t.Fatalf("expected small upload retained, got %v %v", retained, err)
	}
	if retained, err := f.target.UploadRetained(ctx, "folder-a", "acta.pdf", "application/pdf", 4096, nil); err != nil || retained {
		t.Fatalf("expected different size in folder-a not retained, got %v %v", retained, err)
	}
	if retained, err := f.target.UploadRetained(ctx, "folder-b", "acta.pdf", "application/pdf", 4096, nil); err != nil || !retained {
		t.Fatalf("expected large upload retained, got %v %v", retained, err)
	}
}

func TestPendingUploadsBackwardCompatibilityWithLegacyEntries(t *testing.T) {
	f := newCatalogTransferFixture(t)
	ctx := t.Context()

	// 1. Legacy entry without item.size_bytes, size present on staged file.
	if err := f.journal.Write(f.target.owner(), migrationNamespace, "upload_01_staged_only", map[string]any{
		"v":     1,
		"scope": readerScope,
		"creation": map[string]any{
			"item":   map[string]any{"parent_id": "folder-1", "name": "staged.bin"},
			"staged": map[string]any{"id": "s1", "size_bytes": 777},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 2. Legacy entry without staged or item.size_bytes, size inside raw payload.
	rawPayload, _ := json.Marshal(map[string]any{"id": "f2", "name": "raw.bin", "size_bytes": 512})
	if err := f.journal.Write(f.target.owner(), migrationNamespace, "upload_02_raw_only", map[string]any{
		"v":     1,
		"scope": readerScope,
		"creation": map[string]any{
			"item": map[string]any{"parent_id": "folder-1", "name": "raw.bin"},
			"raw":  rawPayload,
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 3. Legacy entry without any size field at all: degrades gracefully.
	if err := f.journal.Write(f.target.owner(), migrationNamespace, "upload_03_no_size", map[string]any{
		"v":     1,
		"scope": readerScope,
		"creation": map[string]any{
			"item": map[string]any{"parent_id": "folder-1", "name": "legacy.bin"},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 4. Corrupted/partial entry without creation: still reported by ID.
	if err := f.journal.Write(f.target.owner(), migrationNamespace, "upload_04_corrupt", map[string]any{
		"broken": true,
	}); err != nil {
		t.Fatal(err)
	}

	// 5. Entry from a different scope: excluded.
	otherScope := readerScope
	otherScope.Subject = "other-subject"
	if err := f.journal.Write(f.target.owner(), migrationNamespace, "upload_05_other_scope", map[string]any{
		"v":        1,
		"scope":    otherScope,
		"creation": map[string]any{"item": map[string]any{"name": "foreign.bin", "size_bytes": 99}},
	}); err != nil {
		t.Fatal(err)
	}

	got, err := f.target.PendingUploads(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("got %d entries, want 4: %+v", len(got), got)
	}
	if got[0].ID != "upload_01_staged_only" || got[0].Name != "staged.bin" || got[0].SizeBytes != 777 || !got[0].SizeKnown {
		t.Fatalf("entry 0 mismatch: %+v", got[0])
	}
	if got[1].ID != "upload_02_raw_only" || got[1].Name != "raw.bin" || got[1].SizeBytes != 512 || !got[1].SizeKnown {
		t.Fatalf("entry 1 mismatch: %+v", got[1])
	}
	if got[2].ID != "upload_03_no_size" || got[2].Name != "legacy.bin" || got[2].SizeBytes != 0 || got[2].SizeKnown {
		t.Fatalf("entry 2 mismatch: %+v", got[2])
	}
	if got[3].ID != "upload_04_corrupt" || got[3].Name != "" || got[3].SizeBytes != 0 || got[3].SizeKnown {
		t.Fatalf("entry 3 mismatch: %+v", got[3])
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := f.target.PendingUploads(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context returned %v", err)
	}
}

func TestResumeUploadErrorCarriesPendingUploadSize(t *testing.T) {
	f := newCatalogTransferFixture(t)
	raw, err := json.Marshal(rowWork{
		V:          1,
		Scope:      readerScope,
		SourceKind: "file",
		SourceID:   "file-bad",
		Creation: &creationIntent{
			InputSHA256: "mismatch",
			Item: summary{
				Kind:        itemKind,
				SourceKind:  "file",
				SourceID:    "file-bad",
				ParentID:    "folder-1",
				Name:        "informe.pdf",
				ContentType: "application/pdf",
				SizeBytes:   2048,
			},
			Staged: &offline.StagedFile{
				ID:        "staged-1",
				SizeBytes: 2048,
				SHA256:    digest([]byte("informe")),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, done, err := f.target.resumeUpload(t.Context(), offline.Record{ID: "upload_bad", Value: raw})
	if done || !errors.Is(err, ErrSource) {
		t.Fatalf("expected ErrSource, got done=%v err=%v", done, err)
	}
	var pendingErr *PendingUploadError
	if !errors.As(err, &pendingErr) {
		t.Fatalf("expected PendingUploadError wrapper, got %T: %v", err, err)
	}
	if pendingErr.Upload.ID != "upload_bad" || pendingErr.Upload.Name != "informe.pdf" || pendingErr.Upload.SizeBytes != 2048 || !pendingErr.Upload.SizeKnown {
		t.Fatalf("unexpected pending upload metadata in error: %+v", pendingErr.Upload)
	}
}
