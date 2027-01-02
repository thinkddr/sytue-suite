// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// tailPort es una sala que solo crece por el final mientras no cambie su generación (el
// almacén local entre dos lecturas de su diario): da lo añadido desde una marca y, como
// cualquier lector, todo con StorageObjectHistory.
type tailPort struct {
	binding    Binding
	entries    []RecordEntry
	records    map[Reference]Record
	generation uint64
}

func (p *tailPort) StorageBindings(context.Context) (Binding, error) { return p.binding, nil }

func (p *tailPort) StorageObjectHistory(_ context.Context, room, cursor string, _ int) (ObjectPage, error) {
	if room != p.binding.Rooms[0] || cursor != "" {
		return ObjectPage{}, ErrCatalogSource
	}
	return ObjectPage{Entries: slices.Clone(p.entries)}, nil
}

func (p *tailPort) ReadStorageRecord(_ context.Context, ref Reference, _, _ string) (Record, error) {
	record, ok := p.records[ref]
	if !ok {
		return Record{}, ErrIncompleteCatalog
	}
	return record, nil
}

func (p *tailPort) StorageObjectTail(_ context.Context, room string, from TailMark) ([]RecordEntry, TailMark, bool, error) {
	to := TailMark{Generation: p.generation, Count: uint64(len(p.entries))}
	if room != p.binding.Rooms[0] {
		return nil, to, false, ErrCatalogSource
	}
	if from != (TailMark{}) && (from.Generation != to.Generation || from.Count > to.Count) {
		return nil, to, false, nil
	}
	return slices.Clone(p.entries[from.Count:]), to, true, nil
}

// wholePort es el mismo lector sin la cola: LoadAtomicCatalog lo carga todo como siempre.
type wholePort struct{ p *tailPort }

func (w wholePort) StorageBindings(ctx context.Context) (Binding, error) {
	return w.p.StorageBindings(ctx)
}

func (w wholePort) StorageObjectHistory(ctx context.Context, room, cursor string, limit int) (ObjectPage, error) {
	return w.p.StorageObjectHistory(ctx, room, cursor, limit)
}

func (w wholePort) ReadStorageRecord(ctx context.Context, ref Reference, object, role string) (Record, error) {
	return w.p.ReadStorageRecord(ctx, ref, object, role)
}

// tailHistory genera lo que van escribiendo varias instancias sobre la sala: objetos
// nuevos, ediciones de una cabeza, ramas desde una versión cualquiera, uniones de dos
// cabezas, borrados y, de vez en cuando, un lote atómico.
type tailHistory struct {
	t        *testing.T
	rng      *rand.Rand
	p        *tailPort
	versions map[string][]Reference // las versiones de cada objeto
	heads    map[string][]Reference
	objects  []string
	used     map[string]bool
	n        int
}

func (h *tailHistory) event() string {
	for {
		id := fmt.Sprintf("%08x", h.rng.Uint32())
		if !h.used[id] {
			h.used[id] = true
			return id
		}
	}
}

func (h *tailHistory) version(object string, parents ...Reference) RecordEntry {
	h.n++
	state := "live"
	if h.rng.IntN(8) == 0 {
		state = "deleted"
	}
	entry := catalogEntry(h.event(), fmt.Sprint("r", h.n), state, parents...)
	entry.Record.ObjectID = object
	return entry
}

// note anota la versión entry de object como escrita.
func (h *tailHistory) note(object string, entry RecordEntry) {
	if _, ok := h.versions[object]; !ok {
		h.objects = append(h.objects, object)
	}
	h.versions[object] = append(h.versions[object], entry.Reference)
	var commit ObjectCommit
	if err := json.Unmarshal(entry.Record.Payload, &commit); err != nil {
		h.t.Fatal(err)
	}
	heads := slices.DeleteFunc(h.heads[object], func(ref Reference) bool { return slices.Contains(commit.Parents, ref) })
	h.heads[object] = append(heads, entry.Reference)
}

// plain escribe una versión suelta y dice de qué objeto.
func (h *tailHistory) plain() string {
	if len(h.objects) == 0 || h.rng.IntN(5) == 0 {
		object := fmt.Sprint("object", len(h.objects))
		entry := h.version(object)
		h.p.entries = append(h.p.entries, entry)
		h.note(object, entry)
		return object
	}
	object := h.objects[h.rng.IntN(len(h.objects))]
	heads := h.heads[object]
	var parents []Reference
	switch choice := h.rng.IntN(6); {
	case choice == 0:
		// Una rama desde cualquier versión, cabeza o no.
		all := h.versions[object]
		parents = []Reference{all[h.rng.IntN(len(all))]}
	case choice == 1 && len(heads) > 1:
		parents = []Reference{heads[0], heads[1]}
	default:
		parents = []Reference{heads[h.rng.IntN(len(heads))]}
	}
	entry := h.version(object, parents...)
	h.p.entries = append(h.p.entries, entry)
	h.note(object, entry)
	return object
}

// batch escribe un lote atómico con una versión nueva de uno o dos objetos; sin raíz, se
// queda a medias (lo preparado no se ve) hasta otro lote completo.
func (h *tailHistory) batch(complete bool) {
	id := "batch" + h.event()
	count := 1 + h.rng.IntN(2)
	var members []AtomicMember
	var done []func()
	for range count {
		object := h.objects[h.rng.IntN(len(h.objects))]
		if slices.ContainsFunc(members, func(m AtomicMember) bool { return m.ObjectID == object }) {
			continue
		}
		heads := h.heads[object]
		entry := h.version(object, heads[h.rng.IntN(len(heads))])
		var commit ObjectCommit
		if err := json.Unmarshal(entry.Record.Payload, &commit); err != nil {
			h.t.Fatal(err)
		}
		entry.Record.Payload = atomicPayload(h.t, AtomicPrepared{Kind: ObjectPreparedKind, BatchID: id, Ordinal: uint64(len(members)), Commit: commit})
		sum, err := AtomicRecordSHA256(entry.Record)
		if err != nil {
			h.t.Fatal(err)
		}
		members = append(members, AtomicMember{Reference: entry.Reference, ObjectID: object, RevisionID: entry.Record.RevisionID, SHA256: sum})
		h.p.entries = append(h.p.entries, entry)
		visible := entry
		visible.Record.Payload, _ = json.Marshal(commit)
		done = append(done, func() { h.note(object, visible) })
	}
	if !complete {
		return
	}
	revision := "page" + h.event()
	ref := Reference{RoomID: h.p.binding.Rooms[0], EventID: "$" + revision}
	page := Record{Version: 1, Scope: catalogScope, ObjectID: AtomicBatchObjectID(id), RevisionID: revision, Role: "manifest", Payload: atomicPayload(h.t, AtomicBatchPage{Kind: ObjectBatchPageKind, BatchID: id, Start: 0, Members: members})}
	sum, err := AtomicRecordSHA256(page)
	if err != nil {
		h.t.Fatal(err)
	}
	h.p.records[ref] = page
	root := RecordEntry{Reference: Reference{RoomID: h.p.binding.Rooms[0], EventID: "$" + h.event()}, Record: Record{Version: 1, Scope: catalogScope, ObjectID: AtomicBatchObjectID(id), RevisionID: "commit" + h.event(), Role: "index", Payload: atomicPayload(h.t, AtomicBatchCommit{Kind: ObjectBatchKind, BatchID: id, Count: uint64(len(members)), Last: AtomicPagePointer{Reference: ref, RevisionID: revision, SHA256: sum}})}}
	h.p.entries = append(h.p.entries, root)
	for _, f := range done {
		f()
	}
}

// TestElCatalogoExtendidoEsElDeCargarloTodo: con un lector que da lo añadido, cada carga
// tras escribir extiende la anterior, y es exactamente lo que da cargarlo todo (las
// entradas, la historia en su orden, las cabezas, los lotes y la vinculación), escritura
// a escritura, en historias al azar con ramas, uniones, borrados, lotes atómicos (que se
// cargan enteros) y diarios releídos (que también). Las escrituras de versiones sueltas
// se extienden de verdad, sin cargarlo todo; una versión con un padre que no está falla
// igual que al cargarlo todo.
// VISTO EN ROJO colocando la versión nueva al final de la historia, con su padre que sale
// el primero en vez del último, sin correr las posiciones de las que van detrás y sin
// quitar los padres de las cabezas.
func TestElCatalogoExtendidoEsElDeCargarloTodo(t *testing.T) {
	t.Parallel()
	for seed := range uint64(16) {
		t.Run(fmt.Sprintf("semilla_%d", seed), func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			room := "!private:test"
			p := &tailPort{binding: Binding{Scope: catalogScope, Target: PublicationTarget{RoomID: room, DeviceID: "DEVICE"}, Rooms: []string{room}}, records: map[Reference]Record{}}
			h := &tailHistory{t: t, rng: rand.New(rand.NewPCG(seed, 2026)), p: p, versions: map[string][]Reference{}, heads: map[string][]Reference{}, used: map[string]bool{}}
			previous, err := LoadAtomicCatalogFrom(ctx, p, catalogScope, AtomicCatalogSnapshot{})
			if err != nil {
				t.Fatal(err)
			}
			extended := 0
			for step := range 120 {
				onlyPlain := true
				var changed []string
				switch choice := h.rng.IntN(40); {
				case choice == 0 && len(h.objects) > 0:
					h.batch(true)
					onlyPlain = false
				case choice == 1 && len(h.objects) > 0:
					h.batch(false)
					onlyPlain = false
				case choice == 2 && len(p.entries) > 0:
					p.generation++ // el diario, releído
					onlyPlain = false
				default:
					for range 1 + h.rng.IntN(3) {
						if object := h.plain(); !slices.Contains(changed, object) {
							changed = append(changed, object)
						}
					}
				}
				got, err := LoadAtomicCatalogFrom(ctx, p, catalogScope, previous)
				want, wantErr := LoadAtomicCatalog(ctx, wholePort{p}, catalogScope)
				if err != nil || wantErr != nil {
					t.Fatalf("semilla %d, paso %d: %v / %v", seed, step, err, wantErr)
				}
				if !SameAtomicCatalog(got, want) {
					t.Fatalf("semilla %d, paso %d: la carga extendida no es la de cargarlo todo\nextendida: %v\nentera:    %v", seed, step, refsOf(got.History), refsOf(want.History))
				}
				objects, ok := got.ExtendedFrom(previous)
				if ok != onlyPlain {
					t.Fatalf("semilla %d, paso %d: extendida %v con solo versiones sueltas %v", seed, step, ok, onlyPlain)
				}
				if ok {
					extended++
					slices.Sort(objects)
					slices.Sort(changed)
					if !slices.Equal(objects, changed) {
						t.Fatalf("semilla %d, paso %d: cambian %v y dice %v", seed, step, changed, objects)
					}
				}
				previous = got
			}
			if extended < 60 {
				t.Fatalf("semilla %d: solo %d cargas extendidas", seed, extended)
			}
			// Una versión cuyo padre no está: falla como al cargarlo todo.
			ghost := catalogEntry(h.event(), "ghost", "live", Reference{RoomID: room, EventID: "$missing"})
			ghost.Record.ObjectID = h.objects[0]
			p.entries = append(p.entries, ghost)
			_, err = LoadAtomicCatalogFrom(ctx, p, catalogScope, previous)
			_, wantErr := LoadAtomicCatalog(ctx, wholePort{p}, catalogScope)
			if err == nil || !errors.Is(err, wantErr) {
				t.Fatalf("semilla %d: con un padre que no está, %v y al cargarlo todo %v", seed, err, wantErr)
			}
		})
	}
}

func refsOf(versions []ObjectVersion) []string {
	out := make([]string, len(versions))
	for i, v := range versions {
		out[i] = v.Reference.EventID
	}
	return out
}
