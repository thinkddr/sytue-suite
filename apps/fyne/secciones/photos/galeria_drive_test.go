// SPDX-License-Identifier: Apache-2.0
package photos

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	privatePhotos "git.sytue.eu/sytue/one/apps/nucleo/photos"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultfiles"
)

func TestGaleriaDriveSubePorElDriveOcultoYCierraElResto(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "photos"}
	driveScope := scope
	driveScope.Product = "drive"
	asked := 0
	data := galeriaDriveData{
		resolve: func(context.Context) (*privateDrive.Repository, error) {
			asked++
			return nil, privatePhotos.ErrNotReady
		},
		scope: driveScope,
	}
	facade, err := api.NewDrive("http://drive.invalid", nil, nil).WithPrivateData(data)
	if err != nil {
		t.Fatal(err)
	}
	if data.PrivateStorageScope() != driveScope || data.PrivateStorageScope().Product != "drive" {
		t.Fatal("gallery Drive facade lost the hidden repository scope", data.PrivateStorageScope())
	}
	for _, subir := range []struct {
		nombre string
		llama  func() error
	}{
		{"Root", func() error { _, err := facade.Root(t.Context()); return err }},
		{"Children", func() error { _, err := facade.Children(t.Context(), "carpeta", ""); return err }},
		{"CreateFolder", func() error { _, err := facade.CreateFolder(t.Context(), "carpeta", "Fotos"); return err }},
		{"Upload", func() error {
			_, err := facade.Upload(t.Context(), "carpeta", "foto.png", "image/png", nil, 0)
			return err
		}},
		// La galería cifrada (ADR 0086) lee su índice, sus miniaturas y el original.
		{"Download", func() error { _, err := facade.Download(t.Context(), "f"); return err }},
		// Y guarda una edición como versión nueva de la foto vista.
		{"ReplaceFile", func() error {
			_, err := facade.ReplaceFile(t.Context(), api.File{ID: "f", Name: "foto.jpg"}, "image/jpeg", nil, 0)
			return err
		}},
		// Y envía originales a la papelera de Drive y los restaura al deshacer.
		{"DeleteFile", func() error { return facade.Delete(t.Context(), api.DriveFile, "f") }},
		{"RestoreFile", func() error { return facade.Restore(t.Context(), api.DriveFile, "f") }},
	} {
		if err := subir.llama(); !errors.Is(err, privatePhotos.ErrNotReady) {
			t.Fatal(subir.nombre, "did not resolve the hidden Drive repository", err)
		}
	}
	if asked != 8 {
		t.Fatal("facade did not resolve per gallery operation", asked)
	}
	for _, cerrado := range []struct {
		nombre string
		llama  func() error
	}{
		{"File", func() error { _, err := facade.File(t.Context(), "f"); return err }},
		{"DeleteFolder", func() error { return facade.Delete(t.Context(), api.DriveFolder, "f") }},
		{"RestoreFolder", func() error { return facade.Restore(t.Context(), api.DriveFolder, "f") }},
		{"Trash", func() error { _, err := facade.Trash(t.Context()); return err }},
		{"Zip", func() error { _, _, err := facade.Zip(t.Context(), nil, nil, "fotos.zip"); return err }},
	} {
		if err := cerrado.llama(); !errors.Is(err, api.ErrPrivateDriveOperation) {
			t.Fatal(cerrado.nombre, "was not closed on the gallery facade", err)
		}
	}
	if asked != 8 {
		t.Fatal("closed operations resolved the hidden repository", asked)
	}
}

// TestGaleriaDriveTiraYDevuelveFotoCifrada: a través de galeriaDriveData (la fachada real
// de Drive privado de Photos) una foto cifrada puede enviarse a la papelera de Drive,
// restaurarse con Deshacer y borrar un álbum cifrado; antes Delete/Restore devolvían
// api.ErrPrivateDriveOperation y fallaban todas las bajas cifradas.
func TestGaleriaDriveTiraYDevuelveFotoCifrada(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	_, gateway, account := pqvaulttest.New(t, scope)
	journal, err := offline.OpenWithSecrets(t.TempDir(), &authtest.Secrets{})
	if err != nil {
		t.Fatal(err)
	}
	clave := bytes.Repeat([]byte{0x42}, 32)
	vault, err := pqvault.Open(t.Context(), pqvault.Config{
		Scope: scope, Server: gateway, Registry: account, UnlockKey: clave,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { vault.Close() })
	store, err := vaultfiles.New(vault)
	if err != nil {
		t.Fatal(err)
	}
	fuente := &fuenteDriveMigrada{state: storage.LegacyMigrationState{Scope: scope, Mode: "legacy"}}
	repo, err := privateDrive.New(privateDrive.Config{
		Context: t.Context(), Scope: scope, Crypto: store, Gateway: gateway, Source: fuente, Journal: journal, DirectImport: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { repo.Close() })
	if err := repo.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}

	facade, err := api.NewDrive("http://drive.invalid", nil, nil).WithPrivateData(galeriaDriveData{
		resolve: func(context.Context) (*privateDrive.Repository, error) { return repo, nil },
		scope:   scope,
	})
	if err != nil {
		t.Fatal(err)
	}
	g := galeriacifrada.Nueva(facade, nil)
	raiz, err := facade.Root(t.Context())
	if err != nil {
		t.Fatalf("Root: %v", err)
	}
	carpeta, err := facade.CreateFolder(t.Context(), raiz.ID, "Fotos")
	if err != nil {
		t.Fatalf("CreateFolder: %v", err)
	}
	var jpg bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	img.Set(0, 0, color.RGBA{R: 200, G: 80, B: 40, A: 255})
	if err := jpeg.Encode(&jpg, img, nil); err != nil {
		t.Fatal(err)
	}
	subida, err := facade.Upload(t.Context(), carpeta.ID, "playa.jpg", "image/jpeg", bytes.NewReader(jpg.Bytes()), int64(jpg.Len()))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if err := g.Indexar(t.Context(), subida, jpg.Bytes()); err != nil {
		t.Fatalf("Indexar: %v", err)
	}
	al, err := g.CrearAlbum(t.Context(), "Verano")
	if err != nil {
		t.Fatalf("CrearAlbum: %v", err)
	}
	if err := g.BorrarAlbum(t.Context(), al.ID); err != nil {
		t.Fatalf("BorrarAlbum falló sobre galeriaDriveData: %v", err)
	}

	if err := g.Tirar(t.Context(), subida.ID); err != nil {
		t.Fatalf("Tirar falló sobre galeriaDriveData: %v", err)
	}
	trasTirar, err := g.Leer(t.Context())
	if err != nil {
		t.Fatalf("Leer tras tirar: %v", err)
	}
	if len(trasTirar.Fotos) != 0 {
		t.Fatalf("tras tirar quedan %d fotos cifradas; quiero 0", len(trasTirar.Fotos))
	}
	if err := g.Devolver(t.Context(), subida.ID); err != nil {
		t.Fatalf("Devolver falló sobre galeriaDriveData: %v", err)
	}
	trasDevolver, err := g.Leer(t.Context())
	if err != nil {
		t.Fatalf("Leer tras devolver: %v", err)
	}
	if len(trasDevolver.Fotos) != 1 || trasDevolver.Fotos[0].Fichero.ID != subida.ID {
		t.Fatalf("tras devolver: %+v", trasDevolver.Fotos)
	}
}
