// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build !js

package offline

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func derivada(b byte) func(string) ([]byte, error) {
	return func(string) ([]byte, error) { return bytes.Repeat([]byte{b}, 32), nil }
}

func TestDerivedStoreReopensOnlyWithItsKey(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenDerivedContext(t.Context(), dir, derivada(1))
	if err != nil || !store.Encrypted() {
		t.Fatal(err)
	}
	if err := store.Write("ana", "n", "id", "valor"); err != nil {
		t.Fatal(err)
	}
	again, err := OpenDerivedContext(t.Context(), dir, derivada(1))
	if err != nil {
		t.Fatal(err)
	}
	var got string
	if found, err := again.Read("ana", "n", "id", &got); err != nil || !found || got != "valor" {
		t.Fatal(found, got, err)
	}
	other, err := OpenDerivedContext(t.Context(), dir, derivada(2))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Read("ana", "n", "id", &got); !errors.Is(err, ErrCacheCiphertext) {
		t.Fatal("another key opened the record", err)
	}
	// Signing out needs no key at all.
	if err := ClearDirectory(dir); err != nil {
		t.Fatal(err)
	}
	if found, err := again.Read("ana", "n", "id", &got); err != nil || found {
		t.Fatal(found, err)
	}
}

func TestDerivedStoreNeedsAUsableKey(t *testing.T) {
	fallo := errors.New("no")
	for name, derive := range map[string]func(string) ([]byte, error){
		"none": nil, "error": func(string) ([]byte, error) { return nil, fallo },
		"short": func(string) ([]byte, error) { return make([]byte, 16), nil },
	} {
		if _, err := OpenDerivedContext(t.Context(), t.TempDir(), derive); !errors.Is(err, ErrCacheKey) {
			t.Fatal(name, err)
		}
	}
}

func TestDerivedStoreWarmOpenAvoidsLockFiles(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenDerivedContext(t.Context(), dir, derivada(3))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Write("ana", "n", "id", "valor"); err != nil {
		t.Fatal(err)
	}
	// Remove lock files created during initial bootstrap; a warm reopen with
	// `.encrypted-cache-v1` already present must derive the key without recreating them.
	for _, lock := range []string{cacheKeyLock, ".http-cache-lock"} {
		_ = os.Remove(filepath.Join(dir, lock))
	}
	again, err := OpenDerivedContext(t.Context(), dir, derivada(3))
	if err != nil {
		t.Fatal(err)
	}
	var got string
	if found, err := again.Read("ana", "n", "id", &got); err != nil || !found || got != "valor" {
		t.Fatalf("warm derived read: found=%v got=%q err=%v", found, got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, cacheKeyLock)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("warm derived open unexpectedly recreated %s: %v", cacheKeyLock, err)
	}
}
