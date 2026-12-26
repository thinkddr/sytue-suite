// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Unused methods deliberately have no implementation. These tests check the API
// boundary; real repository dispatch is also exercised against SDK/Synapse.
type privateDriveDataFixture struct {
	DriveData
	scope    storage.Scope
	root     func(context.Context) (Folder, error)
	download func(context.Context, string) (io.ReadCloser, error)
}

func (f privateDriveDataFixture) PrivateStorageScope() storage.Scope       { return f.scope }
func (f privateDriveDataFixture) Root(ctx context.Context) (Folder, error) { return f.root(ctx) }
func (f privateDriveDataFixture) Download(ctx context.Context, id string) (io.ReadCloser, error) {
	return f.download(ctx, id)
}

func TestPrivateDriveFacadePreservesPrivateFailuresAndKeepsOriginalSeparate(t *testing.T) {
	ctx := t.Context()
	calls := 0
	original := NewDrive("https://drive.example", nil, &http.Client{Transport: intentTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"id":"legacy"}`)), Header: http.Header{}, Request: r}, nil
	})})
	unavailable := errors.New("private keys unavailable")
	data := privateDriveDataFixture{scope: storage.Scope{Tenant: "org", Subject: "owner", Product: "drive"}, root: func(context.Context) (Folder, error) { return Folder{}, unavailable }, download: func(_ context.Context, id string) (io.ReadCloser, error) {
		if id != "file" {
			t.Fatal("changed file ID")
		}
		return io.NopCloser(strings.NewReader("private content")), nil
	}}
	private, err := original.WithPrivateData(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := private.Root(ctx); !errors.Is(err, unavailable) || calls != 0 {
		t.Fatal("private failure fell back to legacy", err, calls)
	}
	body, err := private.Download(ctx, "file")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(body)
	_ = body.Close()
	if err != nil || string(raw) != "private content" || calls != 0 {
		t.Fatal("private bytes not dispatched", err, calls)
	}
	if got, err := original.Root(ctx); err != nil || got.ID != "legacy" || calls != 1 {
		t.Fatal("facade changed original", got, err, calls)
	}
	if _, err := private.WithPrivateData(data); !errors.Is(err, ErrPrivateDriveOperation) {
		t.Fatal("nested facade accepted", err)
	}
	for _, scope := range []storage.Scope{{}, {Tenant: "org", Subject: "owner", Product: "notes"}} {
		data.scope = scope
		if _, err := original.WithPrivateData(data); !errors.Is(err, ErrPrivateDriveOperation) {
			t.Fatal("wrong private scope accepted", err)
		}
	}
	if _, err := original.WithPrivateData(nil); !errors.Is(err, ErrPrivateDriveOperation) {
		t.Fatal("nil private data accepted", err)
	}
}

func TestPrivateDriveFacadeNeverUsesLegacyHTTPForUnhandledOperations(t *testing.T) {
	calls := 0
	original := NewDrive("https://drive.example", nil, &http.Client{Transport: intentTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, errors.New("unexpected network") })})
	private, err := original.WithPrivateData(privateDriveDataFixture{scope: storage.Scope{Tenant: "org", Subject: "owner", Product: "drive"}})
	if err != nil {
		t.Fatal(err)
	}
	actions := map[string]func() error{
		"purge":       func() error { return private.Purge(t.Context(), DriveFile, "file") },
		"folder-copy": func() error { _, e := private.CopyFolder(t.Context(), "folder"); return e },
		"share": func() error {
			_, e := private.ShareWith(t.Context(), DriveFile, "file", "user", "other", false)
			return e
		},
		"shared-list": func() error { _, e := private.SharedList(t.Context(), "root", ""); return e },
		"shared-upload": func() error {
			_, e := private.SharedUpload(t.Context(), "root", "", "private", "text/plain", strings.NewReader("private"), 7)
			return e
		},
		"team-upload": func() error {
			_, e := private.UploadTeamDrive(t.Context(), "team", "folder", "private", "text/plain", strings.NewReader("private"), 7)
			return e
		},
		"quota":           func() error { _, e := private.Quota(t.Context()); return e },
		"account-control": func() error { return private.SaveExternalStorage(t.Context(), ConfigAlmacen{}) },
	}
	for name, action := range actions {
		t.Run(name, func(t *testing.T) {
			if err := action(); !errors.Is(err, ErrPrivateDriveOperation) || calls != 0 {
				t.Fatal("legacy operation reached transport", err, calls)
			}
		})
	}
}

func TestDrivePrivadoYUnidadCifrada(t *testing.T) {
	original := NewDrive("https://drive.example", nil, nil)
	if original.Privado() || (*Drive)(nil).Privado() {
		t.Fatal("el cliente del servidor no es privado")
	}
	scope := storage.Scope{Tenant: "acme", Subject: "owner", Product: "drive"}
	private, err := original.WithPrivateData(privateDriveDataFixture{scope: scope})
	if err != nil || !private.Privado() {
		t.Fatalf("WithPrivateData = %v, %v", private, err)
	}
	cifrada := &Error{Status: http.StatusConflict, Body: `{"error":{"code":"private_storage_migration_required","message":"x"}}`}
	if !EsUnidadCifrada(cifrada) || !EsUnidadCifrada(errors.Join(errors.New("x"), cifrada)) || !EsUnidadCifrada(ErrUnidadCifrada) {
		t.Fatal("el 409 de la unidad cifrada no se reconoce")
	}
	for _, otro := range []error{
		&Error{Status: http.StatusConflict, Body: `{"error":{"code":"name_conflict"}}`},
		&Error{Status: http.StatusForbidden, Body: `{"error":{"code":"private_storage_migration_required"}}`},
		errors.New("private_storage_migration_required"),
		nil,
	} {
		if EsUnidadCifrada(otro) {
			t.Fatalf("%v no es la unidad cifrada", otro)
		}
	}
}

// drivePurgable es un repositorio que sí borra del todo, como el Drive de Sytue Office.
type drivePurgable struct {
	privateDriveDataFixture
	purgados *[]string
}

func (d drivePurgable) Purge(_ context.Context, _ DriveKind, id string) error {
	*d.purgados = append(*d.purgados, id)
	return nil
}

// drivePurgableSegun es el repositorio cifrado: borra según el cifrado que lleve debajo.
type drivePurgableSegun struct {
	drivePurgable
	puede bool
}

func (d drivePurgableSegun) PuedePurgar() bool { return d.puede }

func (d drivePurgableSegun) BatchPurge(_ context.Context, ficheros, carpetas []string) (DriveLote, error) {
	*d.purgados = append(append(*d.purgados, ficheros...), carpetas...)
	return DriveLote{Ficheros: len(ficheros), Carpetas: len(carpetas)}, nil
}

// TestPuedePurgarDiceLoQueHacePurge: la papelera ofrece borrar del todo donde `Purge`
// borra (el servicio y un repositorio que lo cumple) y en ningún otro sitio.
//
// VISTO EN ROJO con `PuedePurgar` siempre a true: la bóveda lo ofrecía y `Purge` fallaba.
func TestPuedePurgarDiceLoQueHacePurge(t *testing.T) {
	servidor := NewDrive("https://drive.example", nil, nil)
	if !servidor.PuedePurgar() {
		t.Error("el Drive del servidor dice que no puede borrar del todo")
	}
	bovedaDatos := privateDriveDataFixture{scope: storage.Scope{Tenant: "org", Subject: "owner", Product: "drive"}}
	boveda, err := servidor.WithPrivateData(bovedaDatos)
	if err != nil {
		t.Fatal(err)
	}
	if boveda.PuedePurgar() {
		t.Error("datos privados sin Purge dicen que pueden borrar del todo")
	}
	var purgados []string
	equipo, err := servidor.WithPrivateData(drivePurgable{bovedaDatos, &purgados})
	if err != nil {
		t.Fatal(err)
	}
	if !equipo.PuedePurgar() {
		t.Error("un repositorio con Purge dice que no puede borrar del todo")
	}
	if err := equipo.Purge(t.Context(), DriveFile, "f1"); err != nil || len(purgados) != 1 || purgados[0] != "f1" {
		t.Fatalf("la purga no llegó al repositorio: %v, %v", purgados, err)
	}
	if servidor.PuedePurgarEnLote() || boveda.PuedePurgarEnLote() || equipo.PuedePurgarEnLote() {
		t.Error("se ofrece borrar en lote donde solo se borra de uno en uno")
	}
	// Un repositorio que depende de con qué se abrió lo dice él.
	for _, puede := range []bool{true, false} {
		cifrado, err := servidor.WithPrivateData(drivePurgableSegun{drivePurgable{bovedaDatos, &purgados}, puede})
		if err != nil {
			t.Fatal(err)
		}
		if cifrado.PuedePurgar() != puede || cifrado.PuedePurgarEnLote() != puede {
			t.Errorf("un repositorio que dice %v sale como %v y %v", puede, cifrado.PuedePurgar(), cifrado.PuedePurgarEnLote())
		}
	}
}
