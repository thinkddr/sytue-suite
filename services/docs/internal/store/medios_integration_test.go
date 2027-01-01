// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// Los medios de un documento: uno por contenido, con un tope por documento, sin salir entre
// las exportaciones y sin que los vea otra organización.
func TestMediosDeUnDocumento(t *testing.T) {
	t.Parallel()
	st := newStore(t)
	ctx := tenantCtx("acme")
	doc, _, err := st.CreateDocument(ctx, domain.CreateDocumentParams{
		Kind: domain.KindPresentation, Title: "Charla", OwnerSub: "user-ada",
	})
	if err != nil {
		t.Fatal(err)
	}
	medio := func(nombre string, peso int64) domain.Blob {
		return domain.Blob{DocumentID: doc.ID, BlobKey: "docs/" + doc.ID + "/media/" + nombre, SizeBytes: peso, ContentType: "audio/mp4", CreatedBy: "user-ada"}
	}
	for _, b := range []domain.Blob{medio("a", 60), medio("a", 60), medio("b", 30)} {
		if err := st.RegistrarMedio(ctx, b, 100); err != nil {
			t.Fatal(err)
		}
	}
	if peso, err := st.PesoDeMedios(ctx, doc.ID); err != nil || peso != 90 {
		t.Errorf("peso %d %v: el repetido no cuenta dos veces", peso, err)
	}
	if err := st.RegistrarMedio(ctx, medio("c", 11), 100); !errors.Is(err, domain.ErrMediosLlenos) {
		t.Errorf("pasa del tope: %v", err)
	}
	b, err := st.MedioDe(ctx, doc.ID, medio("a", 0).BlobKey)
	if err != nil || b.SizeBytes != 60 || b.ContentType != "audio/mp4" {
		t.Errorf("medio %+v %v", b, err)
	}
	if exports, err := st.ListBlobs(ctx, doc.ID); err != nil || len(exports) != 0 {
		t.Errorf("sale entre las exportaciones: %+v %v", exports, err)
	}
	if b != nil {
		if _, err := st.GetBlob(ctx, doc.ID, b.ID); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("se descarga como una exportación: %v", err)
		}
	}
	if _, err := st.MedioDe(tenantCtx("globex"), doc.ID, medio("a", 0).BlobKey); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("otra organización lo ve: %v", err)
	}
	if err := st.SoftDeleteDocument(ctx, doc.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.MedioDe(ctx, doc.ID, medio("a", 0).BlobKey); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("en la papelera se sigue oyendo: %v", err)
	}
	if err := st.RegistrarMedio(ctx, medio("d", 1), 100); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("se guarda en un documento de la papelera: %v", err)
	}
}
