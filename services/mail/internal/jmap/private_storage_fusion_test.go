// SPDX-License-Identifier: Apache-2.0
package jmap

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
)

// Congelar el correo para la bóveda y la cola de la entrada privada escriben en
// tablas bajo la valla de admisión. Mientras una fusión tiene cerrada la
// organización, eso es esperar a que acabe (el mismo 503 que soltar), no un fallo:
// ni el 500 de congelar ni el «internal» de la cola.
//
// VISTO EN ROJO (2026-12-14): sin su caso en privateMailError, congelar daba el
// PST03 tal cual (500 al pasar por httpx.Fail) y la cola, 500 «internal».
func TestElCorreoDuranteUnaFusionEsEsperar(t *testing.T) {
	cerrada := fmt.Errorf("congelar: %w", &pgconn.PgError{Code: "PST03", Message: "scope admission closed or retired"})
	var congelar *httpx.Error
	if !errors.As(privateMailError(cerrada), &congelar) || congelar.Status != http.StatusServiceUnavailable || congelar.Code != "private_storage_admission_closed" {
		t.Fatalf("congelar durante una fusión: %v; quiero 503 private_storage_admission_closed", privateMailError(cerrada))
	}
	if cola := mailIngressError(cerrada); cola.Status != http.StatusServiceUnavailable || cola.Code != "private_storage_admission_closed" {
		t.Fatalf("la cola de la entrada privada durante una fusión: %d %s", cola.Status, cola.Code)
	}
	// Otra valla no es una fusión en curso.
	if otra := mailIngressError(&pgconn.PgError{Code: "PST03", Message: "scope admission pair mismatch"}); otra.Status != http.StatusInternalServerError {
		t.Fatalf("otra valla: %d %s; quiero 500", otra.Status, otra.Code)
	}
}
