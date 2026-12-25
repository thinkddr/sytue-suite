// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// El almacenamiento se cobra una sola vez por tramo, y lo que se anotaba al abrir el panel
// (unidad 'gb') no se cobra ni suelto ni después de agregarse por meses.
func TestElAlmacenamientoSeCobraUnaVez(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx, fondo := tenantCtx("acme"), context.Background()
	p := seedProject(ctx, t, st, "tienda")

	bucket := func(proyecto uuid.UUID, nombre string) uuid.UUID {
		t.Helper()
		m, err := st.ProvisionService(ctx, store.NewServiceRecord{ProjectID: proyecto, Kind: domain.ServiceStorage, Name: nombre}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.MarkServiceReady(fondo, "acme", m.ID, m.UpdatedAt, map[string]string{"bucket": nombre}, nil); err != nil {
			t.Fatal(err)
		}
		return m.ID
	}
	vivo := bucket(p.ID, "vivo")
	borrado := seedProject(ctx, t, st, "borrado")
	bucket(borrado.ID, "de-un-proyecto-borrado")
	if err := st.DeleteProject(ctx, borrado.ID); err != nil {
		t.Fatal(err)
	}

	// Recién creado no toca todavía: empieza a contar en ese momento, no desde siempre.
	if bs, err := st.ListBucketsToMeter(fondo, time.Now().Add(-time.Hour)); err != nil || len(bs) != 0 {
		t.Fatalf("recién creado: %+v, %v", bs, err)
	}

	desde := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	now := desde.Add(6 * time.Hour)
	if err := h.Pool.InMaintenanceTx(fondo, func(tx pgx.Tx) error {
		_, err := tx.Exec(fondo, `UPDATE managed_services SET metered_at = $1`, desde)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	bs, err := st.ListBucketsToMeter(fondo, now)
	if err != nil || len(bs) != 1 || bs[0].ServiceID != vivo || bs[0].Bucket != "vivo" || !bs[0].MeteredAt.Equal(desde) {
		t.Fatalf("por medir: %+v, %v; quiero solo el bucket vivo", bs, err)
	}

	// Dos controladores midiendo a la vez el mismo tramo: solo cuenta uno.
	tramo := []store.StorageWindow{{From: desde, To: now, GBMonth: 0.5}}
	for i, quiero := range []bool{true, false} {
		if ok, err := st.RecordStorageUsage(fondo, bs[0], now, tramo); err != nil || ok != quiero {
			t.Fatalf("anotación %d: %v, %v; quiero %v", i, ok, err, quiero)
		}
	}
	if bs, err := st.ListBucketsToMeter(fondo, now.Add(-time.Second)); err != nil || len(bs) != 0 {
		t.Fatalf("tras medir sigue pendiente: %+v, %v", bs, err)
	}

	// Las visitas de antes.
	for range 3 {
		if err := st.RecordUsage(fondo, store.UsageInput{
			Tenant: "acme", ProjectID: &p.ID, Metric: "storage_gb", Quantity: 40, Unit: "gb", PeriodFrom: desde, PeriodTo: now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	enero, febrero := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	comprobar := func(cuando string) {
		t.Helper()
		uso, err := st.SummarizeUsage(ctx, enero, febrero)
		if err != nil || len(uso) != 1 || uso[0].Metric != "storage_gb" || math.Abs(uso[0].Total-0.5) > 1e-9 {
			t.Errorf("%s: %+v, %v; quiero 0,5 GB·mes", cuando, uso, err)
		}
		if det, err := st.ListUsage(ctx, enero, febrero, 0); err != nil || len(det) != 1 {
			t.Errorf("%s, detalle: %+v, %v; quiero una fila", cuando, det, err)
		}
	}
	comprobar("recién anotado")
	if _, err := st.PurgeExpired(fondo, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), 10); err != nil {
		t.Fatal(err)
	}
	comprobar("agregado por meses")
	// No se borran: hacen falta para revisar las facturas que ya salieron.
	if n := maintCount(t, h.Pool, `SELECT count(*) FROM usage_records WHERE metric='storage_gb' AND unit='gb' AND quantity=120`); n != 1 {
		t.Errorf("las visitas antiguas: %d filas mensuales; quiero 1", n)
	}

	// Una organización del plan gratuito que solo tiene visitas no recibe factura de 0 €.
	otra := tenantCtx("globex")
	if _, err := st.GetOrCreateBillingAccount(otra); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordUsage(fondo, store.UsageInput{
		Tenant: "globex", Metric: "storage_gb", Quantity: 40, Unit: "gb", PeriodFrom: desde, PeriodTo: now,
	}); err != nil {
		t.Fatal(err)
	}
	if ts, err := st.ListTenantsToInvoice(fondo, enero, febrero, 0); err != nil || !slices.Equal(ts, []string{"acme"}) {
		t.Errorf("a facturar: %v, %v; quiero solo acme, que sí ha almacenado", ts, err)
	}
}
