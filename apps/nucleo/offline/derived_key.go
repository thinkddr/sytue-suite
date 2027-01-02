// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build !js

package offline

import (
	"context"
	"encoding/json"
)

// OpenDerivedContext opens a store whose key never touches the OS keychain: derive
// returns the 32 bytes for a cache name, always the same for the same name. Whoever
// can no longer derive it (after signing out, for a vault) cannot read what is left on
// disk; a record sealed with another key is ErrCacheCiphertext, never plaintext.
//
// It is for copies that can be thrown away. Durable work belongs in OpenContext.
func OpenDerivedContext(ctx context.Context, dir string, derive func(name string) ([]byte, error)) (*Store, error) {
	if derive == nil {
		return nil, ErrCacheKey
	}
	return OpenWithSecretsContext(ctx, dir, derivedSecrets(derive))
}

type derivedSecrets func(name string) ([]byte, error)

func (d derivedSecrets) Read(name string) ([]byte, error) {
	key, err := d(name)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	return json.Marshal(cacheKey{Version: 1, Key: key})
}

// Write is never reached: a derived key is never missing nor half migrated.
func (derivedSecrets) Write(string, []byte) error { return ErrCacheKey }
