// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
)

// Escribir en la bóveda mientras una fusión tiene cerrada la organización —un
// registro de cualquier producto, el alta o el vaciado de sus claves, la clave de
// firma que se añade a un secreto, la marca de copia— no es un fallo: la valla de
// admisión (pq_vaults, pq_vault_keys y pq_vault_records están bajo ella, 0040) lo
// rechaza sin tocar nada y basta con esperar. Contesta el mismo 503 que soltar
// durante una fusión, que la web y las apps ya enseñan sin tono de error.
//
// VISTO EN ROJO (2026-12-14): sin su caso en toAPIError, las seis escrituras daban
// «500 internal», con el PST03 tal cual y envuelto.
func TestEscribirEnLaBovedaDuranteUnaFusionEsEsperar(t *testing.T) {
	cerrada := &pgconn.PgError{Code: "PST03", Message: "scope admission closed or retired"}
	clave := `{"wrapper":{"v":1},"set_active":true`
	for _, tc := range []struct {
		nombre string
		pedir  func(h *Handlers) *httptest.ResponseRecorder
	}{
		{"registro", func(h *Handlers) *httptest.ResponseRecorder {
			return pedirBoveda(t, h.AppendPQVaultRecord, http.MethodPost, "/api/v1/pq-vault/drive/records", `{"vault_id":"!pqv_a","transaction_id":"t","payload":{}}`)
		}},
		{"alta de la clave", func(h *Handlers) *httptest.ResponseRecorder {
			return pedirBoveda(t, h.PutPQVaultKey, http.MethodPut, "/api/v1/pq-vault/drive/keys", clave+`}`)
		}},
		{"vaciado sin soltar", func(h *Handlers) *httptest.ResponseRecorder {
			return pedirBoveda(t, h.PutPQVaultKey, http.MethodPut, "/api/v1/pq-vault/drive/keys", clave+`,"reset":true,"expect":{"vault_id":"!pqv_a","version":7}}`)
		}},
		{"vaciado de un cliente anterior", func(h *Handlers) *httptest.ResponseRecorder {
			return pedirBoveda(t, h.PutPQVaultKey, http.MethodPut, "/api/v1/pq-vault/drive/keys", clave+`,"reset":true}`)
		}},
		{"poner la marca de copia", func(h *Handlers) *httptest.ResponseRecorder {
			return pedirBoveda(t, h.PutPQVaultCopy, http.MethodPut, "/api/v1/pq-vault/drive/copy", `{"id":"m","holder":"native-linux","kind":"matrix-copy","epoch":"e","ttl_seconds":300}`)
		}},
		{"borrado definitivo", func(h *Handlers) *httptest.ResponseRecorder {
			return pedirBoveda(t, h.ErasePQVault, http.MethodPost, "/api/v1/pq-vault/drive/erase", `{"vault_id":"!pqv_a","version":7,"commits":[],"records":["$pqe_a"],"blobs":[]}`)
		}},
		{"retirar la marca de copia", func(h *Handlers) *httptest.ResponseRecorder {
			return pedirBoveda(t, h.DeletePQVaultCopy, http.MethodDelete, "/api/v1/pq-vault/drive/copy?id=m", "")
		}},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			// Como lo devuelve el almacén: el PST03 de la valla, tal cual o envuelto.
			for _, err := range []error{cerrada, fmt.Errorf("pq vault: %w", cerrada)} {
				w := tc.pedir(&Handlers{pqVault: &bovedaConMarca{err: err}})
				if w.Code != http.StatusServiceUnavailable || codigo(t, w) != "private_storage_admission_closed" {
					t.Fatalf("%v: %d %s; quiero 503 private_storage_admission_closed", err, w.Code, w.Body.String())
				}
			}
		})
	}
}

// Los demás PST03 de la valla (historia, pareja, generación) no son una fusión en
// curso de la que esperar a que acabe: siguen siendo un fallo interno.
//
// VISTO EN ROJO (2026-12-14): traduciendo cualquier PST03 a la fusión en curso
// (`failure.Code == "PST03"` en vez de pg.IsPrivateStorageAdmissionClosed), «scope
// admission pair mismatch» salía como 503 private_storage_admission_closed.
func TestOtraVallaDeLaBovedaSigueSiendoUnFallo(t *testing.T) {
	var got *httpx.Error
	if !errors.As(toAPIError(&pgconn.PgError{Code: "PST03", Message: "scope admission pair mismatch"}), &got) || got.Status != http.StatusInternalServerError {
		t.Fatalf("otra valla: %+v; quiero 500", got)
	}
}
