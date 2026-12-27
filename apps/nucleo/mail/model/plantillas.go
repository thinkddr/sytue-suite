// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"errors"
	"time"
)

// Los topes de las plantillas de respuesta son los del servicio
// (services/mail/internal/domain/template.go): la web y las nativas los comparten.
const (
	TemplateNameMax      = 100
	TemplateBodyMaxBytes = 16 << 10
	TemplatesMax         = 100
)

var (
	// ErrTemplateExists: ya hay una plantilla con ese nombre (sin distinguir mayúsculas).
	ErrTemplateExists = errors.New("mail: reply template already exists")
	// ErrTemplateLimit: la cuenta ya tiene TemplatesMax plantillas.
	ErrTemplateLimit = errors.New("mail: reply template limit reached")
	// ErrInvalidTemplate: nombre vacío, demasiado largo o con controles; cuerpo
	// demasiado largo o no UTF-8.
	ErrInvalidTemplate = errors.New("mail: invalid reply template")
	// ErrTemplateGone: la que se quería cambiar o borrar ya no existe.
	ErrTemplateGone = errors.New("mail: reply template no longer exists")
)

// ReplyTemplate es una plantilla de respuesta: un texto PLANO con nombre.
type ReplyTemplate struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Body      string    `json:"body"`
	UpdatedAt time.Time `json:"updated_at"`
}
