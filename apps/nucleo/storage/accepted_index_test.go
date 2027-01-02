// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"reflect"
	"slices"
	"sync"
	"testing"
)

// TestElIndiceDaLoMismoQueRecorrerLaHistoria: con el índice, AcceptedAtomicObject da
// exactamente lo que daba recorrer la historia (la misma versión, encontrada o no, y el
// mismo error), en historias al azar con ramas, uniones, borrados y lotes atómicos
// completos y a medias, cargadas enteras y extendidas. Se pregunta por cada referencia
// de la historia y de las entradas (también lo preparado sin raíz y las raíces de los
// lotes), por una que no está y por una de otra sala; con el objeto de esa versión o con
// otro; con su revisión, con otra del mismo objeto (una retirada, que ya no es la
// cabeza), con una que no existe o sin ella; y con el alcance del catálogo o con otro.
// Y lo mismo después de cambiar lo que el índice no guarda (una entrada que pasa a otro
// alcance, una que desaparece) y con referencias repetidas en la historia.
// VISTO EN ROJO (2026-12-14): sin marcar las referencias repetidas (el índice aceptaba
// una y el recorrido da error), sin comprobar la entrada de la versión encontrada
// (aceptaba una que había pasado a otro alcance) y sin comprobar la revisión pedida
// (aceptaba otra revisión del mismo objeto).
func TestElIndiceDaLoMismoQueRecorrerLaHistoria(t *testing.T) {
	t.Parallel()
	for seed := range uint64(8) {
		t.Run(fmt.Sprintf("semilla_%d", seed), func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			room := "!private:test"
			p := &tailPort{binding: Binding{Scope: catalogScope, Target: PublicationTarget{RoomID: room, DeviceID: "DEVICE"}, Rooms: []string{room}}, records: map[Reference]Record{}}
			h := &tailHistory{t: t, rng: rand.New(rand.NewPCG(seed, 1213)), p: p, versions: map[string][]Reference{}, heads: map[string][]Reference{}, used: map[string]bool{}}
			previous, err := LoadAtomicCatalogFrom(ctx, p, catalogScope, AtomicCatalogSnapshot{})
			if err != nil {
				t.Fatal(err)
			}
			for step := range 90 {
				switch choice := h.rng.IntN(20); {
				case choice == 0 && len(h.objects) > 0:
					h.batch(true)
				case choice == 1 && len(h.objects) > 0:
					h.batch(false)
				default:
					h.plain()
				}
				got, err := LoadAtomicCatalogFrom(ctx, p, catalogScope, previous)
				if err != nil {
					t.Fatal(err)
				}
				previous = got
				if step%15 != 14 {
					continue
				}
				que := fmt.Sprintf("semilla %d, paso %d", seed, step)
				mismasBusquedas(t, que, got, h.rng)
				// Lo que el índice no guarda: se comprueba en cada búsqueda, con el mismo
				// índice (la misma History).
				at := got.History[h.rng.IntN(len(got.History))].Reference
				otroAlcance := got
				otroAlcance.Entries = maps.Clone(got.Entries)
				entry := otroAlcance.Entries[at]
				entry.Record.Scope.Product = "mail"
				otroAlcance.Entries[at] = entry
				mismasBusquedas(t, que+", una entrada en otro alcance", otroAlcance, h.rng)
				sinEntrada := got
				sinEntrada.Entries = maps.Clone(got.Entries)
				delete(sinEntrada.Entries, at)
				mismasBusquedas(t, que+", una entrada que falta", sinEntrada, h.rng)
				// Referencias repetidas, exactas o con otra revisión: un resultado falseado,
				// con su propio índice.
				repetidas := got
				repetidas.History = slices.Clone(got.History)
				otra := got.History[h.rng.IntN(len(got.History))]
				otra.RevisionID = "otra"
				repetidas.History = append(repetidas.History, got.History[h.rng.IntN(len(got.History))], otra)
				repetidas.accepted = newAcceptedIndex(repetidas.History)
				mismasBusquedas(t, que+", referencias repetidas", repetidas, h.rng)
			}
		})
	}
}

// mismasBusquedas compara AcceptedAtomicObject con el recorrido de siempre en s, con
// el índice de s, para las búsquedas de TestElIndiceDaLoMismoQueRecorrerLaHistoria.
func mismasBusquedas(t *testing.T, que string, s AtomicCatalogSnapshot, rng *rand.Rand) {
	t.Helper()
	// Sin esperar a acceptedWalksFirst: desde la primera, con el índice.
	s.accepted.lookups.Store(acceptedWalksFirst)
	revisions := map[string][]string{}
	var objects []string
	for _, v := range s.History {
		if _, ok := revisions[v.ObjectID]; !ok {
			objects = append(objects, v.ObjectID)
		}
		revisions[v.ObjectID] = append(revisions[v.ObjectID], v.RevisionID)
	}
	for id := range s.Batches {
		objects = append(objects, AtomicBatchObjectID(id))
	}
	refs := make([]Reference, 0, len(s.History)+len(s.Entries)+2)
	for _, v := range s.History {
		refs = append(refs, v.Reference)
	}
	for ref := range s.Entries {
		refs = append(refs, ref)
	}
	room := s.Binding.Rooms[0]
	refs = append(refs, Reference{RoomID: room, EventID: "$falta"}, Reference{RoomID: "!retained:test", EventID: s.History[0].Reference.EventID})
	otroAlcance := catalogScope
	otroAlcance.Product = "mail"
	busquedas := 0
	for i, ref := range refs {
		entry := s.Entries[ref]
		object := entry.Record.ObjectID
		if object == "" {
			object = objects[rng.IntN(len(objects))]
		}
		retirada := "nope"
		if all := revisions[object]; len(all) > 0 {
			retirada = all[rng.IntN(len(all))]
		}
		scopes := []Scope{catalogScope}
		if i%7 == 0 {
			scopes = append(scopes, otroAlcance)
		}
		for _, scope := range scopes {
			for _, o := range []string{object, objects[rng.IntN(len(objects))], ""} {
				for _, revision := range []string{"", entry.Record.RevisionID, retirada, "nope"} {
					busquedas++
					want, wantFound, wantErr := acceptedAtomicObjectWalk(s, scope, o, revision, &ref)
					got, found, err := AcceptedAtomicObject(s, scope, o, revision, &ref)
					if found != wantFound || !errors.Is(err, wantErr) || !reflect.DeepEqual(got, want) {
						t.Fatalf("%s: %v %q %q en %s: con el índice %v %v %+v, recorriendo %v %v %+v", que, scope, o, revision, ref.EventID, found, err, got, wantFound, wantErr, want)
					}
				}
			}
		}
	}
	if busquedas == 0 {
		t.Fatal(que, ": ninguna búsqueda")
	}
	if _, ok := s.accepted.positions(s.History); !ok || s.accepted.at == nil {
		t.Fatal(que, ": no se buscó con el índice")
	}
}

// TestUnResultadoNuevoNoReutilizaElIndiceViejo: cada carga trae su índice, también la
// que extiende la anterior con lo añadido (que comparte con ella lo que no cambia) y la
// que no añade nada, y busca con el suyo, no con el de la anterior. Una versión nueva
// sin padres que va la primera corre todas las posiciones de la historia: el índice
// viejo, con posiciones viejas, las daría mal.
// VISTO EN ROJO (2026-12-14): sin darle al resultado extendido un índice nuevo (usaba
// el del anterior); y sin eso ni la comprobación de que el índice es de esa History, no
// encontraba la versión nueva.
func TestUnResultadoNuevoNoReutilizaElIndiceViejo(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	room := "!private:test"
	p := &tailPort{binding: Binding{Scope: catalogScope, Target: PublicationTarget{RoomID: room, DeviceID: "DEVICE"}, Rooms: []string{room}}, records: map[Reference]Record{}}
	h := &tailHistory{t: t, rng: rand.New(rand.NewPCG(7, 1213)), p: p, versions: map[string][]Reference{}, heads: map[string][]Reference{}, used: map[string]bool{}}
	for range 40 {
		h.plain()
	}
	viejo, err := LoadAtomicCatalogFrom(ctx, p, catalogScope, AtomicCatalogSnapshot{})
	if err != nil {
		t.Fatal(err)
	}
	mismasBusquedas(t, "el viejo", viejo, h.rng)
	primera := catalogEntry("00000000", "primera", "live")
	primera.Record.ObjectID = "object-primera"
	p.entries = append(p.entries, primera)
	extendido, err := LoadAtomicCatalogFrom(ctx, p, catalogScope, viejo)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := extendido.ExtendedFrom(viejo); !ok || extendido.History[0].Reference != primera.Reference {
		t.Fatal("no se extendió con la versión nueva delante", ok)
	}
	igual, err := LoadAtomicCatalogFrom(ctx, p, catalogScope, extendido)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := igual.ExtendedFrom(extendido); !ok {
		t.Fatal("sin nada añadido, no se extendió")
	}
	entero, err := LoadAtomicCatalogFrom(ctx, wholePort{p}, catalogScope, igual)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		que      string
		s, antes AtomicCatalogSnapshot
	}{{"extendido", extendido, viejo}, {"sin nada añadido", igual, extendido}, {"cargado entero", entero, igual}} {
		if c.s.accepted == nil || c.s.accepted == c.antes.accepted {
			t.Fatal(c.que, ": usa el índice del anterior")
		}
		mismasBusquedas(t, c.que, c.s, h.rng)
		if version, found, err := AcceptedAtomicObject(c.s, catalogScope, "object-primera", "primera", &primera.Reference); err != nil || !found || version.Reference != primera.Reference {
			t.Fatal(c.que, ": no encuentra la versión nueva", found, err)
		}
	}
}

// TestPocasBusquedasNoConstruyenElIndice: un resultado que se consulta una vez no paga
// el índice; las primeras acceptedWalksFirst búsquedas recorren la historia y la
// siguiente lo construye.
// VISTO EN ROJO (2026-12-14): con acceptedWalksFirst a 0, la primera búsqueda lo
// construía.
func TestPocasBusquedasNoConstruyenElIndice(t *testing.T) {
	t.Parallel()
	s := catalogoDeVersiones(t, 200)
	v := s.History[len(s.History)/2]
	for i := 1; i <= acceptedWalksFirst+1; i++ {
		if _, found, err := AcceptedAtomicObject(s, catalogScope, v.ObjectID, v.RevisionID, &v.Reference); err != nil || !found {
			t.Fatal(err)
		}
		if built := s.accepted.at != nil; i == 1 && built || built != (i > acceptedWalksFirst) {
			t.Fatal("tras", i, "búsquedas, índice construido:", built)
		}
	}
}

// TestElIndiceSeComparteEntreGoroutines: varias goroutines buscan a la vez en copias
// del mismo resultado, que comparten su índice; se construye una vez y todas dan lo
// que da el recorrido. Sirve de algo con -race.
// VISTO EN ROJO (2026-12-14), con -race: construyéndolo sin sync.Once (si x.at es nil),
// carrera de datos.
func TestElIndiceSeComparteEntreGoroutines(t *testing.T) {
	t.Parallel()
	s := catalogoDeVersiones(t, 400)
	var wg sync.WaitGroup
	fallos := make(chan string, 8)
	for g := range 8 {
		wg.Go(func() {
			copia := s
			for i := range 3 * acceptedWalksFirst {
				v := copia.History[(g*31+i*7)%len(copia.History)]
				got, found, err := AcceptedAtomicObject(copia, catalogScope, v.ObjectID, "", &v.Reference)
				want, wantFound, wantErr := acceptedAtomicObjectWalk(copia, catalogScope, v.ObjectID, "", &v.Reference)
				if found != wantFound || !errors.Is(err, wantErr) || !reflect.DeepEqual(got, want) {
					fallos <- v.Reference.EventID
					return
				}
			}
		})
	}
	wg.Wait()
	close(fallos)
	for ref := range fallos {
		t.Fatal("distinto del recorrido en", ref)
	}
	if s.accepted.at == nil || len(s.accepted.at) != len(s.History) {
		t.Fatal("el índice no se construyó entero")
	}
}

// catalogoDeVersiones carga un catálogo de una sala con objetos de dos versiones cada
// uno: versiones versiones en su History.
func catalogoDeVersiones(tb testing.TB, versiones int) AtomicCatalogSnapshot {
	tb.Helper()
	room := "!private:test"
	p := &tailPort{binding: Binding{Scope: catalogScope, Target: PublicationTarget{RoomID: room, DeviceID: "DEVICE"}, Rooms: []string{room}}, records: map[Reference]Record{}}
	for i := range versiones / 2 {
		root := catalogEntry(fmt.Sprintf("raiz%06d", i), "r0", "live")
		root.Record.ObjectID = fmt.Sprint("object", i)
		edit := catalogEntry(fmt.Sprintf("edicion%06d", i), "r1", "deleted", root.Reference)
		edit.Record.ObjectID = root.Record.ObjectID
		p.entries = append(p.entries, root, edit)
	}
	snapshot, err := LoadAtomicCatalog(tb.Context(), wholePort{p}, catalogScope)
	if err != nil || len(snapshot.History) != versiones/2*2 {
		tb.Fatal("no se cargó el catálogo", err, len(snapshot.History))
	}
	return snapshot
}

// BenchmarkAcceptedAtomicObject mide una búsqueda con referencia en una historia de
// 5.000 versiones: recorriéndola, construyendo el índice para una sola búsqueda y con
// el índice ya hecho.
func BenchmarkAcceptedAtomicObject(b *testing.B) {
	snapshot := catalogoDeVersiones(b, 5000)
	pedidas := make([]ObjectVersion, 0, len(snapshot.History))
	pedidas = append(pedidas, snapshot.History...)
	b.Run("recorrido", func(b *testing.B) {
		i := 0
		for b.Loop() {
			v := pedidas[i%len(pedidas)]
			if _, found, err := acceptedAtomicObjectWalk(snapshot, catalogScope, v.ObjectID, "", &v.Reference); err != nil || !found {
				b.Fatal(err)
			}
			i++
		}
	})
	b.Run("construir-y-una", func(b *testing.B) {
		i := 0
		for b.Loop() {
			v := pedidas[i%len(pedidas)]
			s := snapshot
			s.accepted = newAcceptedIndex(s.History)
			s.accepted.lookups.Store(acceptedWalksFirst)
			if _, found, err := AcceptedAtomicObject(s, catalogScope, v.ObjectID, "", &v.Reference); err != nil || !found {
				b.Fatal(err)
			}
			i++
		}
	})
	b.Run("indice", func(b *testing.B) {
		i := 0
		for b.Loop() {
			v := pedidas[i%len(pedidas)]
			if _, found, err := AcceptedAtomicObject(snapshot, catalogScope, v.ObjectID, "", &v.Reference); err != nil || !found {
				b.Fatal(err)
			}
			i++
		}
	})
}
