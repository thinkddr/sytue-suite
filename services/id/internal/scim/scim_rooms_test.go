// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package scim

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Desaprovisionar con Rooms caído sigue fallando cerrado, pero el directorio
// (Entra, Okta) recibe un error SCIM 503 que dice la causa y cuándo reintentar,
// no un 500 genérico. El error de Rooms llega envuelto por el store, como en la
// vida real. Lo demás sigue siendo el 500 de siempre.
//
// VISTO EN ROJO (2026-12-13): con scimErr(500, genérico) en su lugar,
// «Rooms caído: status=500 Retry-After="" detail="error al eliminar usuario"».
func TestDesaprovisionarConRoomsCaidoDiceLaCausa(t *testing.T) {
	caido := fmt.Errorf("store: DeleteUser: %w", fmt.Errorf("%w: respondió 503", store.ErrRoomsNoContesta))
	rr := httptest.NewRecorder()
	scimErrEscritura(rr, caido, "error al eliminar usuario")
	var cuerpo struct {
		Schemas []string `json:"schemas"`
		Status  string   `json:"status"`
		Detail  string   `json:"detail"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("cuerpo ilegible: %v (%s)", err, rr.Body)
	}
	if rr.Code != http.StatusServiceUnavailable || rr.Header().Get("Retry-After") == "" || cuerpo.Detail != detalleRoomsSinConfirmar {
		t.Fatalf("Rooms caído: status=%d Retry-After=%q detail=%q", rr.Code, rr.Header().Get("Retry-After"), cuerpo.Detail)
	}
	if len(cuerpo.Schemas) != 1 || cuerpo.Schemas[0] != schemaError || cuerpo.Status != "503" {
		t.Fatalf("no es un error SCIM: %s", rr.Body)
	}

	rr = httptest.NewRecorder()
	scimErrEscritura(rr, errors.New("la base no contesta"), "error al eliminar usuario")
	if rr.Code != http.StatusInternalServerError || rr.Header().Get("Retry-After") != "" {
		t.Fatalf("un fallo que no es de Rooms dio %d (Retry-After=%q); quiero el 500 de siempre", rr.Code, rr.Header().Get("Retry-After"))
	}
}

// Una cuenta ya cerrada no se actualiza (la verja anti-resurrección de
// store.UpdateUser responde domain.ErrNotFound). Para el directorio es «no
// existe», un 404 que Entra y Okta no reintentan, y no un 500 que reintentan sin
// fin y marcan el aprovisionamiento como averiado.
//
// VISTO EN ROJO (2026-12-13): antes de distinguirlo, «cuenta cerrada: status=500
// Retry-After=""; quiero 404».
func TestActualizarUnaCuentaCerradaEsNoEncontrada(t *testing.T) {
	rr := httptest.NewRecorder()
	scimErrEscritura(rr, fmt.Errorf("store: %w", domain.ErrNotFound), "error al actualizar usuario")
	if rr.Code != http.StatusNotFound || rr.Header().Get("Retry-After") != "" {
		t.Fatalf("cuenta cerrada: status=%d Retry-After=%q; quiero 404", rr.Code, rr.Header().Get("Retry-After"))
	}
}
