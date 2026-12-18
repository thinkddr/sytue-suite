// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// «Reanudar» una fusión detenida (POST /api/v1/platform/merges/{id}/resume) la
// devuelve a la cola: antes solo despertaba al ejecutor, que solo descubre las
// pendientes y en marcha, así que una `failed` se quedaba parada aunque la consola
// dijera que se había reanudado. La respuesta dice `pending`. Con otra fusión
// abierta sobre una de las dos organizaciones, o cancelada, contesta 409 y no
// cambia nada.
func TestPlatformReanudarUnaDetenidaLaDevuelveALaCola(t *testing.T) {
	l := newLiveServer(t)
	pide, _ := dosAdmins(t, l)
	conMFA := []string{"pwd", "mfa"}
	crear := func(slug string) domain.Organization {
		o, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: slug, Name: slug})
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	origen, destino, otro := crear("absorbida"), crear("receptora"), crear("otra")
	m, err := l.st.CreateOrgMerge(l.ctx, nil, origen.ID, destino.ID, pide)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.st.FinishOrgMerge(l.ctx, m.ID, "merge preflight: choque en hub"); err != nil {
		t.Fatal(err)
	}
	reanudar := func() (int, string) {
		rec := l.pimReq(t, http.MethodPost, "/api/v1/platform/merges/"+m.ID+"/resume", pide, conMFA, "")
		var cuerpo struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &cuerpo)
		return rec.Code, cuerpo.Status
	}
	estado := func() string {
		got, err := l.st.GetOrgMerge(l.ctx, m.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got.Status
	}

	if codigo, status := reanudar(); codigo != http.StatusAccepted || status != "pending" || estado() != "pending" {
		t.Fatalf("reanudar una detenida: código %d, respuesta %q, en la base %q; quiero 202 y pending", codigo, status, estado())
	}
	intents, err := l.st.RecoverableMergeIntentsPage(l.ctx, "")
	if err != nil || len(intents) != 1 || intents[0].ID != m.ID {
		t.Fatalf("el ejecutor no la encuentra: %+v %v", intents, err)
	}

	// Otra fusión abierta con el mismo destino: reanudar esta pisaría sus filas.
	if err := l.st.FinishOrgMerge(l.ctx, m.ID, "otra vez"); err != nil {
		t.Fatal(err)
	}
	otra, err := l.st.CreateOrgMerge(l.ctx, nil, otro.ID, destino.ID, pide)
	if err != nil {
		t.Fatal(err)
	}
	if codigo, _ := reanudar(); codigo != http.StatusConflict || estado() != "failed" {
		t.Fatalf("con otra fusión abierta sobre el destino: código %d y %q en la base; quiero 409 y failed", codigo, estado())
	}

	// Cancelada no vuelve.
	if err := l.st.FinishOrgMerge(l.ctx, otra.ID, "parada"); err != nil {
		t.Fatal(err)
	}
	session, err := pg.TrySessionLock(l.ctx, l.pool, "organization-operation:"+m.ID, pg.OrganizationOperationLockGroup)
	if err != nil {
		t.Fatal(err)
	}
	_, err = l.st.WithDatabase(session).CancelOwnedOrgMerge(l.ctx, m.ID, "no se juntan")
	if cerr := session.Close(context.WithoutCancel(l.ctx)); cerr != nil {
		t.Fatal(cerr)
	}
	if err != nil {
		t.Fatal(err)
	}
	if codigo, _ := reanudar(); codigo != http.StatusConflict || estado() != "aborted" {
		t.Fatalf("una cancelada: código %d y %q en la base; quiero 409 y aborted", codigo, estado())
	}
}
