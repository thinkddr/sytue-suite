// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package storage

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
)

// Qué se borra del servidor cuando un objeto deja de existir (ADR 0086 y 0097). Va aquí, y
// no con la bóveda de la app nativa (pqvault) ni con el cliente del servidor (api), porque lo
// decide igual el núcleo de la web, que no puede llevarlos dentro: con ellos el WebAssembly
// pasaba de 11 a 41 MB y el navegador lo rechazaba.

var (
	// ErrVaultChanged: la bóveda cambió desde que se decidió qué borrar.
	ErrVaultChanged = errors.New("pqvault: la bóveda cambió desde que se vio; no se borró nada")
	// ErrEraseUnavailable: el servidor que contesta es anterior al borrado definitivo.
	ErrEraseUnavailable = errors.New("api: el servidor aún no sabe borrar del todo en la bóveda")
)

type eraseSummaryKey struct{}

// EraseSummary acumula el resumen de un borrado definitivo en la bóveda (ADR 0097):
// cuántos elementos de la copia anterior conservó el servidor (`source_retained`).
// Es seguro compartirlo entre goroutines.
type EraseSummary struct {
	sourceRetained atomic.Int64
}

// SourceRetained devuelve cuántos elementos de la copia anterior conservó el servidor.
func (s *EraseSummary) SourceRetained() int {
	if s == nil {
		return 0
	}
	return int(s.sourceRetained.Load())
}

// AddSourceRetained suma `n` elementos retenidos al resumen.
func (s *EraseSummary) AddSourceRetained(n int) {
	if s == nil || n <= 0 {
		return
	}
	s.sourceRetained.Add(int64(n))
}

// WithEraseSummary devuelve un contexto que anota el resumen del borrado definitivo en `s`.
func WithEraseSummary(ctx context.Context, s *EraseSummary) context.Context {
	if s == nil {
		return ctx
	}
	return context.WithValue(ctx, eraseSummaryKey{}, s)
}

// AddEraseSourceRetained suma `n` al resumen asociado a `ctx`, si el llamador pasó uno.
func AddEraseSourceRetained(ctx context.Context, n int) {
	if n <= 0 || ctx == nil {
		return
	}
	if s, ok := ctx.Value(eraseSummaryKey{}).(*EraseSummary); ok && s != nil {
		s.AddSourceRetained(n)
	}
}

// MaxEraseCommits son los objetos que el servidor elimina en una petición.
const MaxEraseCommits = 500

// EraseSource es un elemento de la copia congelada: Kind es "file", "version" o
// "folder", e ID el que tenía en el servidor (un UUID). Un fichero se va con todas sus
// versiones; una versión sola, o una carpeta con algo dentro, se queda y cuenta en
// SourceRetained.
type EraseSource struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// EraseObject es un objeto del catálogo que se elimina del todo: se borra el contenido de
// TODAS sus revisiones y se publica su commit `deleted`.
type EraseObject struct {
	ObjectID string
	// Metadata son los metadatos de ese commit (JSON): los mínimos con los que las apps
	// ya publicadas siguen leyendo el catálogo. Sin nombres: el commit se queda para
	// siempre. No hace falta si el objeto ya tiene una única cabeza y es `deleted`: no se
	// publica otro, solo se borra el contenido que quedara.
	Metadata json.RawMessage
	// Source, solo en `drive`: el elemento de la copia que el servidor congeló al pasar a
	// la bóveda, si el objeto se importó de ella. Su contenido antiguo se va también.
	Source *EraseSource
	// Republish publica el commit aunque el objeto ya conste como eliminado. Lo usa quien
	// limpia lo que otra versión solo marcó: el commit nuevo dice a los demás dispositivos
	// que de ese ya no queda contenido, y no lo vuelven a mirar.
	Republish bool
	// Superseded: el objeto SIGUE VIVO y solo se va el contenido de sus versiones
	// anteriores que la actual no usa. No publica nada y no lleva Metadata. El objeto tiene
	// que tener una sola cabeza, y viva.
	Superseded bool
}

// ErasePart es lo que el catálogo dice de un objeto que se elimina.
type ErasePart struct {
	EraseObject

	// Parents son todas sus cabezas: los padres de su commit `deleted`. Vacío: no se
	// publica ninguno, solo se va contenido.
	Parents []Reference
	// Contents son los punteros de sus revisiones que se van, sin repetir.
	Contents []ContentPointer
}

// ErasePlan saca de `catalog` qué se publica y qué contenido se va con cada objeto, en el
// orden de `objects`. No lee nada. Es lo mismo para la bóveda de la app nativa
// (EraseObjects) y para la de la web, que borra su anfitrión (webport.Storage).
func ErasePlan(catalog AtomicCatalogSnapshot, objects []EraseObject) ([]ErasePart, error) {
	history := make(map[string][]ObjectVersion, len(objects))
	for _, object := range objects {
		if _, repeated := history[object.ObjectID]; repeated || object.Superseded && (object.Republish || object.Source != nil || len(object.Metadata) != 0) {
			return nil, ErrRecord
		}
		history[object.ObjectID] = nil
	}
	for _, revision := range catalog.History {
		if _, erased := history[revision.ObjectID]; erased {
			history[revision.ObjectID] = append(history[revision.ObjectID], revision)
		}
	}
	parts := make([]ErasePart, len(objects))
	for i, object := range objects {
		part, err := erasePart(object, history[object.ObjectID])
		if err != nil {
			return nil, err
		}
		parts[i] = part
	}
	return parts, nil
}

func erasePart(object EraseObject, revisions []ObjectVersion) (ErasePart, error) {
	part := ErasePart{EraseObject: object}
	if len(revisions) == 0 {
		// No está en el catálogo (o es la raíz de un lote, que no es un objeto).
		return part, ErrRecord
	}
	heads := HeadsOf(revisions)
	seen := map[Reference]bool{}
	switch {
	case object.Superseded:
		if len(heads) != 1 || heads[0].Commit.Content == nil {
			return part, ErrRecord
		}
		seen[heads[0].Commit.Content.Reference] = true
	case len(heads) == 1 && heads[0].Commit.State == "deleted" && !object.Republish:
		// «Ya está eliminado» no es un error: solo se va su contenido.
	default:
		for _, head := range heads {
			part.Parents = append(part.Parents, head.Reference)
		}
	}
	for _, revision := range revisions {
		if pointer := revision.Commit.Content; pointer != nil && !seen[pointer.Reference] {
			seen[pointer.Reference] = true
			part.Contents = append(part.Contents, *pointer)
		}
	}
	return part, nil
}
