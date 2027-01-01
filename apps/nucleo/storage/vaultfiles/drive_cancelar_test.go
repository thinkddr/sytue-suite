// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package vaultfiles

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// cortable para una subida antes o después de publicar la entrada del fichero.
type cortable struct {
	*Store
	antes, despues func()
}

func (c *cortable) PutStorageObjectAt(ctx context.Context, target storage.PublicationTarget, transaction, object, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	entrada := bytes.Contains(commit.Metadata, []byte("cancelado.bin"))
	if entrada && c.antes != nil {
		c.antes()
		return storage.ObjectVersion{}, errors.New("cancelado")
	}
	v, err := c.Store.PutStorageObjectAt(ctx, target, transaction, object, revision, commit)
	if entrada && c.despues != nil {
		c.despues()
		return storage.ObjectVersion{}, errors.New("cancelado sin acuse")
	}
	return v, err
}

// Cancelar no deja un fichero a medias ni una entrada en el diario que reanudar lo termine
// por su cuenta; y si ya estaba publicado, se dice que subió en vez de esconderlo. Los
// mismos dos casos que `private-drive-upload.test.ts`.
func TestCancelarUnaSubidaNoDejaNadaAMedias(t *testing.T) {
	t.Parallel()
	for _, publicada := range []bool{false, true} {
		b := nuevaBovedaDrive(t)
		ctx, cancelar := context.WithCancel(t.Context())
		corte := &cortable{Store: b.store}
		if publicada {
			corte.despues = cancelar
		} else {
			corte.antes = cancelar
		}
		repo, err := drive.New(drive.Config{Context: t.Context(), Scope: scope, Crypto: corte, Gateway: b.gateway, Source: nuevaFuente(), Journal: b.journal, DirectImport: true})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(repo.Close)
		if err := repo.Initialize(t.Context()); err != nil {
			t.Fatal(err)
		}
		datos := bytes.Repeat([]byte("se cancela "), 900)
		if _, err := repo.Upload(ctx, carpetaID, "cancelado.bin", "text/plain", bytes.NewReader(datos), int64(len(datos))); err == nil {
			t.Fatal("la subida cortada no puede darse por buena")
		}
		corte.antes, corte.despues = nil, nil
		subida, err := repo.DiscardUpload(t.Context(), carpetaID, "cancelado.bin", "text/plain", int64(len(datos)), nil)
		if err != nil || subida != publicada {
			t.Fatal("DiscardUpload", subida, err)
		}
		hijos, err := repo.Children(t.Context(), carpetaID, "")
		if err != nil {
			t.Fatal(err)
		}
		visto := ""
		for _, f := range hijos.Files {
			if f.Name == "cancelado.bin" {
				visto = f.ID
			}
		}
		if (visto != "") != publicada {
			t.Fatalf("publicada=%v: a la vista %q", publicada, visto)
		}
		if publicada && !bytes.Equal(leerFichero(t, repo, visto), datos) {
			t.Fatal("lo publicado no está entero")
		}
		if hechas, err := repo.ResumeUploads(t.Context()); err != nil || len(hechas) != 0 {
			t.Fatal("reanudar terminó lo cancelado", hechas, err)
		}
		owner := scope.Tenant + "\x00" + scope.Subject + "\x00" + scope.Product
		if ids, err := b.journal.RecordIDs(owner, storage.PendingUploadsNamespace); err != nil || len(ids) != 0 {
			t.Fatal("quedan claves de una subida cancelada", ids, err)
		}
	}
}
