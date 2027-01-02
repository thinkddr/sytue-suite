// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/peticiones"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// D7, fase 2 (ADR 0091): con la captura sin lo compartido, lo que Alicia comparte y
// lo que le comparten se queda solo en el servidor; lo demás se captura como
// siempre, y el inventario de filas y de ficheros cuadra con lo capturado.

// escenarioCompartido deja a Alicia con: una carpeta compartida con Bob con un
// fichero y una subcarpeta con otro dentro, un fichero suelto compartido por enlace,
// una carpeta privada con un fichero (y un share ya revocado, que no la comparte),
// sus favoritos en lo compartido y en lo privado, y una petición de edición suya
// sobre un fichero que Bob le comparte. El fichero de la carpeta compartida y el
// privado tienen además una versión anterior (se volvieron a subir con otro
// contenido), para que la captura de las rutas de las versiones cuadre también.
type escenarioCompartido struct {
	proyecto, actas, privado           domain.Folder
	plan, acta, enlace, diario, suelto domain.File
	deBob                              domain.File
	revocado, compartido               domain.Share
}

func montarEscenarioCompartido(alicia context.Context, t *testing.T, st *store.Store, root domain.Folder, suelto domain.File) escenarioCompartido {
	t.Helper()
	var e escenarioCompartido
	e.suelto = suelto
	e.proyecto = carpeta(alicia, t, st, root.ID, "Proyecto")
	e.plan = seedFile(alicia, t, st, e.proyecto.ID, "plan.txt", 4)
	e.actas = carpeta(alicia, t, st, e.proyecto.ID, "Actas")
	e.acta = seedFile(alicia, t, st, e.actas.ID, "acta.txt", 3)
	e.enlace = seedFile(alicia, t, st, root.ID, "enlace.txt", 2)
	e.privado = carpeta(alicia, t, st, root.ID, "Privado")
	e.diario = seedFile(alicia, t, st, e.privado.ID, "diario.txt", 5)
	for _, f := range []struct {
		carpeta uuid.UUID
		nombre  string
	}{{e.proyecto.ID, "plan.txt"}, {e.privado.ID, "diario.txt"}} {
		if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: f.carpeta, Name: f.nombre, StorageKey: "files/v2-" + f.nombre, SizeBytes: 9, ContentType: "text/plain"}); err != nil {
			t.Fatal("otra versión:", err)
		}
	}
	e.compartido = compartir(alicia, t, st, &e.proyecto.ID, nil, domain.PermWrite, nil)
	if _, err := st.CreateShare(alicia, store.NewShareRecord{FileID: &e.enlace.ID, Kind: domain.ShareLink, Token: strings.Repeat("e", 43), Permission: domain.PermRead, CreatedBy: "alice"}); err != nil {
		t.Fatal("compartir por enlace:", err)
	}
	e.revocado = compartir(alicia, t, st, &e.privado.ID, nil, domain.PermRead, nil)
	if _, err := st.RevokeShare(alicia, e.revocado.ID); err != nil {
		t.Fatal("revocar:", err)
	}
	for _, id := range []uuid.UUID{e.plan.ID, e.diario.ID} {
		if err := st.SetFavorite(alicia, "alice", &id, nil, true); err != nil {
			t.Fatal("favorito:", err)
		}
	}

	// Lo que Bob le comparte, y la petición de Alicia para editarlo.
	bob := store.WithOwner(tenantCtx("acme"), "bob")
	raizDeBob, err := st.EnsureRoot(bob)
	if err != nil {
		t.Fatal(err)
	}
	e.deBob = seedFile(bob, t, st, raizDeBob.ID, "de-bob.txt", 6)
	if _, err := st.CreateShare(bob, store.NewShareRecord{FileID: &e.deBob.ID, Kind: domain.ShareUser, Subject: "alice", Permission: domain.PermRead, CreatedBy: "bob"}); err != nil {
		t.Fatal("Bob comparte con Alicia:", err)
	}
	if _, err := st.PedirEdicion(alicia, e.deBob.ID, peticiones.Peticion{Sujeto: "alice", Nombre: "Alicia"}); err != nil {
		t.Fatal("Alicia pide editar lo de Bob:", err)
	}
	return e
}

// capturadas indexa las filas de la captura vigente por "kind:id" y devuelve también
// el estado, para cuadrar el inventario.
func capturadas(alicia context.Context, t *testing.T, st *store.Store, epoch uuid.UUID) (map[string]storage.LegacySourceRow, store.PrivateStorageState) {
	t.Helper()
	filas := map[string]storage.LegacySourceRow{}
	for _, row := range privateRows(alicia, t, st, epoch, 3) {
		filas[row.Kind+":"+row.ID] = row
	}
	state, err := st.PrivateStorageState(alicia)
	if err != nil {
		t.Fatal(err)
	}
	return filas, state
}

// cuadrar comprueba que el estado dice las filas y los ficheros que de verdad hay:
// la importación de la bóveda (apps/nucleo/drive, importSnapshot) se niega si no.
func cuadrar(t *testing.T, filas map[string]storage.LegacySourceRow, state store.PrivateStorageState) {
	t.Helper()
	var binarias int64
	for _, row := range filas {
		if row.Kind == "file" || row.Kind == "version" {
			binarias++
		}
	}
	if state.Rows != int64(len(filas)) || state.Blobs != binarias {
		t.Fatalf("el inventario no cuadra: el estado dice %d filas y %d ficheros, hay %d y %d", state.Rows, state.Blobs, len(filas), binarias)
	}
}

func favoritoDe(t *testing.T, filas map[string]storage.LegacySourceRow, fichero uuid.UUID) bool {
	t.Helper()
	for clave, row := range filas {
		if len(clave) < 9 || clave[:9] != "favorite:" {
			continue
		}
		var fav struct {
			FileID *uuid.UUID `json:"file_id"`
		}
		if err := json.Unmarshal(row.Payload, &fav); err != nil {
			t.Fatal(err)
		}
		if fav.FileID != nil && *fav.FileID == fichero {
			return true
		}
	}
	return false
}

// versionesDe cuenta las versiones capturadas de un fichero.
func versionesDe(t *testing.T, filas map[string]storage.LegacySourceRow, fichero uuid.UUID) []string {
	t.Helper()
	var ids []string
	for clave, row := range filas {
		if !strings.HasPrefix(clave, "version:") {
			continue
		}
		var v struct {
			FileID uuid.UUID `json:"file_id"`
		}
		if err := json.Unmarshal(row.Payload, &v); err != nil {
			t.Fatal(err)
		}
		if v.FileID == fichero {
			ids = append(ids, row.ID)
		}
	}
	return ids
}

func peticionDe(filas map[string]storage.LegacySourceRow, recurso uuid.UUID) bool {
	for clave := range filas {
		if len(clave) > 8 && clave[:8] == "request:" && len(clave) > 8+36 && clave[8:8+36] == recurso.String() {
			return true
		}
	}
	return false
}

func TestCapturaSinCompartidoDejaFueraLoCompartidoYLoAjeno(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, suelto := privateDriveFixture(t)
	e := montarEscenarioCompartido(alicia, t, st, root, suelto)
	st.CapturarSinCompartido(true)
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(alicia, epoch); err != nil {
		t.Fatal("empezar la bóveda sin lo compartido:", err)
	}
	filas, state := capturadas(alicia, t, st, epoch)
	cuadrar(t, filas, state)

	for nombre, clave := range map[string]string{
		"la carpeta compartida":            "folder:" + e.proyecto.ID.String(),
		"la subcarpeta de lo compartido":   "folder:" + e.actas.ID.String(),
		"el fichero de la carpeta":         "file:" + e.plan.ID.String(),
		"el fichero de la subcarpeta":      "file:" + e.acta.ID.String(),
		"el fichero compartido por enlace": "file:" + e.enlace.ID.String(),
	} {
		if _, ok := filas[clave]; ok {
			t.Errorf("%s se captura como suyo", nombre)
		}
	}
	for nombre, clave := range map[string]string{
		"la raíz":              "folder:" + root.ID.String(),
		"la carpeta privada":   "folder:" + e.privado.ID.String(),
		"el fichero privado":   "file:" + e.diario.ID.String(),
		"lo suelto de la raíz": "file:" + e.suelto.ID.String(),
		"el share ya revocado": "share:" + e.revocado.ID.String(),
	} {
		if _, ok := filas[clave]; !ok {
			t.Errorf("%s no se captura", nombre)
		}
	}
	if favoritoDe(t, filas, e.plan.ID) {
		t.Error("el favorito de lo compartido se captura")
	}
	if !favoritoDe(t, filas, e.diario.ID) {
		t.Error("el favorito de lo privado no se captura")
	}
	if peticionDe(filas, e.deBob.ID) {
		t.Error("la petición de Alicia sobre lo que Bob le comparte se captura como suya")
	}
	// Las versiones siguen a su fichero, y su ruta entra en la captura con ellas: la
	// rama de las versiones de privateBlobCaptureSQL con la fase 2.
	if v := versionesDe(t, filas, e.plan.ID); len(v) != 0 {
		t.Errorf("la versión de lo compartido se captura: %v", v)
	}
	privadas := versionesDe(t, filas, e.diario.ID)
	if len(privadas) != 1 {
		t.Fatalf("la versión de lo privado no se captura: %v", privadas)
	}
	if _, err := st.PrivateStorageSourceBlob(alicia, epoch, "version", privadas[0]); err != nil {
		t.Error("la ruta de la versión de lo privado no entra en la captura:", err)
	}
	for clave := range filas {
		if len(clave) > 6 && clave[:6] == "share:" && clave != "share:"+e.revocado.ID.String() {
			t.Errorf("se captura un share vivo: %s", clave)
		}
	}
	// Lo que no se capturó no tiene su fichero en la ruta de la importación.
	if _, err := st.PrivateStorageSourceBlob(alicia, epoch, "file", e.plan.ID.String()); err == nil {
		t.Error("el blob de lo compartido entra en la captura")
	}
	if _, err := st.PrivateStorageSourceBlob(alicia, epoch, "file", e.diario.ID.String()); err != nil {
		t.Error("el blob de lo privado no entra en la captura:", err)
	}

	// Y sigue en el servidor, a la vista: «Lo que sigue en el servidor» lo lista
	// como compartido y fuera de la bóveda.
	items, err := st.ServerItems(alicia)
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[uuid.UUID]store.ServerItem{}
	for _, it := range items {
		vistos[it.ID] = it
	}
	for _, id := range []uuid.UUID{e.proyecto.ID, e.enlace.ID} {
		it, ok := vistos[id]
		if !ok || !it.Shared || it.EnBoveda || len(it.Shares) != 1 {
			t.Errorf("lo compartido no sale en lo que sigue en el servidor como compartido y fuera de la bóveda: %+v", it)
		}
	}
	if _, ok := vistos[e.privado.ID]; ok {
		t.Error("lo privado capturado sale en lo que sigue en el servidor")
	}
}

// Apagada (lo de siempre) se captura todo lo personal, compartido o no, y la
// petición sobre lo ajeno: la fase 2 no cambia nada hasta que se enciende.
func TestCapturaConCompartidoEsLaDeSiempre(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, suelto := privateDriveFixture(t)
	e := montarEscenarioCompartido(alicia, t, st, root, suelto)
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(alicia, epoch); err != nil {
		t.Fatal(err)
	}
	filas, state := capturadas(alicia, t, st, epoch)
	cuadrar(t, filas, state)
	for _, clave := range []string{"folder:" + e.proyecto.ID.String(), "file:" + e.plan.ID.String(), "file:" + e.enlace.ID.String(), "file:" + e.diario.ID.String()} {
		if _, ok := filas[clave]; !ok {
			t.Errorf("apagada, %s no se captura", clave)
		}
	}
	if !favoritoDe(t, filas, e.plan.ID) || !peticionDe(filas, e.deBob.ID) {
		t.Error("apagada, faltan el favorito de lo compartido o la petición sobre lo ajeno")
	}
	if len(versionesDe(t, filas, e.plan.ID)) != 1 || len(versionesDe(t, filas, e.diario.ID)) != 1 {
		t.Error("apagada, falta alguna versión")
	}
}

// fuera pregunta a FueraDeLaCaptura y falla si no contesta lo esperado.
func fuera(ctx context.Context, t *testing.T, st *store.Store, kind string, id uuid.UUID, quiere bool, que string) {
	t.Helper()
	got, err := st.FueraDeLaCaptura(ctx, kind, id)
	if err != nil {
		t.Fatalf("%s: %v", que, err)
	}
	if got != quiere {
		t.Errorf("%s: fuera de la captura = %v, quiero %v", que, got, quiere)
	}
}

// Con la captura sin lo compartido (0054), lo que no se capturó solo vive en el
// servidor: su dueña lo puede renombrar, tirar, restaurar y purgar también después
// de dejar de compartirlo, y no se le queda de solo lectura. Lo capturado sigue
// vallado, y no se crea nada nuevo fuera de lo compartido ni se mueve a donde no lo
// esté: la base decide con la misma regla que la puerta (FueraDeLaCaptura).
func TestFase2LaDuenaGestionaLoQueNoSeCapturo(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, suelto := privateDriveFixture(t)
	e := montarEscenarioCompartido(alicia, t, st, root, suelto)
	st.CapturarSinCompartido(true)
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(alicia, epoch); err != nil {
		t.Fatal("empezar la bóveda sin lo compartido:", err)
	}

	for _, c := range []struct {
		kind, que string
		id        uuid.UUID
		quiere    bool
	}{
		{"folder", "la carpeta compartida", e.proyecto.ID, true},
		{"folder", "la subcarpeta de lo compartido", e.actas.ID, true},
		{"file", "el fichero de la carpeta compartida", e.plan.ID, true},
		{"file", "el fichero compartido por enlace", e.enlace.ID, true},
		{"folder", "la carpeta privada", e.privado.ID, false},
		{"file", "el fichero privado", e.diario.ID, false},
		{"file", "lo suelto de la raíz", e.suelto.ID, false},
		{"folder", "la raíz", root.ID, false},
		{"file", "lo de Bob", e.deBob.ID, false},
		{"folder", "un fichero preguntado como carpeta", e.plan.ID, false},
	} {
		fuera(alicia, t, st, c.kind, c.id, c.quiere, c.que)
	}
	bob := store.WithOwner(tenantCtx("acme"), "bob")
	fuera(bob, t, st, "folder", e.proyecto.ID, false, "Bob, sobre lo de Alicia")

	if _, err := st.RevokeShare(alicia, e.compartido.ID); err != nil {
		t.Fatal("dejar de compartir:", err)
	}
	fuera(alicia, t, st, "folder", e.proyecto.ID, true, "la carpeta, ya sin compartir")

	// Lo no capturado: renombrar, tirar, restaurar y purgar pasan.
	if _, err := st.RenameFolder(alicia, e.proyecto.ID, "Proyecto viejo"); err != nil {
		t.Fatal("renombrar la carpeta no capturada:", err)
	}
	if _, err := st.RenameFile(alicia, e.plan.ID, "plan-viejo.txt"); err != nil {
		t.Fatal("renombrar el fichero no capturado:", err)
	}
	if _, err := st.DeleteFile(alicia, e.enlace.ID); err != nil {
		t.Fatal("tirar el fichero no capturado:", err)
	}
	if _, err := st.RestoreFile(alicia, e.enlace.ID); err != nil {
		t.Fatal("restaurar el fichero no capturado:", err)
	}
	if _, err := st.DeleteFile(alicia, e.enlace.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.PurgeFile(alicia, e.enlace.ID); err != nil {
		t.Fatal("purgar el fichero no capturado:", err)
	}

	// Pero nada nuevo fuera de lo compartido, nada a donde no lo esté, y lo
	// capturado sigue vallado.
	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: e.proyecto.ID, Name: "nuevo.txt", StorageKey: "files/nuevo", SizeBytes: 1}); !vallado(err) {
		t.Error("se crea en lo no capturado que ya no está compartido:", err)
	}
	if _, err := st.MoveFile(alicia, e.acta.ID, root.ID); !vallado(err) {
		t.Error("lo no capturado se mueve a lo capturado:", err)
	}
	if _, err := st.MoveFile(alicia, e.diario.ID, e.proyecto.ID); !vallado(err) {
		t.Error("lo capturado sale hacia lo no capturado:", err)
	}
	if _, err := st.RenameFile(alicia, e.diario.ID, "otro.txt"); !vallado(err) {
		t.Error("lo capturado se renombra:", err)
	}
	if _, err := st.DeleteFolder(alicia, e.privado.ID); !vallado(err) {
		t.Error("lo capturado se tira:", err)
	}

	// La carpeta entera, con lo que cuelga de ella: a la papelera, de vuelta y fuera.
	if _, err := st.DeleteFolder(alicia, e.proyecto.ID); err != nil {
		t.Fatal("tirar la carpeta no capturada:", err)
	}
	if _, err := st.RestoreFolder(alicia, e.proyecto.ID); err != nil {
		t.Fatal("restaurar la carpeta no capturada:", err)
	}
	if _, err := st.DeleteFolder(alicia, e.proyecto.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.PurgeFolder(alicia, e.proyecto.ID); err != nil {
		t.Fatal("purgar la carpeta no capturada:", err)
	}

	// Lo capturado sigue en la captura, legible para la importación.
	if _, err := st.PrivateStorageSourceBlob(alicia, epoch, "file", e.diario.ID.String()); err != nil {
		t.Error("la captura pierde lo privado:", err)
	}
}

// Apagada, la época no lleva el apunte: lo compartido se capturó, la valla de la
// 0047 vuelve a cerrarlo al dejar de compartir y la puerta no exime nada.
func TestFase1NoEximeNadaDeLaValla(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, suelto := privateDriveFixture(t)
	e := montarEscenarioCompartido(alicia, t, st, root, suelto)
	if _, err := st.BeginPrivateStorageMigration(alicia, uuid.New()); err != nil {
		t.Fatal(err)
	}
	fuera(alicia, t, st, "folder", e.proyecto.ID, false, "apagada, la carpeta compartida")
	if _, err := st.RevokeShare(alicia, e.compartido.ID); err != nil {
		t.Fatal(err)
	}
	fuera(alicia, t, st, "folder", e.proyecto.ID, false, "apagada, la carpeta ya sin compartir")
	if _, err := st.RenameFolder(alicia, e.proyecto.ID, "Proyecto viejo"); !vallado(err) {
		t.Error("apagada, lo capturado se renombra tras dejar de compartirlo:", err)
	}
}

// El apunte solo vale para la época vigente: al soltarla, la puerta deja de eximir,
// y la retirada lo limpia sin tocar el de la época que la sustituye.
func TestElApunteSinCompartidoSeVaConSuEpoca(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, suelto := privateDriveFixture(t)
	e := montarEscenarioCompartido(alicia, t, st, root, suelto)
	st.CapturarSinCompartido(true)
	primera := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(alicia, primera); err != nil {
		t.Fatal(err)
	}
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	if err := st.ReleasePrivateStorage(alicia, scope, pg.PrivateStorageRelease{Epoch: primera, AuthTime: time.Now(), AMR: []string{"pwd"}}); err != nil {
		t.Fatal("soltar la fuente:", err)
	}
	fuera(alicia, t, st, "folder", e.proyecto.ID, false, "soltada, la carpeta compartida")
	segunda := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(alicia, segunda); err != nil {
		t.Fatal("volver a empezar:", err)
	}
	if r := retirar(t, st, time.Now().Add(-time.Hour)); r.SinCompartido != 1 {
		t.Fatalf("la retirada limpia %d apuntes, quiero el de la época soltada: %+v", r.SinCompartido, r)
	}
	fuera(alicia, t, st, "folder", e.proyecto.ID, true, "la época nueva, tras la limpieza")
	if r := retirar(t, st, time.Now().Add(-time.Hour)); r.SinCompartido != 0 {
		t.Fatalf("la limpieza se repite o se lleva el apunte vigente: %+v", r)
	}
}
