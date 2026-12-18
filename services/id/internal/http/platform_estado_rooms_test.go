// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/callaccess"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Suspender o eliminar una organización con Rooms caído sigue fallando cerrado,
// pero lo dice: 503 matrix_revocation_unconfirmed, con un mensaje que habla de
// los miembros de la organización, y no el 500 sin causa de mapDomainErr. El
// error de Rooms llega envuelto por el store, como en la vida real. Los demás
// fallos se traducen como siempre.
//
// VISTO EN ROJO (2026-12-13): con mapDomainErr en su lugar, «Rooms caído dio 500
// internal; quiero 503 matrix_revocation_unconfirmed».
func TestEstadoDeOrgConRoomsCaidoDiceLaCausa(t *testing.T) {
	caido := fmt.Errorf("store: suspendExternalOrg: %w", fmt.Errorf("%w: sin respuesta", store.ErrRoomsNoContesta))
	var e *httpx.Error
	if !errors.As(errorDeEstadoOrg(caido), &e) {
		t.Fatalf("Rooms caído no dio una respuesta HTTP: %v", errorDeEstadoOrg(caido))
	}
	if e.Status != http.StatusServiceUnavailable || e.Code != "matrix_revocation_unconfirmed" {
		t.Fatalf("Rooms caído dio %d %s; quiero 503 matrix_revocation_unconfirmed", e.Status, e.Code)
	}
	if e.Message == errRevocacionSinConfirmar.Message {
		t.Fatalf("el mensaje habla de una persona y lo que no se confirmó es el acceso de los miembros: %q", e.Message)
	}
	if !errors.Is(e, store.ErrRoomsNoContesta) {
		t.Fatal("la respuesta perdió la causa: el registro no diría que fue Rooms")
	}
	for _, c := range []struct {
		err    error
		status int
	}{
		{domain.ErrNotFound, http.StatusNotFound},
		{httpx.ErrForbidden, http.StatusForbidden},
		{errors.New("la base no contesta"), http.StatusInternalServerError},
	} {
		if !errors.As(errorDeEstadoOrg(c.err), &e) || e.Status != c.status {
			t.Errorf("%v dio %v; quiero %d, como antes", c.err, errorDeEstadoOrg(c.err), c.status)
		}
	}
}

// Aprobar una suspensión o una eliminación con Rooms caído tiene dos salidas que
// comparten código: la solicitud vuelve a pendiente (se aprueba otra vez) o no se
// pudo reabrir y queda cerrada (se pide de nuevo). La consola lo dice en el idioma
// de quien mira y no puede leerlo del mensaje en inglés: viaja en params.approval.
//
// VISTO EN ROJO (2026-12-13): sin el WithParams de las dos, «params.approval = "";
// quiero "pending"».
func TestAprobarSinRoomsDiceQueHaSidoDeLaSolicitud(t *testing.T) {
	causa := fmt.Errorf("%w: sin respuesta", store.ErrRoomsNoContesta)
	for _, c := range []struct {
		err  *httpx.Error
		want string
	}{
		{errAprobacionSinRooms, "pending"},
		{errAprobacionSinRoomsCerrada, "closed"},
	} {
		rec := httptest.NewRecorder()
		httpx.Fail(rec, httptest.NewRequest(http.MethodPost, "/api/v1/platform/approvals/x/approve", http.NoBody), c.err.Wrap(causa))
		var out struct {
			Error struct {
				Code   string            `json:"code"`
				Params map[string]string `json:"params"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("respuesta ilegible: %v (%s)", err, rec.Body)
		}
		if rec.Code != http.StatusServiceUnavailable || out.Error.Code != "matrix_revocation_unconfirmed" {
			t.Fatalf("dio %d %s; quiero 503 matrix_revocation_unconfirmed: el código es el contrato", rec.Code, out.Error.Code)
		}
		if got := out.Error.Params["approval"]; got != c.want {
			t.Errorf("params.approval = %q; quiero %q (%s)", got, c.want, rec.Body)
		}
	}
}

// Una fusión que se para al mover la identidad porque Rooms no confirmó lleva su
// código en la lista: el texto guardado es el error del runner, en castellano y
// con la causa enterrada tras ErrFusionDetenida, y es lo único que veía la
// consola. Se construye como lo guarda el runner (FinishOrgMerge con err.Error()
// de lo que devuelve settleFailedMergeAdmission). Otra causa no lleva código.
//
// VISTO EN ROJO (2026-12-13): con codigoDeFusionParada devolviendo siempre "",
// «error_code = <nil>; quiero matrix_revocation_unconfirmed».
func TestFusionParadaPorRoomsLlevaSuCodigo(t *testing.T) {
	rooms := fmt.Errorf("store: MergeIdentity: %w", fmt.Errorf("%w: sin respuesta: %w", store.ErrRoomsNoContesta, io.ErrUnexpectedEOF))
	parada := store.OrgMerge{ID: "m", Status: "failed", Error: errors.Join(rooms, merge.ErrFusionDetenida).Error()}
	if got := mergeWire(parada)["error_code"]; got != "matrix_revocation_unconfirmed" {
		t.Fatalf("error_code = %v; quiero matrix_revocation_unconfirmed (error %q)", got, parada.Error)
	}
	for _, otra := range []store.OrgMerge{
		{ID: "m", Status: "failed", Error: errors.Join(errors.New("merge: verify notes"), merge.ErrFusionDetenida).Error()},
		{ID: "m", Status: "completed"},
	} {
		if got, ok := mergeWire(otra)["error_code"]; ok {
			t.Errorf("%q lleva error_code %v: solo lo lleva la causa que la consola sabe decir", otra.Error, got)
		}
	}
}

// Una fusión que se para porque Rooms no confirmó el cierre de las llamadas
// (callaccess.ErrUnavailable, con las llamadas de documentos encendidas) también
// lleva su código: sin él la consola enseñaba «callaccess: synchronous document
// call revocation is unavailable», en inglés y sin decir dónde se ha quedado.
// Sale de un servicio de datos (Flush en merge.MoveService) o del paso de la
// identidad (la valla de llamadas de las personas, en la transacción de
// store.MergeIdentity); en los dos casos las personas siguen en el origen. Se
// construye como lo guarda el runner.
//
// VISTO EN ROJO (2026-12-13): sin el caso de callaccess en codigoDeFusionParada,
// «error_code = <nil>; quiero call_revocation_unconfirmed».
func TestFusionParadaPorLasLlamadasLlevaSuCodigo(t *testing.T) {
	for _, causa := range []error{
		callaccess.ErrUnavailable,
		fmt.Errorf("store: MergeIdentity: %w", callaccess.ErrUnavailable),
	} {
		parada := store.OrgMerge{ID: "m", Status: "failed", Error: errors.Join(causa, merge.ErrFusionDetenida).Error()}
		if got := mergeWire(parada)["error_code"]; got != "call_revocation_unconfirmed" {
			t.Errorf("error_code = %v; quiero call_revocation_unconfirmed (error %q)", got, parada.Error)
		}
	}
}
