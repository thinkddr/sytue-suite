// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package vaultfiles

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Dos cambios a la vez sobre lo mismo, o uno que se retoma tarde: los mismos casos que
// `private-drive-forks.test.ts`.
//
// VISTO EN ROJO (2026-12-24) sin forks.go: «drive: multiple private revisions require resolution» en
// Children, Recent y Trash, y para siempre; con dos subidas a la vez, también en Versions.

func nombres(t *testing.T, repo *drive.Repository, carpeta string) []string {
	t.Helper()
	hijos, err := repo.Children(t.Context(), carpeta, "")
	if err != nil {
		t.Fatal(err)
	}
	todos := make([]string, 0, len(hijos.Folders)+len(hijos.Files))
	for _, c := range hijos.Folders {
		todos = append(todos, c.Name)
	}
	for _, f := range hijos.Files {
		todos = append(todos, f.Name)
	}
	return todos
}

// abre comprueba que todo se puede abrir y que los dos equipos ven lo mismo.
func (b *bancoEliminar) abre(uno, otro *drive.Repository, carpeta string) []string {
	b.t.Helper()
	vistas := make([]string, 0, 2)
	for _, repo := range []*drive.Repository{uno, otro, uno} {
		b.bien(repo.Refresh(b.t.Context()))
	}
	for _, repo := range []*drive.Repository{uno, otro} {
		b.bien(repo.Refresh(b.t.Context()))
		_, _, err := repo.Recent(b.t.Context(), "")
		b.bien(err)
		vistas = append(vistas, fmt.Sprint(nombres(b.t, repo, carpeta), b.papelera(repo)))
	}
	if vistas[0] != vistas[1] {
		b.t.Fatalf("no ven lo mismo:\n%s\n%s", vistas[0], vistas[1])
	}
	return nombres(b.t, uno, carpeta)
}

// aLaVez deja lo primero con la publicación en el aire hasta que acaba lo segundo.
func (b *bancoEliminar) aLaVez(primero, segundo func() error) {
	b.t.Helper()
	b.medio.antesDePublicar = func() {
		b.medio.antesDePublicar = nil
		b.bien(segundo())
	}
	b.bien(primero())
	if b.medio.antesDePublicar != nil {
		b.t.Fatal("no llegó a publicarse nada")
	}
}

func subeEn(repo *drive.Repository, carpeta, nombre, datos string) error {
	_, err := repo.Upload(context.Background(), carpeta, nombre, "text/plain", strings.NewReader(datos), int64(len(datos)))
	return err
}

func historial(t *testing.T, repo *drive.Repository, id string) (textos []string, numeros []int) {
	t.Helper()
	versiones, _, err := repo.Versions(t.Context(), id, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range versiones {
		numeros = append(numeros, v.Version)
		if v.IsCurrent {
			continue
		}
		cuerpo, err := repo.DownloadVersion(t.Context(), id, v.Version)
		if err != nil {
			t.Fatal(err)
		}
		datos, err := io.ReadAll(cuerpo)
		_ = cuerpo.Close()
		if err != nil {
			t.Fatal(err)
		}
		textos = append(textos, string(datos))
	}
	slices.Sort(textos)
	return textos, numeros
}

func TestDosEquiposCambianLoMismoALaVez(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	otro, _ := b.otro()

	x := b.sube(carpetaID, "x.txt", []byte("uno"))
	b.bien(otro.Refresh(ctx))
	b.aLaVez(func() error { return b.repo.Rename(ctx, api.DriveFile, x.ID, "A.txt") }, func() error { return otro.Rename(ctx, api.DriveFile, x.ID, "B.txt") })
	if vistos := b.abre(b.repo, otro, carpetaID); slices.Contains(vistos, "x.txt") || !slices.Contains(vistos, "A.txt") && !slices.Contains(vistos, "B.txt") {
		t.Fatal("renombrar a la vez:", vistos)
	}

	y := b.sube(carpetaID, "y.txt", []byte("uno"))
	viaje, err := b.repo.CreateFolder(ctx, carpetaID, "Viaje")
	b.bien(err)
	b.bien(otro.Refresh(ctx))
	b.aLaVez(func() error { return b.repo.Move(ctx, api.DriveFile, y.ID, viaje.ID) }, func() error { return subeEn(otro, carpetaID, "y.txt", "dos") })
	if vistos := b.abre(b.repo, otro, viaje.ID); !slices.Equal(vistos, []string{"y.txt"}) {
		t.Fatal("mover y subir a la vez:", vistos)
	}
	if datos := leerFichero(t, b.repo, y.ID); string(datos) != "dos" {
		t.Fatalf("la versión nueva se perdió: %q", datos)
	}

	z := b.sube(carpetaID, "z.txt", []byte("uno"))
	b.bien(otro.Refresh(ctx))
	b.aLaVez(func() error { return b.repo.Delete(ctx, api.DriveFile, z.ID) }, func() error { return subeEn(otro, carpetaID, "z.txt", "dos") })
	if vistos := b.abre(b.repo, otro, carpetaID); !slices.Contains(vistos, "z.txt") {
		t.Fatal("lo cambiado mientras otro lo tiraba no se ve:", vistos)
	}

	b.bien(b.repo.SetFavorite(ctx, api.DriveFile, z.ID, true))
	b.bien(b.repo.SetFavorite(ctx, api.DriveFile, z.ID, false))
	b.bien(otro.Refresh(ctx))
	b.aLaVez(func() error { return b.repo.SetFavorite(ctx, api.DriveFile, z.ID, true) }, func() error { return otro.SetFavorite(ctx, api.DriveFile, z.ID, true) })
	if marcados, err := b.repo.Favorites(ctx); err != nil || len(marcados) != 1 {
		t.Fatal("destacar a la vez:", marcados, err)
	}
}

func TestDosVersionesSubidasALaVezQuedanLasDos(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	otro, _ := b.otro()
	x := b.sube(carpetaID, "x.txt", []byte("original"))
	b.bien(otro.Refresh(ctx))
	b.aLaVez(func() error { return subeEn(b.repo, carpetaID, "x.txt", "desde el portátil") }, func() error { return subeEn(otro, carpetaID, "x.txt", "desde el móvil") })
	b.abre(b.repo, otro, carpetaID)
	actual := string(leerFichero(t, b.repo, x.ID))
	for _, repo := range []*drive.Repository{b.repo, otro} {
		textos, numeros := historial(t, repo, x.ID)
		if !slices.Equal(textos, []string{"desde el móvil", "desde el portátil", "original"}) {
			t.Fatal("se perdió una versión:", textos)
		}
		unicos := slices.Clone(numeros)
		slices.Sort(unicos)
		if len(slices.Compact(unicos)) != len(numeros) || string(leerFichero(t, repo, x.ID)) != actual {
			t.Fatal("números repetidos o contenidos distintos", numeros)
		}
	}
	_, numeros := historial(t, b.repo, x.ID)
	for _, n := range numeros[1:] {
		cuerpo, err := b.repo.DownloadVersion(ctx, x.ID, n)
		b.bien(err)
		datos, err := io.ReadAll(cuerpo)
		b.bien(errors.Join(err, cuerpo.Close()))
		if string(datos) == actual {
			continue
		}
		b.bien(b.repo.RestoreVersion(ctx, x.ID, n))
		if vuelto := leerFichero(t, b.repo, x.ID); !bytes.Equal(vuelto, datos) {
			t.Fatalf("volver a la %d dejó %q", n, vuelto)
		}
		return
	}
	t.Fatal("no había otra versión a la que volver")
}

func TestUnaCarpetaMetidaEnOtraYAlRevesALaVezSeSiguenViendo(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	otro, _ := b.otro()
	aves, err := b.repo.CreateFolder(ctx, carpetaID, "Aves")
	b.bien(err)
	barcos, err := b.repo.CreateFolder(ctx, carpetaID, "Barcos")
	b.bien(err)
	garza := b.sube(aves.ID, "garza.txt", []byte("garza"))
	b.bien(otro.Refresh(ctx))
	b.aLaVez(func() error { return b.repo.Move(ctx, api.DriveFolder, aves.ID, barcos.ID) }, func() error { return otro.Move(ctx, api.DriveFolder, barcos.ID, aves.ID) })
	b.abre(b.repo, otro, carpetaID)
	if _, err := b.repo.File(ctx, garza.ID); err != nil {
		t.Fatal("lo de dentro ya no se encuentra:", err)
	}
}

func TestUnCorteOtroCambioYRepetirNoDejaLaCarpetaSinAbrir(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	corte := &sinAcuse{aMedias: b.medio}
	repo, err := drive.New(drive.Config{Context: ctx, Scope: scope, Crypto: corte, Gateway: b.gateway, Source: b.fuente, Journal: otroDiario(t), DirectImport: true})
	b.bien(err)
	t.Cleanup(repo.Close)
	b.bien(repo.Initialize(ctx))
	b.bien(subeEn(repo, carpetaID, "x.txt", "uno"))
	viaje, err := repo.CreateFolder(ctx, carpetaID, "Viaje")
	b.bien(err)
	id := ""
	hijos, err := repo.Children(ctx, carpetaID, "")
	b.bien(err)
	for _, f := range hijos.Files {
		if f.Name == "x.txt" {
			id = f.ID
		}
	}
	corte.contenido = true
	if repo.Delete(ctx, api.DriveFile, id) == nil {
		t.Fatal("el corte no cortó")
	}
	corte.contenido = false
	b.bien(repo.Move(ctx, api.DriveFile, id, viaje.ID))
	b.bien(repo.Delete(ctx, api.DriveFile, id))
	if vistos := nombres(t, repo, viaje.ID); len(vistos) != 0 || !slices.Contains(b.papelera(repo), id) {
		t.Fatal("no quedó en la papelera", vistos, b.papelera(repo))
	}

	// Una carpeta creada sin que llegara la respuesta, renombrada, y otra igual.
	corte.indice = true
	if _, err := repo.CreateFolder(ctx, carpetaID, "Lisboa"); err == nil {
		t.Fatal("el corte no cortó")
	}
	corte.indice = false
	b.bien(repo.Refresh(ctx))
	hijos, err = repo.Children(ctx, carpetaID, "")
	b.bien(err)
	for _, c := range hijos.Folders {
		if c.Name == "Lisboa" {
			b.bien(repo.Rename(ctx, api.DriveFolder, c.ID, "Oporto"))
		}
	}
	if _, err := repo.CreateFolder(ctx, carpetaID, "Lisboa"); err != nil {
		t.Fatal("no deja crear otra carpeta con ese nombre:", err)
	}
	if vistos := nombres(t, repo, carpetaID); !slices.Contains(vistos, "Lisboa") || !slices.Contains(vistos, "Oporto") {
		t.Fatal(vistos)
	}
}

// sinAcuse pierde la respuesta de lo que se publica: el contenido o la entrada.
type sinAcuse struct {
	*aMedias
	contenido, indice bool
}

func (s *sinAcuse) PutStorageRecordAt(ctx context.Context, target storage.PublicationTarget, transaction string, record storage.Record) (storage.Reference, error) {
	ref, err := s.aMedias.PutStorageRecordAt(ctx, target, transaction, record)
	if err == nil && s.contenido {
		return storage.Reference{}, errors.New("sin red")
	}
	return ref, err
}

func (s *sinAcuse) PutStorageObjectAt(ctx context.Context, target storage.PublicationTarget, transaction, object, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	version, err := s.aMedias.PutStorageObjectAt(ctx, target, transaction, object, revision, commit)
	if err == nil && s.indice {
		return storage.ObjectVersion{}, errors.New("sin red")
	}
	return version, err
}

func TestRestaurarSinCarpetaOConElNombreCogido(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	raiz, err := b.repo.Root(ctx)
	b.bien(err)
	viaje, err := b.repo.CreateFolder(ctx, raiz.ID, "Viaje")
	b.bien(err)
	x := b.sube(viaje.ID, "x.txt", []byte("de Viaje"))
	b.sube(raiz.ID, "x.txt", []byte("otro"))
	b.bien(b.repo.Delete(ctx, api.DriveFile, x.ID))
	b.bien(b.repo.Delete(ctx, api.DriveFolder, viaje.ID))
	b.bien(b.repo.Restore(ctx, api.DriveFile, x.ID))
	vuelto, err := b.repo.File(ctx, x.ID)
	b.bien(err)
	if vuelto.FolderID != raiz.ID || vuelto.Name != "x (2).txt" || string(leerFichero(t, b.repo, x.ID)) != "de Viaje" {
		t.Fatalf("%+v", vuelto)
	}
	if _, err := b.repo.CreateFolder(ctx, raiz.ID, "Viaje"); err != nil {
		t.Fatal(err)
	}
	b.bien(b.repo.Restore(ctx, api.DriveFolder, viaje.ID))
	carpeta, err := b.repo.Folder(ctx, viaje.ID)
	b.bien(err)
	if carpeta.Name != "Viaje (2)" {
		t.Fatal(carpeta.Name)
	}
}

func TestLoQueEsperabaBuscaSitioYNoTapaLoNuevo(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	raiz, err := b.repo.Root(ctx)
	b.bien(err)
	viaje, err := b.repo.CreateFolder(ctx, raiz.ID, "Viaje")
	b.bien(err)
	x := b.sube(raiz.ID, "x.txt", []byte("original"))
	corta := func(carpeta, nombre, datos string) {
		t.Helper()
		b.medio.corta = nombre
		if subeEn(b.repo, carpeta, nombre, datos) == nil {
			t.Fatal("el corte no cortó")
		}
		b.medio.corta = ""
	}
	corta(viaje.ID, "x.txt", "para Viaje")
	b.bien(b.repo.Delete(ctx, api.DriveFolder, viaje.ID))
	corta(raiz.ID, "x.txt", "a medias")
	b.bien(subeEn(b.repo, raiz.ID, "x.txt", "la buena de verdad"))
	if _, err := b.repo.ResumeUploads(ctx); err != nil {
		t.Fatal(err)
	}
	if vistos := nombres(t, b.repo, raiz.ID); !slices.Contains(vistos, "x (2).txt") {
		t.Fatal("lo que iba a Viaje no está:", vistos)
	}
	if datos := string(leerFichero(t, b.repo, x.ID)); datos != "la buena de verdad" {
		t.Fatalf("lo que quedó a medias tapó lo nuevo: %q", datos)
	}
	if textos, _ := historial(t, b.repo, x.ID); !slices.Contains(textos, "a medias") || !slices.Contains(textos, "original") {
		t.Fatal("falta en el historial:", textos)
	}
	// El mismo fichero, cambiado y con el mismo tamaño, se puede volver a subir.
	corta(raiz.ID, "igual.txt", "aaaa")
	b.bien(subeEn(b.repo, raiz.ID, "igual.txt", "bbbb"))
	hijos, err := b.repo.Children(ctx, raiz.ID, "")
	b.bien(err)
	for _, f := range hijos.Files {
		if f.Name == "igual.txt" && string(leerFichero(t, b.repo, f.ID)) != "bbbb" {
			t.Fatal("se subió lo de antes")
		}
	}
}

func TestCrearLoMismoALaVezDejaLosDosConSuNombre(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	otro, _ := b.otro()
	crea := func(repo *drive.Repository) func() error {
		return func() error {
			_, err := repo.CreateFolder(ctx, carpetaID, "Fotos")
			return err
		}
	}
	b.aLaVez(crea(b.repo), crea(otro))
	b.aLaVez(func() error { return subeEn(b.repo, carpetaID, "x.txt", "de uno") }, func() error { return subeEn(otro, carpetaID, "x.txt", "del otro") })
	vistos := b.abre(b.repo, otro, carpetaID)
	for _, nombre := range []string{"Fotos", "Fotos (2)", "x.txt", "x (2).txt"} {
		if !slices.Contains(vistos, nombre) {
			t.Fatal("falta", nombre, "en", vistos)
		}
	}
	// Subir otra vez lo mismo no deja una versión nueva idéntica.
	otraVez := b.sube(carpetaID, "x.txt", leerFichero(t, b.repo, b.sube(carpetaID, "z.txt", []byte("z")).ID))
	igual := b.sube(carpetaID, "x.txt", []byte("z"))
	if igual.ID != otraVez.ID || igual.Version != otraVez.Version {
		t.Fatalf("versión de más: %d y %d", otraVez.Version, igual.Version)
	}
}
