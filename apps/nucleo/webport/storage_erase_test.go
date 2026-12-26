// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package webport

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

type llamadaDeBorrado struct {
	Version int64      `json:"version"`
	Objects []eraseRow `json:"objects"`
}

func bancoDeBorrado(t *testing.T, contesta func(Method, llamadaDeBorrado) string) (*Storage, *[]llamadaDeBorrado) {
	t.Helper()
	llamadas := &[]llamadaDeBorrado{}
	identity := fixtureIdentity()
	port := storagePort{sourcePort: sourcePort{id: "port", identity: identity}, handle: func(method Method, raw []byte) ([]byte, error) {
		limite, ok := Limits(method)
		var llamada llamadaDeBorrado
		if !ok || len(raw) > limite.Request || json.Unmarshal(raw, &llamada) != nil {
			return nil, ErrRejected
		}
		if method == StorageEraseObjects {
			*llamadas = append(*llamadas, llamada)
		}
		return []byte(contesta(method, llamada)), nil
	}}
	s, err := OpenStorage(t.Context(), port, NewSources())
	if err != nil {
		t.Fatal(err)
	}
	return s, llamadas
}

func revisionDePrueba(objeto string, n int, estado string, contenido bool, padres ...int) storage.ObjectVersion {
	ref := func(clase string, n int) storage.Reference {
		return storage.Reference{RoomID: "!room:test", EventID: fmt.Sprintf("$%s-%s-%d", objeto, clase, n)}
	}
	v := storage.ObjectVersion{Reference: ref("indice", n), ObjectID: objeto, RevisionID: fmt.Sprintf("r%d", n), Commit: storage.ObjectCommit{Kind: storage.ObjectKind, State: estado, Metadata: []byte(`{}`)}}
	for _, padre := range padres {
		v.Commit.Parents = append(v.Commit.Parents, ref("indice", padre))
	}
	if contenido {
		v.Commit.Content = &storage.ContentPointer{Kind: "record", RevisionID: fmt.Sprintf("c%d", n), Reference: ref("contenido", n)}
	}
	return v
}

func TestEraseObjectsMandaCabezasYContenidos(t *testing.T) {
	s, llamadas := bancoDeBorrado(t, func(m Method, l llamadaDeBorrado) string {
		if m == StorageEraseVersion {
			return `{"version":7}`
		}
		return fmt.Sprintf(`{"version":%d}`, l.Version+1)
	})
	version, err := s.Version(t.Context())
	if version != 7 || err != nil {
		t.Fatal(version, err)
	}
	catalogo := storage.AtomicCatalogSnapshot{Binding: storage.Binding{Scope: s.identity.Scope}, History: []storage.ObjectVersion{
		revisionDePrueba("vivo", 1, "live", true), revisionDePrueba("vivo", 2, "live", true, 1), revisionDePrueba("vivo", 3, "live", true, 1),
		revisionDePrueba("marcado", 1, "live", true), revisionDePrueba("marcado", 2, "deleted", false, 1),
		revisionDePrueba("limpio", 1, "deleted", false),
		revisionDePrueba("plantillas", 1, "live", true), revisionDePrueba("plantillas", 2, "live", true, 1),
		revisionDePrueba("ajeno", 1, "live", true),
	}}
	meta := json.RawMessage(`{"kind":"x"}`)
	if err := s.EraseObjects(t.Context(), version, catalogo, []pqvault.EraseObject{
		{ObjectID: "vivo", Metadata: meta}, {ObjectID: "marcado", Metadata: meta}, {ObjectID: "limpio", Metadata: meta}, {ObjectID: "plantillas", Superseded: true},
	}); err != nil {
		t.Fatal(err)
	}
	if len(*llamadas) != 1 || (*llamadas)[0].Version != 7 {
		t.Fatalf("%+v", *llamadas)
	}
	filas := map[string]string{}
	for _, fila := range (*llamadas)[0].Objects {
		filas[fila.Object] = fmt.Sprintf("%d %q %d", len(fila.Parents), fila.Metadata, len(fila.Contents))
	}
	quiere := map[string]string{"vivo": `2 "{\"kind\":\"x\"}" 3`, "marcado": `0 "" 1`, "plantillas": `0 "" 1`}
	if fmt.Sprint(filas) != fmt.Sprint(quiere) {
		t.Fatalf("filas %v", filas)
	}
}

func TestEraseObjectsPorTandasEncadenaLaVersion(t *testing.T) {
	s, llamadas := bancoDeBorrado(t, func(_ Method, l llamadaDeBorrado) string { return fmt.Sprintf(`{"version":%d}`, l.Version+3) })
	catalogo := storage.AtomicCatalogSnapshot{Binding: storage.Binding{Scope: s.identity.Scope}}
	objetos := make([]pqvault.EraseObject, 0, maxEraseObjects+1)
	for i := range maxEraseObjects + 1 {
		id := fmt.Sprintf("o%d", i)
		catalogo.History = append(catalogo.History, revisionDePrueba(id, 1, "live", true))
		objetos = append(objetos, pqvault.EraseObject{ObjectID: id, Metadata: []byte(`{}`)})
	}
	if err := s.EraseObjects(t.Context(), 1, catalogo, objetos); err != nil {
		t.Fatal(err)
	}
	if len(*llamadas) != 2 || len((*llamadas)[0].Objects) != maxEraseObjects || (*llamadas)[1].Version != 4 || (*llamadas)[1].Objects[0].Object != fmt.Sprintf("o%d", maxEraseObjects) {
		t.Fatalf("%d llamadas", len(*llamadas))
	}
	// Y por tamaño: metadatos grandes no pasan del tope del método.
	*llamadas = nil
	grande := json.RawMessage(`"` + strings.Repeat("x", 3<<20) + `"`)
	for i := range objetos[:3] {
		objetos[i].Metadata = grande
	}
	if err := s.EraseObjects(t.Context(), 1, catalogo, objetos[:3]); err != nil {
		t.Fatal(err)
	}
	if len(*llamadas) != 2 {
		t.Fatalf("%d llamadas", len(*llamadas))
	}
}

func TestEraseObjectsDistingueLoQueContestaElAnfitrion(t *testing.T) {
	respuesta := ""
	s, _ := bancoDeBorrado(t, func(Method, llamadaDeBorrado) string { return respuesta })
	catalogo := storage.AtomicCatalogSnapshot{Binding: storage.Binding{Scope: s.identity.Scope}, History: []storage.ObjectVersion{revisionDePrueba("a", 1, "live", true)}}
	for texto, quiere := range map[string]error{
		`{"version":0,"error":"changed"}`:           pqvault.ErrChanged,
		`{"version":0,"error":"erase_unavailable"}`: api.ErrPQVaultEraseUnavailable,
		`{"version":0,"error":"otra"}`:              ErrRejected,
		`{}`:                                        ErrRejected,
		`{"version":-1}`:                            ErrRejected,
	} {
		respuesta = texto
		if err := s.EraseObjects(t.Context(), 1, catalogo, []pqvault.EraseObject{{ObjectID: "a", Metadata: []byte(`{}`)}}); !errors.Is(err, quiere) {
			t.Errorf("%s: %v", texto, err)
		}
		if _, err := s.Version(t.Context()); !errors.Is(err, quiere) {
			t.Errorf("versión con %s: %v", texto, err)
		}
	}
	if err := s.EraseObjects(t.Context(), 1, catalogo, []pqvault.EraseObject{{ObjectID: "no está", Metadata: []byte(`{}`)}}); !errors.Is(err, storage.ErrRecord) {
		t.Fatal(err)
	}
}
