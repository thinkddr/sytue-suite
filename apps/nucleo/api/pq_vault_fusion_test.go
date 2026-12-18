// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Escribir en la bóveda mientras una fusión tiene cerrada la organización —un
// registro, el alta o el vaciado sin soltar de una clave, la clave de firma que se
// añade al abrir, poner o retirar la marca de copia— contesta el 503 de la valla
// de admisión. Es ErrFusionEnCurso, como al soltar, para que quien lo enseña diga
// que se está fusionando la organización y no «no se ha podido»; y la respuesta
// sigue debajo, para quien ya miraba el *Error. Otro 503 no lo es.
//
// VISTO EN ROJO (2026-12-14): sin enFusion, las seis escrituras devolvían solo el
// *Error del 503 («HTTP 503 Service Unavailable en …/api/v1/pq-vault/mail/records»),
// sin ErrFusionEnCurso.
func TestEscribirEnLaBovedaDuranteUnaFusionEsErrFusionEnCurso(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "mail"}
	codigo := "private_storage_admission_closed"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": codigo}})
	}))
	defer server.Close()
	d := NewDrive(server.URL, nil, nil)
	envoltorio := envoltorioDePrueba(t, scope)
	escrituras := map[string]func() error{
		"registro": func() error {
			_, err := d.AppendPQVaultRecord(t.Context(), scope, "!pqv_AAAAAAAAAAAAAAAAAAAAAAAAAA", "tx", json.RawMessage(`{}`))
			return err
		},
		"alta de la clave": func() error {
			_, err := d.PutPQVaultKey(t.Context(), scope, envoltorio, true, nil)
			return err
		},
		"vaciado sin soltar": func() error {
			_, err := d.PutPQVaultKey(t.Context(), scope, envoltorio, true, &PQVaultExpect{VaultID: "!pqv_AAAAAAAAAAAAAAAAAAAAAAAAAA", Version: 3})
			return err
		},
		"clave de firma": func() error {
			_, err := d.PutPQVaultKey(t.Context(), scope, envoltorio, false, nil)
			return err
		},
		"poner la marca de copia": func() error {
			_, err := d.ClaimPQVaultCopy(t.Context(), scope, PQVaultCopyClaim{ID: "m", Holder: "native-linux", Epoch: "e", TTL: time.Minute})
			return err
		},
		"retirar la marca de copia": func() error {
			_, err := d.ReleasePQVaultCopy(t.Context(), scope, "m")
			return err
		},
	}
	for nombre, escribir := range escrituras {
		err := escribir()
		var respuesta *Error
		if !errors.Is(err, ErrFusionEnCurso) || !errors.As(err, &respuesta) || respuesta.Status != http.StatusServiceUnavailable {
			t.Errorf("%s: %v; quiero ErrFusionEnCurso con el 503 debajo", nombre, err)
		}
	}
	// Otro 503 (el servicio caído) no es una fusión: se queda como estaba.
	codigo = "unavailable"
	for nombre, escribir := range escrituras {
		if err := escribir(); err == nil || errors.Is(err, ErrFusionEnCurso) {
			t.Errorf("%s con otro 503: %v", nombre, err)
		}
	}
}

// Congelar la fuente para la bóveda (el `begin` de la migración: Drive, Mail y el
// alta de Mail que además da el buzón) también escribe bajo la valla de admisión.
// Con la fuente aún en `legacy` es lo PRIMERO que se pide al abrir durante una
// fusión, antes de cualquier registro: si no fuera ErrFusionEnCurso, quien lo enseña
// pintaba un fallo en rojo y nunca llegaba al aviso de esperar.
//
// VISTO EN ROJO (2026-12-14): sin enFusion en frozenPrivateMigrationResponse, los
// tres devolvían solo el *Error del 503 («HTTP 503 Service Unavailable en
// …/api/v1/private-storage/migration»), sin ErrFusionEnCurso.
func TestCongelarLaFuenteDuranteUnaFusionEsErrFusionEnCurso(t *testing.T) {
	codigo := "private_storage_admission_closed"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": codigo}})
	}))
	defer server.Close()
	drive := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	mail := storage.Scope{Tenant: "acme", Subject: "alice", Product: "mail"}
	epoca := "12345678-1234-1234-1234-123456789abc"
	congelar := map[string]func() error{
		"Drive": func() error {
			_, err := NewDrive(server.URL, nil, nil).BeginPrivateStorageMigration(t.Context(), drive, epoca)
			return err
		},
		"Mail": func() error {
			_, err := NewMail(server.URL, nil, nil).BeginPrivateStorageMigration(t.Context(), mail, epoca)
			return err
		},
		"alta de Mail": func() error {
			_, err := NewMail(server.URL, nil, nil).ProvisionAndBeginPrivateStorageMigration(t.Context(), mail, epoca)
			return err
		},
	}
	for nombre, pedir := range congelar {
		err := pedir()
		var respuesta *Error
		if !errors.Is(err, ErrFusionEnCurso) || !errors.As(err, &respuesta) || respuesta.Status != http.StatusServiceUnavailable {
			t.Errorf("%s: %v; quiero ErrFusionEnCurso con el 503 debajo", nombre, err)
		}
	}
	codigo = "unavailable"
	for nombre, pedir := range congelar {
		if err := pedir(); err == nil || errors.Is(err, ErrFusionEnCurso) {
			t.Errorf("%s con otro 503: %v", nombre, err)
		}
	}
}
