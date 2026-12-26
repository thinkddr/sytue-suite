// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// Al terminar de aprovisionar, la configuración que pidió el cliente sigue ahí: el
// aprovisionador solo devuelve lo suyo.
func TestMarcarListoConservaLoQuePidioElCliente(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx, fondo := tenantCtx("acme"), context.Background()
	p := seedProject(ctx, t, st, "web")
	m, err := st.ProvisionService(ctx, store.NewServiceRecord{
		ProjectID: p.ID, Kind: domain.ServiceWorker, Name: "cola",
		Config: map[string]string{"image": "r/web:1", "command": "node cola.js", "replicas": "9"},
	}, 0)
	if err != nil {
		t.Fatalf("ProvisionService: %v", err)
	}
	if err := st.MarkServiceReady(fondo, "acme", m.ID, m.UpdatedAt,
		map[string]string{"state": "running", "replicas": "3"}, []byte("sellado")); err != nil {
		t.Fatalf("MarkServiceReady: %v", err)
	}
	got, err := st.GetService(ctx, m.ID)
	if err != nil {
		t.Fatalf("GetService: %v", err)
	}
	for k, v := range map[string]string{"image": "r/web:1", "command": "node cola.js", "state": "running", "replicas": "3"} {
		if got.Config[k] != v {
			t.Errorf("config[%q] = %q, se esperaba %q", k, got.Config[k], v)
		}
	}
	if !got.HasCredentials {
		t.Error("HasCredentials debe ser cierto con creds_enc puesto")
	}

	// Reaprovisionar sin credenciales nuevas deja las que había, y mientras está en la
	// cola un despliegue las sigue recibiendo.
	if _, err := st.UpdateServiceConfig(ctx, m.ID, nil, map[string]string{"replicas": "4"}); err != nil {
		t.Fatalf("UpdateServiceConfig: %v", err)
	}
	creds, err := st.ResolveServiceCreds(fondo, "acme", p.ID, domain.TargetProduction)
	if err != nil || string(creds["worker"]) != "sellado" {
		t.Errorf("un despliegue con el servicio en la cola se queda sin credenciales: %q, %v", creds["worker"], err)
	}
	cur, _ := st.GetService(ctx, m.ID)
	if err := st.MarkServiceReady(fondo, "acme", m.ID, cur.UpdatedAt, nil, nil); err != nil {
		t.Fatalf("MarkServiceReady sin credenciales: %v", err)
	}
	creds, _ = st.ResolveServiceCreds(fondo, "acme", p.ID, domain.TargetProduction)
	if string(creds["worker"]) != "sellado" {
		t.Errorf("las credenciales se perdieron al reaprovisionar: %q", creds["worker"])
	}
}

// Lo que alguien haga mientras el controlador aprovisiona manda: un servicio borrado no
// vuelve a «listo», y uno cambiado se repite con el cambio.
func TestMarcarListoNoPisaUnBorradoNiUnCambio(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx, fondo := tenantCtx("acme"), context.Background()
	p := seedProject(ctx, t, st, "web")
	alta := func(nombre string) domain.ManagedService {
		t.Helper()
		if _, err := st.ProvisionService(ctx, store.NewServiceRecord{
			ProjectID: p.ID, Kind: domain.ServiceCron, Name: nombre, Config: map[string]string{"schedule": "0 3 * * *"},
		}, 0); err != nil {
			t.Fatalf("ProvisionService: %v", err)
		}
		// Como lo lee el controlador.
		pend, err := st.ListPendingServices(fondo, 10)
		if err != nil || len(pend) != 1 {
			t.Fatalf("ListPendingServices: %d, %v", len(pend), err)
		}
		return pend[0]
	}

	borrado := alta("uno")
	if err := st.DeleteService(ctx, borrado.ID); err != nil {
		t.Fatalf("DeleteService: %v", err)
	}
	if err := st.MarkServiceReady(fondo, "acme", borrado.ID, borrado.UpdatedAt, nil, nil); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("err = %v, se esperaba ErrConflict", err)
	}
	if got, _ := st.GetService(ctx, borrado.ID); got.Status != domain.ServiceDeleting {
		t.Errorf("el servicio borrado volvió a %q", got.Status)
	}
	if err := st.FinalizeServiceDeletion(fondo, "acme", borrado.ID); err != nil {
		t.Fatalf("FinalizeServiceDeletion: %v", err)
	}

	cambiado := alta("dos")
	if _, err := st.UpdateServiceConfig(ctx, cambiado.ID, nil, map[string]string{"schedule": "0 5 * * *"}); err != nil {
		t.Fatalf("UpdateServiceConfig: %v", err)
	}
	if err := st.MarkServiceReady(fondo, "acme", cambiado.ID, cambiado.UpdatedAt,
		map[string]string{"schedule": "0 3 * * *"}, nil); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("err = %v, se esperaba ErrConflict", err)
	}
	got, _ := st.GetService(ctx, cambiado.ID)
	if got.Status != domain.ServiceProvisioning || got.Config["schedule"] != "0 5 * * *" {
		t.Errorf("el cambio se perdió: %s %v", got.Status, got.Config)
	}
}

// Con dos bases de datos en el proyecto, la app recibe siempre la misma: la más antigua,
// que es la que enseña el panel. Retocar una no puede cambiar a cuál apunta la app.
func TestConDosBasesLaAppRecibeSiempreLaMasAntigua(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	st := store.New(h.Pool)
	ctx, fondo := tenantCtx("acme"), context.Background()
	p := seedProject(ctx, t, st, "web")
	for _, n := range []string{"primera", "segunda"} {
		m, err := st.ProvisionService(ctx, store.NewServiceRecord{ProjectID: p.ID, Kind: domain.ServicePostgres, Name: n}, 0)
		if err != nil {
			t.Fatalf("ProvisionService: %v", err)
		}
		if err := st.MarkServiceReady(fondo, "acme", m.ID, m.UpdatedAt, nil, []byte(n)); err != nil {
			t.Fatalf("MarkServiceReady: %v", err)
		}
	}
	creds, err := st.ResolveServiceCreds(fondo, "acme", p.ID, domain.TargetProduction)
	if err != nil || string(creds["postgres"]) != "primera" {
		t.Errorf("la app recibe %q, se esperaba «primera» (%v)", creds["postgres"], err)
	}
}
