// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El correo importado («Trae tus datos») llega por la misma cola que el que llega
// por SMTP, con un sobre que dice a qué carpeta iba (model.InboundEnvelope.Import).
// El servidor no puede elegirla: no ve las carpetas de la bóveda ni puede crearlas.
// Lo hace aquí el dispositivo que recibe, con la regla del servidor
// (model.PlaceImport): la carpeta de ese papel, la que se llama así o una nueva, y
// si nada de eso, el Archivo o la Entrada.
//
// Lo que se guarda es el sobre recibido con el mailbox_id cambiado por la carpeta
// elegida. Esa elección se toma UNA vez por tarea: la reconciliación compara el
// sobre guardado byte a byte, y si un reintento eligiera otra carpeta (porque entre
// medias alguien renombró la que se creó) la tarea quedaría en conflicto para
// siempre. Por eso, antes de decidir, se adopta lo ya decidido: el sobre del diario
// de esa operación o el del mensaje ya guardado. Solo puede diferir en mailbox_id
// (adoptEnvelope lo comprueba): lo demás es el sobre que selló el servidor.

// importProbe es lo único que hace falta leer de un sobre para colocarlo.
type importProbe struct {
	MailboxID string              `json:"mailbox_id"`
	Import    *model.ImportTarget `json:"import"`
}

// withMailbox es el sobre con otra carpeta. Determinista: el mismo sobre y la
// misma carpeta dan los mismos bytes.
func withMailbox(envelope []byte, mailboxID string) ([]byte, error) {
	return patchField(envelope, "mailbox_id", mailboxID)
}

// adoptEnvelope es el sobre que corresponde a metadata si ya se colocó en
// stored: si es una importación, el de la cola con la carpeta de stored; si no, stored
// mientras solo difiera en lo que decide quien recibe (adoptReceived). Siempre devuelve
// una copia que quien llama puede borrar.
func adoptEnvelope(metadata, stored []byte) ([]byte, error) {
	var probe importProbe
	if json.Unmarshal(metadata, &probe) != nil {
		return nil, ErrRecord
	}
	if probe.Import == nil {
		return adoptReceived(metadata, stored)
	}
	var placed importProbe
	if json.Unmarshal(stored, &placed) != nil || placed.MailboxID == "" {
		return nil, ErrRecord
	}
	return withMailbox(metadata, placed.MailboxID)
}

// placeImport coloca un sobre importado: devuelve nil si no lo es (se guarda tal
// cual) y, si lo es, el sobre con su carpeta y el catálogo en el que ya existe esa
// carpeta si hubo que crearla.
func (r *Repository) placeImport(ctx context.Context, snapshot storage.AtomicCatalogSnapshot, operation, id string, metadata []byte) ([]byte, storage.AtomicCatalogSnapshot, error) {
	var probe importProbe
	if json.Unmarshal(metadata, &probe) != nil {
		return nil, snapshot, ErrRecord
	}
	if probe.Import == nil {
		return nil, snapshot, nil
	}
	if decided, err := r.decidedImport(ctx, snapshot, operation, id); err != nil || decided != nil {
		defer clear(decided)
		if err != nil {
			return nil, snapshot, err
		}
		placed, err := adoptEnvelope(metadata, decided)
		return placed, snapshot, err
	}
	values, err := r.list(ctx, snapshot, "mailbox")
	if err != nil {
		return nil, snapshot, err
	}
	refs := make([]model.MailboxRef, 0, len(values))
	for _, data := range values {
		var box api.Mailbox
		if json.Unmarshal(data, &box) != nil {
			clearDocuments(values)
			return nil, snapshot, ErrRecord
		}
		refs = append(refs, model.MailboxRef{ID: box.ID, Name: box.Name, Role: box.Role, Nested: box.ParentID != nil})
	}
	clearDocuments(values)
	target, create := model.PlaceImport(refs, *probe.Import, validName)
	if create != "" {
		box := api.Mailbox{ID: uuid.NewString(), Name: create}
		if err := r.createMailbox(ctx, snapshot, box); err != nil {
			return nil, snapshot, err
		}
		if snapshot, err = r.cargar(ctx); err != nil {
			return nil, snapshot, err
		}
		target = box.ID
	}
	if target == "" {
		// Sin Archivo ni Entrada en la bóveda: el buzón de sistema que eligió el
		// servidor, que es donde lo habría guardado un receptor de antes.
		target = probe.MailboxID
	}
	placed, err := withMailbox(metadata, target)
	return placed, snapshot, err
}

// decidedImport es el sobre ya colocado de esa operación, si lo hay: el del diario
// (se escribe antes de subir nada) o el del mensaje ya guardado.
func (r *Repository) decidedImport(ctx context.Context, snapshot storage.AtomicCatalogSnapshot, operation, id string) ([]byte, error) {
	owner := r.cfg.Scope.Tenant + "\x00" + r.cfg.Scope.Subject + "\x00mail"
	var work ingestIntent
	found, err := r.cfg.Journal.Read(owner, ingestNamespace, operation, &work)
	if err != nil || found {
		return work.Envelope, err
	}
	raw, err := r.document(ctx, snapshot, "message", id)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	_, document, err := decodeMessage(raw, id)
	if err != nil || document.Operation != operation {
		clear(document.Envelope)
		return nil, err
	}
	return document.Envelope, nil
}
