// SPDX-License-Identifier: Apache-2.0

package service

import (
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// El barrido borra cada objeto donde está: la clave propia que deja la baja de una
// persona, bajo la organización donde se subió (la del origen si la fila llegó por
// una fusión); la compartida, sin organización, como siempre.
//
// VISTO EN ROJO (2026-12-13): con borrarCandidato borrando con tenancy.Tenant{},
// como hacía el barrido de las compartidas, la propia se buscaba sin organización.
// VISTO EN ROJO (2026-12-14): con borrarCandidato borrando bajo la organización de
// la fila (c.Organizacion), la que llegó por una fusión se buscaba en globex.
func TestElBarridoBorraCadaClaveEnSuOrganizacion(t *testing.T) {
	blobs := &fakeBlobs{}
	svc := newSvc(&fakeStore{}, blobs, nil)
	for _, c := range []store.BlobCandidato{
		{Clave: "files/carpeta/objeto", Organizacion: "acme", Almacen: "acme"},
		{Clave: "files/otra/objeto", Organizacion: "globex", Almacen: "acme"},
		{Clave: "shared/drive/acme/abc"},
	} {
		if err := svc.borrarCandidato(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(blobs.delKeys, []string{"files/carpeta/objeto", "files/otra/objeto", "shared/drive/acme/abc"}) ||
		!slices.Equal(blobs.delTenants, []string{"acme", "acme", ""}) {
		t.Fatalf("borró %q en %q", blobs.delKeys, blobs.delTenants)
	}
}

// Para saber dónde está el objeto de una clave propia dudosa, el barrido pregunta
// al almacén bajo cada organización posible: bajo tenants/<organización>/, no en la
// raíz del almacén.
//
// VISTO EN ROJO (2026-12-14): con existeCandidato preguntando con tenancy.Tenant{},
// las dos preguntas salían sin organización.
func TestElBarridoBuscaLaClaveDudosaBajoCadaOrganizacion(t *testing.T) {
	blobs := &fakeBlobs{}
	svc := newSvc(&fakeStore{}, blobs, nil)
	for _, org := range []string{"globex", "acme"} {
		if _, err := svc.existeCandidato(t.Context(), org, "files/a/objeto"); err != nil {
			t.Fatal(err)
		}
	}
	if quiere := []string{"globex|files/a/objeto", "acme|files/a/objeto"}; !slices.Equal(blobs.existeEn, quiere) {
		t.Fatalf("preguntó %q, quiero %q", blobs.existeEn, quiere)
	}
}
