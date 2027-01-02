// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package vaultfiles

import (
	"bytes"
	"image"
	"image/jpeg"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// bancoFotos es el Drive de siempre con la galería cifrada de Photos encima.
type bancoFotos struct {
	*bancoEliminar
	datos   *api.Drive
	galeria *galeriacifrada.Galeria
	fotos   api.Folder
}

func nuevoBancoFotos(t *testing.T) *bancoFotos {
	t.Helper()
	b := &bancoFotos{bancoEliminar: nuevoBancoEliminar(t)}
	var err error
	b.datos, err = b.gateway.WithPrivateData(b.repo)
	b.bien(err)
	b.galeria = galeriacifrada.Nueva(b.datos, nil)
	b.fotos, err = b.repo.CreateFolder(t.Context(), raizID, galeriacifrada.CarpetaFotos)
	b.bien(err)
	return b
}

// foto sube una foto a `carpeta` y la apunta en la galería, con dos versiones de su ficha.
func (b *bancoFotos) foto(carpeta, nombre string, lado int) api.File {
	b.t.Helper()
	var datos bytes.Buffer
	b.bien(jpeg.Encode(&datos, image.NewGray(image.Rect(0, 0, lado, lado)), nil))
	f, err := b.repo.Upload(b.t.Context(), carpeta, nombre, "image/jpeg", bytes.NewReader(datos.Bytes()), int64(datos.Len()))
	b.bien(err)
	b.bien(b.galeria.Indexar(b.t.Context(), f, datos.Bytes()))
	_, err = b.galeria.Actualizar(b.t.Context(), f, func(e *galeriacifrada.Entrada) { e.Favorita = true })
	b.bien(err)
	return f
}

// guardado son los ficheros de la galería, por su ruta dentro de ella.
func (b *bancoFotos) guardado() []string {
	b.t.Helper()
	b.bien(b.repo.Refresh(b.t.Context()))
	var rutas []string
	var bajar func(id, ruta string)
	bajar = func(id, ruta string) {
		hijos, err := b.repo.Children(b.t.Context(), id, "")
		b.bien(err)
		for _, c := range hijos.Folders {
			bajar(c.ID, ruta+c.Name+"/")
		}
		for _, f := range hijos.Files {
			rutas = append(rutas, ruta+f.Name)
		}
	}
	bajar(b.fotos.ID, "")
	slices.Sort(rutas)
	return rutas
}

func (b *bancoFotos) carpetaDe(ruta ...string) string {
	b.t.Helper()
	id := b.fotos.ID
	for _, nombre := range ruta {
		hijos, err := b.repo.Children(b.t.Context(), id, "")
		b.bien(err)
		i := slices.IndexFunc(hijos.Folders, func(c api.Folder) bool { return c.Name == nombre })
		if i < 0 {
			b.t.Fatal("no está la carpeta", nombre)
		}
		id = hijos.Folders[i].ID
	}
	return id
}

func deGaleria(ids ...string) []string {
	rutas := make([]string, 0, 2*len(ids))
	for _, id := range ids {
		rutas = append(rutas, ".sytue-galeria/indice/"+id+".json", ".sytue-galeria/miniaturas/"+id+".jpg")
	}
	return rutas
}

// Con la foto se van su miniatura y su ficha, en la misma petición y sin contarlas; lo que
// se llama igual en otro sitio, y los álbumes, no.
func TestEliminarUnaFotoSeLlevaSuMiniaturaYSuFicha(t *testing.T) {
	t.Parallel()
	b := nuevoBancoFotos(t)
	quedan := b.trozos()
	una := b.foto(b.fotos.ID, "una.jpg", 40)
	con := b.trozos()
	otra := b.foto(b.fotos.ID, "otra.jpg", 50)
	album, err := b.galeria.CrearAlbum(t.Context(), "Verano")
	b.bien(err)
	// La misma ruta, pero dentro de otra carpeta.
	dentro := carpetaID
	for _, nombre := range []string{galeriacifrada.CarpetaFotos, galeriacifrada.CarpetaGaleria, galeriacifrada.CarpetaMiniaturas} {
		carpeta, err := b.repo.CreateFolder(t.Context(), dentro, nombre)
		b.bien(err)
		dentro = carpeta.ID
	}
	parecidos := []string{
		b.sube(dentro, una.ID+".jpg", []byte("en una galería que no lo es")).ID,
		b.sube(carpetaID, una.ID+".json", []byte("de otra carpeta")).ID,
		b.sube(b.fotos.ID, una.ID+".jpg", []byte("en Fotos, no en la galería")).ID,
		b.sube(b.carpetaDe(galeriacifrada.CarpetaGaleria), una.ID+".json", []byte("en la galería, suelto")).ID,
		b.sube(b.carpetaDe(galeriacifrada.CarpetaGaleria, galeriacifrada.CarpetaIndice), una.ID+".jpg", []byte("con otra extensión")).ID,
		b.sube(b.carpetaDe(galeriacifrada.CarpetaGaleria, galeriacifrada.CarpetaAlbumes), una.ID+".json", []byte("un álbum")).ID,
	}
	antes := b.trozos()
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, una.ID))
	lote, err := b.repo.BatchPurge(t.Context(), []string{una.ID}, nil)
	if err != nil || lote != (api.DriveLote{Ficheros: 1}) {
		t.Fatalf("la miniatura y la ficha cuentan como eliminadas: %+v %v", lote, err)
	}
	if len(b.fake.Erases) != 1 || antes-b.trozos() != con-quedan {
		t.Fatalf("%d peticiones; se fueron %d trozos y eran %d", len(b.fake.Erases), antes-b.trozos(), con-quedan)
	}
	quiero := append(deGaleria(otra.ID),
		".sytue-galeria/"+una.ID+".json", ".sytue-galeria/albumes/"+album.ID+".json", ".sytue-galeria/albumes/"+una.ID+".json",
		".sytue-galeria/indice/"+una.ID+".jpg", "otra.jpg", una.ID+".jpg")
	slices.Sort(quiero)
	if hay := b.guardado(); !slices.Equal(hay, quiero) {
		t.Fatalf("queda en la galería\n%s\ny tenía que quedar\n%s", strings.Join(hay, "\n"), strings.Join(quiero, "\n"))
	}
	for _, id := range parecidos {
		if !b.seVe(b.repo, id) {
			t.Error("se eliminó un fichero que solo se llama parecido", id)
		}
	}
	b.historiaEntera()
}

// La foto que alguien restaura antes de vaciar conserva lo suyo; la de una carpeta, no.
func TestVaciarConFotosRestauradasYEnCarpetas(t *testing.T) {
	t.Parallel()
	b := nuevoBancoFotos(t)
	viaje, err := b.repo.CreateFolder(t.Context(), b.fotos.ID, "Viaje")
	b.bien(err)
	b.foto(viaje.ID, "dentro.jpg", 30)
	vuelve, seVa := b.foto(b.fotos.ID, "vuelve.jpg", 40), b.foto(b.fotos.ID, "se-va.jpg", 50)
	for _, id := range []string{vuelve.ID, seVa.ID} {
		b.bien(b.repo.Delete(t.Context(), api.DriveFile, id))
	}
	b.bien(b.repo.Delete(t.Context(), api.DriveFolder, viaje.ID))
	otro, _ := b.otro()
	b.medio.antesDeBorrar = func() {
		b.medio.antesDeBorrar = nil
		b.bien(otro.Restore(t.Context(), api.DriveFile, vuelve.ID))
	}
	lote, err := b.repo.BatchPurge(t.Context(), []string{vuelve.ID, seVa.ID}, []string{viaje.ID})
	if err != nil || lote != (api.DriveLote{Ficheros: 1, Carpetas: 1}) {
		t.Fatalf("%+v %v", lote, err)
	}
	quiero := append(deGaleria(vuelve.ID), "vuelve.jpg")
	slices.Sort(quiero)
	if hay := b.guardado(); !slices.Equal(hay, quiero) {
		t.Fatalf("queda en la galería: %v", hay)
	}
	b.historiaEntera()
}

// Lo que dejó un borrado anterior se lo lleva el siguiente. Es limpieza: si no se puede, lo
// que se pidió se elimina igual.
func TestElSiguienteBorradoLimpiaLasMiniaturasDeAntes(t *testing.T) {
	t.Parallel()
	b := nuevoBancoFotos(t)
	quedan := b.trozos()
	foto := b.foto(b.fotos.ID, "antes.jpg", 40)
	// Una versión anterior: la foto con su contenido, y nada más.
	b.medio.recorta = func(o pqvault.EraseObject) bool { return !bytes.Contains(o.Metadata, []byte(foto.ID)) }
	b.elimina(foto.ID)
	b.medio.recorta = nil
	if hay := b.guardado(); !slices.Equal(hay, deGaleria(foto.ID)) {
		t.Fatalf("el banco no se parece a un borrado anterior: %v", hay)
	}

	b.medio.ilegible = objetoDe(t, b.bancoEliminar, foto.ID+".jpg")
	b.elimina(b.sube(carpetaID, "uno.txt", []byte("uno")).ID)
	b.medio.ilegible = ""
	// Un fichero que quizá use el contenido de la miniatura, y no se puede leer.
	hijos, err := b.repo.Children(t.Context(), b.carpetaDe(galeriacifrada.CarpetaGaleria, galeriacifrada.CarpetaMiniaturas), "")
	b.bien(err)
	igual := b.sube(carpetaID, "igual.jpg", leerFichero(t, b.repo, hijos.Files[0].ID))
	b.medio.ilegible = objetoDe(t, b.bancoEliminar, "igual.jpg")
	b.elimina(b.sube(carpetaID, "otro-mas.txt", []byte("otro más")).ID)
	b.medio.ilegible = ""
	if hay := b.guardado(); !slices.Equal(hay, deGaleria(foto.ID)) {
		t.Fatalf("queda en la galería: %v", hay)
	}
	b.elimina(igual.ID)
	if hay := b.guardado(); len(hay) != 0 || b.trozos() != quedan {
		t.Fatalf("no se limpió: %v, %d trozos", hay, b.trozos()-quedan)
	}
	b.historiaEntera()
}

// La carpeta de miniaturas que dos dispositivos cambiaron a la vez se une al escribir, y con
// la foto se van las suyas. (Antes se quedaba con dos cabezas para siempre, y ellas dentro.)
func TestEliminarTrasCambiarALaVezLaCarpetaDeMiniaturas(t *testing.T) {
	t.Parallel()
	b := nuevoBancoFotos(t)
	foto := b.foto(b.fotos.ID, "una.jpg", 40)
	miniaturas := b.carpetaDe(galeriacifrada.CarpetaGaleria, galeriacifrada.CarpetaMiniaturas)
	otro, _ := b.otro()
	b.bien(b.repo.Delete(t.Context(), api.DriveFolder, miniaturas))
	b.medio.texto, b.medio.antesDePublicar = galeriacifrada.CarpetaMiniaturas, func() { b.bien(otro.Restore(t.Context(), api.DriveFolder, miniaturas)) }
	b.bien(b.repo.Restore(t.Context(), api.DriveFolder, miniaturas))
	cabezas := slices.DeleteFunc(b.historiaEntera().Heads, func(v storage.ObjectVersion) bool {
		return !bytes.Contains(v.Commit.Metadata, []byte(`"`+galeriacifrada.CarpetaMiniaturas+`"`))
	})
	if b.medio.antesDePublicar != nil || len(cabezas) != 1 {
		t.Fatalf("no se unió: %d cabezas", len(cabezas))
	}
	b.elimina(foto.ID)
	if hay := b.guardado(); len(b.fake.Erases) != 1 || len(hay) != 0 {
		t.Fatalf("%d peticiones y queda %v", len(b.fake.Erases), hay)
	}
}

// Algo de un tipo que esta versión no conoce puede estar usando el contenido de un fichero:
// ante la duda no se borra. Sin contenido no hay duda.
func TestEliminarConAlgoQueNoSeConoce(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	f := b.sube(carpetaID, "a.txt", []byte("quizá lo use otro"))
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, f.ID))
	trozos := b.trozos()
	publica := func(object, state string) {
		t.Helper()
		commit := storage.ObjectCommit{Kind: storage.ObjectKind, State: state, Metadata: []byte(`{"kind":"org.sytue.drive.futuro.v9"}`)}
		if state != "deleted" {
			ref, err := b.store.PutStorageRecord(t.Context(), object+"_c", storage.Record{Version: 1, Scope: scope, ObjectID: object, RevisionID: object + "_c", Role: "content", Payload: []byte(`{}`)})
			b.bien(err)
			commit.Content = &storage.ContentPointer{Kind: "record", RevisionID: object + "_c", Reference: ref}
		}
		_, err := b.store.PutStorageObjectAt(t.Context(), b.store.PublicationTarget(), object+"_i", object, object+"_i", commit)
		b.bien(err)
	}
	publica("futuro_vacio", "deleted")
	g := b.sube(carpetaID, "b.txt", []byte("sin duda"))
	b.elimina(g.ID)
	publica("futuro", "live")
	if err := b.repo.Purge(t.Context(), api.DriveFile, f.ID); err == nil || len(b.fake.Erases) != 1 || b.trozos() != trozos {
		t.Fatal("se borró sin saber si algo lo usa:", err)
	}
	if ids := b.papelera(b.repo); len(ids) != 1 {
		t.Fatal("lo que no se pudo eliminar no sigue en la papelera:", ids)
	}
}
