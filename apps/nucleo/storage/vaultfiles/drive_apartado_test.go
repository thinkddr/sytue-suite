// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package vaultfiles

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// Lo que se mete en una carpeta mientras otro dispositivo la elimina o la tira.
//
// VISTO EN ROJO (2026-12-24): la subida respondía bien y el fichero no salía en ningún
// sitio, ni para quien lo había subido ni para el otro.
func TestLoMetidoEnUnaCarpetaQueOtroElimina(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	for _, caso := range []struct {
		nombre string
		quita  func(*drive.Repository, string) error
	}{
		{"tirada", func(r *drive.Repository, id string) error { return r.Delete(ctx, api.DriveFolder, id) }},
		{"eliminada", func(r *drive.Repository, id string) error {
			return errors.Join(r.Delete(ctx, api.DriveFolder, id), r.Purge(ctx, api.DriveFolder, id))
		}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			b := nuevoBancoEliminar(t)
			otro, medio := b.otro()
			avisos := 0
			otro.OnDisplaced(func() { avisos++ })
			unidad, err := b.repo.Root(ctx)
			b.bien(err)
			suelto := b.sube(carpetaID, "suelto.txt", []byte("ya estaba"))
			b.sube(unidad.ID, "nuevo.txt", []byte("otro con ese nombre"))
			mientras := func(texto string) string {
				carpeta, err := b.repo.CreateFolder(ctx, carpetaID, "Viaje")
				b.bien(err)
				b.bien(otro.Refresh(ctx))
				medio.texto, medio.antesDePublicar = `"name":"`+texto+`"`, func() { b.bien(caso.quita(b.repo, carpeta.ID)) }
				return carpeta.ID
			}
			subido, err := otro.Upload(ctx, mientras("nuevo.txt"), "nuevo.txt", "text/plain", strings.NewReader("algo nuevo"), 10)
			b.bien(err)
			if subido.FolderID != unidad.ID || subido.Name == "nuevo.txt" {
				t.Errorf("no dice dónde ha quedado: %+v", subido)
			}
			creada, err := otro.CreateFolder(ctx, mientras("Fotos"), "Fotos")
			b.bien(err)
			if creada.ParentID == nil || *creada.ParentID != unidad.ID {
				t.Errorf("no dice dónde ha quedado la carpeta: %+v", creada)
			}
			b.bien(otro.Move(ctx, api.DriveFile, suelto.ID, mientras("suelto.txt")))
			if avisos != 3 {
				t.Errorf("de las 3 cosas que no quedaron donde se pusieron se avisa de %d", avisos)
			}
			// Un borrado posterior no se lo lleva.
			b.elimina(b.sube(carpetaID, "basura.txt", []byte("nada")).ID)
			if vistos := b.abre(b.repo, otro, unidad.ID); !slices.Contains(vistos, subido.Name) || !slices.Contains(vistos, "Fotos") || !slices.Contains(vistos, "suelto.txt") {
				t.Fatal("lo que se metió no se ve:", vistos)
			}
			if datos := leerFichero(t, b.repo, subido.ID); string(datos) != "algo nuevo" {
				t.Fatalf("no se puede abrir: %q", datos)
			}
		})
	}
}

// Quien lo metió no llegó a enterarse (se cortó, o es una versión anterior de la app): lo
// saca el primero que abre.
func TestLoQueYaColgabaDeUnaCarpetaEliminadaVuelveAVerse(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	otro, medio := b.otro()
	carpeta, err := b.repo.CreateFolder(ctx, carpetaID, "Viaje")
	b.bien(err)
	b.bien(otro.Refresh(ctx))
	medio.texto, medio.sinAcuse = "nuevo.txt", true
	medio.antesDePublicar = func() {
		b.bien(b.repo.Delete(ctx, api.DriveFolder, carpeta.ID))
		b.bien(b.repo.Purge(ctx, api.DriveFolder, carpeta.ID))
	}
	if subeEn(otro, carpeta.ID, "nuevo.txt", "algo nuevo") == nil {
		t.Fatal("la prueba no corta nada")
	}
	b.bien(b.repo.Refresh(ctx))
	unidad, err := b.repo.Root(ctx)
	b.bien(err)
	if vistos := nombres(t, b.repo, unidad.ID); !slices.Contains(vistos, "nuevo.txt") {
		t.Fatal("sigue sin verse:", vistos)
	}
	b.historiaEntera()
}

// Muchos equipos cambian lo mismo a la vez y ninguno se entera de los demás.
//
// VISTO EN ROJO (2026-12-24): con 17, «multiple private revisions require resolution» al
// abrir la carpeta, Recientes y la Papelera.
func TestMasCabezasDeLasQueCabenEnUnaRevision(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	x := b.sube(carpetaID, "x.txt", []byte("uno"))
	const equipos = 18
	repos, medios := make([]*drive.Repository, equipos), make([]*aMedias, equipos)
	for i := range repos {
		repos[i], medios[i] = b.otro()
	}
	var renombra func(int)
	renombra = func(i int) {
		if i == equipos {
			return
		}
		nombre := fmt.Sprintf("x%d.txt", i)
		medios[i].texto, medios[i].sinAcuse, medios[i].antesDePublicar = nombre, true, func() { renombra(i + 1) }
		if repos[i].Rename(ctx, api.DriveFile, x.ID, nombre) == nil {
			t.Fatal("la prueba no corta nada")
		}
	}
	renombra(0)
	if cabezas := cabezasDe(b, x.ID); cabezas != equipos {
		t.Fatal("la prueba no deja un registro por equipo:", cabezas)
	}
	otro, _ := b.otro()
	if vistos := b.abre(b.repo, otro, carpetaID); len(vistos) != 4 {
		t.Fatal("no se ve una vez:", vistos)
	}
	if cabezas := cabezasDe(b, x.ID); cabezas != 1 {
		t.Fatal("no se han unido:", cabezas)
	}
	b.bien(otro.Rename(ctx, api.DriveFile, x.ID, "final.txt"))
	if datos := leerFichero(t, otro, x.ID); string(datos) != "uno" {
		t.Fatalf("se perdió el contenido: %q", datos)
	}
}

func cabezasDe(b *bancoEliminar, id string) (cabezas int) {
	for _, cabeza := range b.historiaEntera().Heads {
		var ficha struct {
			ID     string `json:"source_id"`
			Nombre string `json:"name"`
		}
		if json.Unmarshal(cabeza.Commit.Metadata, &ficha) == nil && ficha.ID == id && ficha.Nombre != "" {
			cabezas++
		}
	}
	return cabezas
}

// Un registro que esta versión no entiende se aparta él solo, y se cuenta.
//
// VISTO EN ROJO (2026-12-24): uno bastaba para que Recientes y la Papelera dijeran
// «invalid or changed private migration source».
func TestUnRegistroQueNoSeEntiendeNoCierraLosDemas(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	raro := b.sube(carpetaID, "raro.txt", []byte("uno"))
	b.sube(carpetaID, "bien.txt", []byte("dos"))
	viaje, err := b.repo.CreateFolder(ctx, carpetaID, "Viaje")
	b.bien(err)
	dentro := b.sube(viaje.ID, "dentro.txt", []byte("tres"))
	basura := b.sube(carpetaID, "basura.txt", []byte("cuatro"))
	b.bien(b.repo.Delete(ctx, api.DriveFile, basura.ID))
	otro, _ := b.otro()
	for i, id := range []string{raro.ID, viaje.ID} {
		if apartados, err := b.repo.SetAside(ctx); err != nil || len(apartados) != i {
			t.Fatal("cuenta lo que no es:", apartados, err)
		}
		estropea(b, id)
		b.bien(b.repo.Refresh(ctx))
	}
	// La carpeta, el fichero, y lo que lleva la carpeta dentro.
	if apartados, err := b.repo.SetAside(ctx); err != nil || !slices.Equal(apartados, []string{"Viaje", "dentro.txt", "raro.txt"}) {
		t.Fatal("no se dice:", apartados, err)
	}
	if vistos := b.abre(b.repo, otro, carpetaID); !slices.Equal(vistos, []string{"bien.txt", "f0.bin", "f1.bin", "f2.bin"}) {
		t.Fatal("no se ve lo demás:", vistos)
	}
	if !slices.Equal(b.papelera(b.repo), []string{basura.ID}) {
		t.Fatal("la papelera no se ve:", b.papelera(b.repo))
	}
	if hallados, err := b.repo.Search(ctx, "bien"); err != nil || len(hallados.Files) != 1 {
		t.Fatal("no busca:", hallados, err)
	}
	b.bien(b.repo.SetFavorite(ctx, api.DriveFile, hallado(t, b.repo, "bien.txt"), true))
	if marcados, err := b.repo.Favorites(ctx); err != nil || len(marcados) != 1 {
		t.Fatal("no destaca:", marcados, err)
	}
	// Y no se ha movido nada de sitio: la carpeta puede entenderla una versión más nueva.
	if raw, err := b.repo.ReadRaw(ctx, "file", dentro.ID); err != nil || !json.Valid(raw) {
		t.Fatal("se perdió lo de dentro:", err)
	} else if f := (api.File{}); json.Unmarshal(raw, &f) != nil || f.FolderID != viaje.ID {
		t.Fatal("se ha sacado de una carpeta que solo está sin entender:", f.FolderID)
	}
}

func hallado(t *testing.T, repo *drive.Repository, nombre string) string {
	t.Helper()
	hijos, err := repo.Children(t.Context(), carpetaID, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range hijos.Files {
		if f.Name == nombre {
			return f.ID
		}
	}
	t.Fatal("no está", nombre)
	return ""
}

// estropea publica encima una versión con un tamaño imposible.
func estropea(b *bancoEliminar, id string) {
	b.t.Helper()
	for _, cabeza := range b.historiaEntera().Heads {
		var ficha map[string]any
		if json.Unmarshal(cabeza.Commit.Metadata, &ficha) != nil || ficha["source_id"] != id || ficha["parent_id"] == nil {
			continue
		}
		ficha["size_bytes"] = -4
		commit := cabeza.Commit
		commit.Metadata, _ = json.Marshal(ficha)
		commit.Parents = []storage.Reference{cabeza.Reference}
		_, err := b.store.PutStorageObjectAt(b.t.Context(), b.store.PublicationTarget(), "raro_"+id, cabeza.ObjectID, "raro_"+id, commit)
		b.bien(err)
		return
	}
	b.t.Fatal("no está", id)
}

// Un contenido que no se va a poder leer nunca no cierra su carpeta: su fila sale con lo
// que dice el catálogo, y falla él al abrirlo. Sin red no se da nada por perdido.
func TestUnContenidoIlegibleNoCierraSuCarpeta(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := nuevoBancoEliminar(t)
	x := b.sube(carpetaID, "x.txt", []byte("uno"))
	b.sube(carpetaID, "y.txt", []byte("dos"))
	otro, medio := b.otro()
	medio.ilegible = objetoDe(t, b, "x.txt")
	if hijos, err := otro.Children(ctx, carpetaID, ""); err == nil {
		t.Fatal("sin red parece que está todo:", hijos)
	}
	for _, porque := range []error{pqvault.ErrIdentity, storage.ErrRecord, &api.Error{Status: 404}} {
		medio.porque = porque
		if vistos := nombres(t, otro, carpetaID); !slices.Equal(vistos, []string{"f0.bin", "f1.bin", "f2.bin", "x.txt", "y.txt"}) {
			t.Fatal(porque, vistos)
		}
		if recientes, _, err := otro.Recent(ctx, ""); err != nil || !slices.ContainsFunc(recientes, func(r api.Compartido) bool { return r.ID == x.ID }) {
			t.Fatal(porque, recientes, err)
		}
		if _, err := otro.File(ctx, x.ID); err == nil {
			t.Fatal("se da por bueno lo que no se puede leer")
		}
	}
}

// Lo que cuelga de una carpeta que no está en este Drive se ve en «Mi unidad». La
// importación trae lo que es de la persona, y un fichero suyo dentro de la carpeta de otra
// —de cuando «Mi unidad» era una para toda la organización (mig. 0032)— llega sin ella.
//
// VISTO EN ROJO (2026-12-26): nada de eso salía en ningún sitio, y Drive decía en cada
// apertura «Algo de tu Drive no se puede leer», cuando se lee todo.
func TestLoQueLlegaSinSuCarpetaSeVeEnMiUnidad(t *testing.T) {
	t.Parallel()
	const (
		ajena  = "0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5fa0"
		viaje  = "0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5fa1"
		sola   = "0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5fa2"
		acta   = "0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5fb0"
		dentro = "0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5fb1"
		tirada = "0b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5fb2"
		stamp  = `"created_at": "2026-01-01T10:00:00+00:00", "updated_at": "2026-01-02T10:00:00+00:00"`
	)
	ctx := t.Context()
	fuente := fuenteComoEnProduccion()
	fila := func(kind, id, payload string) {
		fuente.rows = append(fuente.rows, storage.LegacySourceRow{Kind: kind, ID: id, Payload: []byte(payload)})
	}
	fichero := func(id, carpeta, nombre, mas string) {
		datos := []byte(nombre)
		fuente.blobs["file/"+id] = datos
		fila("file", id, fmt.Sprintf(`{"id": %q, "name": %q, "version": 1, "folder_id": %q, "owner_sub": "persona-1", "size_bytes": %d, "content_type": "text/plain", %s%s}`, id, nombre, carpeta, len(datos), mas, stamp))
	}
	fila("folder", viaje, `{"id": "`+viaje+`", "name": "Viaje", "owner_sub": "persona-1", "parent_id": "`+ajena+`", `+stamp+`}`)
	fila("folder", sola, `{"id": "`+sola+`", "name": "Sola", "owner_sub": "persona-1", "parent_id": null, `+stamp+`}`)
	fichero(acta, ajena, "acta.txt", "")
	fichero(dentro, viaje, "dentro.txt", "")
	fichero(tirada, ajena, "tirada.txt", `"deleted_at": "2026-01-03T10:00:00+00:00", `)
	slices.SortFunc(fuente.rows, func(a, b storage.LegacySourceRow) int {
		return cmp.Or(strings.Compare(a.Kind, b.Kind), strings.Compare(a.ID, b.ID))
	})
	b := nuevoBancoEliminarDe(t, fuente)
	if _, err := b.repo.ResumeUploads(ctx); err != nil { // lo que hace la app al abrir Drive
		t.Fatal(err)
	}
	if apartado, err := b.repo.SetAside(ctx); err != nil || len(apartado) != 0 {
		t.Fatal("dice que no se puede leer lo que se lee:", apartado, err)
	}
	otro, _ := b.otro()
	if vistos := b.abre(b.repo, otro, raizID); !slices.Equal(vistos, []string{"Documentos", "Sola", "Viaje", "acta.txt"}) {
		t.Fatal("en «Mi unidad» no sale:", vistos)
	}
	if vistos := nombres(t, otro, viaje); !slices.Equal(vistos, []string{"dentro.txt"}) {
		t.Fatal("la carpeta rescatada no lleva lo suyo:", vistos)
	}
	if papelera := b.papelera(otro); !slices.Equal(papelera, []string{tirada}) {
		t.Fatal("lo que estaba en la papelera no sale en ella:", papelera)
	}
	if datos := leerFichero(t, otro, acta); string(datos) != "acta.txt" {
		t.Fatalf("no vuelve igual: %q", datos)
	}
}
