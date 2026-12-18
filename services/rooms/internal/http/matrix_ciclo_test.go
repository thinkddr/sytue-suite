// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package chathttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

// cicloMatrixService apunta con qué origen llegó cada orden sobre la cuenta o
// sobre su paso por una organización.
type cicloMatrixService struct {
	fakeService
	origenes []store.OrigenOrden
}

func (s *cicloMatrixService) MatrixAccountAccess(_ context.Context, _, _ string, _ int64, origen store.OrigenOrden) error {
	s.origenes = append(s.origenes, origen)
	return nil
}

func (s *cicloMatrixService) MatrixTenantAccess(_ context.Context, _, _, _ string, _ int64, origen store.OrigenOrden) error {
	s.origenes = append(s.origenes, origen)
	return nil
}

// Una orden sobre la cuenta es síncrona solo si Sytue ID lo dice con la cabecera:
// entonces Rooms deshace la retirada que marcó si Synapse falla. Sin ella —lo
// que entrega el outbox, o un Sytue ID anterior— está decidida y la marca se
// queda, como antes.
//
// VISTO EN ROJO (2026-12-13): con el handler pasando siempre store.OrdenDecidida,
// «Sytue ID espera la respuesta: origen 0; quiero 1»; pasando siempre
// store.OrdenSincrona, «el outbox o un Sytue ID anterior: origen 1; quiero 0».
func TestLaCabeceraDiceSiLaOrdenDeLaCuentaEsSincrona(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		marcar bool
		quiero store.OrigenOrden
	}{
		{"Sytue ID espera la respuesta", true, store.OrdenSincrona},
		{"el outbox o un Sytue ID anterior", false, store.OrdenDecidida},
	} {
		f := &cicloMatrixService{}
		r := req(http.MethodPost, "/internal/matrix/account-access", `{"subject":"s","status":"suspended","version":3}`, nil, nil)
		if caso.marcar {
			httpx.MarcarOrdenSincrona(r)
		}
		w := httptest.NewRecorder()
		(&Handlers{svc: f}).MatrixAccountAccess(w, r)
		if w.Code != http.StatusNoContent || len(f.origenes) != 1 {
			t.Fatalf("%s: respondió %d con %d órdenes; quiero 204 con una", caso.nombre, w.Code, len(f.origenes))
		}
		if f.origenes[0] != caso.quiero {
			t.Errorf("%s: origen %d; quiero %d", caso.nombre, f.origenes[0], caso.quiero)
		}
	}
}

// Lo mismo para una orden sobre el paso por una organización: Sytue ID la manda
// síncrona al quitar a alguien, suspender la organización o fusionarla, y
// entonces Rooms deshace la retirada que marcó si Synapse no la aplica.
//
// VISTO EN ROJO (2026-12-14): con el handler pasando siempre store.OrdenDecidida,
// «Sytue ID espera la respuesta: origen 0; quiero 1»; pasando siempre
// store.OrdenSincrona, «el outbox o un Sytue ID anterior: origen 1; quiero 0».
func TestLaCabeceraDiceSiLaOrdenDeLaOrganizacionEsSincrona(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		marcar bool
		quiero store.OrigenOrden
	}{
		{"Sytue ID espera la respuesta", true, store.OrdenSincrona},
		{"el outbox o un Sytue ID anterior", false, store.OrdenDecidida},
	} {
		f := &cicloMatrixService{}
		r := req(http.MethodPost, "/internal/matrix/tenant-access", `{"subject":"s","tenant":"acme","status":"removed","version":3}`, nil, nil)
		if caso.marcar {
			httpx.MarcarOrdenSincrona(r)
		}
		w := httptest.NewRecorder()
		(&Handlers{svc: f}).MatrixTenantAccess(w, r)
		if w.Code != http.StatusNoContent || len(f.origenes) != 1 {
			t.Fatalf("%s: respondió %d con %d órdenes; quiero 204 con una", caso.nombre, w.Code, len(f.origenes))
		}
		if f.origenes[0] != caso.quiero {
			t.Errorf("%s: origen %d; quiero %d", caso.nombre, f.origenes[0], caso.quiero)
		}
	}
}
