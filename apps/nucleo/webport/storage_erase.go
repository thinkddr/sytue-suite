// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package webport

import (
	"context"
	"encoding/json"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El borrado definitivo en la bóveda de la web. El anfitrión abre, comprueba y borra; aquí
// se decide lo mismo que en pqvault.Vault, con el mismo catálogo y las mismas reglas
// (storage.ErasePlan). Matrix y un servidor anterior contestan que no saben borrar
// (storage.ErrEraseUnavailable).

const (
	// maxEraseObjects son los objetos que el anfitrión admite por llamada: van todos en
	// una petición al servidor (storage.MaxEraseCommits).
	maxEraseObjects = storage.MaxEraseCommits
	// maxEraseBytes deja sitio para la envoltura de la llamada en el tope del método.
	maxEraseBytes = 8<<20 - 4096
)

type eraseRow struct {
	Object   string                   `json:"object"`
	Parents  []storage.Reference      `json:"parents"`
	Metadata string                   `json:"metadata"`
	Contents []storage.ContentPointer `json:"contents"`
}

// Version es la versión de la bóveda, como pqvault.Vault.Version: se lee ANTES del
// catálogo con el que se decide.
func (s *Storage) Version(ctx context.Context) (int64, error) {
	return s.erase(ctx, StorageEraseVersion, struct{}{})
}

// EraseObjects es pqvault.Vault.EraseObjects por el puerto del anfitrión: por tandas y en
// el orden de `objects`, encadenando la versión que devuelve cada una.
func (s *Storage) EraseObjects(ctx context.Context, version int64, catalog storage.AtomicCatalogSnapshot, objects []storage.EraseObject) error {
	if catalog.Binding.Scope != s.identity.Scope || len(objects) == 0 || version < 0 {
		return ErrRejected
	}
	parts, err := storage.ErasePlan(catalog, objects)
	if err != nil {
		return err
	}
	var batch []json.RawMessage
	size := 0
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		next, err := s.erase(ctx, StorageEraseObjects, struct {
			Version int64             `json:"version"`
			Objects []json.RawMessage `json:"objects"`
		}{version, batch})
		version, batch, size = next, nil, 0
		return err
	}
	for _, part := range parts {
		if part.Source != nil {
			return ErrRejected // Solo lo usa Drive, que en la web no pasa por aquí.
		}
		if len(part.Parents)+len(part.Contents) == 0 {
			continue // Ya estaba eliminado y sin contenido.
		}
		row := eraseRow{Object: part.ObjectID, Parents: part.Parents, Contents: part.Contents}
		if len(part.Parents) > 0 {
			if !json.Valid(part.Metadata) {
				return ErrRejected
			}
			row.Metadata = string(part.Metadata)
		}
		raw, err := json.Marshal(row)
		if err != nil {
			return err
		}
		if len(raw)+1 > maxEraseBytes {
			return ErrRejected
		}
		if len(batch) == maxEraseObjects || size+len(raw)+1 > maxEraseBytes {
			if err := flush(); err != nil {
				return err
			}
		}
		batch, size = append(batch, raw), size+len(raw)+1
	}
	return flush()
}

// erase llama al anfitrión y entiende su respuesta. Lo que el núcleo tiene que distinguir
// llega como respuesta y no como rechazo, que cruza sin decir por qué.
func (s *Storage) erase(ctx context.Context, method Method, input any) (int64, error) {
	var out struct {
		Version *int64 `json:"version"`
		Error   string `json:"error"`
	}
	if err := s.call(ctx, method, input, &out); err != nil {
		return 0, err
	}
	switch out.Error {
	case "":
	case "changed":
		return 0, storage.ErrVaultChanged
	case "erase_unavailable":
		return 0, storage.ErrEraseUnavailable
	default:
		return 0, ErrRejected
	}
	if out.Version == nil || *out.Version < 0 {
		return 0, ErrRejected
	}
	return *out.Version, nil
}
