// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package controller

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// Una copia pedida con el controlador reiniciándose se hace cuando vuelve, y lo que no es
// suyo se lo deja al que avisa.
func TestUnaOrdenEsperaAlControlador(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	id := uuid.New()
	for _, tipo := range []string{service.EventServiceBackup, store.EventDeployReady} {
		ev, err := events.NewEvent(service.EventChannel, tipo, "acme", map[string]any{"service_id": id})
		if err != nil {
			t.Fatal(err)
		}
		if err := events.PublishTx(t.Context(), h.Pool, ev); err != nil {
			t.Fatal(err)
		}
	}

	// Arranca después de que se publicaran: el NOTIFY ya se perdió.
	rec := &restoreRecorder{}
	getter := &fakeGetter{svc: domain.ManagedService{ID: id, Tenant: "acme", Kind: domain.ServicePostgres}}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- events.NewDispatcher(h.Pool, Orders{Services: getter, Provisioner: rec}.Handle, events.DispatcherConfig{
			Channels: []events.Channel{service.EventChannel}, Types: service.OrderEvents,
		}).Run(ctx)
	}()
	pending := func(tipo string) (n int) {
		if err := h.Pool.QueryRow(t.Context(),
			`SELECT count(*) FROM events_outbox WHERE type=$1 AND processed_at IS NULL`, tipo).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for fin := time.Now().Add(10 * time.Second); pending(service.EventServiceBackup) > 0 && time.Now().Before(fin); {
		time.Sleep(20 * time.Millisecond)
	}
	stop()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if rec.did != "backup" {
		t.Errorf("ha hecho %q", rec.did)
	}
	if n := pending(store.EventDeployReady); n != 1 {
		t.Errorf("el aviso del despliegue: %d pendientes, quiero 1", n)
	}
}
