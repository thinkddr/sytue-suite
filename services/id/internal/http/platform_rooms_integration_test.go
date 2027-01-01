// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// Suspender o eliminar una organización con Rooms caído, contra PostgreSQL real:
// desde la plataforma, por aprobación y desde la consola de la propia organización.
//
// Siguen fallando cerradas (ADR 0091, enmienda del 2026-12-07): si Rooms no
// confirma que los miembros han perdido el acceso, no cambia nada. Lo que se
// prueba aquí es que lo digan —503 matrix_revocation_unconfirmed y no un 500 sin
// causa— y que, por aprobación, la segunda firma no se gaste en algo que no pasó:
// la solicitud sigue pendiente y se aprueba otra vez cuando Rooms vuelve.
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// orgConMiembroYRoomsCaido crea una organización con un miembro —sin miembros,
// suspenderla no pregunta nada a Rooms— y deja Rooms caído. Devuelve también el
// interruptor para que vuelva.
func orgConMiembroYRoomsCaido(t *testing.T, l *liveServer, slug string) (domain.Organization, func()) {
	t.Helper()
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: slug, Name: slug})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	_ = l.addMember(t, org, "miembro@"+slug+".test", domain.RoleMember)
	return org, dejarRoomsCaido(t, l)
}

// dejarRoomsCaido pone el guardián de Rooms a no contestar y devuelve el
// interruptor para que vuelva.
func dejarRoomsCaido(t *testing.T, l *liveServer) func() {
	t.Helper()
	// Con el guardián, la compensación del intento fallido va al outbox.
	if err := events.Migrate(l.dbOwnerDSN); err != nil {
		t.Fatal(err)
	}
	l.st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(context.Context, store.MatrixAccessChange) error {
		return fmt.Errorf("%w: sin respuesta", store.ErrRoomsNoContesta)
	}})
	return func() {
		l.st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(context.Context, store.MatrixAccessChange) error { return nil }})
	}
}

func codigoDeRespuesta(t *testing.T, cuerpo []byte) string {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(cuerpo, &out); err != nil {
		t.Fatalf("respuesta ilegible: %v (%s)", err, cuerpo)
	}
	return codigoDeError(out)
}

// Con un solo admin global, suspender va directo: con Rooms caído, 503 y la
// organización sigue activa.
func TestPlatformSuspenderConRoomsCaidoDiceLaCausa(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	conMFA := []string{"pwd", "mfa"}
	solo := pimActor(t, l, "unico-rooms@id.test")
	if rec := l.pimReq(t, http.MethodPost, "/api/v1/platform/activate", solo, conMFA,
		`{"justification":"pruebas"}`); rec.Code != http.StatusOK {
		t.Fatalf("elevar: código=%d body=%s", rec.Code, rec.Body)
	}
	org, _ := orgConMiembroYRoomsCaido(t, l, "suspender-sin-rooms")

	for _, estado := range []string{"suspended", "deleted"} {
		rec := l.pimReq(t, http.MethodPost, "/api/v1/platform/orgs/"+org.ID+"/status", solo, conMFA,
			`{"status":"`+estado+`","reason":"impago"}`)
		if rec.Code != http.StatusServiceUnavailable || codigoDeRespuesta(t, rec.Body.Bytes()) != "matrix_revocation_unconfirmed" {
			t.Fatalf("%s con Rooms caído: %d %s; quiero 503 matrix_revocation_unconfirmed", estado, rec.Code, rec.Body)
		}
		if o, _ := l.st.GetPlatformOrg(l.ctx, org.ID); o.Status != domain.StatusActive {
			t.Fatalf("%s sin que Rooms confirmara dejó la organización %q", estado, o.Status)
		}
	}
}

// Quien administra una organización también la suspende desde la consola (PATCH
// de tenants): con Rooms caído, el mismo 503, y no cambia ni el estado ni el
// nombre que iba en la misma petición.
func TestTenantSuspenderConRoomsCaidoDiceLaCausa(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, admin := l.seedOrgAdmin(t, "tenant-sin-rooms")
	_ = l.addMember(t, org, "miembro@tenant-sin-rooms.test", domain.RoleMember)
	_ = dejarRoomsCaido(t, l)
	tok := l.token(t, admin.ID, org.Slug, []string{"admin"})

	rr, _ := l.do(t, http.MethodPatch, "/api/v1/admin/tenants/"+org.Slug, tok,
		map[string]any{"name": "Renombrada", "status": "suspended"})
	if rr.Code != http.StatusServiceUnavailable || codigoDeRespuesta(t, rr.Body.Bytes()) != "matrix_revocation_unconfirmed" {
		t.Fatalf("suspender con Rooms caído: %d %s; quiero 503 matrix_revocation_unconfirmed", rr.Code, rr.Body)
	}
	got, _ := l.st.GetOrgBySlug(l.ctx, org.Slug)
	if got.Status != domain.StatusActive || got.Name == "Renombrada" {
		t.Fatalf("sin que Rooms confirmara cambió la organización: %+v", got)
	}
}

// Por aprobación: con Rooms caído, aprobar responde 503, la organización sigue
// activa y la solicitud sigue pendiente. Cuando Rooms vuelve, la misma persona la
// aprueba otra vez y se ejecuta.
func TestPlatformAprobarSuspensionConRoomsCaidoNoGastaLaFirma(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	pide, aprueba := dosAdmins(t, l)
	conMFA := []string{"pwd", "mfa"}
	org, vuelve := orgConMiembroYRoomsCaido(t, l, "aprobar-sin-rooms")

	rec := l.pimReq(t, http.MethodPost, "/api/v1/platform/orgs/"+org.ID+"/status", pide, conMFA,
		`{"status":"suspended","reason":"impago de tres meses"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("pedir suspensión: código=%d, quiero 409 (body=%s)", rec.Code, rec.Body)
	}
	solicitud := idAprobacion(t, rec.Body.String())

	rec = l.pimReq(t, http.MethodPost, "/api/v1/platform/approvals/"+solicitud+"/approve", aprueba, conMFA, "")
	if rec.Code != http.StatusServiceUnavailable || codigoDeRespuesta(t, rec.Body.Bytes()) != "matrix_revocation_unconfirmed" {
		t.Fatalf("aprobar con Rooms caído: %d %s; quiero 503 matrix_revocation_unconfirmed", rec.Code, rec.Body)
	}
	// La consola dice «sigue pendiente, apruébala otra vez» solo si lo dice esto: el
	// mismo código sale también cuando la solicitud no se pudo reabrir.
	var cuerpo struct {
		Error struct {
			Params map[string]string `json:"params"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil || cuerpo.Error.Params["approval"] != "pending" {
		t.Fatalf("aprobar con Rooms caído no dice que la solicitud sigue pendiente: %s (%v)", rec.Body, err)
	}
	if o, _ := l.st.GetPlatformOrg(l.ctx, org.ID); o.Status != domain.StatusActive {
		t.Fatalf("aprobar sin que Rooms confirmara dejó la organización %q", o.Status)
	}
	if a, err := l.st.GetPlatformApproval(l.ctx, solicitud); err != nil || a.Status != "pending" || a.DecidedBy != "" || a.Result != "" {
		t.Fatalf("la solicitud quedó %+v (%v); quiero pendiente, sin decidir: la firma no se gasta en algo que no pasó", a, err)
	}

	vuelve()
	rec = l.pimReq(t, http.MethodPost, "/api/v1/platform/approvals/"+solicitud+"/approve", aprueba, conMFA, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("aprobar con Rooms de vuelta: código=%d body=%s", rec.Code, rec.Body)
	}
	if o, _ := l.st.GetPlatformOrg(l.ctx, org.ID); o.Status != domain.StatusSuspended {
		t.Fatalf("con Rooms de vuelta, la aprobación dejó la organización %q", o.Status)
	}
}
