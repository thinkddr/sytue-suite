// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build cgo

package matrix

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

func TestDeviceStoreHoldsNoTransactionWhileSuspended(t *testing.T) {
	iosLocks(t)
	db, err := openDeviceStore(filepath.Join(t.TempDir(), "device.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := t.Context()
	var mode string
	if err := db.QueryRow(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal mode %q, want cryptohelper's: %v", mode, err)
	}
	if _, err := db.Exec(ctx, "CREATE TABLE t (n INTEGER)"); err != nil {
		t.Fatal(err)
	}
	count := func() (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM t").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// A transaction under way ends before the app is suspended.
	inside, finished := make(chan struct{}), make(chan error, 1)
	go func() {
		finished <- db.DoTxn(ctx, nil, func(ctx context.Context) error {
			close(inside)
			time.Sleep(20 * time.Millisecond)
			_, err := db.Exec(ctx, "INSERT INTO t VALUES (1)")
			return err
		})
	}()
	<-inside
	ajustes.AppEnFondo()
	ajustes.FondoAgotado()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("the app is suspended with a transaction open (iOS 0xdead10cc)")
	}

	// And none starts until it is back, in a transaction or on its own.
	for name, write := range map[string]func(context.Context) error{
		"statement": func(ctx context.Context) error {
			_, err := db.Exec(ctx, "INSERT INTO t VALUES (2)")
			return err
		},
		"transaction": func(ctx context.Context) error {
			return db.DoTxn(ctx, nil, func(ctx context.Context) error {
				_, err := db.Exec(ctx, "INSERT INTO t VALUES (3)")
				return err
			})
		},
	} {
		wait, cancel := context.WithTimeout(ctx, 60*time.Millisecond)
		if err := write(wait); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%s ran without background time: %v", name, err)
		}
		cancel()
	}
	ajustes.AppEnPrimerPlano()
	if n := count(); n != 1 {
		t.Fatalf("%d rows, want the one that was committed", n)
	}

	// With background time everything runs, and rolling back leaves nothing held.
	ajustes.AppEnFondo()
	failed := errors.New("rolled back")
	if err := db.DoTxn(ctx, nil, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "INSERT INTO t VALUES (4)"); err != nil {
			return err
		}
		return failed
	}); !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if n := count(); n != 1 {
		t.Fatalf("%d rows after the rollback", n)
	}
	started := time.Now()
	ajustes.FondoAgotado()
	if waited := time.Since(started); waited > 100*time.Millisecond {
		t.Fatalf("something still holds the store: waited %s", waited)
	}
}
