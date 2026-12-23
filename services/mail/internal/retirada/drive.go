// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package retirada

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// ErrSinDrive: no se sabe qué bóveda tiene la persona, así que no se decide nada.
var ErrSinDrive = errors.New("retirada: Drive no dice cómo está la bóveda")

// Drive pregunta a Sytue Drive cómo está la bóveda de Mail de una persona
// (`POST /internal/pq-vault/state`), con el secreto interno de la suite.
type Drive struct {
	url, secreto string
	http         *http.Client
}

// NuevoDrive devuelve nil sin dirección o sin secreto: entonces no se retira nada.
func NuevoDrive(base, secreto string) *Drive {
	if base == "" || secreto == "" {
		return nil
	}
	return &Drive{
		url: strings.TrimRight(base, "/") + "/internal/pq-vault/state", secreto: secreto,
		http: &http.Client{Timeout: 5 * time.Second},
	}
}

// Boveda: cualquier cosa que no sea una respuesta entera es ErrSinDrive. Los campos son
// punteros para que un 200 al que le falte uno no se lea como «sin retención».
func (d *Drive) Boveda(ctx context.Context, scope storage.Scope) (store.BovedaDeDrive, error) {
	if d == nil {
		return store.BovedaDeDrive{}, ErrSinDrive
	}
	cuerpo, err := json.Marshal(map[string]any{"scope": scope})
	if err != nil {
		return store.BovedaDeDrive{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.url, bytes.NewReader(cuerpo))
	if err != nil {
		return store.BovedaDeDrive{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+d.secreto)
	res, err := d.http.Do(req)
	if err != nil {
		return store.BovedaDeDrive{}, fmt.Errorf("%w: %w", ErrSinDrive, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return store.BovedaDeDrive{}, fmt.Errorf("%w: HTTP %d", ErrSinDrive, res.StatusCode)
	}
	var v struct {
		VaultID *string `json:"vault_id"`
		Copying *bool   `json:"copying"`
		Held    *bool   `json:"held"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&v); err != nil || v.VaultID == nil || v.Copying == nil || v.Held == nil {
		return store.BovedaDeDrive{}, fmt.Errorf("%w: respuesta incompleta", ErrSinDrive)
	}
	return store.BovedaDeDrive{VaultID: *v.VaultID, Copiando: *v.Copying, Retenida: *v.Held}, nil
}
