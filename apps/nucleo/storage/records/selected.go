// SPDX-License-Identifier: Apache-2.0
package records

import (
	"encoding/json"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # Lo que da Selected, guardado
//
// Selected recorre las cabezas de todos los objetos para dar las de un tipo, y Notes lo
// pide en cada escritura (las notas, para comprobar sus grupos; los cuadernos): MEDIDO el
// 2026-12-05 con 5.000 notas (TestCargaNotas), 8 de los 16 ms de guardar una nota, ya
// sin recargar el catálogo entero. Lo que da solo cambia con las cabezas, así que se
// guarda por tipo mientras sean las mismas: un refresco que lo carga todo lo olvida, y
// uno extendido (solo cambiaron las cabezas de unos objetos) rehace solo lo de esos
// objetos. Si alguno haría fallar a Selected (una cabecera ajena o ilegible, dos cabezas
// de un objeto del tipo), lo de ese tipo se olvida y Selected lo recorre entero, que dará
// el error como siempre.

// selectLocked es Selected sin guardar nada: las cabezas de los objetos del tipo kind,
// ordenadas por objeto, sin copiar. Con r.mu.
func (r *Repository) selectLocked(kind string) ([]storage.ObjectVersion, error) {
	var out []storage.ObjectVersion
	for _, heads := range r.heads {
		for _, version := range heads {
			header, entity, ok := r.headerLocked(version)
			if !ok {
				return nil, ErrSource
			}
			if header == r.cfg.ReceiptKind {
				continue
			}
			if header != r.cfg.EntityKind {
				return nil, ErrSource
			}
			if entity != kind {
				continue
			}
			if len(heads) != 1 {
				return nil, ErrConflict
			}
			out = append(out, version)
		}
	}
	slices.SortFunc(out, func(a, b storage.ObjectVersion) int { return strings.Compare(a.ObjectID, b.ObjectID) })
	return out, nil
}

// headerLocked es el tipo de registro y de entidad de los metadatos de version, de lo ya
// descodificado si son los mismos; false si no se leen.
func (r *Repository) headerLocked(version storage.ObjectVersion) (string, string, bool) {
	if kind, entity, ok := r.verified.header(version); ok {
		return kind, entity, true
	}
	var header struct{ Kind, Entity string }
	if json.Unmarshal(version.Commit.Metadata, &header) != nil {
		return "", "", false
	}
	r.verified.putHeader(version, header.Kind, header.Entity)
	return header.Kind, header.Entity, true
}

// reselectLocked es lo guardado de Selected con las cabezas next, en las que solo han
// cambiado las de objects. Con r.mu, antes de ponerlas.
func (r *Repository) reselectLocked(next map[string][]storage.ObjectVersion, objects []string) map[string][]storage.ObjectVersion {
	if len(r.selections) == 0 {
		return nil
	}
	out := make(map[string][]storage.ObjectVersion, len(r.selections))
	for kind, selected := range r.selections {
		if updated, ok := r.reselectKindLocked(kind, selected, next, objects); ok {
			out[kind] = updated
		}
	}
	return out
}

func (r *Repository) reselectKindLocked(kind string, selected []storage.ObjectVersion, next map[string][]storage.ObjectVersion, objects []string) ([]storage.ObjectVersion, bool) {
	byObject := func(v storage.ObjectVersion, object string) int { return strings.Compare(v.ObjectID, object) }
	selected = slices.Clone(selected)
	for _, object := range objects {
		if i, found := slices.BinarySearchFunc(selected, object, byObject); found {
			selected = slices.Delete(selected, i, i+1)
		}
		heads := next[object]
		for _, version := range heads {
			header, entity, ok := r.headerLocked(version)
			if !ok || header != r.cfg.ReceiptKind && header != r.cfg.EntityKind {
				return nil, false
			}
			if header == r.cfg.ReceiptKind || entity != kind {
				continue
			}
			if len(heads) != 1 {
				return nil, false
			}
			i, _ := slices.BinarySearchFunc(selected, object, byObject)
			selected = slices.Insert(selected, i, version)
		}
	}
	return selected, true
}
