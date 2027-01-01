// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package vaultfiles

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// aMedias mete algo de otro dispositivo en mitad de una escritura de este.
type aMedias struct {
	*Store
	// antesDeBorrar corre antes de cada petición de borrado, ya decidido qué se borra.
	antesDeBorrar func()
	// antesDePublicar corre una vez, antes de publicar el índice que lleve ese texto.
	texto           string
	antesDePublicar func()
	// sinAcuse: el índice que lleve ese texto se publica, y la respuesta se pierde.
	sinAcuse bool
	// corta es el nombre de un fichero cuya entrada no llega a publicarse.
	corta string
	// ilegible es un objeto cuyo contenido no se puede leer, y porque el motivo (sin red, si
	// no se dice).
	ilegible string
	porque   error
	// recorta deja fuera de la petición algunos objetos, como una versión anterior.
	recorta func(pqvault.EraseObject) bool
}

func (m *aMedias) EraseObjects(ctx context.Context, version int64, catalog storage.AtomicCatalogSnapshot, objects []pqvault.EraseObject) error {
	if m.antesDeBorrar != nil {
		m.antesDeBorrar()
	}
	for _, object := range objects {
		if m.ilegible == object.ObjectID {
			return errors.New("sin red")
		}
	}
	if m.recorta != nil {
		objects = slices.DeleteFunc(slices.Clone(objects), m.recorta)
	}
	return m.Store.EraseObjects(ctx, version, catalog, objects)
}

func (m *aMedias) PutStorageObjectAt(ctx context.Context, target storage.PublicationTarget, transaction, object, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	if f := m.antesDePublicar; f != nil && bytes.Contains(commit.Metadata, []byte(m.texto)) {
		m.antesDePublicar = nil
		f()
	}
	if m.corta != "" && bytes.Contains(commit.Metadata, []byte(`"name":"`+m.corta+`"`)) {
		return storage.ObjectVersion{}, errors.New("sin red")
	}
	version, err := m.Store.PutStorageObjectAt(ctx, target, transaction, object, revision, commit)
	if m.sinAcuse && err == nil && bytes.Contains(commit.Metadata, []byte(m.texto)) {
		return storage.ObjectVersion{}, errors.New("sin red")
	}
	return version, err
}

func (m *aMedias) ReadStorageRecord(ctx context.Context, ref storage.Reference, object, role string) (storage.Record, error) {
	if m.ilegible != "" && m.ilegible == object && role == "content" {
		return storage.Record{}, cmp.Or(m.porque, errors.New("sin red"))
	}
	return m.Store.ReadStorageRecord(ctx, ref, object, role)
}

// bancoEliminar son dos dispositivos con la misma bóveda, ya importada.
type bancoEliminar struct {
	*bovedaDrive
	t      *testing.T
	medio  *aMedias
	repo   *drive.Repository
	fuente *fuenteFilas
}

func nuevoBancoEliminar(t *testing.T) *bancoEliminar {
	t.Helper()
	return nuevoBancoEliminarDe(t, fuenteComoEnProduccion())
}

func nuevoBancoEliminarDe(t *testing.T, fuente *fuenteFilas) *bancoEliminar {
	t.Helper()
	b := &bancoEliminar{bovedaDrive: nuevaBovedaDrive(t), t: t, fuente: fuente}
	b.medio = &aMedias{Store: b.store}
	repo, err := drive.New(drive.Config{Context: t.Context(), Scope: scope, Crypto: b.medio, Gateway: b.gateway, Source: b.fuente, Journal: b.journal, DirectImport: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := repo.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.repo = repo
	return b
}

// otro es el Drive en otro dispositivo: su propia bóveda abierta y su propio diario.
func (b *bancoEliminar) otro() (*drive.Repository, *aMedias) {
	b.t.Helper()
	vault, err := pqvault.Open(b.t.Context(), pqvault.Config{Scope: scope, Server: b.gateway, Registry: b.account, UnlockKey: bytes.Repeat([]byte{3}, recoverywrap.UnlockKeyLen)})
	if err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(vault.Close)
	store, err := New(vault)
	if err != nil {
		b.t.Fatal(err)
	}
	medio := &aMedias{Store: store}
	repo, err := drive.New(drive.Config{Context: b.t.Context(), Scope: scope, Crypto: medio, Gateway: b.gateway, Source: b.fuente, Journal: otroDiario(b.t), DirectImport: true})
	if err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(repo.Close)
	b.bien(repo.Initialize(b.t.Context()))
	return repo, medio
}

func (b *bancoEliminar) bien(err error) {
	b.t.Helper()
	if err != nil {
		b.t.Fatal(err)
	}
}

func (b *bancoEliminar) sube(carpeta, nombre string, datos []byte) api.File {
	b.t.Helper()
	f, err := b.repo.Upload(b.t.Context(), carpeta, nombre, "text/plain", bytes.NewReader(datos), int64(len(datos)))
	b.bien(err)
	return f
}

func (b *bancoEliminar) copia(id string) api.File {
	b.t.Helper()
	f, err := b.repo.CopyFile(b.t.Context(), id)
	b.bien(err)
	return f
}

func (b *bancoEliminar) elimina(id string) {
	b.t.Helper()
	b.bien(b.repo.Delete(b.t.Context(), api.DriveFile, id))
	b.bien(b.repo.Purge(b.t.Context(), api.DriveFile, id))
}

func (b *bancoEliminar) trozos() int { return len(b.fake.Blobs.Data) }

// historiaEntera comprueba que cualquier cliente sigue abriendo la bóveda: la historia de
// índices está completa y se lee sin nada en memoria, y no queda ningún objeto a la vez
// eliminado y vivo.
func (b *bancoEliminar) historiaEntera() storage.AtomicCatalogSnapshot {
	b.t.Helper()
	vault, err := pqvault.Open(b.t.Context(), pqvault.Config{Scope: scope, Server: b.gateway, Registry: b.account, UnlockKey: bytes.Repeat([]byte{3}, recoverywrap.UnlockKeyLen)})
	b.bien(err)
	defer vault.Close()
	catalogo, err := storage.LoadAtomicCatalog(b.t.Context(), vault, scope)
	if err != nil {
		b.t.Fatal("la bóveda no vuelve a abrir:", err)
	}
	if len(storage.DeletedWins(catalogo.Heads)) != len(catalogo.Heads) {
		b.t.Fatal("queda algo a la vez eliminado y vivo")
	}
	return catalogo
}

func (b *bancoEliminar) papelera(repo *drive.Repository) []string {
	b.t.Helper()
	b.bien(repo.Refresh(b.t.Context()))
	basura, err := repo.Trash(b.t.Context())
	b.bien(err)
	ids := make([]string, 0, len(basura.Files)+len(basura.Folders))
	for _, f := range basura.Files {
		ids = append(ids, f.ID)
	}
	for _, f := range basura.Folders {
		ids = append(ids, f.ID)
	}
	return ids
}

func (b *bancoEliminar) seVe(repo *drive.Repository, id string) bool {
	b.t.Helper()
	b.bien(repo.Refresh(b.t.Context()))
	_, err := repo.File(b.t.Context(), id)
	if err != nil && !errors.Is(err, drive.ErrNotFound) {
		b.t.Fatal(err)
	}
	return err == nil
}

// Dos trozos y dos versiones: se van los tres, y de lo demás no se toca nada.
func TestEliminarUnFicheroBorraTodasSusVersiones(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	quedan := b.trozos()
	f := b.sube(carpetaID, "grande.bin", bytes.Repeat([]byte("dos trozos"), int(storage.MaxCipherBlockBytes)/10+1))
	nuevo := []byte("otra version")
	f, err := b.repo.ReplaceFile(t.Context(), f, "text/plain", bytes.NewReader(nuevo), int64(len(nuevo)))
	b.bien(err)
	if b.trozos() != quedan+3 {
		t.Fatalf("el banco no tiene los tres trozos: %d", b.trozos()-quedan)
	}
	if err := b.repo.Purge(t.Context(), api.DriveFile, f.ID); !errors.Is(err, drive.ErrNotFound) {
		t.Fatal("se eliminó algo que no estaba en la papelera:", err)
	}
	b.elimina(f.ID)
	if b.trozos() != quedan {
		t.Fatalf("quedan %d trozos de lo eliminado", b.trozos()-quedan)
	}
	otro, _ := b.otro()
	for nombre, repo := range map[string]*drive.Repository{"el que eliminó": b.repo, "otro dispositivo": otro} {
		if ids := b.papelera(repo); len(ids) != 0 || b.seVe(repo, f.ID) {
			t.Errorf("%s: sigue viéndose: %v", nombre, ids)
		}
		comprobarFuente(t, repo, b.fuente)
	}
	// Lo que queda para siempre no dice cómo se llamaba en el commit nuevo.
	for _, cabeza := range b.historiaEntera().Heads {
		if cabeza.Commit.State == "deleted" && bytes.Contains(cabeza.Commit.Metadata, []byte("grande.bin")) {
			t.Error("el commit de eliminado lleva el nombre")
		}
	}
	// Eliminar lo ya eliminado (otro dispositivo llegó antes) no es un error.
	b.bien(b.repo.Purge(t.Context(), api.DriveFile, f.ID))
}

// Una copia apunta al mismo contenido: mientras viva, se conserva entero; cuando se
// elimina también, se va.
func TestEliminarConservaLoQueUsaUnaCopia(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	quedan := b.trozos()
	datos := bytes.Repeat([]byte("lo comparte una copia "), 2000)
	original := b.sube(carpetaID, "original.txt", datos)
	copia := b.copia(original.ID)
	// La copia de la copia, en la papelera: tampoco está eliminada.
	segunda := b.copia(copia.ID)
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, segunda.ID))
	b.elimina(original.ID)
	b.elimina(copia.ID)
	otro, _ := b.otro()
	b.bien(otro.Restore(t.Context(), api.DriveFile, segunda.ID))
	if !bytes.Equal(leerFichero(t, otro, segunda.ID), datos) {
		t.Fatal("la copia perdió su contenido")
	}
	b.elimina(segunda.ID)
	if b.trozos() != quedan {
		t.Fatalf("sin copias quedan %d trozos", b.trozos()-quedan)
	}
	b.historiaEntera()
}

// Una versión restaurada apunta a un contenido anterior, y una copia hecha de una versión
// vieja también.
func TestEliminarConVersionesRestauradas(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	quedan := b.trozos()
	uno, dos := []byte("la primera version"), []byte("la segunda")
	f := b.sube(carpetaID, "versiones.txt", uno)
	copia := b.copia(f.ID)
	_, err := b.repo.ReplaceFile(t.Context(), copia, "text/plain", bytes.NewReader(dos), int64(len(dos)))
	b.bien(err)
	f, err = b.repo.ReplaceFile(t.Context(), f, "text/plain", bytes.NewReader(dos), int64(len(dos)))
	b.bien(err)
	b.bien(b.repo.RestoreVersion(t.Context(), f.ID, 1))
	b.elimina(f.ID)
	// La copia ya no usa ese contenido, pero su primera versión sí.
	b.bien(b.repo.RestoreVersion(t.Context(), copia.ID, 1))
	if !bytes.Equal(leerFichero(t, b.repo, copia.ID), uno) {
		t.Fatal("la versión anterior de la copia perdió su contenido")
	}
	b.elimina(copia.ID)
	if b.trozos() != quedan {
		t.Fatalf("quedan %d trozos", b.trozos()-quedan)
	}
	b.historiaEntera()
}

// De una carpeta se va su subárbol, con lo que se hubiera tirado antes dentro y con lo que
// vino de la copia congelada del servidor, que también se pide borrar.
func TestEliminarUnaCarpetaConSuSubarbol(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	fuera := b.sube(raizID, "fuera.txt", []byte("se queda"))
	dentro, err := b.repo.CreateFolder(t.Context(), carpetaID, "dentro")
	b.bien(err)
	hondo := b.sube(dentro.ID, "hondo.txt", []byte("muy dentro"))
	tirado := b.sube(dentro.ID, "tirado.txt", []byte("ya en la papelera"))
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, tirado.ID))
	b.bien(b.repo.Delete(t.Context(), api.DriveFolder, carpetaID))
	b.bien(b.repo.Purge(t.Context(), api.DriveFolder, carpetaID))
	if b.trozos() != 1 || !b.seVe(b.repo, fuera.ID) || b.seVe(b.repo, hondo.ID) || b.seVe(b.repo, ficherosProduccion[0].id) {
		t.Fatalf("no se fue el subárbol y solo él: %d trozos", b.trozos())
	}
	fuente := map[string]int{}
	for _, e := range b.fake.Erases[0].Source {
		fuente[e.Kind]++
	}
	if fuente["file"] != len(ficherosProduccion) || fuente["version"] != 1 || fuente["folder"] != 1 || len(fuente) != 3 {
		t.Fatalf("la copia del servidor que se pide borrar no es la de la carpeta: %v", fuente)
	}
	if err := b.repo.Purge(t.Context(), api.DriveFolder, raizID); !errors.Is(err, drive.ErrRootImmutable) {
		t.Fatal("la raíz:", err)
	}
	b.historiaEntera()
	otro, _ := b.otro()
	if !b.seVe(otro, fuera.ID) || len(b.papelera(otro)) != 0 {
		t.Fatal("otro dispositivo no ve lo mismo")
	}
}

// Alguien publica entre que se decide y que se borra. Nada se borra con una decisión
// vieja: se vuelve a decidir, tres veces como mucho.
func TestEliminarMientrasOtroDispositivoPublica(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	otro, _ := b.otro()
	datos := []byte("lo restaura otro")
	f := b.sube(carpetaID, "a.txt", datos)
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, f.ID))
	b.medio.antesDeBorrar = func() {
		b.medio.antesDeBorrar = nil
		b.bien(otro.Restore(t.Context(), api.DriveFile, f.ID))
	}
	if err := b.repo.Purge(t.Context(), api.DriveFile, f.ID); !errors.Is(err, drive.ErrNotFound) {
		t.Fatal("se restauró a la vez y no se dijo:", err)
	}
	if len(b.fake.Erases) != 0 || !bytes.Equal(leerFichero(t, otro, f.ID), datos) {
		t.Fatal("se borró el contenido de un fichero restaurado")
	}

	// Otra cosa cualquiera: se decide otra vez y se elimina.
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, f.ID))
	veces := 0
	b.medio.antesDeBorrar = func() {
		veces++
		if veces < 3 {
			b.bien(otro.SetFavorite(t.Context(), api.DriveFolder, carpetaID, veces == 1))
		}
	}
	b.bien(b.repo.Purge(t.Context(), api.DriveFile, f.ID))
	if veces != 3 || b.seVe(otro, f.ID) {
		t.Fatalf("no se eliminó a la tercera: %d", veces)
	}

	// Y si no paran, se deja y se dice.
	g := b.sube(carpetaID, "b.txt", datos)
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, g.ID))
	veces = 0
	b.medio.antesDeBorrar = func() {
		veces++
		b.bien(otro.SetFavorite(t.Context(), api.DriveFolder, carpetaID, veces%2 == 1))
	}
	if err := b.repo.Purge(t.Context(), api.DriveFile, g.ID); !errors.Is(err, pqvault.ErrChanged) || veces != 3 {
		t.Fatal(veces, err)
	}
	b.bien(otro.Restore(t.Context(), api.DriveFile, g.ID))
	if !bytes.Equal(leerFichero(t, otro, g.ID), datos) {
		t.Fatal("se borró algo sin permiso del servidor")
	}
}

// El que restaura llega tarde: «eliminado» gana, se le dice, y no queda un conflicto ni el
// contenido de la rama que perdió.
func TestRestaurarLoQueOtroDispositivoElimina(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	quedan := b.trozos()
	otro, medio := b.otro()
	f := b.sube(carpetaID, "carrera.txt", []byte("carrera"))
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, f.ID))
	medio.texto, medio.antesDePublicar = "carrera.txt", func() { b.bien(b.repo.Purge(t.Context(), api.DriveFile, f.ID)) }
	if err := otro.Restore(t.Context(), api.DriveFile, f.ID); !errors.Is(err, drive.ErrPurged) {
		t.Fatal("restaurar algo eliminado tiene que decirlo:", err)
	}
	if b.trozos() != quedan || b.seVe(otro, f.ID) || b.seVe(b.repo, f.ID) || len(b.papelera(b.repo)) != 0 {
		t.Fatal("volvió lo eliminado")
	}
	b.historiaEntera()
	if pendiente, err := otro.Pending(t.Context()); err != nil || pendiente.Count != 0 {
		t.Fatal("queda algo a medias en el dispositivo:", pendiente.Count, err)
	}
}

// Las apps de antes no saben que «eliminado» gana y dejan las dos cabezas: quien sí lo
// sabe lista la carpeta sin conflicto, y su siguiente borrado cierra la rama.
func TestEliminadoGanaSinEsperarANadie(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	f := b.sube(carpetaID, "dosramas.txt", []byte("dos ramas"))
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, f.ID))
	antes, err := storage.LoadAtomicCatalog(t.Context(), b.store, scope)
	b.bien(err)
	var viva storage.ObjectVersion
	for _, cabeza := range antes.Heads {
		if strings.Contains(string(cabeza.Commit.Metadata), "dosramas.txt") {
			viva = cabeza
		}
	}
	b.bien(b.repo.Purge(t.Context(), api.DriveFile, f.ID))
	// Como 4.0: publica «vivo» con el padre que vio, sin mirar después.
	var metadatos map[string]any
	b.bien(json.Unmarshal(viva.Commit.Metadata, &metadatos))
	delete(metadatos, "deleted_at")
	raw, _ := json.Marshal(metadatos)
	contenido, err := b.store.PutStorageRecord(t.Context(), "tarde_c", storage.Record{Version: 1, Scope: scope, ObjectID: viva.ObjectID, RevisionID: "tarde", Role: "content", Payload: []byte(`{}`)})
	b.bien(err)
	_, err = b.store.PutStorageObjectAt(t.Context(), b.store.PublicationTarget(), "tarde_i", viva.ObjectID, "tarde_i", storage.ObjectCommit{Kind: storage.ObjectKind, State: "live", Metadata: raw, Content: &storage.ContentPointer{Kind: "record", RevisionID: "tarde", Reference: contenido}, Parents: []storage.Reference{viva.Reference}})
	b.bien(err)
	if b.seVe(b.repo, f.ID) {
		t.Fatal("lo eliminado volvió")
	}
	if _, err := b.repo.Children(t.Context(), carpetaID, ""); err != nil {
		t.Fatal("la carpeta quedó en conflicto:", err)
	}
	if _, err := b.repo.AuditBinaries(t.Context(), drive.AuditBudget{MaxDuration: time.Minute, MaxRevisions: 1000, MaxBytes: 1 << 30}); err != nil {
		t.Fatal("la revisión de todo el historial tropieza con lo eliminado:", err)
	}
	g := b.sube(carpetaID, "otro.txt", []byte("otro"))
	b.elimina(g.ID)
	b.historiaEntera()
	if ok, err := b.store.RecordStored(t.Context(), contenido); err != nil || ok {
		t.Fatal("queda el contenido de la rama que perdió", err)
	}
}

func TestEliminarConLaRespuestaPerdida(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	quedan := b.trozos()
	f := b.sube(carpetaID, "a.txt", []byte("sin respuesta"))
	b.fake.LoseErase = true
	b.elimina(f.ID)
	if b.trozos() != quedan || len(b.fake.Erases) != 1 || b.seVe(b.repo, f.ID) {
		t.Fatal("no se reconoció lo que el servidor ya había hecho")
	}
	b.historiaEntera()
}

// Sin permiso del servidor no se ha tocado nada, y se dice por qué.
func TestEliminarCuandoElServidorNoPuede(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	datos := []byte("no se toca")
	f := b.sube(carpetaID, "a.txt", datos)
	b.bien(b.repo.Delete(t.Context(), api.DriveFile, f.ID))
	registros, trozos := b.fake.RecordCount(), b.trozos()

	b.fake.NoErase = true
	if err := b.repo.Purge(t.Context(), api.DriveFile, f.ID); !errors.Is(err, api.ErrPQVaultEraseUnavailable) {
		t.Fatal("servidor anterior:", err)
	}
	b.fake.NoErase, b.fake.LegalHold = false, true
	var respuesta *api.Error
	if err := b.repo.Purge(t.Context(), api.DriveFile, f.ID); !errors.As(err, &respuesta) || respuesta.Code() != api.CodePQVaultLegalHold {
		t.Fatal("retención legal:", err)
	}
	b.fake.LegalHold = false
	if b.fake.RecordCount() != registros || b.trozos() != trozos {
		t.Fatal("se borró algo sin permiso")
	}

	// Un fichero que quizá use el mismo contenido y no se puede leer.
	g := b.sube(carpetaID, "igual.txt", datos)
	registros, trozos = b.fake.RecordCount(), b.trozos()
	b.medio.ilegible = objetoDe(t, b, "igual.txt")
	if err := b.repo.Purge(t.Context(), api.DriveFile, f.ID); err == nil {
		t.Fatal("con la duda, se borró")
	}
	b.medio.ilegible = ""
	if b.fake.RecordCount() != registros || b.trozos() != trozos || len(b.fake.Erases) != 0 {
		t.Fatal("se borró algo")
	}
	b.bien(b.repo.Purge(t.Context(), api.DriveFile, f.ID))
	if !bytes.Equal(leerFichero(t, b.repo, g.ID), datos) {
		t.Fatal("el fichero igual perdió lo suyo")
	}
}

func objetoDe(t *testing.T, b *bancoEliminar, nombre string) string {
	t.Helper()
	for _, cabeza := range b.historiaEntera().Heads {
		if strings.Contains(string(cabeza.Commit.Metadata), nombre) {
			return cabeza.ObjectID
		}
	}
	t.Fatal("no está", nombre)
	return ""
}

// Otro dispositivo elimina el original justo antes de que se publique su copia: la copia
// no se da por buena sin contenido, se retira y se dice.
func TestCopiarLoQueOtroDispositivoElimina(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	quedan := b.trozos()
	otro, medio := b.otro()
	f := b.sube(carpetaID, "copiame.txt", []byte("se copia y se elimina"))
	medio.texto, medio.antesDePublicar = "Copia de copiame.txt", func() { b.elimina(f.ID) }
	if copia, err := otro.CopyFile(t.Context(), f.ID); !errors.Is(err, drive.ErrPurged) {
		t.Fatalf("se dio por buena una copia sin contenido: %+v %v", copia, err)
	}
	hijos, err := otro.Children(t.Context(), carpetaID, "")
	b.bien(err)
	if slices.ContainsFunc(hijos.Files, func(f api.File) bool { return strings.Contains(f.Name, "copiame") }) {
		t.Fatal("queda la copia sin contenido")
	}
	if pendiente, err := otro.Pending(t.Context()); err != nil || pendiente.Count != 0 || b.trozos() != quedan {
		t.Fatal("queda algo de la copia:", pendiente.Count, b.trozos()-quedan, err)
	}
	b.historiaEntera()
}

// Vaciar es una petición con todo. Lo que se restauró entretanto se queda.
func TestVaciarLaPapeleraDeUnaVez(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	otro, _ := b.otro()
	carpeta, err := b.repo.CreateFolder(t.Context(), raizID, "para tirar")
	b.bien(err)
	ficheros := make([]string, 3)
	for i, nombre := range []string{"a.txt", "b.txt", "c.txt"} {
		ficheros[i] = b.sube(carpetaID, nombre, []byte(nombre)).ID
	}
	b.sube(carpeta.ID, "d.txt", []byte("d.txt"))
	for _, id := range ficheros {
		b.bien(b.repo.Delete(t.Context(), api.DriveFile, id))
	}
	b.bien(b.repo.Delete(t.Context(), api.DriveFolder, carpeta.ID))
	b.bien(otro.Restore(t.Context(), api.DriveFile, ficheros[1]))
	datos, err := b.gateway.WithPrivateData(b.repo)
	b.bien(err)
	if !datos.PuedePurgar() || !datos.PuedePurgarEnLote() {
		t.Fatal("la bóveda dice que no sabe borrar del todo")
	}
	lote, err := datos.BatchPurge(t.Context(), ficheros, []string{carpeta.ID})
	if err != nil || lote != (api.DriveLote{Ficheros: 2, Carpetas: 1}) {
		t.Fatalf("%+v %v", lote, err)
	}
	if len(b.fake.Erases) != 1 || len(b.papelera(b.repo)) != 0 || !bytes.Equal(leerFichero(t, b.repo, ficheros[1]), []byte("b.txt")) {
		t.Fatalf("%d peticiones, papelera %v", len(b.fake.Erases), b.papelera(b.repo))
	}
	b.historiaEntera()
}

// Lo que quedó a medias hacia algo eliminado no se puede terminar: se dice una vez al
// reanudar y no se vuelve a intentar en cada arranque.
func TestLasSubidasHaciaLoEliminadoSeOlvidan(t *testing.T) {
	t.Parallel()
	b := nuevoBancoEliminar(t)
	carpeta, err := b.repo.CreateFolder(t.Context(), raizID, "destino")
	b.bien(err)
	otro, medio := b.otro()
	ctx, cancelar := context.WithCancel(t.Context())
	medio.texto, medio.antesDePublicar = "amedias.txt", cancelar
	if _, err := otro.Upload(ctx, carpeta.ID, "amedias.txt", "text/plain", strings.NewReader("a medias"), 8); err == nil {
		t.Fatal("la subida cortada no puede darse por buena")
	}
	b.bien(b.repo.Delete(t.Context(), api.DriveFolder, carpeta.ID))
	b.bien(b.repo.Purge(t.Context(), api.DriveFolder, carpeta.ID))
	if _, err := otro.ResumeUploads(t.Context()); !errors.Is(err, drive.ErrPurged) {
		t.Fatal("la primera vez se dice:", err)
	}
	if _, err := otro.ResumeUploads(t.Context()); err != nil {
		t.Fatal("la segunda ya no:", err)
	}
	if pendiente, err := otro.Pending(t.Context()); err != nil || pendiente.Count != 0 {
		t.Fatal("queda en el dispositivo:", pendiente.Count, err)
	}
}
