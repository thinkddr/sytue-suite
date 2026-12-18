// SPDX-License-Identifier: Apache-2.0
package delivery

import (
	"context"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// SMTP is an external plaintext boundary. Admission has already reserved its
// bounded in-memory input; this path stores neither MIME nor its envelope in
// PostgreSQL, legacy shared blobs, notifications or local plaintext files.
//
// El sobre es el mínimo de siempre (id, buzón, tamaño y llegada): el receptor de la
// bóveda saca el resto del MIME. La importación usa el mismo PersistPrivateInbound
// con un sobre más rico (fecha original, marcas y carpeta).
func (in *Inbound) persistPrivateInbound(ctx context.Context, plan store.PrivateInboundPlan, raw []byte) error {
	return in.store.PersistPrivateInbound(ctx, in.privateObjects, plan, model.InboundEnvelope{
		ID:         uuid.NewString(),
		MailboxID:  plan.MailboxID.String(),
		Size:       int64(len(raw)),
		ReceivedAt: plan.ReceivedAt,
	}, raw)
}
