// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"bytes"
	"slices"
)

// AcceptedObject locates one exact index in an already complete authenticated
// catalog. Cleanup acknowledges that revision even if a later edit is now head.
// It never selects a branch or authorizes publishing from an old device.
// A nil reference allows recovery of a lost publication ACK by unique revision.
func AcceptedObject(snapshot CatalogSnapshot, scope Scope, object, revision string, reference *Reference) (ObjectVersion, bool, error) {
	if !snapshot.Binding.Valid() || snapshot.Binding.Scope != scope || object == "" || reference == nil && revision == "" {
		return ObjectVersion{}, false, ErrCatalogSource
	}
	var accepted ObjectVersion
	found := false
	for key, entry := range snapshot.Entries {
		if reference != nil && key != *reference {
			continue
		}
		version, err := DecodeObject(entry, scope)
		if err != nil || key != entry.Reference || !slices.Contains(snapshot.Binding.Rooms, key.RoomID) {
			return ObjectVersion{}, false, ErrCatalogSource
		}
		if version.ObjectID != object || revision != "" && version.RevisionID != revision {
			if reference != nil {
				return ObjectVersion{}, false, ErrCatalogSource
			}
			continue
		}
		if found {
			return ObjectVersion{}, false, ErrCatalogSource
		}
		accepted, found = version, true
	}
	if reference != nil && !found {
		return ObjectVersion{}, false, ErrCatalogSource
	}
	return accepted, found, nil
}

// AcceptedAtomicObject locates an exact committed revision in the validated
// History returned by LoadAtomicCatalog. The caller must retain that snapshot
// intact: its exported fields are mutable and this lookup is not an SDK proof.
// Orphan prepared indexes and roots do not occur in its committed History.
// Like AcceptedObject, it grants neither publication authority nor permission
// to delete anything.
//
// Con una referencia, la versión de History con ella sale del índice del resultado
// (accepted_index.go) en vez de recorrer la historia entera, con las mismas
// comprobaciones y el mismo resultado. Sin referencia se recorre: hay que comprobar
// todas las versiones.
func AcceptedAtomicObject(snapshot AtomicCatalogSnapshot, scope Scope, object, revision string, reference *Reference) (ObjectVersion, bool, error) {
	if reference != nil && acceptedAtomicRequest(snapshot, scope, object, revision, reference) {
		if at, ok := snapshot.accepted.positions(snapshot.History); ok {
			switch pos, found := at[*reference]; {
			case !found:
				// El recorrido no encontraría ninguna: sin versión, no hay nada aceptado.
				return ObjectVersion{}, false, ErrCatalogSource
			case pos >= 0 && snapshot.History[pos].Reference == *reference:
				return acceptedAtomicMatch(snapshot, scope, object, revision, snapshot.History[pos])
			}
			// Repetida (o History cambiada en su sitio, que el contrato no admite): se
			// recorre, y eso dirá lo que tenga que decir.
		}
	}
	return acceptedAtomicObjectWalk(snapshot, scope, object, revision, reference)
}

// acceptedAtomicRequest dice si la petición tiene sentido para snapshot; si no, no se
// acepta nada (ErrCatalogSource).
func acceptedAtomicRequest(snapshot AtomicCatalogSnapshot, scope Scope, object, revision string, reference *Reference) bool {
	return snapshot.Binding.Valid() && snapshot.Binding.Scope == scope && object != "" && (reference != nil || revision != "")
}

// acceptedAtomicObjectWalk es AcceptedAtomicObject recorriendo la historia entera,
// como era hasta el 2026-12-13. Es lo que hace sin referencia, sin índice (un
// resultado que no sale de LoadAtomicCatalogFrom, o cuya History ya no es la que
// cargó), en las primeras búsquedas (acceptedWalksFirst) y con una referencia
// repetida; y aquello contra lo que se prueba el índice
// (TestElIndiceDaLoMismoQueRecorrerLaHistoria).
func acceptedAtomicObjectWalk(snapshot AtomicCatalogSnapshot, scope Scope, object, revision string, reference *Reference) (ObjectVersion, bool, error) {
	if !acceptedAtomicRequest(snapshot, scope, object, revision, reference) {
		return ObjectVersion{}, false, ErrCatalogSource
	}
	var accepted ObjectVersion
	found := false
	for _, version := range snapshot.History {
		if reference != nil && version.Reference != *reference {
			continue
		}
		if err := verifyAcceptedAtomicHistoryEntry(snapshot, scope, version); err != nil {
			return ObjectVersion{}, false, err
		}
		if version.ObjectID != object || revision != "" && version.RevisionID != revision {
			if reference != nil {
				return ObjectVersion{}, false, ErrCatalogSource
			}
			continue
		}
		if found {
			return ObjectVersion{}, false, ErrCatalogSource
		}
		accepted, found = version, true
	}
	if reference != nil && !found {
		return ObjectVersion{}, false, ErrCatalogSource
	}
	if found {
		accepted = cloneAcceptedObjectVersion(accepted)
	}
	return accepted, found, nil
}

// acceptedAtomicMatch es lo que hace el recorrido con una referencia que sale una sola
// vez en History, en version: la comprueba contra su entrada, exige el objeto y, si se
// pide, la revisión, y la devuelve copiada.
func acceptedAtomicMatch(snapshot AtomicCatalogSnapshot, scope Scope, object, revision string, version ObjectVersion) (ObjectVersion, bool, error) {
	if err := verifyAcceptedAtomicHistoryEntry(snapshot, scope, version); err != nil {
		return ObjectVersion{}, false, err
	}
	if version.ObjectID != object || revision != "" && version.RevisionID != revision {
		return ObjectVersion{}, false, ErrCatalogSource
	}
	return cloneAcceptedObjectVersion(version), true, nil
}

func verifyAcceptedAtomicHistoryEntry(snapshot AtomicCatalogSnapshot, scope Scope, version ObjectVersion) error {
	if !version.Reference.Valid() || !slices.Contains(snapshot.Binding.Rooms, version.Reference.RoomID) || !Identifier(version.ObjectID) || !Identifier(version.RevisionID) || !version.Commit.Valid() {
		return ErrCatalogSource
	}
	entry, ok := snapshot.Entries[version.Reference]
	if !ok || entry.Reference != version.Reference {
		return ErrCatalogSource
	}
	kind, err := atomicKind(entry, scope)
	if err != nil {
		return ErrCatalogSource
	}
	var decoded ObjectVersion
	switch kind {
	case ObjectKind:
		decoded, err = DecodeObject(entry, scope)
	case ObjectPreparedKind:
		_, decoded, err = DecodeAtomicPrepared(entry, scope)
	default:
		return ErrCatalogSource
	}
	if err != nil || decoded.Reference != version.Reference || decoded.ObjectID != version.ObjectID || decoded.RevisionID != version.RevisionID || !decoded.Commit.MatchesExact(version.Commit) {
		return ErrCatalogSource
	}
	return nil
}

func cloneAcceptedObjectVersion(accepted ObjectVersion) ObjectVersion {
	accepted.Commit.Metadata = slices.Clone(accepted.Commit.Metadata)
	accepted.Commit.Parents = slices.Clone(accepted.Commit.Parents)
	if accepted.Commit.Content != nil {
		content := *accepted.Commit.Content
		accepted.Commit.Content = &content
	}
	return accepted
}

// SameAtomicCatalog compares two complete, unmodified LoadAtomicCatalog
// observations, including the raw index envelopes and manifest pages. It is
// an equality check, not SDK provenance, a distributed fence, or deletion
// authority. Binding.Same deliberately ignores harmless room ordering.
func SameAtomicCatalog(a, b AtomicCatalogSnapshot) bool {
	if !a.Binding.Same(b.Binding) || !sameAtomicEntries(a.Entries, b.Entries) || !sameAtomicEntries(a.Pages, b.Pages) || len(a.Batches) != len(b.Batches) || !sameAtomicVersions(a.History, b.History) || !sameAtomicVersions(a.Heads, b.Heads) {
		return false
	}
	for id, ref := range a.Batches {
		if other, ok := b.Batches[id]; !ok || ref != other {
			return false
		}
	}
	return true
}

func sameAtomicEntries(a, b map[Reference]RecordEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for ref, entry := range a {
		other, ok := b[ref]
		if !ok || entry.Reference != ref || !sameRecordEntry(entry, other) {
			return false
		}
	}
	return true
}

// sameRecordEntry dice si a y b son el mismo registro en la misma referencia.
func sameRecordEntry(a, b RecordEntry) bool {
	x, y := a.Record, b.Record
	return a.Reference == b.Reference && x.Version == y.Version && x.Scope == y.Scope && x.ObjectID == y.ObjectID && x.RevisionID == y.RevisionID && x.Role == y.Role && slices.Equal(x.Previous, y.Previous) && bytes.Equal(x.Payload, y.Payload)
}

func sameAtomicVersions(a, b []ObjectVersion) bool {
	if len(a) != len(b) {
		return false
	}
	for i, version := range a {
		other := b[i]
		if version.Reference != other.Reference || version.ObjectID != other.ObjectID || version.RevisionID != other.RevisionID || !version.Commit.MatchesExact(other.Commit) {
			return false
		}
	}
	return true
}
