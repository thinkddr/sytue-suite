// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

const (
	outboundNamespace = storage.MailOutboundNamespace
	outboundStage     = storage.MailOutboundStagingNamespace
	// Completed ACKs are encrypted local receipts, not pending operations.
	outboundReceipts = storage.MailOutboundReceiptNamespace
)

var _ api.PrivateMailOutbound = (*Repository)(nil)

type outboundIntent struct {
	Version      int                      `json:"v"`
	Attempt      api.MailOutgoingAttempt  `json:"attempt"`
	Input        model.Submission         `json:"input"`
	DraftID      string                   `json:"draft_id,omitempty"`
	Message      api.MailMessage          `json:"message"`
	Envelope     []byte                   `json:"envelope"`
	SentMailbox  string                   `json:"sent_mailbox"`
	DraftMailbox string                   `json:"draft_mailbox"`
	Size         int64                    `json:"size"`
	SHA256       string                   `json:"sha256"`
	Fingerprint  string                   `json:"fingerprint"`
	Source       *offline.StagedFile      `json:"source,omitempty"`
	ReleaseAt    time.Time                `json:"release_at"`
	Published    bool                     `json:"published,omitempty"`
	Attempted    bool                     `json:"attempted,omitempty"`
	Canceled     bool                     `json:"canceled,omitempty"`
	Receipt      *model.SubmissionReceipt `json:"receipt,omitempty"`
	MIME         storage.Reference        `json:"mime"`
	Nonce        []byte                   `json:"nonce,omitempty"`
	Shared       bool                     `json:"shared,omitempty"`
	Proposal     *outboundProposal        `json:"proposal,omitempty"`
	// Destino es el de publicación de la bóveda que creó la fila (Config.DestinoPropio).
	// Una fila con el destino propio no se cancela nunca como de otro catálogo. Se
	// llama `destino` y NO `target`: retirarTrabajoAjeno (mail/application) borra sin
	// registro toda intención cuyo `target` es ajeno, y esta fila tiene que pasar por
	// el relevo antes de irse. Las versiones viejas lo ignoran al leer, y al reescribir
	// la fila lo pierden: por eso la guarda de verdad son las cabezas del catálogo.
	Destino *storage.PublicationTarget `json:"destino,omitempty"`
}

func (r *Repository) validOutgoing(attempt api.MailOutgoingAttempt) bool {
	return r.outgoingHere(attempt) && canonicalDraftUUID(attempt.Operation)
}

// outgoingHere: el envío es de este ámbito y de la época con la que se abrió el
// repositorio. Lo que no lo es no sale nunca de aquí (EnvioAjeno).
func (r *Repository) outgoingHere(attempt api.MailOutgoingAttempt) bool {
	return attempt.Scope == r.cfg.Scope && attempt.Epoch == r.cfg.MigrationState.Epoch
}

// EnvioAjeno dice si la fila `raw` del diario de envíos, guardada con el id `id`,
// es una intención bien formada de OTRO ámbito o de OTRA época que este
// repositorio. Ninguna de esas sale nunca de aquí: CommitOutbound la rechaza con
// validOutgoing, y PendingOutbound la salta. Lo que no se entiende o está mal
// formado (sin época, con otro id) no es ajeno, es una fila que no vale: no se
// sabe de quién es, y no se retira.
//
// Decir que es ajena no basta para borrarla: quien la retira tiene que saber
// además que ningún otro cliente puede enviarla (la bóveda con su autoridad,
// mail/application.retirarEnviosAjenos).
func (r *Repository) EnvioAjeno(id string, raw []byte) bool {
	var work struct {
		Attempt api.MailOutgoingAttempt `json:"attempt"`
	}
	if json.Unmarshal(raw, &work) != nil {
		return false
	}
	attempt := work.Attempt
	return attempt.Operation == id && canonicalDraftUUID(id) && attempt.Scope.Valid() && storage.MigrationEpoch(attempt.Epoch) && !r.outgoingHere(attempt)
}

func (r *Repository) outboundOwner() string { return r.draftRevisionOwner() }
func (r *Repository) validateOutbound(work outboundIntent) error {
	if work.Version != 1 || !r.validOutgoing(work.Attempt) || work.Input.Validate() != nil || work.Input.Operation != work.Attempt.Operation || work.Input.Epoch != work.Attempt.Epoch || work.Size <= 0 || work.Size > r.messageLimit() || !storage.Identifier(work.Message.ID) || !storage.Identifier(work.SentMailbox) || !storage.Identifier(work.DraftMailbox) {
		return ErrRecord
	}
	if work.Source != nil && (work.Source.SHA256 != work.SHA256 || work.Source.SizeBytes != work.Size) {
		return ErrRecord
	}
	descriptor := storage.StreamSourceRow{Kind: "mime_message", ID: work.Message.ID, Size: work.Size, SHA256: work.SHA256}
	fingerprint, fpErr := work.Input.FingerprintSHA256(work.SHA256)
	if descriptor.Validate() != nil || fpErr != nil || fingerprint != work.Fingerprint {
		return ErrRecord
	}
	if work.Receipt != nil && validateImmutableSubmissionReceipt(&work, *work.Receipt) != nil {
		return ErrRecord
	}
	return nil
}

// PrepareOutbound captures one immutable message before any external delivery.
// Consent is scoped to this operation and is retained inside the encrypted WAL.
func (r *Repository) PrepareOutbound(parent context.Context, input api.MailOutgoing) (api.MailOutgoingAttempt, error) {
	attempt := api.MailOutgoingAttempt{Scope: r.cfg.Scope, Epoch: r.cfg.MigrationState.Epoch, Operation: input.Operation}
	if !r.validOutgoing(attempt) || len(input.MIME) == 0 || int64(len(input.MIME)) > r.messageLimit() || r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil {
		return attempt, ErrRecord
	}
	raw := bytes.Clone(input.MIME)
	defer clear(raw)
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		return r.cfg.Journal.Exclusive(ctx, r.outboundOwner(), outboundNamespace, input.Operation, func() error {
			return r.prepareOutboundLocked(ctx, s, attempt, input, raw)
		})
	})
	return attempt, err
}

func (r *Repository) prepareOutboundLocked(ctx context.Context, s storage.AtomicCatalogSnapshot, attempt api.MailOutgoingAttempt, input api.MailOutgoing, raw []byte) error {
	var work outboundIntent
	found, err := r.cfg.Journal.Read(r.outboundOwner(), outboundNamespace, input.Operation, &work)
	if err != nil {
		return err
	}
	defer clear(work.Envelope)
	if found {
		candidate := model.Submission{Operation: input.Operation, Epoch: attempt.Epoch, From: input.From, Recipients: input.Recipients, Consent: input.Consent}
		if candidate.From == "" {
			candidate.From = work.Input.From
		}
		fingerprint, err := candidate.Fingerprint(raw)
		if err != nil || fingerprint != work.Fingerprint || input.DraftID != work.DraftID || !input.ReleaseAt.Equal(work.ReleaseAt) {
			return ErrConflict
		}
	} else {
		s, err = r.ensureOutboundMailboxes(ctx, s)
		if err != nil {
			return err
		}
		work, err = r.prepareOutgoing(ctx, s, attempt, input, raw)
		if err != nil {
			return err
		}
		if err := r.cfg.Journal.Write(r.outboundOwner(), outboundNamespace, input.Operation, work); err != nil {
			return err
		}
	}
	if err := r.validateOutbound(work); err != nil {
		return err
	}
	if work.Source != nil {
		return nil
	}
	// Desde aquí la intención está en el diario sin el mensaje. Si guardarlo falla, no
	// se puede quedar así: sin fuente nadie la puede enviar (publishQueueOutbound la
	// pide), cancelarla pedía al relevo un recibo que no hay, porque nunca llegó a él, y
	// el trabajador la reintentaba sin fin. Se descarta (descartarSinFuente), que no
	// pierde nada: el mensaje solo estaba en estos bytes, que siguen en el redactor con
	// su borrador, y reintentar con lo mismo la vuelve a preparar entera.
	staged, err := r.cfg.Journal.StageFile(ctx, r.outboundOwner(), outboundStage, bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return r.descartarSinFuente(&work, err)
	}
	if staged.SHA256 != work.SHA256 || staged.SizeBytes != work.Size {
		return r.descartarSinFuente(&work, ErrRecord, staged)
	}
	work.Source = &staged
	if err := r.cfg.Journal.Write(r.outboundOwner(), outboundNamespace, input.Operation, work); err != nil {
		work.Source = nil
		return r.descartarSinFuente(&work, err, staged)
	}
	return nil
}

// sinFuente: la intención no tiene el mensaje y nunca ha salido del diario de este
// dispositivo. Sin fuente no se publicó en la cola del catálogo (publishQueueOutbound
// la pide antes de nada), así que ni el catálogo, ni el relevo, ni el servidor de
// envío saben de ella: no hay nada que cancelar fuera, y nadie la puede enviar. Solo
// la deja así un preparar que falló al guardar el mensaje.
func (w *outboundIntent) sinFuente() bool {
	return w.Source == nil && !w.Published && !w.Shared && !w.Attempted && !w.Canceled && w.Receipt == nil && w.Proposal == nil && w.Input.Generation == 0 && !w.MIME.Valid()
}

// descartarSinFuente quita del diario la intención de work si se quedó sin fuente
// (sinFuente) y devuelve causa, con lo que fallara al quitarla. Una que ya salió de
// aquí no se toca. El mensaje ya guardado de un intento que no llegó a apuntarse
// (staged) se borra solo si la intención se quitó: si quitarla falló, puede ser la
// que lo apunta.
func (r *Repository) descartarSinFuente(work *outboundIntent, causa error, staged ...offline.StagedFile) error {
	if !work.sinFuente() {
		return causa
	}
	owner := r.outboundOwner()
	if err := r.cfg.Journal.Delete(owner, outboundNamespace, work.Attempt.Operation); err != nil {
		return errors.Join(causa, err)
	}
	for _, file := range staged {
		if err := r.cfg.Journal.DeleteStagedFile(owner, outboundStage, file); err != nil {
			return errors.Join(causa, err)
		}
	}
	return causa
}

// OutboundMessageID es el mensaje de un envío: el que se ve en «Programados» mientras
// espera su hora y el que vuelve a Borradores, entero, si se cancela. «Deshacer» de la
// web reabre ese borrador (`scheduled.cancel` lo devuelve) en vez de una copia de texto
// sin adjuntos que, al volver a enviarla, saldría sin ellos.
func OutboundMessageID(operation string) string { return api.MailOutboundMessageID(operation) }

func (r *Repository) prepareOutgoing(ctx context.Context, s storage.AtomicCatalogSnapshot, attempt api.MailOutgoingAttempt, input api.MailOutgoing, raw []byte) (outboundIntent, error) {
	var work outboundIntent
	draft, err := r.prepareDraftFromRaw(ctx, s, OutboundMessageID(input.Operation), input.From, raw)
	if err != nil {
		return work, err
	}
	defer clear(draft.envelope)
	scheduled, err := r.roleMailbox(ctx, s, "scheduled")
	if err != nil {
		return work, err
	}
	sent, err := r.roleMailbox(ctx, s, "sent")
	if err != nil {
		return work, err
	}
	drafts, err := r.roleMailbox(ctx, s, "drafts")
	if err != nil {
		return work, err
	}
	message := draft.message
	message.MailboxID = scheduled
	message.Keywords = []string{api.MailFlagSeen}
	envelope, err := draftEnvelope(message)
	if err != nil {
		return work, err
	}
	submission := model.Submission{Operation: input.Operation, Epoch: attempt.Epoch, From: message.From, Recipients: input.Recipients, Consent: input.Consent}
	fingerprint, err := submission.Fingerprint(raw)
	if err != nil {
		clear(envelope)
		return work, err
	}
	return outboundIntent{Version: 1, Attempt: attempt, Input: submission, DraftID: input.DraftID, Message: message, Envelope: envelope, SentMailbox: sent, DraftMailbox: drafts, Size: int64(len(raw)), SHA256: digest(raw), Fingerprint: fingerprint, ReleaseAt: input.ReleaseAt, Destino: r.destinoPropio()}, nil
}

func (r *Repository) loadOutbound(operation string) (outboundIntent, error) {
	var work outboundIntent
	found, err := r.cfg.Journal.Read(r.outboundOwner(), outboundNamespace, operation, &work)
	if found && err != nil {
		// Se leyó y no se entiende: es una fila que no vale, como la que no pasa
		// validateOutbound, y no un fallo del diario.
		clear(work.Envelope)
		return outboundIntent{}, ErrRecord
	}
	if err != nil {
		return work, err
	}
	if !found {
		return work, ErrNotFound
	}
	return work, r.validateOutbound(work)
}

// decodeOutbound es la intención de una fila del diario solo si vale en este
// repositorio: se entiende, es la de su id y pasa validateOutbound.
func (r *Repository) decodeOutbound(id string, raw []byte) (outboundIntent, bool) {
	var work outboundIntent
	if json.Unmarshal(raw, &work) != nil || work.Attempt.Operation != id || r.validateOutbound(work) != nil {
		clear(work.Envelope)
		return outboundIntent{}, false
	}
	return work, true
}

// recorrerEnvios llama a fn con cada intención del diario que vale y devuelve las
// filas de las que no. Una que no vale no detiene a las demás: antes, una sola
// (una de otra época o de otro ámbito, que en la web puede estar en el diario
// que comparten el Mail de Matrix y el de la bóveda, o una que no se entiende)
// hacía fallar la lista entera, y el trabajador no enviaba nada, en cada paso y
// sin decirlo. Saltarla no es aceptarla: no se le da a fn, así que ni se envía
// ni se enseña como programada; tampoco se borra.
//
// Las que valen pero son de otro catálogo (outbound_otro_catalogo.go) tampoco se
// le dan a fn: no salen desde aquí, se cancelan en el relevo. Se devuelven aparte,
// sin sobre, para que EnviosSaltados las enseñe mientras no se han podido cancelar.
func (r *Repository) recorrerEnvios(ctx context.Context, s storage.AtomicCatalogSnapshot, fn func(outboundIntent)) ([]offline.Record, []outboundIntent, error) {
	rows, err := r.cfg.Journal.List(r.outboundOwner(), outboundNamespace)
	if err != nil {
		return nil, nil, err
	}
	vistas := &ajenas{r: r, s: s}
	var saltados []offline.Record
	var ajenos []outboundIntent
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		work, ok := r.decodeOutbound(row.ID, row.Value)
		if !ok {
			saltados = append(saltados, row)
			continue
		}
		if vistas.es(work) {
			clear(work.Envelope)
			work.Envelope = nil
			ajenos = append(ajenos, work)
			continue
		}
		fn(work)
		clear(work.Envelope)
	}
	return saltados, ajenos, nil
}

// EnviosSaltados son los envíos que no salen desde aquí, con lo que se puede leer de
// ellos (`outbound.skipped`, «No saldrán» en Programados):
//   - los que se retiraron y dejaron registro (outbound_otro_catalogo.go):
//     cancelados en el relevo al traspasar o al vaciar la bóveda («traspaso»), que
//     pudieron salir antes («dudoso»), o que salieron desde otro dispositivo antes
//     de poder cancelarlos («salió»). La persona los quita cuando quiera;
//   - los de otro catálogo que aún no se han podido cancelar («cancelando»): siguen
//     en el diario y cuentan como pendientes al cerrar sesión;
//   - las filas del diario que el trabajador salta porque no valen aquí. Siguen en
//     el diario y cuentan como trabajo pendiente al cerrar sesión, así que no se
//     borran sin que la persona lo sepa: las retira ella con DescartarEnvioSaltado;
//   - los trabajos compartidos del catálogo que no valen aquí y de los que este
//     dispositivo no tiene fila. El descubrimiento no los adopta.
//
// Una fila que no vale y cuyo trabajo compartido sí vale está aquí hasta que el
// siguiente descubrimiento (el de «Programados», o el del trabajador cada 30 s) la
// rehace desde el catálogo.
func (r *Repository) EnviosSaltados(parent context.Context) ([]api.MailEnvioSaltado, error) {
	var out []api.MailEnvioSaltado
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		aqui := map[string]bool{}
		registros, err := r.enviosCancelados()
		if err != nil {
			return err
		}
		for _, registro := range registros {
			aqui[registro.Programado.ID] = true
			out = append(out, api.MailEnvioSaltado{MailScheduled: registro.Programado, Descartable: true, Motivo: registro.Motivo})
		}
		vale := map[string]bool{}
		saltados, ajenos, err := r.recorrerEnvios(ctx, s, func(work outboundIntent) { vale[work.Attempt.Operation] = true })
		if err != nil {
			return err
		}
		for _, work := range ajenos {
			if aqui[work.Attempt.Operation] {
				continue // ya tiene registro: la próxima pasada retira la fila
			}
			aqui[work.Attempt.Operation] = true
			out = append(out, api.MailEnvioSaltado{MailScheduled: programado(work.Attempt.Operation, work.Input, work.Message, work.ReleaseAt), Descartable: true, Motivo: api.MotivoSaltadoCancelando})
		}
		for _, row := range saltados {
			if aqui[row.ID] {
				continue
			}
			aqui[row.ID] = true
			var work outboundIntent
			_ = json.Unmarshal(row.Value, &work) // solo para reconocerla: lo que se entienda
			clear(work.Envelope)
			out = append(out, api.MailEnvioSaltado{MailScheduled: programado(row.ID, work.Input, work.Message, work.ReleaseAt), Descartable: true})
		}
		for _, id := range sharedOutboundIDs(s) {
			if aqui[id] || vale[id] {
				continue
			}
			job, err := r.readSharedJob(ctx, s, id)
			clear(job.Envelope)
			if ilegible(ctx, err) {
				out = append(out, api.MailEnvioSaltado{MailScheduled: programado(id, job.Input, job.Message, job.ReleaseAt)})
			}
		}
		return nil
	})
	return out, err
}

// programado es cómo se enseña un envío: en «Programados», y también el que no vale
// en EnviosSaltados, para que la persona sepa cuál es (de ese no se valida nada,
// porque no es para enviarlo).
func programado(id string, input model.Submission, message api.MailMessage, release time.Time) api.MailScheduled {
	return api.MailScheduled{ID: id, From: input.From, Recipients: slices.Clone(input.Recipients), Subject: message.Subject, ReleaseAt: release, CreatedAt: message.Date}
}

// DescartarEnvioSaltado retira de este dispositivo un envío saltado, porque la
// persona lo ha pedido viéndolo en EnviosSaltados. Es la salida que no tira nada
// más: sin ella, una sola fila que no sale nunca y cuenta como pendiente obligaba a
// «Descartar y cerrar sesión», que vacía el almacén entero, borradores y envíos que
// sí valen incluidos.
//
// Con el cerrojo de la fila se vuelve a mirar qué es:
//   - un registro de los que no salieron: se borra, con su MIME preparado;
//   - uno de otro catálogo aún sin cancelar: se intenta cancelar ahora. Si el relevo
//     no contesta se devuelve el error y no se retira nada, porque sin la valla del
//     relevo «no saldrá» dejaría de ser cierto; si contesta algo que no se arregla,
//     queda como «dudoso». Cancelado, se quita también de la lista;
//   - una fila que vale no está saltada y no se toca (ErrConflict; un envío que vale
//     se cancela con CancelOutbound);
//   - una fila que no vale se borra. No retira nada del catálogo ni del relé: si el
//     catálogo tiene un trabajo compartido de ese id que vale, el descubrimiento lo
//     vuelve a adoptar, porque eso sale igual desde cualquier dispositivo y se para
//     cancelándolo. El fichero preparado de esa fila, si lo tenía, se queda hasta
//     cerrar sesión: su referencia está en una fila que no vale.
func (r *Repository) DescartarEnvioSaltado(parent context.Context, id string) error {
	return r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		return r.cfg.Journal.Exclusive(ctx, r.outboundOwner(), outboundNamespace, id, func() error {
			if quitado, err := r.quitarRegistroCancelado(id); err != nil || quitado {
				return err
			}
			var raw json.RawMessage
			found, err := r.cfg.Journal.Read(r.outboundOwner(), outboundNamespace, id, &raw)
			defer clear(raw)
			if err != nil {
				return err
			}
			if !found {
				return ErrNotFound
			}
			work, ok := r.decodeOutbound(id, raw)
			if !ok {
				return r.cfg.Journal.Delete(r.outboundOwner(), outboundNamespace, id)
			}
			clear(work.Envelope)
			if work.sinFuente() {
				return r.cfg.Journal.Delete(r.outboundOwner(), outboundNamespace, id)
			}
			if !(&ajenas{r: r, s: s}).es(work) {
				return ErrConflict
			}
			return r.descartarAjeno(ctx, id)
		})
	})
}

// descartarAjeno cancela ya un envío de otro catálogo que la persona quiere quitar.
func (r *Repository) descartarAjeno(ctx context.Context, id string) error {
	if r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil {
		return ErrNotReady
	}
	if err := r.resolverAjenoBloqueado(ctx, id); err != nil {
		return err
	}
	var registro envioCancelado
	found, err := r.cfg.Journal.Read(r.outboundOwner(), envioCanceladoNamespace, id, &registro)
	if err != nil || !found || registro.Motivo != api.MotivoSaltadoTraspaso {
		// Sin registro (lo canceló otro), o «dudoso» o «salió», que se enseñan: lo que
		// le pasó cambió al intentarlo, y la persona lo tiene que ver antes de quitarlo.
		return err
	}
	_, err = r.quitarRegistroCancelado(id)
	return err
}

func (r *Repository) CommitOutbound(parent context.Context, attempt api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
	status := api.MailOutgoingStatus{Attempt: attempt}
	if !r.validOutgoing(attempt) {
		return status, ErrRecord
	}
	var completed *outboundIntent
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		return r.cfg.Journal.Exclusive(ctx, r.outboundOwner(), outboundNamespace, attempt.Operation, func() error {
			var err error
			status, completed, err = r.commitOutboundLocked(ctx, s, attempt)
			return err
		})
	})
	if err != nil || completed == nil {
		return status, err
	}
	return status, r.finalizeCommittedOutbound(parent, attempt, completed)
}

func (r *Repository) commitOutboundLocked(ctx context.Context, s storage.AtomicCatalogSnapshot, attempt api.MailOutgoingAttempt) (api.MailOutgoingStatus, *outboundIntent, error) {
	status := api.MailOutgoingStatus{Attempt: attempt}
	work, hecho, err := r.cargarParaConfirmar(ctx, s, attempt)
	if err != nil || hecho != nil {
		if hecho != nil {
			status = *hecho
		}
		return status, nil, err
	}
	defer clear(work.Envelope)
	if work.Canceled && (work.Receipt == nil || !work.Receipt.Canceled) {
		return status, nil, api.ErrDemasiadoTarde
	}
	status.ReleaseAt = work.ReleaseAt
	if work.Receipt != nil && (work.Receipt.Accepted() || work.Receipt.Canceled) {
		status.Receipt = *work.Receipt
		return status, &work, nil
	}
	if err := r.publishAndSubmitOutgoing(ctx, s, &work); err != nil {
		return status, nil, err
	}
	status.ReleaseAt = work.ReleaseAt
	status.Queued = work.ReleaseAt.After(time.Now())
	if work.Receipt != nil {
		status.Receipt = *work.Receipt
		if work.Receipt.Accepted() || work.Receipt.Canceled {
			return status, &work, nil
		}
	}
	return status, nil, nil
}

// cargarParaConfirmar es la intención de attempt para confirmarla: la del diario o,
// si no está, la del trabajo compartido. Si ya se completó, hecho es su estado
// recordado y no hay nada más que hacer.
func (r *Repository) cargarParaConfirmar(ctx context.Context, s storage.AtomicCatalogSnapshot, attempt api.MailOutgoingAttempt) (outboundIntent, *api.MailOutgoingStatus, error) {
	work, err := r.loadOutbound(attempt.Operation)
	if errors.Is(err, ErrNotFound) {
		var receipt api.MailOutgoingStatus
		found, readErr := r.cfg.Journal.Read(r.outboundOwner(), outboundReceipts, attempt.Operation, &receipt)
		switch {
		case readErr != nil:
			return work, nil, readErr
		case !found:
			work, err = r.adoptSharedOutbound(ctx, s, attempt.Operation)
		case receipt.Attempt != attempt || !receipt.Receipt.Accepted() && !receipt.Receipt.Canceled:
			return work, nil, ErrNotFound
		default:
			return work, &receipt, nil
		}
	}
	if err != nil {
		clear(work.Envelope)
		return outboundIntent{}, nil, err
	}
	if work.sinFuente() {
		// La dejó así un preparar de antes que fallaba al guardar el mensaje y no la
		// descartaba. No sale nunca (no hay bytes que enviar) y solo la conoce este
		// diario: el trabajador la reintentaba cada pocos segundos para siempre, y
		// seguía en «Programados» como si fuera a salir. Se quita; el redactor que aún
		// tenga los bytes la vuelve a preparar entera con la misma operación.
		clear(work.Envelope)
		if err := r.cfg.Journal.Delete(r.outboundOwner(), outboundNamespace, attempt.Operation); err != nil {
			return outboundIntent{}, nil, err
		}
		return outboundIntent{}, nil, ErrNotFound
	}
	return work, nil, nil
}

func (r *Repository) finalizeCommittedOutbound(parent context.Context, attempt api.MailOutgoingAttempt, completed *outboundIntent) error {
	// Publish Sent only after the durable external receipt accepts every recipient.
	// Drafts remain intact: a scheduled operation must not delete a newer editor.
	destination := completed.SentMailbox
	if completed.Receipt.Canceled {
		destination = completed.DraftMailbox
	}
	err := r.changeMessage(parent, []string{completed.Message.ID}, "mailbox", destination, func(message api.MailMessage) (api.MailMessage, error) {
		message.MailboxID = destination
		if completed.Receipt.Canceled && !message.Has("\\Draft") {
			message.Keywords = append(message.Keywords, "\\Draft")
		}
		return message, nil
	})
	// Si la persona lo eliminó del todo mientras salía no hay nada que pasar a Enviados,
	// pero el envío ha terminado: sin retirarlo se intentaba acabar en cada pasada.
	if err != nil && (!errors.Is(err, errEliminado) || !r.mensajeEliminado(parent, completed.Message.ID)) {
		return err
	}
	if err := r.retireSharedOutbound(parent, attempt); err != nil {
		return err
	}
	return r.cleanupOutbound(parent, attempt)
}

func (r *Repository) mensajeEliminado(parent context.Context, id string) bool {
	hecho := false
	err := r.run(parent, true, func(_ context.Context, s storage.AtomicCatalogSnapshot) error {
		hecho = eliminado(s, objectID("message", id))
		return nil
	})
	return err == nil && hecho
}

func (r *Repository) publishQueueOutbound(ctx context.Context, s storage.AtomicCatalogSnapshot, work *outboundIntent) error {
	if work.Published {
		return nil
	}
	if work.Source == nil {
		return ErrDraftRevisionSource
	}
	source, err := r.cfg.Journal.OpenStagedFile(ctx, r.outboundOwner(), outboundStage, *work.Source)
	if err != nil {
		return err
	}
	defer source.Close()
	checksum, err := sourceDigest(ctx, source, work.Size, r.messageLimit())
	if err != nil {
		return err
	}
	if checksum != work.SHA256 {
		return ErrRecord
	}
	if err := r.storeMessage(ctx, s, "outbound_queue_"+work.Attempt.Operation, ingestMessage{ID: work.Message.ID, MailboxID: work.Message.MailboxID, Size: work.Size}, work.Envelope, source, work.Size); err != nil {
		return err
	}
	work.Published = true
	return r.saveOutbound(work)
}

func (r *Repository) prepareSharedOutbound(ctx context.Context, s storage.AtomicCatalogSnapshot, work *outboundIntent) error {
	if err := r.publishQueueOutbound(ctx, s, work); err != nil {
		return err
	}
	return r.ensureSharedOutbound(ctx, s, work)
}

func (r *Repository) publishAndSubmitOutgoing(ctx context.Context, s storage.AtomicCatalogSnapshot, work *outboundIntent) error {
	if err := r.prepareSharedOutbound(ctx, s, work); err != nil {
		return err
	}
	if work.Receipt != nil && !containsReady(work.Receipt.States) {
		return nil
	}
	if work.ReleaseAt.After(time.Now()) {
		return nil
	}
	if err := r.stageSharedOutbound(ctx, work); err != nil {
		return err
	}
	source, err := r.cfg.Journal.OpenStagedFile(ctx, r.outboundOwner(), outboundStage, *work.Source)
	if err != nil {
		return err
	}
	defer source.Close()
	checksum, err := sourceDigest(ctx, source, work.Size, r.messageLimit())
	if err != nil {
		return err
	}
	if checksum != work.SHA256 {
		return ErrRecord
	}
	raw, err := io.ReadAll(io.NewSectionReader(source, 0, work.Size))
	if err != nil {
		clear(raw)
		return err
	}
	defer clear(raw)
	fingerprint, err := work.Input.Fingerprint(raw)
	if err != nil || fingerprint != work.Fingerprint {
		return ErrRecord
	}
	work.Attempted = true
	if err := r.saveOutbound(work); err != nil {
		return err
	}
	if err := r.cfg.AuthorizeSubmission(ctx); err != nil {
		return err
	}
	receipt, err := r.cfg.Submission.Submit(ctx, work.Input, bytes.NewReader(raw), work.Size)
	if err != nil {
		return err
	}
	if receipt.Validate(work.Input, work.Fingerprint) != nil {
		return model.ErrSubmissionControl
	}
	if err := r.cfg.AuthorizeSubmission(ctx); err != nil {
		return err
	}
	work.Receipt = &receipt
	return r.saveOutbound(work)
}

func containsReady(states []string) bool {
	return slices.Contains(states, "ready")
}

func (r *Repository) cleanupOutbound(parent context.Context, attempt api.MailOutgoingAttempt) error {
	return r.run(parent, true, func(ctx context.Context, _ storage.AtomicCatalogSnapshot) error {
		return r.cfg.Journal.Exclusive(ctx, r.outboundOwner(), outboundNamespace, attempt.Operation, func() error {
			work, err := r.loadOutbound(attempt.Operation)
			if err != nil {
				return err
			}
			defer clear(work.Envelope)
			if work.Receipt == nil || !work.Receipt.Accepted() && !work.Receipt.Canceled {
				return ErrRecord
			}
			receipt := api.MailOutgoingStatus{Attempt: attempt, Receipt: *work.Receipt, ReleaseAt: work.ReleaseAt}
			if err := r.cfg.Journal.Write(r.outboundOwner(), outboundReceipts, attempt.Operation, receipt); err != nil {
				return err
			}
			if work.Source != nil {
				if err := r.cfg.Journal.DeleteStagedFile(r.outboundOwner(), outboundStage, *work.Source); err != nil {
					return err
				}
			}
			return r.cfg.Journal.Delete(r.outboundOwner(), outboundNamespace, attempt.Operation)
		})
	})
}

func (r *Repository) PendingOutbound(parent context.Context) ([]api.MailOutgoingAttempt, error) {
	var out []api.MailOutgoingAttempt
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		_, _, err := r.recorrerEnvios(ctx, s, func(work outboundIntent) {
			if !work.Canceled {
				out = append(out, work.Attempt)
			}
		})
		return err
	})
	return out, err
}

func (r *Repository) CancelPrivateOutbound(parent context.Context, attempt api.MailOutgoingAttempt) error {
	_, err := r.cancelarEnvio(parent, attempt)
	return err
}

// CancelarProgramado cancela el envío id, como CancelOutbound, y dice qué borrador
// dejó: el mensaje entero vuelve a Borradores con OutboundMessageID, y la web lo
// reabre o el redactor lo adopta como suyo en vez de quedar dos. Vacío si no dejó
// ninguno: el envío se había quedado sin fuente en el diario (sinFuente), nunca se
// guardó en el catálogo, y cancelarlo solo lo quita de aquí.
func (r *Repository) CancelarProgramado(ctx context.Context, id string) (string, error) {
	volvio, err := r.cancelarEnvio(ctx, api.MailOutgoingAttempt{Scope: r.cfg.Scope, Epoch: r.cfg.MigrationState.Epoch, Operation: id})
	if err != nil || !volvio {
		return "", err
	}
	return OutboundMessageID(id), nil
}

// cancelarEnvio cancela attempt y dice si su mensaje volvió a Borradores.
func (r *Repository) cancelarEnvio(parent context.Context, attempt api.MailOutgoingAttempt) (bool, error) {
	if !r.validOutgoing(attempt) {
		return false, ErrRecord
	}
	descartada := false
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		return r.cfg.Journal.Exclusive(ctx, r.outboundOwner(), outboundNamespace, attempt.Operation, func() error {
			work, err := r.loadOutbound(attempt.Operation)
			if errors.Is(err, ErrNotFound) {
				var completed api.MailOutgoingStatus
				found, readErr := r.cfg.Journal.Read(r.outboundOwner(), outboundReceipts, attempt.Operation, &completed)
				if readErr != nil {
					return readErr
				}
				if found && completed.Attempt == attempt && completed.Receipt.Canceled {
					return nil
				}
				// Ya salió y se completó: lo único que queda en el diario es su recibo.
				// Antes se seguía buscando en el catálogo, donde su trabajo ya está
				// retirado, y cancelar no decía «ya ha salido» sino que no lo encontraba,
				// como si nunca se hubiera pedido: el redactor que lo reemplaza por la
				// versión corregida la habría enviado también.
				if found && completed.Attempt == attempt && completed.Receipt.Accepted() {
					return api.ErrDemasiadoTarde
				}
				work, err = r.adoptSharedOutbound(ctx, s, attempt.Operation)
			}
			if err != nil {
				return err
			}
			defer clear(work.Envelope)
			if work.sinFuente() {
				// Nunca salió de este diario: no hay recibo que pedir ni control que
				// proponer, y antes cancelarla fallaba para siempre pidiéndolos. Se quita.
				descartada = true
				return r.cfg.Journal.Delete(r.outboundOwner(), outboundNamespace, attempt.Operation)
			}
			return r.proposeOutboundControl(ctx, s, &work, work.ReleaseAt, true)
		})
	})
	if err != nil {
		return false, yaSalio(err)
	}
	if descartada {
		return false, nil
	}
	status, err := r.CommitOutbound(parent, attempt)
	if err != nil {
		return false, yaSalio(err)
	}
	if !status.Receipt.Canceled {
		return false, envioYaSalido{api.ErrDemasiadoTarde}
	}
	return true, nil
}

// envioYaSalido: cancelar ya no puede, porque el correo salió o empezó a salir. Es
// api.ErrDemasiadoTarde con un motivo fijo para la web (paquete fallo), que sin él solo
// recibe `crypto_rejected` y no distingue «ya ha salido» de «no se pudo cancelar»: el
// redactor que reemplaza un envío por su versión corregida tiene que saberlo para no
// mandar las dos sin decirlo.
type envioYaSalido struct{ causa error }

func (e envioYaSalido) Error() string       { return api.ErrDemasiadoTarde.Error() }
func (e envioYaSalido) Unwrap() []error     { return []error{api.ErrDemasiadoTarde, e.causa} }
func (envioYaSalido) MotivoFallo() []string { return []string{"demasiado_tarde"} }

// yaSalio da err como envioYaSalido si dice que el correo ya salió o empezó a salir: el
// centinela del núcleo, el del relevo de prueba o el 409 con el que contesta el relevo
// real (`private_mail_delivery_started`, services/mail). Cualquier otro sigue igual.
func yaSalio(err error) error {
	var ya envioYaSalido
	if errors.As(err, &ya) {
		return err
	}
	var relevo *api.Error
	if errors.Is(err, api.ErrDemasiadoTarde) || errors.Is(err, model.ErrSubmissionStarted) || errors.As(err, &relevo) && relevo.Status == http.StatusConflict && relevo.Code() == "private_mail_delivery_started" {
		return envioYaSalido{err}
	}
	return err
}

// Scheduled is a client-owned E2E mailbox, not a legacy SQL account setting.
// Existing accounts may predate it (or Sent/Drafts); connecting a mailbox must
// not require manual folder setup before the first private send.
func (r *Repository) ensureOutboundMailboxes(ctx context.Context, s storage.AtomicCatalogSnapshot) (storage.AtomicCatalogSnapshot, error) {
	hay, roles, repetido := map[string]bool{}, map[string]bool{}, false
	apartadas, err := r.recorrer(ctx, s, "mailbox", func(id string, raw []byte) error {
		var box api.Mailbox
		if err := propio(raw, id, &box); err != nil {
			return err
		}
		repetido = repetido || box.Role != "" && roles[box.Role]
		hay[id], roles[box.Role] = true, true
		return nil
	})
	if err != nil {
		return s, err
	}
	if repetido {
		return s, ErrConflict
	}
	changed := false
	for _, role := range []struct{ id, name string }{{"drafts", "Drafts"}, {"sent", "Sent"}, {"scheduled", "Scheduled"}} {
		if roles[role.id] {
			continue
		}
		if apartadas > 0 {
			return s, ErrRecord // puede ser una de las que no se pueden leer: no se crea otra
		}
		id := "builtin_" + role.id
		if hay[id] {
			return s, ErrConflict
		}
		raw, err := json.Marshal(api.Mailbox{ID: id, Name: role.name, Role: role.id})
		if err != nil {
			return s, err
		}
		if err := r.writeDocument(ctx, s, "mailbox", id, raw, "live"); err != nil {
			return s, err
		}
		changed = true
	}
	if changed {
		return r.cargar(ctx)
	}
	return s, nil
}
