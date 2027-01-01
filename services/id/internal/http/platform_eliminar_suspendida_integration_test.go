// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"net/http"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Desde la plataforma, eliminar una organización que se suspendió con Rooms en
// pie no espera a Rooms: con Rooms caído responde 200 y la deja eliminada (la
// retirada de sus miembros va al outbox, store.comoRetirarDesdeLaPlataforma).
// Suspender una activa con Rooms caído sigue siendo 503
// (TestPlatformSuspenderConRoomsCaidoDiceLaCausa).
func TestPlatformEliminarUnaSuspendidaConRoomsCaido(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	conMFA := []string{"pwd", "mfa"}
	solo := pimActor(t, l, "unico-eliminar@id.test")
	if rec := l.pimReq(t, http.MethodPost, "/api/v1/platform/activate", solo, conMFA,
		`{"justification":"pruebas"}`); rec.Code != http.StatusOK {
		t.Fatalf("elevar: código=%d body=%s", rec.Code, rec.Body)
	}
	org, vuelve := orgConMiembroYRoomsCaido(t, l, "eliminar-suspendida")

	vuelve()
	if rec := l.pimReq(t, http.MethodPost, "/api/v1/platform/orgs/"+org.ID+"/status", solo, conMFA,
		`{"status":"suspended","reason":"impago"}`); rec.Code != http.StatusOK {
		t.Fatalf("suspender con Rooms en pie: %d %s", rec.Code, rec.Body)
	}

	dejarRoomsCaido(t, l)
	if rec := l.pimReq(t, http.MethodPost, "/api/v1/platform/orgs/"+org.ID+"/status", solo, conMFA,
		`{"status":"deleted","reason":"baja del contrato"}`); rec.Code != http.StatusOK {
		t.Fatalf("eliminar una suspendida con Rooms caído: %d %s; quiero 200", rec.Code, rec.Body)
	}
	if o, _ := l.st.GetPlatformOrg(l.ctx, org.ID); o.Status != domain.StatusDeleted {
		t.Fatalf("eliminar una suspendida con Rooms caído la dejó %q", o.Status)
	}
}
