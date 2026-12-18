// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package service_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/peticiones"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/service"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// Con Alicia y Bob en la bóveda, colaborar en lo que Alicia comparte sigue
// funcionando por los caminos del servicio (ADR 0091, D7): Bob pide editar lo que
// solo puede leer —sin que su propia bóveda lo pare: la guarda ya no mira a quien
// pide—, Alicia se lo concede y luego deja de compartir lo otro. Después, Bob ya no
// llega (ErrNotFound del servicio, un 404, no PST01) y una escritura de Alicia en
// esa carpeta vuelve a estar retenida.
//
// La subida de Bob con éxito se prueba en el store
// (TestVallaPorElementoDejaColaborarYRetieneLoDemas, con CreateFile bajo
// WithOwner(alicia), que es lo que hace SharedUpload): el S3 de juguete de este
// paquete no sabe de subidas multiparte, que es como sube putBlob un cuerpo de
// tamaño desconocido.
// VISTO EN ROJO (2026-12-07): sobre 0046 (sin 0047) la PedirEdicion de Bob daba
// PST01.
func TestVallaPorElementoColaborarPorElServicio(t *testing.T) {
	svc, st, _, _, ctx := nuevoServicioConS3Real(t)
	alicia := store.WithOwner(ctx, "alicia")
	bob := store.WithOwner(ctx, "bob")
	raiz, err := st.EnsureRoot(alicia)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.EnsureRoot(bob); err != nil {
		t.Fatal(err)
	}
	proyecto, err := st.CreateFolder(alicia, raiz.ID, "Proyecto", "alicia", false)
	if err != nil {
		t.Fatal(err)
	}
	lectura, err := st.CreateFolder(alicia, raiz.ID, "Lectura", "alicia", false)
	if err != nil {
		t.Fatal(err)
	}
	escribe, err := svc.CreateShare(alicia, service.CreateShareInput{FolderID: &proyecto.ID, Kind: domain.ShareUser, Subject: "bob", Permission: domain.PermWrite, CreatedBy: "alicia"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateShare(alicia, service.CreateShareInput{FolderID: &lectura.ID, Kind: domain.ShareUser, Subject: "bob", Permission: domain.PermRead, CreatedBy: "alicia"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.BeginPrivateStorageMigration(alicia, uuid.New()); err != nil {
		t.Fatal("Alicia empieza la bóveda:", err)
	}
	if _, err := svc.BeginPrivateStorageMigration(bob, uuid.New()); err != nil {
		t.Fatal("Bob empieza la bóveda:", err)
	}

	if ya, err := svc.PedirEdicion(bob, lectura.ID, nil, peticiones.Peticion{Sujeto: "bob"}, ""); err != nil || ya {
		t.Fatal("Bob no pudo pedir edición:", ya, err)
	}
	if err := svc.ResolverPeticion(alicia, lectura.ID, "alicia", "bob", true); err != nil {
		t.Fatal("Alicia no pudo conceder:", err)
	}
	if _, err := svc.CreateFolder(alicia, lectura.ID, "de Bob", "alicia", false); err != nil {
		t.Fatal("lo compartido dejó de admitir escrituras:", err)
	}
	if err := svc.RevokeShare(alicia, escribe.ID); err != nil {
		t.Fatal("Alicia no pudo dejar de compartir:", err)
	}
	if _, err := svc.SharedUpload(bob, "bob", nil, proyecto.ID, "", "tarde.txt", "text/plain", "bob", strings.NewReader("x")); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("tras revocar, Bob debería no llegar (ErrNotFound):", err)
	}
	if _, err := svc.CreateFolder(alicia, proyecto.ID, "webdav", "alicia", false); !errors.Is(store.PrivateStorageError(err), domain.ErrPrivateStorageFrozen) {
		t.Fatal("tras revocar, la carpeta de Alicia sigue abierta:", err)
	}
}
