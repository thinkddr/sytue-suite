// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package almacenprueba es lo que comparten las pruebas de los repositorios que guardan
// una instantánea por revisión del catálogo sobre el almacén de Sytue Office
// (contacts/foto.go, calendar/foto.go): otro repositorio sobre el mismo almacén, como el
// de otro proceso, y otro que escribe justo mientras el primero publica. Estaba copiado
// en las pruebas de Contacts y Calendar iba a ser la segunda copia. Solo lo importan las
// pruebas.
package almacenprueba

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// OtroDiario es un diario transitorio del motor aparte, como el de otro proceso u otro
// dispositivo: con él, otro repositorio sobre el mismo almacén no comparte lo que el
// primero tiene pendiente ni lo que ya vio.
func OtroDiario(tb testing.TB) *offline.Store {
	tb.Helper()
	dir := tb.TempDir()
	diario, err := offline.OpenWithSecretsContext(context.Background(), filepath.Join(dir, "diario"), almacen.ClaveEnFichero{Dir: filepath.Join(dir, "clave")})
	if err != nil {
		tb.Fatal(err)
	}
	return diario
}

// Cruce es el puerto del almacén con un gancho que corre una vez, justo antes de
// publicar el siguiente índice: lo que otro escribe mientras este repositorio publica
// el suyo. Se pone con Antes.
type Cruce struct {
	*almacen.Puerto
	mu    sync.Mutex
	antes func()
}

// Antes hace que f corra antes de la siguiente publicación, y solo de esa.
func (c *Cruce) Antes(f func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.antes = f
}

func (c *Cruce) PutStorageObjectAt(ctx context.Context, t storage.PublicationTarget, txn, objeto, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	c.mu.Lock()
	antes := c.antes
	c.antes = nil
	c.mu.Unlock()
	if antes != nil {
		antes()
	}
	return c.Puerto.PutStorageObjectAt(ctx, t, txn, objeto, revision, commit)
}
