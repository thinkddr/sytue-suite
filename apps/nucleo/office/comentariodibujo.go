// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package office

import (
	"context"
	"encoding/json"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

var _ api.DocsDibujos = (*Repository)(nil)

// CreateDrawingDocumentComment adds a comment anchored to a drawing to document id.
func (r *Repository) CreateDrawingDocumentComment(ctx context.Context, id, cuerpo string, a api.AnclaDibujo) (api.DocComment, error) {
	anchor, err := json.Marshal(a)
	if err != nil {
		return api.DocComment{}, err
	}
	return r.createComment(ctx, id, "", cuerpo, anchor)
}
