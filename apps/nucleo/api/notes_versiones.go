// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// NoteVersion es cómo estaba una nota antes de una tanda de edición (`NoteVersion`
// de services/notes/internal/domain/versiones.go). ReplacedBy es quien la editó
// encima. En un cuaderno cifrado Title y Content llegan vacíos y el texto viene en
// ContentCipher: el servicio lo guarda sin poder leerlo, y se abre aquí con la clave,
// como una nota más (AbrirContenidoNota).
//
// En la lista llegan sin texto: cada versión se pide entera al elegirla.
type NoteVersion struct {
	ID            string          `json:"id"`
	NoteID        string          `json:"note_id"`
	ReplacedBy    string          `json:"replaced_by"`
	Title         string          `json:"title,omitempty"`
	Content       string          `json:"content,omitempty"`
	ContentCipher string          `json:"content_cipher,omitempty"`
	Data          json.RawMessage `json:"data,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

// ConVersiones dice si hay historial de versiones al que preguntar. Lo guarda el
// servicio; en la bóveda no hay quien lo guarde, y ofrecerlo para que falle al abrirlo
// es peor que no ofrecerlo.
func (n *Notes) ConVersiones() bool { return n != nil && n.data == nil }

// Versions es el historial de una nota, la más reciente primero, sin el texto.
func (n *Notes) Versions(ctx context.Context, nota string) ([]NoteVersion, error) {
	if n.data != nil {
		return nil, ErrPrivateNotesOperation
	}
	r, err := JSON[struct {
		Versions []NoteVersion `json:"versions"`
	}](ctx, n.c, Request{
		Path:   "/notes/" + url.PathEscape(nota) + "/versions",
		Header: http.Header{"Cache-Control": {"no-store"}},
	})
	return r.Versions, err
}

// Version es una versión entera, con su texto (o su criptograma).
func (n *Notes) Version(ctx context.Context, nota, version string) (NoteVersion, error) {
	if n.data != nil {
		return NoteVersion{}, ErrPrivateNotesOperation
	}
	return JSON[NoteVersion](ctx, n.c, Request{
		Path:   "/notes/" + url.PathEscape(nota) + "/versions/" + url.PathEscape(version),
		Header: http.Header{"Cache-Control": {"no-store"}},
	})
}
