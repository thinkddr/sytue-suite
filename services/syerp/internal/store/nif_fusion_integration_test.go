// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/erp/dominio"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/syerp/db"
)

// El gancho de fusión del ERP decide «misma empresa» con `erp_nif_comparable`, que
// repite en SQL a `dominio.NIFComparable`. La de Go es la que manda: si alguien
// cambia una y no la otra, la fusión juzgaría distinto de lo que dice la prueba
// unitaria, y un falso «igual» borra el perfil fiscal del origen.
func TestNIFComparableEnSQLEsElDeGo(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	casos := []struct{ nif, pais string }{
		{"B12345678", "ES"},
		{"b-12.345.678", "ES"},
		{"ESB12345678", "ES"},
		{"ES B 12345678", "es"},
		{"FRB12345678", "FR"},
		{"FRB12345678", "ES"},
		{"B12345678", "FR"},
		{"EL123456789", "GR"},
		{"123456789", "GR"},
		{"GR123456789", "GR"},
		{"123", "US"},
		{"1-2-3", "us"},
		{"123", "CH"},
		{"123", ""},
		{"", "ES"},
		{" - . ", "ES"},
		{"ñB12345678", "ES"},
		{"ATU12345678", "AT"},
		{"U12345678", "AT"},
		// El código del propio país, aunque no sea el prefijo del IVA.
		{"GR 123 456 789", "GR"},
		{"GRA123", "GR"},
		{"GR", "GR"},
		{"GB123456789", "GB"},
		{"123456789", "GB"},
		{"US123456789", "GB"},
		{"NO123456789MVA", "NO"},
		{"CHE-123.456.789", "CH"},
		{"E123456789", "CH"},
	}
	for _, c := range casos {
		var sql string
		if err := h.Pool.QueryRow(context.Background(), `SELECT erp_nif_comparable($1, $2)`, c.nif, c.pais).Scan(&sql); err != nil {
			t.Fatal(err)
		}
		if goes := domain.NIFComparable(c.nif, c.pais); sql != goes {
			t.Errorf("erp_nif_comparable(%q, %q) = %q; dominio.NIFComparable da %q", c.nif, c.pais, sql, goes)
		}
	}
	// La columna es char(2): el valor llega tal cual desde la tabla y no cambia nada.
	var desdeChar string
	if err := h.Pool.QueryRow(context.Background(), `SELECT erp_nif_comparable('b-12.345.678', 'ES'::char(2))`).Scan(&desdeChar); err != nil || desdeChar != "ESB12345678" {
		t.Fatalf("desde char(2): %q %v", desdeChar, err)
	}
}
