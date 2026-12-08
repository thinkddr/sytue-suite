// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// RetainedOutbound retains the exact historical delivery state. Only a held,
// never-attempted item may be prepared for delivery after fresh SMTP consent.
// Sending/uncertain/failed/sent items remain exportable; none is auto-retried.
type RetainedOutbound struct {
	Source     storage.StreamSourceRow `json:"source"`
	Operation  string                  `json:"operation"`
	From       string                  `json:"from"`
	Recipients []string                `json:"recipients"`
	// Subject es el asunto del MIME retenido. Sin él, «Del servidor, sin enviar» era
	// una lista de destinatarios y la persona no sabía cuál iba a enviar. Vacío si la
	// cabecera del MIME no se puede leer: la lista no falla por un asunto.
	Subject   string    `json:"subject"`
	State     string    `json:"state"`
	Hold      string    `json:"hold"`
	ReleaseAt time.Time `json:"release_at"`
	Eligible  bool      `json:"eligible"`
	// Preparado: ya se pidió enviarlo, desde aquí o desde otro dispositivo, y lo que se
	// vea de él está en «Programados», en «Enviados» o en «No saldrán», no en lo
	// retenido. Lo dice la fila o el recibo de este dispositivo, el mensaje o el
	// trabajo de su operación en el catálogo (lo pidió cualquier dispositivo de esta
	// bóveda), o un recibo del relevo (lo pidió otro catálogo, como una bóveda que se
	// vació).
	Preparado bool `json:"prepared"`
	// SinConfirmar: se podría enviar, pero el relevo no contestó y no se sabe si otro
	// dispositivo ya lo pidió. «Enviar» lo vuelve a preguntar; el aviso al cargar no lo
	// cuenta.
	SinConfirmar bool `json:"unconfirmed,omitempty"`
}
type retainedOutboundMetadata struct {
	ID         string    `json:"id"`
	From       string    `json:"mail_from"`
	Recipients []string  `json:"recipients"`
	State      string    `json:"state"`
	Hold       string    `json:"hold"`
	Attempts   *int      `json:"attempts"`
	ReleaseAt  time.Time `json:"next_retry_at"`
}

func (r *Repository) retainedOutboundOperation(id string) string {
	// UUIDv8 from SHA-256: a stable operation across devices, not key material.
	input, _ := json.Marshal([]string{"mail-retained-outbound-v1", r.cfg.Scope.Tenant, r.cfg.Scope.Subject, r.cfg.MigrationState.Epoch, id})
	sum := sha256.Sum256(input)
	clear(input)
	var operation uuid.UUID
	copy(operation[:], sum[:16])
	operation[6] = operation[6]&0x0f | 0x80
	operation[8] = operation[8]&0x3f | 0x80
	return operation.String()
}

// retainedOutboundOf lee los metadatos de un envío retenido dentro de r.run, con el
// catálogo s: verifyArchive comprueba tamaño y SHA-256 del documento. Antes cada fila
// abría su fuente con OpenRetainedSource, que coge el repositorio y recorre el recibo
// entero para encontrarla: con miles de envíos, miles de pasadas en cada carga.
func (r *Repository) retainedOutboundOf(ctx context.Context, s storage.AtomicCatalogSnapshot, item ImportedSource) (RetainedOutbound, error) {
	row := item.Source
	value := RetainedOutbound{Source: row, Operation: r.retainedOutboundOperation(row.ID)}
	if row.Kind != "outbound" || row.Validate() != nil || row.Size > 1<<20 {
		return value, ErrRecord
	}
	raw, err := r.verifyArchive(ctx, s, row, item.Archive)
	defer clear(raw)
	if err != nil {
		return value, err
	}
	var metadata retainedOutboundMetadata
	if json.Unmarshal(raw, &metadata) != nil || metadata.ID != row.ID {
		return value, ErrRecord
	}
	value.From, value.Recipients, value.State, value.Hold, value.ReleaseAt = metadata.From, metadata.Recipients, metadata.State, metadata.Hold, metadata.ReleaseAt
	// Reuse the pure immutable submission validator for envelope syntax. This does
	// not persist, submit, or grant consent to any operation.
	envelope := model.Submission{Operation: value.Operation, Epoch: r.cfg.MigrationState.Epoch, From: value.From, Recipients: value.Recipients, Consent: model.SMTPConsent}
	value.Eligible = value.State == "queued" && (value.Hold == "scheduled" || value.Hold == "undo") && metadata.Attempts != nil && *metadata.Attempts == 0 && !value.ReleaseAt.IsZero() && envelope.Validate() == nil
	return value, nil
}

// retainedFinal: el servidor ya había terminado con él al traspasar. La fuente
// retenida trae la tabla outbound ENTERA de la cuenta (services/mail,
// privateMailCaptureSQL): lo enviado se queda con state='sent', lo rebotado con
// 'bounced' y lo cancelado con 'cancelled'. Eso es historia, no algo que se quedó en
// la cola; antes se enseñaba para siempre como «No salió.» o «Puede que haya salido»,
// también un rebote de hace años o algo que la persona canceló.
func retainedFinal(state string) bool {
	return state == "sent" || state == "bounced" || state == "cancelled"
}

// retainedOutboundRows son las filas de los envíos retenidos y las de sus MIME, por
// id, leídas del recibo en UNA pasada del catálogo.
//
// Un recibo v1 (de un traspaso anterior a las fuentes retenidas) no tiene ninguna: la
// lista es vacía, no un error. Antes era ErrNotReady, y «Programados» lo habría
// enseñado como un fallo de algo que no existe.
func (r *Repository) retainedOutboundRows(parent context.Context) ([]storage.StreamSourceRow, map[string]storage.StreamSourceRow, error) {
	var outbound []storage.StreamSourceRow
	mime := map[string]storage.StreamSourceRow{}
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		receipt, ok, err := r.retainedReceiptV2(ctx, s)
		if err != nil || !ok {
			return err
		}
		for _, item := range receipt.Sources {
			switch item.Source.Kind {
			case "outbound":
				outbound = append(outbound, item.Source)
			case "mime_outbound":
				mime[item.Source.ID] = item.Source
			}
		}
		return nil
	})
	return outbound, mime, err
}

// retainedReceiptV2 es el recibo comprobado; sin ok si es v1, que no tiene fuentes
// retenidas.
func (r *Repository) retainedReceiptV2(ctx context.Context, s storage.AtomicCatalogSnapshot) (ImportReceipt, bool, error) {
	receipt, err := r.loadImportReceipt(ctx, s)
	if err != nil || receipt.Kind != migrationKindV2 {
		return ImportReceipt{}, false, err
	}
	if err := r.checkRetainedReceipt(receipt); err != nil {
		return ImportReceipt{}, false, err
	}
	return receipt, true, nil
}

// retenidosIndiceNamespace es una caché del dispositivo: los envíos retenidos que
// el servidor no había terminado, con su asunto. La fuente retenida no cambia en una
// época, así que se calcula una vez (por sesión en la web, que borra la base al
// salir) y no en cada carga de Mail, que es cuando se pide para el aviso. No es
// trabajo pendiente: si falta o no cuadra, se calcula otra vez.
const (
	retenidosIndiceNamespace = "mail-private-retained-index-v1"
	retenidosIndiceID        = "pendientes"
)

type indiceRetenidos struct {
	Version int                `json:"v"`
	Clave   string             `json:"clave"`
	Filas   []RetainedOutbound `json:"filas"`
}

// claveRetenidos ata el índice a la época, al ámbito y a las filas exactas de la
// fuente retenida: si cualquiera cambia, el índice no vale.
func (r *Repository) claveRetenidos(receipt ImportReceipt) string {
	parts := []string{"mail-retained-index-v1", r.cfg.Scope.Tenant, r.cfg.Scope.Subject, r.cfg.MigrationState.Epoch}
	for _, item := range receipt.Sources {
		if row := item.Source; row.Kind == "outbound" || row.Kind == "mime_outbound" {
			parts = append(parts, row.Kind, row.ID, row.SHA256, strconv.FormatInt(row.Size, 10))
		}
	}
	input, _ := json.Marshal(parts)
	return digest(input)
}

func (r *Repository) indiceRetenidos(clave string) ([]RetainedOutbound, bool) {
	var indice indiceRetenidos
	found, err := r.cfg.Journal.Read(r.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID, &indice)
	if err != nil || !found || indice.Version != 1 || indice.Clave != clave {
		return nil, false
	}
	return indice.Filas, true
}

// retenidosPendientes son los envíos retenidos que el servidor no había terminado,
// con su asunto, y las operaciones que ya tienen su mensaje o su trabajo en el
// catálogo. Una sola pasada por el repositorio; los asuntos se leen fuera de ella
// (OpenRetainedSource lo coge), solo de las filas que se van a enseñar y solo cuando
// el índice no está.
func (r *Repository) retenidosPendientes(parent context.Context) ([]RetainedOutbound, map[string]bool, error) {
	var filas []RetainedOutbound
	var mime map[string]storage.StreamSourceRow
	var pedidas map[string]bool
	clave, cacheada := "", false
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		receipt, ok, err := r.retainedReceiptV2(ctx, s)
		if err != nil || !ok {
			return err
		}
		clave = r.claveRetenidos(receipt)
		filas, cacheada = r.indiceRetenidos(clave)
		if !cacheada {
			if filas, mime, err = r.retenidosDelRecibo(ctx, s, receipt); err != nil {
				return err
			}
		}
		pedidas = pedidasEnElCatalogo(s, filas)
		return nil
	})
	if err != nil || cacheada || clave == "" {
		return filas, pedidas, err
	}
	for i := range filas {
		if pair, found := mime[filas[i].Source.ID]; found {
			filas[i].Subject = r.retainedSubject(parent, pair)
		}
	}
	// Si no se puede guardar, la próxima vez se calcula otra vez: no es un fallo.
	_ = r.cfg.Journal.Write(r.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID, indiceRetenidos{Version: 1, Clave: clave, Filas: filas})
	return filas, pedidas, nil
}

// retenidosDelRecibo son los envíos del recibo que el servidor no había terminado,
// sin asunto todavía, y las filas de los MIME por id.
func (r *Repository) retenidosDelRecibo(ctx context.Context, s storage.AtomicCatalogSnapshot, receipt ImportReceipt) ([]RetainedOutbound, map[string]storage.StreamSourceRow, error) {
	var filas []RetainedOutbound
	mime := map[string]storage.StreamSourceRow{}
	for _, item := range receipt.Sources {
		switch item.Source.Kind {
		case "outbound":
			value, err := r.retainedOutboundOf(ctx, s, item)
			if err != nil {
				return nil, nil, err
			}
			if !retainedFinal(value.State) {
				filas = append(filas, value)
			}
		case "mime_outbound":
			mime[item.Source.ID] = item.Source
		}
	}
	return filas, mime, nil
}

// pedidasEnElCatalogo son las operaciones que ya tienen su mensaje o su trabajo en
// el catálogo: otro dispositivo de esta bóveda las pidió, y en este no queda nada.
func pedidasEnElCatalogo(s storage.AtomicCatalogSnapshot, filas []RetainedOutbound) map[string]bool {
	objetos := map[string]string{}
	for _, fila := range filas {
		objetos[objectID("message", OutboundMessageID(fila.Operation))] = fila.Operation
		objetos[objectID("outbound", fila.Operation)] = fila.Operation
	}
	pedidas := map[string]bool{}
	for _, version := range s.Heads {
		if op, ok := objetos[version.ObjectID]; ok {
			pedidas[op] = true
		}
	}
	return pedidas
}

// retainedSubject es el asunto del MIME retenido, o vacío si su cabecera no se puede
// leer. Solo se lee la cabecera (eml.LeerCabecera): antes se recorría el MIME entero,
// adjuntos incluidos, para sacar una línea.
func (r *Repository) retainedSubject(ctx context.Context, row storage.StreamSourceRow) string {
	limit := r.messageLimit()
	if limit <= 0 || row.Size > limit {
		return ""
	}
	reader, err := r.OpenRetainedSource(ctx, row)
	if err != nil {
		return ""
	}
	defer func() { _ = reader.Close() }()
	message, err := eml.LeerCabecera(ctx, reader)
	if err != nil {
		return ""
	}
	return message.Asunto
}

// retainedPrepared dice si la operación ya tiene fila en el diario de envíos o recibo
// en este dispositivo.
func (r *Repository) retainedPrepared(operation string) (bool, error) {
	for _, namespace := range []string{outboundNamespace, outboundReceipts} {
		var raw json.RawMessage
		found, err := r.cfg.Journal.Read(r.outboundOwner(), namespace, operation, &raw)
		clear(raw)
		if err != nil || found {
			return found, err
		}
	}
	return false, nil
}

// retenidosQuitadosNamespace guarda lo que la persona quitó de la lista
// (DescartarRetenido). Se conserva al cerrar sesión en el nativo
// (storage.PrivateStagingNamespaces) y, en la web, se va con la base entera.
const retenidosQuitadosNamespace = storage.MailRetainedDismissedNamespace

func (r *Repository) retenidoQuitado(id string) (bool, error) {
	var raw json.RawMessage
	found, err := r.cfg.Journal.Read(r.outboundOwner(), retenidosQuitadosNamespace, id, &raw)
	clear(raw)
	return found, err
}

// RetainedOutbounds son los envíos que estaban en la cola del servidor al traspasar
// y que el servidor no había terminado (retainedFinal), menos los que la persona
// quitó de la lista. «Del servidor, sin enviar» los enseña, y el aviso al cargar
// Mail cuenta los que piden una decisión.
//
// De lo que se podría enviar se pregunta al relevo si alguien ya lo pidió: la
// operación es la misma en todos los dispositivos, y lo pedido desde otro no deja
// nada en este. Antes la lista solo miraba este dispositivo: lo enviado desde otro
// seguía con «Enviar» y con el aviso en cada carga, y al pulsar, «ya está pedido»,
// para volver a salir en la carga siguiente.
func (r *Repository) RetainedOutbounds(ctx context.Context) ([]RetainedOutbound, error) {
	filas, pedidas, err := r.retenidosPendientes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RetainedOutbound, 0, len(filas))
	for _, fila := range filas {
		quitado, err := r.retenidoQuitado(fila.Source.ID)
		if err != nil {
			return nil, err
		}
		if quitado {
			continue
		}
		fila.Preparado = pedidas[fila.Operation]
		if !fila.Preparado {
			if fila.Preparado, err = r.retainedPrepared(fila.Operation); err != nil {
				return nil, err
			}
		}
		out = append(out, fila)
	}
	r.retenidosEnElRelevo(ctx, out)
	return out, nil
}

// retenidosEnElRelevo marca como Preparado lo que el relevo ya conoce (cualquier
// recibo: se pidió, salió o se canceló, y no se puede pedir otra vez) y como
// SinConfirmar lo que no se le pudo preguntar. Si el relevo no contesta a uno, no se
// le pregunta por los demás: la lista no espera a un relevo caído más de una vez.
func (r *Repository) retenidosEnElRelevo(ctx context.Context, filas []RetainedOutbound) {
	var preguntar []int
	for i := range filas {
		if filas[i].Eligible && !filas[i].Preparado {
			preguntar = append(preguntar, i)
		}
	}
	if len(preguntar) == 0 {
		return
	}
	sinRelevo := r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil || r.cfg.AuthorizeSubmission(ctx) != nil
	for _, i := range preguntar {
		if sinRelevo {
			filas[i].SinConfirmar = true
			continue
		}
		_, err := r.reciboDelRelevo(ctx, filas[i].Operation)
		switch {
		case err == nil:
			filas[i].Preparado = true
		case clasificarRelevo(err) != relevoNoEncontrado:
			filas[i].SinConfirmar = true
			sinRelevo = true
		}
	}
}

// DescartarRetenido quita un envío retenido de «Del servidor, sin enviar» en este
// dispositivo, porque la persona no lo quiere enviar. No toca el servidor ni el
// relevo: el original sigue en la fuente retenida, y en otro dispositivo, o en la
// web tras cerrar sesión, vuelve a salir hasta que se quite allí. Sin esto, lo que
// no se quería enviar solo dejaba de avisar enviándolo.
func (r *Repository) DescartarRetenido(ctx context.Context, id string) error {
	rows, _, err := r.retainedOutboundRows(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(rows, func(row storage.StreamSourceRow) bool { return row.ID == id }) {
		return ErrNotFound
	}
	return r.cfg.Journal.Write(r.outboundOwner(), retenidosQuitadosNamespace, id, struct {
		Version int `json:"v"`
	}{1})
}

// retainedOutboundPair es un envío retenido y la fila de su MIME, en una pasada.
func (r *Repository) retainedOutboundPair(parent context.Context, id string) (RetainedOutbound, storage.StreamSourceRow, error) {
	var value RetainedOutbound
	var pair storage.StreamSourceRow
	var item *ImportedSource
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		receipt, ok, err := r.retainedReceiptV2(ctx, s)
		if err != nil || !ok {
			return err
		}
		for i := range receipt.Sources {
			source := receipt.Sources[i].Source
			if source.ID != id {
				continue
			}
			switch source.Kind {
			case "outbound":
				item = &receipt.Sources[i]
			case "mime_outbound":
				pair = source
			}
		}
		if item == nil || pair.Kind == "" {
			item = nil
			return nil
		}
		value, err = r.retainedOutboundOf(ctx, s, *item)
		return err
	})
	if err == nil && item == nil {
		err = ErrNotFound
	}
	return value, pair, err
}

// retenidoYaPedido es ErrSubmissionStarted con un motivo fijo (paquete fallo): la web
// no recibe el error, solo `crypto_rejected` y el motivo, y sin él no distinguía «ya
// está programado o ya salió» de «no se pudo enviar». Registrarlo con fallo.Conocido
// tocaría a quien sirve el módulo, y lo diría también de los envíos normales, que no
// tienen nada que ver. El centinela sigue en la cadena: errors.Is lo encuentra.
type retenidoYaPedido struct{}

func (retenidoYaPedido) Error() string         { return model.ErrSubmissionStarted.Error() }
func (retenidoYaPedido) Unwrap() error         { return model.ErrSubmissionStarted }
func (retenidoYaPedido) MotivoFallo() []string { return []string{"envio_empezado"} }

// retainedNotStarted: sin fila propia de su operación, antes de preparar se pregunta
// al relevo. La operación es la misma en todos los dispositivos
// (retainedOutboundOperation), y otro pudo enviarlo ya: su fila está en SU diario, no
// en este. Un 404 es que nadie lo ha pedido, y se prepara. Cualquier recibo, que ya se
// pidió: no se prepara otra vez (retenidoYaPedido, «ya está programado o ya
// salió»). Sin red o sin sesión, el error tal cual: no se sabe, y no se envía a ciegas.
//
// Con fila propia sigue como antes: PrepareOutbound repite la misma preparación, y la
// web puede confirmar lo que se cortó entre preparar y confirmar.
func (r *Repository) retainedNotStarted(ctx context.Context, operation string) error {
	var raw json.RawMessage
	found, err := r.cfg.Journal.Read(r.outboundOwner(), outboundNamespace, operation, &raw)
	clear(raw)
	if err != nil || found {
		return err
	}
	found, err = r.cfg.Journal.Read(r.outboundOwner(), outboundReceipts, operation, &raw)
	clear(raw)
	if err != nil {
		return err
	}
	if found {
		return retenidoYaPedido{}
	}
	if r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil {
		return ErrNotReady
	}
	if err := r.cfg.AuthorizeSubmission(ctx); err != nil {
		return err
	}
	_, err = r.reciboDelRelevo(ctx, operation)
	switch {
	case err == nil:
		return retenidoYaPedido{}
	case clasificarRelevo(err) == relevoNoEncontrado:
		return nil
	default:
		return err
	}
}

// PrepareRetainedOutbound is an explicit new consent action. It preserves the
// original RFC822 bytes and release instant; its stable operation prevents a
// second logical delivery after reload or adoption by a different device.
func (r *Repository) PrepareRetainedOutbound(ctx context.Context, id, consent string) (api.MailOutgoingAttempt, error) {
	var attempt api.MailOutgoingAttempt
	if consent != model.SMTPConsent {
		return attempt, model.ErrSubmission
	}
	value, mime, err := r.retainedOutboundPair(ctx, id)
	if err != nil {
		return attempt, err
	}
	if !value.Eligible {
		return attempt, model.ErrSubmissionStarted
	}
	if mime.Size > r.messageLimit() {
		return attempt, api.ErrMailTooLarge
	}
	if err := r.retainedNotStarted(ctx, value.Operation); err != nil {
		return attempt, err
	}
	reader, err := r.OpenRetainedSource(ctx, mime)
	if err != nil {
		return attempt, err
	}
	raw, err := io.ReadAll(reader)
	closeErr := reader.Close()
	defer clear(raw)
	if err != nil {
		return attempt, err
	}
	if closeErr != nil {
		return attempt, closeErr
	}
	return r.PrepareOutbound(ctx, api.MailOutgoing{Operation: value.Operation, From: value.From, Recipients: value.Recipients, MIME: raw, Consent: consent, ReleaseAt: value.ReleaseAt})
}
