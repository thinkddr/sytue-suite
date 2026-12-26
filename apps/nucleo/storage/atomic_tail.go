// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"context"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
)

// # Cargar solo lo añadido
//
// Cada escritura del motor vuelve a cargar el catálogo (records.Repository.refresh), y
// cargarlo es leer y proyectar todas las entradas del almacén aunque solo haya una
// nueva. MEDIDO el 2026-12-05 con 5.000 notas (TestCargaNotas): dos tercios de los 46 ms
// de guardar una nota, en un equipo sin carga.
//
// Un lector cuya sala solo crece por el final mientras no cambie una marca suya (el
// almacén local de Sytue Office entre dos lecturas de su diario) puede dar solo lo
// añadido desde ella (CatalogTailReader). Con eso LoadAtomicCatalogFrom extiende el
// resultado anterior en vez de rehacerlo, y da lo mismo que cargarlo todo
// (TestElCatalogoExtendidoEsElDeCargarloTodo):
//
//   - cada entrada nueva se comprueba como al cargarlo todo (acceptCatalogEntry);
//   - solo se extiende con versiones sueltas de objetos, que es lo que deja una
//     escritura; con un lote o cualquier otra cosa se carga entero como siempre, y eso
//     dirá lo que tenga que decir, también si algo está mal;
//   - una versión nueva no tiene hijos (las que ya estaban tenían todos sus padres), así
//     que no cambia el orden de las demás en la historia: va donde la pondría el
//     recorrido de historyTriggers. Sin padres, entre las raíces, por su referencia. Con
//     padres, entre las que puso en la cola su padre que sale el último, por su
//     referencia: las de cada padre van juntas y en el orden de los padres, y por eso se
//     guarda de cada versión quién la puso. Sus padres dejan de ser cabezas, y ella lo es.
//     Un padre que no está, de otro objeto o con la misma revisión, que la historia
//     completa rechazaría, hace cargarlo todo.
//
// El resultado comparte con el anterior lo que no cambia (entradas, versiones, páginas),
// que nadie modifica; los mapas y las listas son suyos.

// TailMark es la marca de lo leído que da un CatalogTailReader; el motor no la
// interpreta, solo la devuelve.
type TailMark struct {
	Generation, Rewrites, Count uint64
}

// CatalogTailReader es opcional en un AtomicCatalogReader de una sola sala que, mientras
// no cambia su marca, solo crece por el final: lo que ya ha dado no cambia.
type CatalogTailReader interface {
	// StorageObjectTail devuelve, en el orden de StorageObjectHistory, las entradas de
	// índice de room añadidas después de lo leído hasta from (con la marca vacía, todas,
	// exactamente las de StorageObjectHistory) y la marca de lo devuelto. false si from
	// ya no sirve porque algo cambió de otra manera que añadiendo: hay que leerlo todo.
	StorageObjectTail(ctx context.Context, room string, from TailMark) ([]RecordEntry, TailMark, bool, error)
}

var catalogSerial atomic.Uint64

// nextCatalogSerial numera cada resultado, para saber de cuál se extendió otro.
func nextCatalogSerial() uint64 { return catalogSerial.Add(1) }

// ExtendedFrom dice qué objetos tienen versiones nuevas si s es previous extendido por
// LoadAtomicCatalogFrom con lo añadido: lo de los demás objetos (sus versiones, sus
// cabezas) es lo mismo que en previous. false si s se cargó entero o de otro.
func (s AtomicCatalogSnapshot) ExtendedFrom(previous AtomicCatalogSnapshot) ([]string, bool) {
	if s.base == 0 || s.base != previous.serial {
		return nil, false
	}
	return slices.Clone(s.changed), true
}

// extendAtomicCatalog es previous con lo que tail ha añadido desde su marca, si se
// puede extender (arriba); false si hay que cargarlo todo.
func extendAtomicCatalog(ctx context.Context, reader AtomicCatalogReader, tail CatalogTailReader, scope Scope, previous AtomicCatalogSnapshot) (AtomicCatalogSnapshot, bool) {
	if previous.tail == nil || previous.serial == 0 || previous.Binding.Scope != scope || len(previous.Binding.Rooms) != 1 || len(previous.triggers) != len(previous.History) || ctx.Err() != nil {
		return AtomicCatalogSnapshot{}, false
	}
	binding, err := reader.StorageBindings(ctx)
	if err != nil || !binding.Valid() || binding.Scope != scope || len(binding.Rooms) != 1 || !binding.Same(previous.Binding) {
		return AtomicCatalogSnapshot{}, false
	}
	binding.Rooms = slices.Clone(binding.Rooms)
	at := scopeRoom{scope, binding.Rooms[0]}
	added, mark, ok, err := tail.StorageObjectTail(ctx, at.room, *previous.tail)
	if err != nil || !ok {
		return AtomicCatalogSnapshot{}, false
	}
	next := previous
	next.Binding = binding
	next.tail, next.serial, next.base, next.changed = &mark, nextCatalogSerial(), previous.serial, nil
	if len(added) > 0 && !next.extendWith(ctx, added, at) {
		return AtomicCatalogSnapshot{}, false
	}
	// El índice de AcceptedAtomicObject es de la History de previous: este resultado
	// hace el suyo, aunque no se haya añadido nada.
	next.accepted = newAcceptedIndex(next.History)
	current, err := reader.StorageBindings(ctx)
	if err != nil || !binding.Same(current) || ctx.Err() != nil {
		return AtomicCatalogSnapshot{}, false
	}
	return next, true
}

// extendWith añade a s, una copia de un resultado anterior, las entradas added de la
// sala at.room, con sus propios mapas y listas. false si alguna no es una versión suelta
// que se pueda colocar.
func (s *AtomicCatalogSnapshot) extendWith(ctx context.Context, added []RecordEntry, at scopeRoom) bool {
	s.Entries = maps.Clone(s.Entries)
	s.plain = maps.Clone(s.plain)
	s.History = slices.Grow(slices.Clone(s.History), len(added))
	s.triggers = slices.Grow(slices.Clone(s.triggers), len(added))
	s.Heads = slices.Grow(slices.Clone(s.Heads), len(added))
	roots := 0
	for roots < len(s.triggers) && s.triggers[roots] < 0 {
		roots++
	}
	decoded := map[Reference]ObjectVersion{}
	for _, entry := range added {
		if ctx.Err() != nil || acceptCatalogEntry(entry, at, s.Entries, nil, nil, decoded) != nil {
			return false
		}
		// Solo un objeto suelto deja su versión al validarse.
		version, plain := decoded[entry.Reference]
		if !plain || !s.place(version, &roots) {
			return false
		}
		s.plain[entry.Reference] = version
		if !slices.Contains(s.changed, version.ObjectID) {
			s.changed = append(s.changed, version.ObjectID)
		}
	}
	return true
}

// place pone version, nueva y sin hijos, en la historia y en las cabezas donde las
// pondría cargarlo todo; roots es cuántas raíces abren la historia. false si la historia
// completa la rechazaría.
func (s *AtomicCatalogSnapshot) place(version ObjectVersion, roots *int) bool {
	byReference := func(v ObjectVersion, ref Reference) int { return compareReferences(v.Reference, ref) }
	parents := version.Commit.Parents
	var pos int
	trigger := -1
	if len(parents) == 0 {
		pos, _ = slices.BinarySearchFunc(s.History[:*roots], version.Reference, byReference)
		*roots++
	} else {
		for i, parent := range parents {
			at := slices.IndexFunc(s.History, func(v ObjectVersion) bool { return v.Reference == parent })
			if at < 0 || slices.Contains(parents[:i], parent) {
				return false
			}
			if prior := s.History[at]; prior.ObjectID != version.ObjectID || prior.RevisionID == version.RevisionID {
				return false
			}
			trigger = max(trigger, at)
		}
		// Las que puso en la cola trigger van juntas, después de las raíces, en el orden
		// de quien las puso, que es el de la historia.
		start, _ := slices.BinarySearch(s.triggers[*roots:], trigger)
		end, _ := slices.BinarySearch(s.triggers[*roots:], trigger+1)
		start, end = start+*roots, end+*roots
		offset, _ := slices.BinarySearchFunc(s.History[start:end], version.Reference, byReference)
		pos = start + offset
	}
	for i, t := range s.triggers {
		if t >= pos {
			s.triggers[i] = t + 1
		}
	}
	s.History = slices.Insert(s.History, pos, version)
	s.triggers = slices.Insert(s.triggers, pos, trigger)
	for _, parent := range parents {
		if i, found := s.headAt(version.ObjectID, parent.EventID); found && s.Heads[i].Reference == parent {
			s.Heads = slices.Delete(s.Heads, i, i+1)
		}
	}
	i, _ := s.headAt(version.ObjectID, version.Reference.EventID)
	s.Heads = slices.Insert(s.Heads, i, cloneAcceptedObjectVersion(version))
	return true
}

// headAt busca en las cabezas, que van por objeto y evento (HeadsOf), la de ese objeto y
// ese evento, o dónde iría.
func (s *AtomicCatalogSnapshot) headAt(object, event string) (int, bool) {
	return slices.BinarySearchFunc(s.Heads, [2]string{object, event}, func(v ObjectVersion, key [2]string) int {
		if order := strings.Compare(v.ObjectID, key[0]); order != 0 {
			return order
		}
		return strings.Compare(v.Reference.EventID, key[1])
	})
}
