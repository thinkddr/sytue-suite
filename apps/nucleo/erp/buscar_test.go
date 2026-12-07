// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/storagetest"
)

// erpPrivado es la fachada del ERP sobre un repositorio privado en memoria, sin red.
func erpPrivado(t *testing.T) *api.ERP {
	t.Helper()
	scope := storage.Scope{Tenant: "local", Subject: "persona", Product: "erp"}
	journal, err := offline.OpenWithSecrets(t.TempDir(), &authtest.Secrets{})
	if err != nil {
		t.Fatal(err)
	}
	repo, err := erp.New(records.Config{
		Context: context.Background(), Scope: scope, Crypto: storagetest.NuevaMemoria(scope),
		Gateway: api.NewDrive("https://sin-red.invalid", nil, nil), Journal: journal,
		Source: storagetest.NuevoOrigenVacio(scope),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := almacen.Preparar(t.Context(), repo); err != nil {
		t.Fatal("preparar:", err)
	}
	e, err := api.NewERP("https://sin-red.invalid", nil, nil, "es").WithPrivateData(repo)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// La búsqueda de todos los modelos, sin término, es la actividad reciente del ERP que lee
// One: lo último editado primero y de cualquier modelo. Antes la fachada privada iba al
// servicio, donde con la cuenta fuera solo queda lo congelado.
//
// VISTO EN ROJO (2026-12-06): sin la rama privada de `api.ERP.Buscar`, la búsqueda
// salió hacia `/api/v1/search` y falló con ErrPrivateERPOperation; ordenando por
// CreadoEn en vez de EditadoEn, el cliente editado el último quedó al final.
func TestBuscarDelERPPrivadoEsDeTodosLosModelosYPorEdicion(t *testing.T) {
	e := erpPrivado(t)
	ctx := t.Context()
	cliente, err := e.Crear(ctx, "cliente", map[string]any{"nombre": "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	if _, err := e.Crear(ctx, "factura", map[string]any{"nombre": "Factura de Acme"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	if _, err := e.Crear(ctx, "producto", map[string]any{"nombre": "Tornillo"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	if _, err := e.Actualizar(ctx, "cliente", cliente.ID, map[string]any{"nombre": "Acme S.L."}); err != nil {
		t.Fatal(err)
	}

	todos, err := e.Buscar(ctx, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := etiquetas(todos), []string{"Acme S.L.", "Tornillo", "Factura de Acme"}; !slices.Equal(got, want) {
		t.Fatalf("sin término = %v, quiero %v (lo último editado primero, de cualquier modelo)", got, want)
	}
	acme, err := e.Buscar(ctx, "acme", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := etiquetas(acme); !slices.Equal(got, []string{"Acme S.L."}) {
		t.Fatalf("«acme» con límite 1 = %v", got)
	}
}

func etiquetas(regs []api.ERPRegistro) []string {
	out := make([]string, len(regs))
	for i, r := range regs {
		out[i] = r.Etiqueta
	}
	return out
}
