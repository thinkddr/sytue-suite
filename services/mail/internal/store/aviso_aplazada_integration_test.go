// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// El aviso de correo aplazado (migración 0044): uno por cuenta y ventana, exacto
// aunque lo pidan varias réplicas a la vez, que se puede soltar si no sale, y que no
// cruza organizaciones.
package store_test

import (
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

func TestElAvisoDeCorreoAplazadoSaleUnaVezPorVentana(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	ada := seedAccount(ctx, t, st, "ada@sytue.eu")
	bob := seedAccount(ctx, t, st, "bob@sytue.eu")
	const dia = 24 * time.Hour

	marca, ok, err := st.ReservarAvisoAplazada(ctx, ada.ID, dia)
	if err != nil || !ok || marca.IsZero() {
		t.Fatalf("primera reserva = %v, %v (err=%v)", marca, ok, err)
	}
	if _, ok, err := st.ReservarAvisoAplazada(ctx, ada.ID, dia); err != nil || ok {
		t.Fatalf("segunda reserva dentro de la ventana = %v (err=%v)", ok, err)
	}
	// Otra cuenta lleva su propia cuenta.
	if _, ok, err := st.ReservarAvisoAplazada(ctx, bob.ID, dia); err != nil || !ok {
		t.Fatalf("otra cuenta = %v (err=%v)", ok, err)
	}
	// Pasada la ventana, vuelve a tocar.
	time.Sleep(10 * time.Millisecond)
	if _, ok, err := st.ReservarAvisoAplazada(ctx, ada.ID, time.Millisecond); err != nil || !ok {
		t.Fatalf("pasada la ventana = %v (err=%v)", ok, err)
	}
	// Desde otra organización no se reserva nada de una cuenta que no es suya.
	if _, ok, err := st.ReservarAvisoAplazada(tenantCtx("other"), bob.ID, time.Millisecond); err != nil || ok {
		t.Fatalf("otra organización reservó = %v (err=%v)", ok, err)
	}
}

// Si el aviso no sale, soltar la reserva deja que el siguiente aplazamiento lo vuelva a
// intentar; soltar una marca que ya no es la de la fila no la toca.
func TestSoltarElAvisoDeCorreoAplazado(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	ada := seedAccount(ctx, t, st, "ada@sytue.eu")
	const dia = 24 * time.Hour

	marca, ok, err := st.ReservarAvisoAplazada(ctx, ada.ID, dia)
	if err != nil || !ok {
		t.Fatalf("reserva = %v (err=%v)", ok, err)
	}
	if err := st.SoltarAvisoAplazada(ctx, ada.ID, marca.Add(-time.Second)); err != nil {
		t.Fatalf("soltar otra marca: %v", err)
	}
	if _, ok, _ := st.ReservarAvisoAplazada(ctx, ada.ID, dia); ok {
		t.Fatal("soltar una marca ajena borró la reserva")
	}
	if err := st.SoltarAvisoAplazada(ctx, ada.ID, marca); err != nil {
		t.Fatalf("soltar: %v", err)
	}
	if _, ok, err := st.ReservarAvisoAplazada(ctx, ada.ID, dia); err != nil || !ok {
		t.Fatalf("tras soltar = %v (err=%v)", ok, err)
	}
}

// Varias réplicas que aplazan a la vez el correo de la misma cuenta: solo una avisa.
func TestElAvisoDeCorreoAplazadoEsUnoEntreReplicas(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	ada := seedAccount(ctx, t, st, "ada@sytue.eu")

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		reservas int
	)
	for range 8 {
		wg.Go(func() {
			_, ok, err := st.ReservarAvisoAplazada(ctx, ada.ID, 24*time.Hour)
			if err != nil {
				t.Errorf("reservar: %v", err)
			}
			if ok {
				mu.Lock()
				reservas++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if reservas != 1 {
		t.Fatalf("%d réplicas reservaron el mismo aviso", reservas)
	}
}
