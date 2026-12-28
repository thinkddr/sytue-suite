// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

// Las claves de los cuadernos cifrados de Sytue Notepads, en la bóveda de la persona
// (ADR 0100). Un cuaderno se cifra con una contraseña propia, así que cada equipo la
// volvía a pedir en cada apertura. Lo que se guarda aquí no es la contraseña: es la
// clave ya derivada, cifrada como cualquier otro registro de la bóveda, que solo abre la
// clave de desbloqueo de la persona. El servidor sigue sin poder leer el cuaderno.
//
// Mismo formato que la web (`packages/offline/src/vault/notebook-keys.ts`); el vector de
// las dos pruebas es el mismo.

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

const (
	dominioCuaderno  = "sytue-notebook-key-v1"
	notebookKeyLen   = 32
	maxNotebookBytes = 256
)

// NotebookKeyRef es un cuaderno con la contraseña que tiene AHORA: su identificador y
// los parámetros de derivación. Cambiar la contraseña cambia la sal, y con ella el
// nombre: la clave de antes no se confunde con la nueva.
type NotebookKeyRef struct {
	ID         string
	Salt       string
	Iterations int
}

// Name identifica la clave sin decir de qué cuaderno es.
func (r NotebookKeyRef) Name() (string, error) {
	if r.ID == "" || r.Salt == "" || r.Iterations <= 0 || strings.ContainsRune(r.ID+r.Salt, 0) {
		return "", storage.ErrRecord
	}
	sum := sha256.Sum256([]byte(strings.Join([]string{dominioCuaderno, r.ID, r.Salt, strconv.Itoa(r.Iterations)}, "\x00")))
	return hex.EncodeToString(sum[:]), nil
}

func (r NotebookKeyRef) secreto() (secreto, error) {
	name, err := r.Name()
	if err != nil {
		return secreto{}, err
	}
	return secreto{transaccion: "notebook_key_" + name, objeto: "notebook_" + name, maximo: maxNotebookBytes}, nil
}

type notebookKey struct {
	Version int    `json:"v"`
	Key     string `json:"key"`
}

// ReadNotebookKey lee la clave de un cuaderno. `found` es falso si nadie la ha guardado.
// Quien la usa la comprueba contra el testigo del cuaderno (api.ComprobarClaveNotas).
func (v *Vault) ReadNotebookKey(ctx context.Context, ref NotebookKeyRef) (key []byte, found bool, err error) {
	donde, err := ref.secreto()
	if err != nil {
		return nil, false, err
	}
	raw, found, err := v.leerSecreto(ctx, donde)
	if err != nil || !found {
		return nil, false, err
	}
	defer clear(raw)
	var saved notebookKey
	if json.Unmarshal(raw, &saved) != nil || saved.Version != 1 {
		return nil, false, ErrIdentity
	}
	key, err = base64.StdEncoding.DecodeString(saved.Key)
	if err != nil || len(key) != notebookKeyLen {
		clear(key)
		return nil, false, ErrIdentity
	}
	return key, true, nil
}

// WriteNotebookKey guarda la clave de un cuaderno para los demás equipos de la persona.
func (v *Vault) WriteNotebookKey(ctx context.Context, ref NotebookKeyRef, key []byte) error {
	donde, err := ref.secreto()
	if err != nil {
		return err
	}
	if len(key) != notebookKeyLen {
		return storage.ErrRecord
	}
	raw, err := json.Marshal(notebookKey{Version: 1, Key: base64.StdEncoding.EncodeToString(key)})
	if err != nil {
		return err
	}
	defer clear(raw)
	return v.escribirSecreto(ctx, donde, raw)
}
