// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"context"
	"time"
)

// PeticionComparar es lo que se manda a comparar con el documento abierto: una versión suya, u otro
// contenido que quien compara ya tiene (otro documento, un fichero importado).
type PeticionComparar struct {
	// HTML es el documento abierto, como está en pantalla.
	HTML      string `json:"html"`
	VersionID string `json:"version_id,omitempty"`
	Otro      string `json:"other,omitempty"`
	// AbiertoEsOriginal: el abierto es el de partida y el otro, el revisado.
	AbiertoEsOriginal bool `json:"open_is_original,omitempty"`
	Formato           bool `json:"formatting,omitempty"`
	// Autor es el nombre que llevan las marcas; de quién son lo sabe el servicio.
	Autor string `json:"author,omitempty"`
}

// Comparacion es el documento con sus cambios marcados.
type Comparacion struct {
	HTML    string `json:"html"`
	Cambios int    `json:"changes"`
}

// Comparar hace la comparación de una petición; `otro` es el contenido con el que se compara.
func (p PeticionComparar) Comparar(otro string, dueno bool, quien Subject) Comparacion {
	original, nuevo := otro, p.HTML
	if p.AbiertoEsOriginal {
		original, nuevo = nuevo, original
	}
	sale, n := CompararHTML(original, nuevo, OpcionesComparar{
		Autor:   AutorDeMarcas{Nombre: p.Autor, ID: quien.Sub, TS: time.Now().UnixMilli()},
		Formato: p.Formato, AbiertoEsOriginal: p.AbiertoEsOriginal, Dueno: dueno, Quien: quien,
	})
	return Comparacion{HTML: sale, Cambios: n}
}

// Comparar compara el documento abierto con una de sus versiones o con otro contenido. No escribe
// nada: el resultado se guarda como cualquier edición, por la misma puerta.
func (s *Service) Comparar(ctx context.Context, subj Subject, docID string, p PeticionComparar, hydrate func(ctx context.Context, blobKey string) (*State, error)) (*Comparacion, error) {
	doc, rol, err := s.Authorize(ctx, docID, subj, RoleEditor)
	if err != nil {
		return nil, err
	}
	if doc.Kind != KindDocument {
		return nil, ErrInvalidKind
	}
	otro := p.Otro
	if p.VersionID != "" {
		version, err := s.store.GetVersion(ctx, docID, p.VersionID)
		if err != nil {
			return nil, err
		}
		estado, _, err := s.store.SnapshotState(ctx, version.SnapshotID, hydrate)
		if err != nil {
			return nil, err
		}
		otro = estado.Contenido(KindDocument)
	}
	c := p.Comparar(otro, rol == RoleOwner, subj)
	return &c, nil
}
