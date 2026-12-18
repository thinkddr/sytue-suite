// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Una fusión cancelada con `id cancel-merge` lleva en la API su motivo y cuándo: sin
// ellos, la consola la pinta igual que una que se paró sola. Las demás no los llevan.
//
// VISTO EN ROJO (2026-12-14): sin el bloque de mergeWire, «cancel_reason = <nil>;
// quiero "las dos empresas ya no se juntan"».
func TestFusionCanceladaDicePorQueYCuando(t *testing.T) {
	cuando := time.Date(2026, 12, 14, 10, 30, 0, 0, time.FixedZone("CET", 3600))
	cancelada := store.OrgMerge{ID: "m", Status: "aborted", CancelReason: "las dos empresas ya no se juntan", CancelledAt: &cuando}
	w := mergeWire(cancelada)
	if got := w["cancel_reason"]; got != "las dos empresas ya no se juntan" {
		t.Fatalf("cancel_reason = %v; quiero %q", got, cancelada.CancelReason)
	}
	if got := w["cancelled_at"]; got != "2026-12-14T09:30:00Z" {
		t.Fatalf("cancelled_at = %v; quiero la fecha en UTC", got)
	}
	for _, k := range []string{"cancel_reason", "cancelled_at"} {
		if got, ok := mergeWire(store.OrgMerge{ID: "m", Status: "failed"})[k]; ok {
			t.Errorf("una fusión parada lleva %s = %v", k, got)
		}
	}
}
