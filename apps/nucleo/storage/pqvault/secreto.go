// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

// Los secretos con nombre: un valor JSON pequeño que se guarda UNA vez en la bóveda y
// se lee por su transacción, sin recorrerla. Son un registro `content` cifrado como los
// demás, así que el servidor no puede leerlos. Es `readSecret`/`writeSecret` de la web
// (`packages/offline/src/vault/pq-vault.ts`): lo que guarda una lo abre la otra. Los
// usan el correo (correo.go) y las claves de los cuadernos (cuadernos.go).

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// secreto es dónde vive un secreto con nombre y cuánto puede ocupar.
type secreto struct {
	transaccion, objeto string
	maximo              int
}

// leerSecreto devuelve el secreto, que es de quien llama (y lo borra). `found` es falso
// si no se ha guardado nunca.
func (v *Vault) leerSecreto(ctx context.Context, s secreto) (value []byte, found bool, err error) {
	record, found, err := v.Find(ctx, s.transaccion)
	if err != nil || !found {
		return nil, false, err
	}
	if record.ObjectID != s.objeto || record.RevisionID != "v1" || record.Role != "content" || len(record.Previous) != 0 ||
		len(record.Payload) > s.maximo || !json.Valid(record.Payload) {
		clear(record.Payload)
		return nil, false, ErrIdentity
	}
	return record.Payload, true, nil
}

// escribirSecreto guarda el secreto. Es de una sola escritura: repetirla con los mismos
// bytes no hace nada; con otros, falla.
func (v *Vault) escribirSecreto(ctx context.Context, s secreto, value []byte) error {
	if len(value) > s.maximo || !json.Valid(value) {
		return storage.ErrRecord
	}
	record := storage.Record{Version: 1, Scope: v.scope, ObjectID: s.objeto, RevisionID: "v1", Role: "content", Payload: bytes.Clone(value)}
	defer clear(record.Payload)
	_, err := v.PutStorageRecord(ctx, s.transaccion, record)
	if err == nil {
		return nil
	}
	// Un reintento tras una escritura que sí llegó choca con su propio cifrado:
	// vale si lo guardado es lo mismo.
	saved, found, readErr := v.leerSecreto(ctx, s)
	if readErr != nil || !found {
		return err
	}
	defer clear(saved)
	if subtle.ConstantTimeCompare(saved, value) != 1 {
		return err
	}
	return nil
}
