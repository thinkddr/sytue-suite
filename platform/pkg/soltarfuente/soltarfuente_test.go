// SPDX-License-Identifier: Apache-2.0
package soltarfuente

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

func TestAvisoYErrores(t *testing.T) {
	one := Aviso(storage.Scope{Tenant: "acme", Subject: "ana", Product: "hub"})
	if one.Source != "one" || one.Type != TipoAviso || one.Params["name"] != "Sytue One" || one.Level != "warning" {
		t.Fatal("aviso de One", one)
	}
	if n := Aviso(storage.Scope{Tenant: "acme", Subject: "ana", Product: "sheets"}); n.Source != "sheets" || n.Params["name"] != "Sytue Calcus" {
		t.Fatal("aviso de Calcus", n)
	}
	// Sin su marca, la campana decía «photos ha vuelto…». VISTO EN ROJO (2026-12-06)
	// quitando "photos" de nombres: «aviso de Photos {acme ana photos
	// security.storage.released warning photos ha vuelto a los datos del servidor
	// map[name:photos]}».
	if n := Aviso(storage.Scope{Tenant: "acme", Subject: "ana", Product: "photos"}); n.Source != "photos" || n.Params["name"] != "Sytue Photos" || n.Title != "Sytue Photos ha vuelto a los datos del servidor" {
		t.Fatal("aviso de Photos", n)
	}
	for err, code := range map[error]string{
		fmt.Errorf("x: %w", pg.ErrPrivateStorageReleaseStale): "private_storage_release_stale",
		pg.ErrPrivateStorageScope:                             "storage_identity_changed",
		&pgconn.PgError{Code: "PST01"}:                        "private_storage_frozen",
		errors.New("cualquier otra cosa"):                     "internal",
	} {
		got := Error(err)
		if internal := code == "internal" && got.Status == http.StatusInternalServerError; got.Code != code && !internal {
			t.Errorf("%v: %s", err, got.Code)
		}
	}
	if _, err := Handler(Config{Product: "notes"}); err == nil {
		t.Fatal("sin Soltar no hay ruta")
	}
}
