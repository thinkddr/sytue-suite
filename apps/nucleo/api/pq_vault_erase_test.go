// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqc"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
)

var ambitoDeBorrado = storage.Scope{Tenant: "acme", Subject: "ana", Product: "drive"}

func sobreDeBoveda(t *testing.T, texto string) json.RawMessage {
	t.Helper()
	raw, err := pqc.EncodeStorageMessage("record", pqc.Envelope{
		Version: pqc.EnvelopeVersion, Profile: pqc.HybridProfile, KeyID: strings.Repeat("a", 64), Ciphertext: []byte(texto),
	})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// bovedaConFichero deja una bóveda con el contenido y el commit de un fichero, y sus
// dos trozos.
func bovedaConFichero(t *testing.T) (*pqvaulttest.Fake, *api.Drive, api.PQVaultErase) {
	t.Helper()
	fake, drive, _ := pqvaulttest.New(t, ambitoDeBorrado)
	fake.VaultID = "!pqv_" + strings.Repeat("A", 26)
	contenido, err := drive.AppendPQVaultRecord(t.Context(), ambitoDeBorrado, fake.VaultID, "contenido", sobreDeBoveda(t, "contenido"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := drive.AppendPQVaultRecord(t.Context(), ambitoDeBorrado, fake.VaultID, "commit", sobreDeBoveda(t, "commit")); err != nil {
		t.Fatal(err)
	}
	trozos := []string{strings.Repeat("A", 26), strings.Repeat("B", 26)}
	fake.Blobs.Data = map[string][]byte{}
	for _, id := range trozos {
		if !storage.BlobID(id) {
			t.Fatalf("identificador de trozo no válido: %q", id)
		}
		fake.Blobs.Data[id] = []byte("cifrado")
	}
	return fake, drive, api.PQVaultErase{
		VaultID: fake.VaultID, Version: fake.Version, Records: []string{contenido.EventID}, Blobs: trozos,
		Commits: []api.PQVaultEraseCommit{{TransactionID: "eliminado", Payload: sobreDeBoveda(t, "eliminado")}},
	}
}

func TestErasePQVaultBorraDeVerdad(t *testing.T) {
	fake, drive, req := bovedaConFichero(t)
	fake.SourceRetained = 1
	// Lo que ya no está no es un error ni cuenta.
	req.Records = append(req.Records, "$pqe_"+strings.Repeat("Z", 26))
	req.Source = []api.PQVaultEraseSource{{Kind: "file", ID: "11111111-1111-4111-8111-111111111111"}}
	out, err := drive.ErasePQVault(t.Context(), ambitoDeBorrado, req)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != req.Version+1 || out.Version != fake.Version || out.Records != 1 || out.Blobs != 2 || out.SourceRetained != 1 || len(out.Commits) != 1 {
		t.Fatalf("respuesta inesperada: %+v", out)
	}
	if _, err := drive.PQVaultRecord(t.Context(), ambitoDeBorrado, fake.VaultID, req.Records[0]); !notFound(err) {
		t.Fatalf("el contenido borrado se sigue leyendo: %v", err)
	}
	if _, err := drive.PQVaultRecord(t.Context(), ambitoDeBorrado, fake.VaultID, out.Commits[0].EventID); err != nil {
		t.Fatalf("falta el commit publicado con el borrado: %v", err)
	}
	if len(fake.Blobs.Data) != 0 || fake.RecordCount() != 2 {
		t.Fatalf("quedan %d trozos y %d registros", len(fake.Blobs.Data), fake.RecordCount())
	}
	// Una respuesta perdida no se repite a ciegas: la misma petición ya no vale.
	if _, err := drive.ErasePQVault(t.Context(), ambitoDeBorrado, req); !api.IsPQVaultCode(err, api.CodePQVaultChanged) {
		t.Fatalf("repetir el borrado: %v", err)
	}
	// El índice por transacción sigue bien tras quitar registros: publicar es idempotente.
	antes := fake.Version
	if _, err := drive.AppendPQVaultRecord(t.Context(), ambitoDeBorrado, fake.VaultID, "commit", sobreDeBoveda(t, "commit")); err != nil || fake.Version != antes {
		t.Fatalf("la transacción anterior se volvió a guardar: versión %d → %d, %v", antes, fake.Version, err)
	}
}

func TestErasePQVaultRespuestaPerdida(t *testing.T) {
	fake, drive, req := bovedaConFichero(t)
	fake.LoseErase = true
	if _, err := drive.ErasePQVault(t.Context(), ambitoDeBorrado, req); err == nil {
		t.Fatal("la respuesta perdida no dio error")
	}
	if len(fake.Erases) != 1 || len(fake.Blobs.Data) != 0 {
		t.Fatal("el borrado con la respuesta perdida no se aplicó")
	}
}

// Cada rechazo llega con el error que el cliente distingue, y sin tocar nada.
// VISTO EN ROJO (2026-12-22): sin traducir el 404 a ErrPQVaultEraseUnavailable fallaba
// «servidor anterior», y sin el tope de registros, «demasiados» llegaba al servidor.
func TestErasePQVaultSinTocarNada(t *testing.T) {
	for nombre, caso := range map[string]struct {
		prepara func(*pqvaulttest.Fake, *api.PQVaultErase)
		vale    func(error) bool
	}{
		"otro dispositivo publicó": {
			func(f *pqvaulttest.Fake, _ *api.PQVaultErase) {
				f.BeforeErase = func(f *pqvaulttest.Fake) { f.AppendOther("otro", sobreDeBoveda(t, "otro")) }
			},
			func(err error) bool { return api.IsPQVaultCode(err, api.CodePQVaultChanged) },
		},
		"otra bóveda": {
			func(_ *pqvaulttest.Fake, req *api.PQVaultErase) { req.VaultID = "!pqv_" + strings.Repeat("B", 26) },
			func(err error) bool { return api.IsPQVaultCode(err, api.CodePQVaultChanged) },
		},
		"copia en curso": {
			func(f *pqvaulttest.Fake, _ *api.PQVaultErase) {
				f.Copy = &api.PQVaultCopy{Holder: "otro", Kind: api.PQVaultCopyKind, ExpiresAt: time.Now().Add(time.Hour)}
			},
			func(err error) bool { return api.IsPQVaultCode(err, api.CodePQVaultCopyInProgress) },
		},
		"retención legal": {
			func(f *pqvaulttest.Fake, _ *api.PQVaultErase) { f.LegalHold = true },
			func(err error) bool { return api.IsPQVaultCode(err, api.CodePQVaultLegalHold) },
		},
		"el commit recién publicado, entre los registros": {
			func(f *pqvaulttest.Fake, req *api.PQVaultErase) {
				req.Commits = append(req.Commits, api.PQVaultEraseCommit{TransactionID: "commit", Payload: f.Records[1].Payload})
				req.Records = append(req.Records, f.Records[1].EventID)
			},
			func(err error) bool { return status(err) == http.StatusBadRequest },
		},
		"servidor anterior": {
			func(f *pqvaulttest.Fake, _ *api.PQVaultErase) { f.NoErase = true },
			func(err error) bool { return errors.Is(err, api.ErrPQVaultEraseUnavailable) },
		},
		"demasiados": {
			func(_ *pqvaulttest.Fake, req *api.PQVaultErase) {
				req.Records = slices.Repeat(req.Records, api.MaxPQVaultEraseRecords+1)
			},
			func(err error) bool { return errors.Is(err, storage.ErrRecord) },
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			fake, drive, req := bovedaConFichero(t)
			caso.prepara(fake, &req)
			if _, err := drive.ErasePQVault(context.Background(), ambitoDeBorrado, req); !caso.vale(err) {
				t.Fatalf("error inesperado: %v", err)
			}
			if len(fake.Erases) != 0 || len(fake.Blobs.Data) != 2 || !slices.ContainsFunc(fake.Records, func(r api.PQVaultRecord) bool { return r.EventID == req.Records[0] }) {
				t.Fatal("se borró algo")
			}
		})
	}
}

func status(err error) int {
	var fallo *api.Error
	if errors.As(err, &fallo) {
		return fallo.Status
	}
	return 0
}

func notFound(err error) bool { return status(err) == http.StatusNotFound }
