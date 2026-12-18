// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"

	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type servidorPropioStore interface {
	ServerItems(context.Context) ([]store.ServerItem, error)
}

// ServerItems es «Lo que sigue en el servidor» de quien llama (ADR 0091, D7): lo
// compartido, lo que llegó después de empezar la bóveda y lo capturado que cambió.
// Es de solo lectura; dejar de compartir va por RevokeShare, que la valla deja
// pasar siempre.
func (s *Service) ServerItems(ctx context.Context) ([]store.ServerItem, error) {
	source, ok := s.store.(servidorPropioStore)
	if !ok {
		return nil, domain.ErrNotFound
	}
	return source.ServerItems(ctx)
}
