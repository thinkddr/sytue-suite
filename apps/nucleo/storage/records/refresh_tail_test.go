// SPDX-License-Identifier: Apache-2.0
package records

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// tailHeadPort es mutationHeadPort con la cola de storage (CatalogTailReader): el
// servidor, compartido por los dispositivos, apunta en qué orden llegan los índices.
type tailHeadPort struct {
	*mutationHeadPort
	order *[]storage.Reference
}

func (p tailHeadPort) PutStorageObjectAt(ctx context.Context, target storage.PublicationTarget, txn, object, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	version, err := p.mutationHeadPort.PutStorageObjectAt(ctx, target, txn, object, revision, commit)
	if err == nil {
		*p.order = append(*p.order, version.Reference)
	}
	return version, err
}

func (p tailHeadPort) StorageObjectTail(ctx context.Context, room string, from storage.TailMark) ([]storage.RecordEntry, storage.TailMark, bool, error) {
	page, err := p.StorageObjectHistory(ctx, room, "", 100)
	if err != nil {
		return nil, storage.TailMark{}, false, err
	}
	to := storage.TailMark{Count: uint64(len(*p.order))}
	if from.Count > to.Count {
		return nil, to, false, nil
	}
	byReference := map[storage.Reference]storage.RecordEntry{}
	for _, entry := range page.Entries {
		byReference[entry.Reference] = entry
	}
	out := make([]storage.RecordEntry, 0, to.Count-from.Count)
	for _, ref := range (*p.order)[from.Count:] {
		out = append(out, byReference[ref])
	}
	return out, to, true, nil
}

// wholeHeadPort lee el mismo servidor sin la cola: lo que da cargarlo todo.
type wholeHeadPort struct{ *mutationHeadPort }

// TestElRefrescoExtendidoEsElDeCargarloTodo: con un Crypto que da lo añadido, el refresco
// de cada escritura extiende el catálogo, y deja las cabezas y las versiones de cada
// objeto como al rehacerlas de todo el catálogo, el catálogo como al cargarlo entero y la
// revisión subiendo por el objeto que cambió (o sin objeto si cambiaron varios), igual
// que comparando todas las cabezas; también con lo que escribe otro dispositivo.
// VISTO EN ROJO sin rehacer las versiones de los objetos que cambian, dejándoles las
// cabezas de antes y contando como mucho un objeto cambiado (la revisión subía por uno
// cuando habían cambiado dos).
func TestElRefrescoExtendidoEsElDeCargarloTodo(t *testing.T) {
	ctx := t.Context()
	server := &mutationHeadServer{objects: map[storage.Reference]storage.ObjectVersion{}, records: map[storage.Reference]storage.Record{}}
	order := []storage.Reference{}
	client := func(device string) *Repository {
		r := mutationHeadClient(t, server, mutationHeadJournal(t), device)
		r.cfg.Crypto = tailHeadPort{r.cfg.Crypto.(*mutationHeadPort), &order}
		return r
	}
	a, b := client("DEVICE_A"), client("DEVICE_B")
	whole := wholeHeadPort{a.cfg.Crypto.(tailHeadPort).mutationHeadPort}
	rng := rand.New(rand.NewPCG(5, 12))
	write := func(r *Repository, step int) {
		t.Helper()
		id := fmt.Sprint("person", rng.IntN(6))
		raw := fmt.Appendf(nil, `{"step":%d}`, step)
		if _, err := r.Mutate(ctx, "set", struct {
			ID   string
			Step int
		}{id, step}, func(context.Context) (string, string, string, []byte, error) {
			return "contact", id, "live", bytes.Clone(raw), nil
		}); err != nil {
			t.Fatal(step, err)
		}
	}
	extended, fromB := 0, 0
	for step := range 80 {
		a.mu.Lock()
		before, oldHeads, oldRevision := a.catalog, a.heads, a.revision.value
		a.mu.Unlock()
		// A refresca en su propia escritura (más de una vez); lo de B lo ve en un solo
		// refresco, y es ahí donde se mira la revisión.
		byB := rng.IntN(2) == 0
		if byB {
			fromB++
			for range 1 + rng.IntN(2) {
				write(b, step)
			}
		} else {
			write(a, step)
		}
		if err := a.refresh(ctx); err != nil {
			t.Fatal(step, err)
		}
		a.mu.Lock()
		catalog, heads, byObject, revision := a.catalog, a.heads, a.byObject, a.revision
		a.mu.Unlock()
		if _, ok := catalog.ExtendedFrom(before); ok && byB {
			extended++
		}
		want, err := storage.LoadAtomicCatalog(ctx, whole, a.cfg.Scope)
		if err != nil || !storage.SameAtomicCatalog(catalog, want) {
			t.Fatalf("paso %d: el catálogo no es el de cargarlo todo (%v)", step, err)
		}
		wantHeads := map[string][]storage.ObjectVersion{}
		for _, version := range want.Heads {
			wantHeads[version.ObjectID] = append(wantHeads[version.ObjectID], version)
		}
		wantByObject := map[string][]storage.ObjectVersion{}
		for _, version := range want.History {
			wantByObject[version.ObjectID] = append(wantByObject[version.ObjectID], cloneVersion(version))
		}
		if !reflect.DeepEqual(heads, wantHeads) || !reflect.DeepEqual(byObject, wantByObject) {
			t.Fatalf("paso %d: cabezas o versiones distintas de las de cargarlo todo", step)
		}
		if byB && oldHeads != nil {
			changed, single := headsChange(oldHeads, wantHeads)
			bumped := revision.value != oldRevision
			if bumped != (changed > 0) || bumped && revision.object != single {
				t.Fatalf("paso %d: la revisión sube %v por %q y cambiaron %d (%q)", step, bumped, revision.object, changed, single)
			}
		}
	}
	if fromB < 20 || extended != fromB {
		t.Fatalf("%d refrescos extendidos de %d con lo de B", extended, fromB)
	}
	if got := slices.Sorted(maps.Keys(a.heads)); len(got) < 4 {
		t.Fatalf("la prueba solo tocó %v", got)
	}
}

// TestLoQueDaSelectedGuardadoEsElDeRecorrerLasCabezas: Selected guarda lo que da por tipo
// y, con cada refresco extendido, rehace solo lo de los objetos que cambian; da siempre
// lo mismo que recorrer todas las cabezas. Si un objeto que cambia lo haría fallar (una
// cabeza con una cabecera ajena, dos cabezas en un objeto del tipo), falla como al
// recorrerlas: no se queda con lo de antes.
// VISTO EN ROJO sin quitar la versión de antes de un objeto que cambia, sin poner la
// nueva, y guardando lo de antes cuando una cabecera es ajena o hay dos cabezas.
func TestLoQueDaSelectedGuardadoEsElDeRecorrerLasCabezas(t *testing.T) {
	ctx := t.Context()
	server := &mutationHeadServer{objects: map[storage.Reference]storage.ObjectVersion{}, records: map[storage.Reference]storage.Record{}}
	order := []storage.Reference{}
	client := func(device string) *Repository {
		r := mutationHeadClient(t, server, mutationHeadJournal(t), device)
		r.cfg.Crypto = tailHeadPort{r.cfg.Crypto.(*mutationHeadPort), &order}
		return r
	}
	a, b := client("DEVICE_A"), client("DEVICE_B")
	rng := rand.New(rand.NewPCG(7, 3))
	kinds := []string{"contact", "group"}
	check := func(step int) {
		t.Helper()
		for _, kind := range kinds {
			got, err := a.Selected(kind)
			a.mu.Lock()
			want, wantErr := a.selectLocked(kind)
			a.mu.Unlock()
			if !errors.Is(err, wantErr) || len(got) != len(want) {
				t.Fatalf("paso %d, %s: %d (%v) y al recorrer %d (%v)", step, kind, len(got), err, len(want), wantErr)
			}
			for i := range got {
				if !reflect.DeepEqual(got[i], cloneVersion(want[i])) {
					t.Fatalf("paso %d, %s: la %d no es la de recorrer las cabezas", step, kind, i)
				}
			}
		}
	}
	for step := range 60 {
		check(step)
		for range 1 + rng.IntN(2) {
			kind, id := kinds[rng.IntN(2)], fmt.Sprint("x", rng.IntN(8))
			raw := fmt.Appendf(nil, `{"step":%d}`, step)
			if _, err := b.Mutate(ctx, "set", struct{ Kind, ID string }{kind, id}, func(context.Context) (string, string, string, []byte, error) {
				return kind, id, "live", bytes.Clone(raw), nil
			}); err != nil {
				t.Fatal(step, err)
			}
		}
		if err := a.refresh(ctx); err != nil {
			t.Fatal(step, err)
		}
	}
	check(60)
	if a.selections == nil {
		t.Fatal("no se guardó nada")
	}

	// Otro escribe dos hermanas sobre la cabeza de un contacto, y luego una versión que no
	// es suya sobre la de otro: Selected falla como al recorrer las cabezas. Cada error,
	// por su lado: con los dos a la vez, cuál sale depende del orden del mapa.
	port := b.cfg.Crypto.(tailHeadPort)
	contacts, err := a.Selected("contact")
	if err != nil || len(contacts) < 2 {
		t.Fatal(len(contacts), err)
	}
	child := func(head storage.ObjectVersion, revision string, metadata []byte) {
		t.Helper()
		commit := head.Commit
		commit.Metadata, commit.Parents = metadata, []storage.Reference{head.Reference}
		if _, err := port.PutStorageObjectAt(ctx, port.binding.Target, revision, head.ObjectID, revision, commit); err != nil {
			t.Fatal(err)
		}
		if err := a.refresh(ctx); err != nil {
			t.Fatal(err)
		}
	}
	child(contacts[0], "hermana-1", bytes.Clone(contacts[0].Commit.Metadata))
	child(contacts[0], "hermana-2", bytes.Clone(contacts[0].Commit.Metadata))
	if _, err := a.Selected("contact"); !errors.Is(err, ErrConflict) {
		t.Fatal("con dos cabezas", err)
	}
	check(61)
	kinds = []string{"group"}
	child(contacts[1], "ajena", []byte(`{"Kind":"otra-cosa","Entity":"contact"}`))
	if _, err := a.Selected("group"); !errors.Is(err, ErrSource) {
		t.Fatal("con una cabecera ajena", err)
	}
	check(62)
}
