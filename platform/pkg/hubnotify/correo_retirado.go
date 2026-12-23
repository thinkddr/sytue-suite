// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hubnotify

import (
	"context"
	"errors"
	"strings"
	"time"
)

// EventoCorreoRetirado es el tipo del evento que Sytue Mail deja en su bandeja de
// salida al retirar la copia antigua del correo de una persona, ya importada en su
// bóveda. Lleva la organización y la persona, y nada del correo.
const EventoCorreoRetirado = "mail.private_source.retired"

// CorreoRetirado pide al Hub que borre los avisos «Nuevo correo de X» de esa persona en
// esa organización anteriores a `cuando`: guardan en claro el remitente y el asunto.
//
// `cuando` es la fecha del evento, no la de la entrega: repetido o tarde, no se lleva
// los avisos de un correo que haya llegado después. Un error hay que reintentarlo.
func (c *Client) CorreoRetirado(ctx context.Context, tenant, subject string, cuando time.Time) error {
	if c == nil {
		return nil
	}
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(subject) == "" || cuando.IsZero() {
		return errors.New("hubnotify: tenant, subject y fecha son obligatorios")
	}
	return c.post(ctx, "/internal/notifications/mail-retired", map[string]any{
		"tenant": tenant, "subject": subject, "at": cuando,
	})
}
