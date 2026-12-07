// SPDX-License-Identifier: Apache-2.0
package records

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type fixedGeneration struct{}

func (fixedGeneration) VerifiedContentGeneration() uint64 { return 1 }

// TestKeepAmongOlvidaLoMismoQueKeep: con escrituras que cambian las cabezas de unos
// objetos y lecturas de cualquier versión entre medias (cabezas o no), olvidar solo lo de
// los objetos cambiados y lo anotado desde la última vez deja lo mismo que mirarlo todo.
// VISTO EN ROJO sin mirar lo anotado desde la última vez: quedaba lo leído de una versión
// que no era cabeza.
func TestKeepAmongOlvidaLoMismoQueKeep(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 9))
	newCache := func() *verifiedCache {
		return &verifiedCache{crypto: fixedGeneration{}, generation: 1, entries: map[storage.Reference]verifiedEntry{}, headers: map[storage.Reference]verifiedHeader{}}
	}
	whole, among := newCache(), newCache()
	heads := map[string][]storage.ObjectVersion{}
	all := make([]storage.ObjectVersion, 0, 800)
	n := 0
	version := func(object string) storage.ObjectVersion {
		n++
		return storage.ObjectVersion{
			Reference: storage.Reference{RoomID: "!local:test", EventID: fmt.Sprintf("$e%d", n)}, ObjectID: object, RevisionID: fmt.Sprint("r", n),
			Commit: storage.ObjectCommit{Kind: storage.ObjectKind, State: "live", Metadata: []byte(`{}`), Content: &storage.ContentPointer{Kind: "record", RevisionID: "c", Reference: storage.Reference{RoomID: "!local:test", EventID: "$c"}}},
		}
	}
	for step := range 400 {
		// Lecturas de cualquier versión, cabeza o no.
		for range rng.IntN(4) {
			if len(all) == 0 {
				break
			}
			v, header := all[rng.IntN(len(all))], rng.IntN(2) == 0
			for _, c := range []*verifiedCache{whole, among} {
				if !header {
					c.mark(v, 1)
				} else {
					c.putHeader(v, "k", "e")
				}
			}
		}
		// Una escritura: versiones nuevas de uno o dos objetos.
		next := maps.Clone(heads)
		var changed []string
		for range 1 + rng.IntN(2) {
			object := fmt.Sprint("o", rng.IntN(10))
			v := version(object)
			all = append(all, v)
			next[object] = []storage.ObjectVersion{v}
			if !slices.Contains(changed, object) {
				changed = append(changed, object)
			}
		}
		whole.keep(next)
		among.keepAmong(next, changed)
		heads = next
		if !slices.Equal(eventsOf(whole.entries), eventsOf(among.entries)) || !slices.Equal(eventsOf(whole.headers), eventsOf(among.headers)) {
			t.Fatalf("paso %d: keep deja %d+%d y keepAmong %d+%d", step, len(whole.entries), len(whole.headers), len(among.entries), len(among.headers))
		}
	}
}

func eventsOf[V any](m map[storage.Reference]V) []string {
	out := make([]string, 0, len(m))
	for ref := range m {
		out = append(out, ref.EventID)
	}
	slices.Sort(out)
	return out
}
