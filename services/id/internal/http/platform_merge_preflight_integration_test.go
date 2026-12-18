// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// D2, tanda 1: una fusión que el motor no sabe hacer se dice ANTES de pedir la
// firma de nadie, y otra vez al firmar, porque entre una cosa y otra pasa hasta un
// día. El informe se sustituye por uno fijo: lo que se prueba aquí es el orden de
// las comprobaciones, no el recorrido de las bases (eso lo prueba el paquete merge).
package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
)

func TestPlatformFusionNoSoportadaNoPideFirmaNiArranca(t *testing.T) {
	l := newLiveServer(t)
	pide, aprueba := dosAdmins(t, l)
	conMFA := []string{"pwd", "mfa"}
	origen, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "absorbida", Name: "Absorbida"})
	if err != nil {
		t.Fatal(err)
	}
	destino, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "receptora", Name: "Receptora"})
	if err != nil {
		t.Fatal(err)
	}
	bloqueada := merge.Informe{
		Blockers: []merge.Bloqueo{{
			Org: "source", Service: "notes", Product: "notes", Kind: merge.TipoCopia,
			People: 2, Gone: 1, Rows: 4, Tables: []string{"notes_private_storage_snapshot"},
		}},
		Problems: []merge.Problema{},
	}
	libre := merge.Informe{OK: true, Blockers: []merge.Bloqueo{}, Problems: []merge.Problema{}}
	informe := bloqueada
	var fallo error
	var pedidos []string
	l.srv.informeFusion = func(_ context.Context, source, target string) (merge.Informe, error) {
		pedidos = append(pedidos, source+"→"+target)
		return informe, fallo
	}

	// 1. El informe se puede pedir sin pedir nada más.
	rec := l.pimReq(t, http.MethodGet, "/api/v1/platform/merges/preflight?source_org_id="+origen.ID+"&target_org_id="+destino.ID, pide, conMFA, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("preflight: código=%d body=%s", rec.Code, rec.Body)
	}
	var leido merge.Informe
	if err := json.Unmarshal(rec.Body.Bytes(), &leido); err != nil {
		t.Fatal(err)
	}
	if leido.OK || len(leido.Blockers) != 1 || leido.Blockers[0].Gone != 1 || leido.Blockers[0].Kind != merge.TipoCopia {
		t.Fatalf("preflight: %+v", leido)
	}

	// 2. Pedir la fusión bloqueada no registra solicitud ni fusión.
	cuerpo := `{"source_org_id":"` + origen.ID + `","target_org_id":"` + destino.ID + `","confirm_source_slug":"absorbida"}`
	rec = l.pimReq(t, http.MethodPost, "/api/v1/platform/merges", pide, conMFA, cuerpo)
	var rechazo struct {
		Error struct {
			Code    string        `json:"code"`
			Details merge.Informe `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rechazo); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusConflict || rechazo.Error.Code != "merge_blocked" || len(rechazo.Error.Details.Blockers) != 1 {
		t.Fatalf("pedir fusión bloqueada: código=%d body=%s", rec.Code, rec.Body)
	}
	if solicitudes, err := l.st.ListPlatformApprovals(l.ctx, false, time.Now(), 50); err != nil || len(solicitudes) != 0 {
		t.Fatalf("se pidió la firma de una fusión imposible: %d %v", len(solicitudes), err)
	}
	if fusiones, err := l.st.ListOrgMerges(l.ctx, 50); err != nil || len(fusiones) != 0 {
		t.Fatalf("se creó una fusión imposible: %d %v", len(fusiones), err)
	}

	// 3. Libre al pedirla, queda esperando la segunda firma.
	informe = libre
	rec = l.pimReq(t, http.MethodPost, "/api/v1/platform/merges", pide, conMFA, cuerpo)
	if rec.Code != http.StatusConflict {
		t.Fatalf("pedir fusión libre: código=%d body=%s", rec.Code, rec.Body)
	}
	solicitud := idAprobacion(t, rec.Body.String())

	// 4. Bloqueada otra vez al firmar: la firma no la arranca NI se gasta. La
	// solicitud sigue pendiente y el 409 lo dice.
	informe = bloqueada
	rec = l.pimReq(t, http.MethodPost, "/api/v1/platform/approvals/"+solicitud+"/approve", aprueba, conMFA, "")
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), `"merge_blocked"`) ||
		!strings.Contains(rec.Body.String(), "still pending") {
		t.Fatalf("aprobar fusión bloqueada: código=%d body=%s", rec.Code, rec.Body)
	}
	if fusiones, err := l.st.ListOrgMerges(l.ctx, 50); err != nil || len(fusiones) != 0 {
		t.Fatalf("la firma arrancó una fusión que ya no se podía hacer: %d %v", len(fusiones), err)
	}
	sigue := func(paso string) {
		t.Helper()
		a, err := l.st.GetPlatformApproval(l.ctx, solicitud)
		if err != nil || a.EffectiveStatus(time.Now()) != "pending" {
			t.Fatalf("%s: la solicitud no sigue pendiente (%q, result %q): %v", paso, a.EffectiveStatus(time.Now()), a.Result, err)
		}
	}
	sigue("bloqueada al firmar")

	// 5. Un fallo al comprobar (una base que no contesta) tampoco gasta la firma.
	fallo = errors.New("la base de notes no contesta")
	rec = l.pimReq(t, http.MethodPost, "/api/v1/platform/approvals/"+solicitud+"/approve", aprueba, conMFA, "")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"merge_check_failed"`) {
		t.Fatalf("aprobar sin poder comprobar: código=%d body=%s", rec.Code, rec.Body)
	}
	sigue("fallo al comprobar")

	// 6. Libre ya, la misma solicitud se firma y arranca, sin una segunda comprobación
	// después de cerrarla.
	fallo, informe = nil, libre
	rec = l.pimReq(t, http.MethodPost, "/api/v1/platform/approvals/"+solicitud+"/approve", aprueba, conMFA, "")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("aprobar fusión libre: código=%d body=%s", rec.Code, rec.Body)
	}
	if fusiones, err := l.st.ListOrgMerges(l.ctx, 50); err != nil || len(fusiones) != 1 {
		t.Fatalf("la firma de una fusión libre no la arrancó: %d %v", len(fusiones), err)
	}
	if len(pedidos) != 6 {
		t.Fatalf("informes pedidos: %v; quiero el del panel, los dos al pedir y uno por cada firma", pedidos)
	}
	for _, p := range pedidos {
		if p != "absorbida→receptora" {
			t.Fatalf("el informe se pidió con %q y no con los slugs", p)
		}
	}
}
