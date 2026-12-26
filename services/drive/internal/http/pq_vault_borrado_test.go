// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/service"
)

const rutaDeBorrado = "/api/v1/pq-vault/drive/erase"

// La petición llega entera, y la respuesta es la del contrato: ni las claves de los
// trozos ni las de los objetos salen del servidor.
func TestErasePQVaultPideYContesta(t *testing.T) {
	b := &bovedaConMarca{}
	h := &Handlers{pqVault: b}
	w := pedirBoveda(t, h.ErasePQVault, http.MethodPost, rutaDeBorrado,
		`{"vault_id":"!pqv_a","version":7,"commits":[{"transaction_id":"t","payload":{"org.sytue.storage_pq":{}}}],"records":["$pqe_a"],"blobs":null,"source":[{"kind":"file","id":"i"}]}`)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	r := b.borrar
	if r == nil || r.VaultID != "!pqv_a" || r.Version != 7 || len(r.Commits) != 1 || r.Commits[0].TransactionID != "t" ||
		len(r.Records) != 1 || len(r.Blobs) != 0 || len(r.Source) != 1 || r.Source[0].Kind != "file" {
		t.Fatalf("llegó %+v", r)
	}
	var campos map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &campos); err != nil {
		t.Fatal(err)
	}
	for campo, quiero := range map[string]string{"version": "8", "commits": "[]", "records": "2", "blobs": "1", "source_retained": "3"} {
		if string(campos[campo]) != quiero {
			t.Errorf("%s = %s; quiero %s", campo, campos[campo], quiero)
		}
		delete(campos, campo)
	}
	if len(campos) != 0 {
		t.Errorf("la respuesta lleva de más: %v", campos)
	}
}

// Cada rechazo llega con su código: el cliente reintenta con la bóveda que ha cambiado,
// y no con las demás.
// VISTO EN ROJO (2026-12-22): sin el WithCode del manejador, la retención legal salía
// como «conflict», igual que cualquier otro 409.
func TestErasePQVaultRechazosConSuCodigo(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrPQVaultChanged, http.StatusConflict, "pq_vault_changed"},
		{domain.ErrPQVaultCopyInProgress, http.StatusConflict, "pq_vault_copy_in_progress"},
		{domain.ErrLegalHold, http.StatusConflict, "legal_hold"},
	} {
		w := pedirBoveda(t, (&Handlers{pqVault: &bovedaConMarca{err: tc.err}}).ErasePQVault, http.MethodPost, rutaDeBorrado, `{"vault_id":"!pqv_a","version":7}`)
		if w.Code != tc.status || codigo(t, w) != tc.code {
			t.Errorf("%v: %d %s; quiero %d %s", tc.err, w.Code, w.Body.String(), tc.status, tc.code)
		}
	}
	if w := pedirBoveda(t, (&Handlers{pqVault: &bovedaConMarca{err: domain.ErrInvalidName}}).ErasePQVault, http.MethodPost, rutaDeBorrado, `{}`); w.Code != http.StatusBadRequest {
		t.Errorf("mal escrito: %d", w.Code)
	}
}

func TestErasePQVaultCuerpo(t *testing.T) {
	b := &bovedaConMarca{}
	h := &Handlers{pqVault: b}
	if w := pedirBoveda(t, h.ErasePQVault, http.MethodPost, rutaDeBorrado, `{"vault_id":"!pqv_a","version":7,"todo":true}`); w.Code != http.StatusBadRequest || b.borrar != nil {
		t.Fatalf("un campo que el servidor no conoce: %d", w.Code)
	}
	grande := `{"vault_id":"` + strings.Repeat("a", service.MaxPQVaultEraseBytes) + `"}`
	if w := pedirBoveda(t, h.ErasePQVault, http.MethodPost, rutaDeBorrado, grande); codigo(t, w) != "body_too_large" || b.borrar != nil {
		t.Fatalf("un cuerpo que se pasa: %d %s", w.Code, codigo(t, w))
	}
}
