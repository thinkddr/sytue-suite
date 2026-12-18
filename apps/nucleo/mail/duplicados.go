// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// LO MISMO PUBLICADO DOS VECES NO ES UN CONFLICTO.
//
// El catálogo no elige ganador entre dos ramas de un objeto: las deja a la vista (dos
// cabezas) y Mail, ante dos cabezas, se niega (ErrConflict) para no perder la edición
// de nadie. Pero dos importadores de la misma época —dos dispositivos, un navegador y
// la app nativa, o uno que esperó el cerrojo del otro con una foto vieja del catálogo—
// publican EL MISMO archivo o LA MISMA proyección cada uno con su revisión, y eso
// también son dos cabezas. La importación exige al final que las cabezas del catálogo
// sean exactamente las de su recibo: con una sola de más, la cuenta se quedaba en
// `importar.importacion.cabezas.conflicto` en cada apertura, sin salida (v4.0.12; la
// apertura anterior había dicho `proyecciones.contenido.conflicto`). Vaciar la bóveda
// no era salida: se pierde el correo recibido desde el traspaso.
//
// Aquí se unen: un commit con todas esas cabezas como padres deja una sola. Solo si
// TODAS son la misma cosa —el mismo objeto, el mismo estado, la misma cabecera y el
// mismo contenido, leído y comparado, o el mismo compromiso autenticado (tamaño y
// SHA-256) si es un fichero—. Dos cabezas que difieren en algo siguen siendo lo que
// eran: un conflicto de verdad, que aquí no se toca.
//
// Los identificadores salen de las cabezas que se unen: dos dispositivos que reparen
// a la vez publican el mismo commit y no vuelven a bifurcar.

// unirDuplicados une las cabezas dobles que son la misma publicación repetida y
// devuelve el catálogo como queda. Sin dobles no lee ni escribe nada.
func (r *Repository) unirDuplicados(ctx context.Context, s storage.AtomicCatalogSnapshot) (storage.AtomicCatalogSnapshot, error) {
	vistos := make(map[string]bool, len(s.Heads))
	var dobles []string
	for _, version := range s.Heads {
		doble, visto := vistos[version.ObjectID]
		if visto && !doble {
			dobles = append(dobles, version.ObjectID)
		}
		vistos[version.ObjectID] = visto
	}
	if len(dobles) == 0 {
		return s, nil
	}
	// Un dispositivo que no puede publicar tampoco puede unir: lo que haya lo dirá
	// quien lo encuentre, como hasta ahora.
	if !r.puedePublicar(s.Binding.Target) {
		return s, nil
	}
	unidas := 0
	for _, object := range dobles {
		versions := heads(s, object)
		igual, err := r.mismaPublicacion(ctx, versions)
		if err != nil {
			return s, err
		}
		if !igual {
			continue
		}
		if err := r.unirCabezas(ctx, s.Binding.Target, versions, nil); err != nil {
			return s, err
		}
		unidas++
	}
	if unidas == 0 {
		return s, nil
	}
	return storage.LoadAtomicCatalogFrom(ctx, r.cfg.Crypto, r.cfg.Scope, s)
}

func (r *Repository) puedePublicar(target storage.PublicationTarget) bool {
	return r.cfg.Crypto.CheckStoragePublicationTarget(target) == nil
}

// mismaPublicacion dice si todas las versiones son el mismo documento publicado más de
// una vez. Un fallo al leer no es un «no»: se devuelve, y no se une nada a ciegas.
func (r *Repository) mismaPublicacion(ctx context.Context, versions []storage.ObjectVersion) (bool, error) {
	if !mismaCabecera(versions) {
		return false, nil
	}
	first := versions[0]
	if first.Commit.State == "deleted" {
		return true, nil
	}
	switch first.Commit.Content.Kind {
	case "record":
		return r.mismosDocumentos(ctx, versions)
	case "file":
		return r.mismosFicheros(ctx, versions)
	default:
		return false, nil
	}
}

// mismaCabecera: lo que se ve sin leer nada. Dos o más versiones de un documento de
// Mail que no es el recibo, con el mismo estado, la misma cabecera y la misma clase
// de contenido (ninguno si están borradas).
func mismaCabecera(versions []storage.ObjectVersion) bool {
	if len(versions) < 2 {
		return false
	}
	first := versions[0]
	cabecera, err := decodeHeader(first)
	if err != nil || cabecera.Type == "migration" {
		return false
	}
	switch first.Commit.State {
	case "live":
		if first.Commit.Content == nil {
			return false
		}
	case "deleted":
		if first.Commit.Content != nil {
			return false
		}
	default:
		return false
	}
	for _, version := range versions[1:] {
		otra, err := decodeHeader(version)
		if err != nil || otra != cabecera || version.Commit.State != first.Commit.State || !bytes.Equal(version.Commit.Metadata, first.Commit.Metadata) {
			return false
		}
		if (version.Commit.Content == nil) != (first.Commit.Content == nil) {
			return false
		}
		if first.Commit.Content != nil && version.Commit.Content.Kind != first.Commit.Content.Kind {
			return false
		}
	}
	return true
}

// mismosDocumentos: el contenido de cada versión, leído y comparado entero.
func (r *Repository) mismosDocumentos(ctx context.Context, versions []storage.ObjectVersion) (bool, error) {
	esperado, err := r.readDocument(ctx, versions[0])
	if err != nil {
		return false, soloSiNoEsElDocumento(err)
	}
	defer clear(esperado)
	for _, version := range versions[1:] {
		actual, err := r.readDocument(ctx, version)
		if err != nil {
			return false, soloSiNoEsElDocumento(err)
		}
		igual := bytes.Equal(actual, esperado)
		clear(actual)
		if !igual {
			return false, nil
		}
	}
	return true, nil
}

// mismosFicheros: el compromiso autenticado del manifiesto de cada fichero (tamaño y
// SHA-256 del contenido en claro), el mismo que comprueba checkArchive.
func (r *Repository) mismosFicheros(ctx context.Context, versions []storage.ObjectVersion) (bool, error) {
	var tamano int64
	var suma string
	for i, version := range versions {
		pointer := version.Commit.Content
		info, sum, err := r.cfg.Files.Commitment(ctx, pointer.Reference, version.ObjectID, pointer.RevisionID)
		if err != nil {
			return false, soloSiNoEsElDocumento(err)
		}
		valido := info.Validate(r.cfg.Scope) == nil && info.ObjectID == version.ObjectID && info.RevisionID == pointer.RevisionID && sum != ""
		if !valido {
			return false, nil
		}
		if i == 0 {
			tamano, suma = info.SizeBytes, sum
			continue
		}
		if info.SizeBytes != tamano || sum != suma {
			return false, nil
		}
	}
	return true, nil
}

// soloSiNoEsElDocumento: una cabeza ilegible o con otro contenido no es «la misma»
// (nil: no se une y el conflicto sigue); cualquier otro fallo —red, sesión— se propaga.
func soloSiNoEsElDocumento(err error) error {
	if errors.Is(err, ErrRecord) || errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// unirCabezas publica el commit que deja una sola cabeza donde había varias. Con
// payload nil conserva el contenido de la primera (todas son la misma); con payload,
// publica ese contenido: las cabezas eran versiones equivalentes de él (ver
// importProjection). El orden de los padres y los identificadores salen de las propias
// cabezas, así que quien repita la unión publica exactamente lo mismo.
func (r *Repository) unirCabezas(ctx context.Context, target storage.PublicationTarget, versions []storage.ObjectVersion, payload []byte) error {
	ordered, id, err := ordenDeUnion(versions, payload)
	if err != nil {
		return err
	}
	object := ordered[0].ObjectID
	revision := "union_" + id
	parents := make([]storage.Reference, len(ordered))
	for i, version := range ordered {
		parents[i] = version.Reference
	}
	commit := storage.ObjectCommit{Kind: storage.ObjectKind, State: ordered[0].Commit.State, Metadata: bytes.Clone(ordered[0].Commit.Metadata), Parents: parents}
	switch {
	case payload != nil:
		if commit.State != "live" {
			return ErrRecord
		}
		ref, err := r.publicarContenidoUnido(ctx, target, object, revision, payload)
		if err != nil {
			return err
		}
		commit.Content = &storage.ContentPointer{Kind: "record", RevisionID: revision, Reference: ref}
	case ordered[0].Commit.Content != nil:
		pointer := *ordered[0].Commit.Content
		commit.Content = &pointer
	}
	if !commit.Valid() {
		return ErrRecord
	}
	index, err := r.cfg.Crypto.PutStorageObjectAt(ctx, target, "mail_"+revision+"_index", object, revision+"_index", commit)
	if err != nil {
		return err
	}
	expected, _ := json.Marshal(commit)
	actual, _ := json.Marshal(index.Commit)
	if index.ObjectID != object || index.RevisionID != revision+"_index" || !index.Reference.Valid() || index.Reference.RoomID != target.RoomID || !bytes.Equal(expected, actual) {
		return ErrRecord
	}
	return nil
}

// ordenDeUnion: las cabezas en un orden que no depende de quién las mire y el
// identificador de su unión, que sale de ellas (y del contenido nuevo, si lo hay).
func ordenDeUnion(versions []storage.ObjectVersion, payload []byte) ([]storage.ObjectVersion, string, error) {
	if len(versions) < 2 {
		return nil, "", ErrRecord
	}
	ordered := slices.Clone(versions)
	slices.SortFunc(ordered, func(a, b storage.ObjectVersion) int {
		if order := strings.Compare(a.Reference.RoomID, b.Reference.RoomID); order != 0 {
			return order
		}
		return strings.Compare(a.Reference.EventID, b.Reference.EventID)
	})
	// Un commit admite 16 padres: con más, se unen los 16 primeros y la próxima
	// pasada sigue con el resto.
	if len(ordered) > 16 {
		ordered = ordered[:16]
	}
	seed := make([]string, 0, len(ordered)+1)
	for _, version := range ordered {
		if version.ObjectID != ordered[0].ObjectID {
			return nil, "", ErrRecord
		}
		seed = append(seed, version.Reference.RoomID+"\x00"+version.Reference.EventID)
	}
	if payload != nil {
		seed = append(seed, digest(payload))
	}
	return ordered, digest([]byte(strings.Join(seed, "\x01"))), nil
}

// publicarContenidoUnido publica el contenido de una unión y lo relee, como cualquier
// otra escritura de documento.
func (r *Repository) publicarContenidoUnido(ctx context.Context, target storage.PublicationTarget, object, revision string, payload []byte) (storage.Reference, error) {
	if !json.Valid(payload) || int64(len(payload)) > r.messageLimit() {
		return storage.Reference{}, ErrRecord
	}
	record := storage.Record{Version: 1, Scope: r.cfg.Scope, ObjectID: object, RevisionID: revision, Role: "content", Payload: bytes.Clone(payload)}
	if record.Validate(r.cfg.Scope) != nil {
		clear(record.Payload)
		return storage.Reference{}, ErrRecord
	}
	ref, err := r.cfg.Crypto.PutStorageRecordAt(ctx, target, "mail_"+revision+"_content", record)
	clear(record.Payload)
	if err != nil {
		return ref, err
	}
	if !ref.Valid() || ref.RoomID != target.RoomID {
		return ref, ErrRecord
	}
	actual, err := r.cfg.Crypto.ReadStorageRecord(ctx, ref, object, "content")
	if err != nil {
		return ref, err
	}
	igual := actual.Validate(r.cfg.Scope) == nil && actual.RevisionID == revision && bytes.Equal(actual.Payload, payload)
	clear(actual.Payload)
	if !igual {
		return ref, ErrRecord
	}
	return ref, nil
}
