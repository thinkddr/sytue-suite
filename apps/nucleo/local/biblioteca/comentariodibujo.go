// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package biblioteca

import (
	"context"
	"encoding/json"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

var _ api.DocsDibujos = (*Biblioteca)(nil)

// CreateDrawingDocumentComment añade un comentario anclado a un dibujo.
func (b *Biblioteca) CreateDrawingDocumentComment(_ context.Context, id, cuerpo string, a api.AnclaDibujo) (api.DocComment, error) {
	raw, err := json.Marshal(a)
	if err != nil {
		return api.DocComment{}, err
	}
	return b.crearComentario(id, "", cuerpo, raw)
}
