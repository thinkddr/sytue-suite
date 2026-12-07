// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jmap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	netmail "net/mail"
	"net/url"
	"slices"
	"strings"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/platform/pkg/validation"
	"git.sytue.eu/sytue/one/services/mail/internal/blobs"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/mime"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// POST /api/v1/messages/import es «Trae tus datos» para el correo: UN mensaje por
// petición, el .eml en el cuerpo y la carpeta, la fecha y las marcas en la cabecera
// X-Sytue-Import. Lo usa la pasarela de integraciones (dest_mail.go).
//
// Por qué una ruta y no Email/import: Email/import importa un blob ya SUBIDO por
// /jmap/upload, y la subida deja el MIME en claro en S3 antes de saber adónde va.
// Con el buzón en la bóveda eso es justo lo que no puede pasar, y un congelado entre
// la subida y el Email/import lo dejaría allí. Aquí el mensaje llega y se decide en
// la MISMA admisión que el SMTP (store.AdmitImport): con el buzón en claro se guarda
// como antes; con el buzón en la bóveda se sella para la clave de la persona y entra
// por la cola de entrada privada, como un correo que llega, sin que el MIME ni su
// sobre toquen PostgreSQL, los blobs compartidos ni un fichero local. Email/import
// sigue para los clientes JMAP y, con la bóveda, sigue contestando «congelado».
//
// La pasarela no sabe ni necesita saber cuál de los dos ha sido: la petición es la
// misma y la respuesta solo cambia el código, 201 (ya está en el buzón) o 202 (en
// la cola; aparece cuando un dispositivo de la persona la vacía).
//
// La cabecera y no la URL porque el nombre de una carpeta es de la persona y una
// query string acaba en los registros de acceso del ingress. Va codificada como un
// formulario (url.Values), que es ASCII y se amplía sin romper nada:
//
//	mailboxRole=sent&mailboxName=Enviados&receivedAt=2024-03-01T10:00:00Z&keyword=$seen
//
// Lo que hace honesta a la importación es lo de Email/import: la fecha ORIGINAL de
// recepción, las marcas y la carpeta. Los límites, también: un mensaje por
// petición (maxImportPerCall se cumple de sobra), el tamaño máximo de mensaje, el
// tope por identidad del grupo de rutas y la cuota (la de la cuenta en claro; en
// la bóveda, lo que espera en la cola: store.AdmitImport).
const importHeader = "X-Sytue-Import"

// maxImportHeader acota la cabecera: un nombre de carpeta son 255 bytes y las
// marcas, unas pocas; 4 KiB sobra incluso con todo codificado.
const maxImportHeader = 4 << 10

// maxImportKeywords acota las marcas de un mensaje, que viajan en el sobre sellado.
const maxImportKeywords = 32

// messageImporter es lo que la ruta necesita del store. Lo satisface *store.Store.
type messageImporter interface {
	AdmitImport(ctx context.Context, recipient store.ResolvedAddress, roles []domain.SpecialUse, size int64, legacy func(store.LegacyImport) error) (*store.PrivateInboundPlan, error)
	PersistPrivateInbound(ctx context.Context, objects objectstore.PrivateIngressObjects, plan store.PrivateInboundPlan, envelope model.InboundEnvelope, raw []byte) error
}

// importRequest es la cabecera X-Sytue-Import ya validada.
type importRequest struct {
	target     model.ImportTarget
	receivedAt string
	keywords   map[string]bool
}

// importRoles son los papeles que se aceptan como destino: los de sistema que
// tienen todas las cuentas. «Pospuestos» no: no es una carpeta a la que se importe.
var importRoles = map[string]domain.SpecialUse{
	string(domain.RoleInbox): domain.RoleInbox, string(domain.RoleSent): domain.RoleSent,
	string(domain.RoleDrafts): domain.RoleDrafts, string(domain.RoleTrash): domain.RoleTrash,
	string(domain.RoleJunk): domain.RoleJunk, string(domain.RoleArchive): domain.RoleArchive,
}

// parseImportHeader lee la cabecera. Un papel desconocido o un nombre que la
// bóveda no podría crear no son un error: se olvidan y el mensaje cae en el Archivo
// (model.PlaceImport). Perder correo por el nombre de una carpeta sería peor que
// guardarlo en otra.
func parseImportHeader(value string) (importRequest, error) {
	var req importRequest
	if len(value) > maxImportHeader {
		return req, httpx.ErrBadRequest.WithCode("import_header").WithMessage("The X-Sytue-Import header is too long.")
	}
	values, err := url.ParseQuery(value)
	if err != nil {
		return req, httpx.ErrBadRequest.WithCode("import_header").WithMessage("The X-Sytue-Import header is not form-encoded.")
	}
	if role, ok := importRoles[strings.ToLower(strings.TrimSpace(values.Get("mailboxRole")))]; ok {
		req.target.MailboxRole = string(role)
	}
	if name := values.Get("mailboxName"); model.ValidMailboxName(name) {
		req.target.MailboxName = name
	}
	req.receivedAt = values.Get("receivedAt")
	if len(values["keyword"]) > maxImportKeywords {
		return req, httpx.ErrBadRequest.WithCode("import_keywords").WithMessage("Too many keywords for one message.")
	}
	req.keywords = map[string]bool{}
	for _, keyword := range values["keyword"] {
		if !validKeyword(keyword) {
			return req, httpx.ErrBadRequest.WithCode("import_keywords").WithMessage("Invalid keyword.")
		}
		req.keywords[keyword] = true
	}
	return req, nil
}

// validKeyword es la forma de una palabra clave de JMAP (RFC 8621 §4.1.1): ASCII
// visible, sin los caracteres que IMAP reserva, y corta.
func validKeyword(keyword string) bool {
	if keyword == "" || len(keyword) > 64 {
		return false
	}
	for i := range len(keyword) {
		c := keyword[i]
		if c < 0x21 || c > 0x7e || strings.IndexByte(`(){]%*"\`, c) >= 0 {
			return false
		}
	}
	return true
}

// systemRoles es la cadena del `mailbox_id` del sobre sellado: el papel pedido y,
// detrás, el Archivo y la Entrada (store.AdmitImport explica por qué de sistema).
func systemRoles(target model.ImportTarget) []domain.SpecialUse {
	roles := make([]domain.SpecialUse, 0, 3)
	if role, ok := importRoles[target.MailboxRole]; ok {
		roles = append(roles, role)
	}
	for _, role := range []domain.SpecialUse{domain.RoleArchive, domain.RoleInbox} {
		if !slices.Contains(roles, role) {
			roles = append(roles, role)
		}
	}
	return roles
}

func (a *API) importMessage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	acc, err := a.account(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	t, err := tenancy.From(ctx)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	if a.importer == nil || a.blobs == nil {
		httpx.Fail(w, r, httpx.ErrUnavailable.WithMessage("Message storage is not available."))
		return
	}
	req, err := parseImportHeader(r.Header.Get(importHeader))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, a.cfg.MaxMessageBytes+1))
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("The body could not be read.").Wrap(err))
		return
	}
	defer clear(raw)
	if len(raw) == 0 || int64(len(raw)) > a.cfg.MaxMessageBytes {
		httpx.Fail(w, r, mapErr(domain.ErrMessageTooLarge))
		return
	}
	parsed, err := mime.Parse(bytes.NewReader(raw))
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithCode("import_not_rfc5322").WithMessage("The body is not an RFC 5322 message.").Wrap(err))
		return
	}
	message := parsed.Envelope
	message.ReceivedAt = importReceivedAt(req.receivedAt, message)
	message.Flags = importFlags(req.keywords)
	slices.Sort(message.Flags)
	message.Flags = slices.Compact(message.Flags)

	recipient := store.ResolvedAddress{Tenant: t.Slug, AccountID: acc.ID, Subject: acc.Subject, Address: acc.Address}
	var stored domain.Message
	plan, err := a.importer.AdmitImport(ctx, recipient, systemRoles(req.target), int64(len(raw)), func(admission store.LegacyImport) error {
		mailbox, err := legacyImportMailbox(ctx, admission, req.target)
		if err != nil {
			return err
		}
		// Clave definitiva, la compartida por contenido: lo mismo que Email/import y
		// el SMTP, sin blob de subida que borrar después.
		key, err := blobs.GuardarMensaje(ctx, admission, a.blobs, t, raw)
		if err != nil {
			return err
		}
		stored = message
		stored.AccountID, stored.MailboxID, stored.BlobKey, stored.SizeBytes = acc.ID, mailbox.ID, key, int64(len(raw))
		return admission.Insert(ctx, &stored)
	})
	if err != nil {
		httpx.Fail(w, r, importError(err))
		return
	}
	if plan == nil {
		httpx.JSON(w, r, http.StatusCreated, map[string]string{"id": stored.ID.String()})
		return
	}
	envelope, err := importEnvelope(*plan, message, raw, req.target)
	if err != nil {
		httpx.Fail(w, r, importError(err))
		return
	}
	if err := a.importer.PersistPrivateInbound(ctx, a.blobs, *plan, envelope, raw); err != nil {
		httpx.Fail(w, r, importError(err))
		return
	}
	httpx.JSON(w, r, http.StatusAccepted, map[string]string{"id": envelope.ID})
}

// legacyImportMailbox elige (o crea) la carpeta con la regla de la bóveda,
// model.PlaceImport, para que importar dé lo mismo con el buzón en claro o cifrado.
// Crear sigue la regla de nombres del servidor, que no admite «/»: lo que no se
// puede crear aquí cae en el Archivo en vez de perderse.
func legacyImportMailbox(ctx context.Context, admission store.LegacyImport, target model.ImportTarget) (domain.Mailbox, error) {
	mailboxes, err := admission.Mailboxes(ctx)
	if err != nil {
		return domain.Mailbox{}, err
	}
	refs := make([]model.MailboxRef, len(mailboxes))
	for i, mailbox := range mailboxes {
		refs[i] = model.MailboxRef{ID: mailbox.ID.String(), Name: mailbox.Name, Role: string(mailbox.Role), Nested: mailbox.ParentID != nil}
	}
	id, create := model.PlaceImport(refs, target, domain.ValidMailboxName)
	if create != "" {
		return admission.CreateMailbox(ctx, create)
	}
	for _, mailbox := range mailboxes {
		if mailbox.ID.String() == id {
			return mailbox, nil
		}
	}
	return domain.Mailbox{}, domain.ErrNotFound
}

// importError traduce lo que puede fallar al importar. Que la bóveda no tenga aún
// clave de entrada no es culpa del mensaje: 503, y la pasarela lo reintenta en otra
// pasada en vez de darlo por imposible.
func importError(err error) error {
	switch {
	case errors.Is(err, pg.ErrPrivateIngressMissing):
		return httpx.ErrUnavailable.WithCode("private_ingress_not_ready").WithMessage("The mailbox is end-to-end encrypted and none of its devices can receive yet. Open Mail on one of them and try again.")
	case errors.Is(err, ingress.ErrContract):
		return httpx.ErrBadRequest.WithCode("import_envelope").WithMessage("The message cannot be queued for the encrypted mailbox.")
	default:
		return privateMailError(err)
	}
}

// importEnvelope es el sobre que viaja sellado con el MIME. Lleva lo que la bóveda
// enseña en la lista (el receptor lo guarda tal cual): sin él, un buzón importado
// serían miles de filas sin asunto ni remitente hasta abrir cada una. Todo sale del
// propio mensaje, que el servidor ya está viendo de paso, y nada de ello se queda.
func importEnvelope(plan store.PrivateInboundPlan, message domain.Message, raw []byte, target model.ImportTarget) (model.InboundEnvelope, error) {
	envelope := model.InboundEnvelope{
		ID:            uuid.NewString(),
		MailboxID:     plan.MailboxID.String(),
		Size:          int64(len(raw)),
		ReceivedAt:    message.ReceivedAt.UTC(),
		MessageID:     validation.TruncateRunes(message.MessageID, 998),
		InReplyTo:     validation.TruncateRunes(message.InReplyTo, 998),
		Subject:       validation.TruncateRunes(message.Subject, 998),
		From:          validation.TruncateRunes(message.FromAddr, 320),
		FromName:      validation.TruncateRunes(message.FromName, 200),
		To:            truncateList(message.To),
		Cc:            truncateList(message.Cc),
		Bcc:           truncateList(message.Bcc),
		ReplyTo:       truncateList(message.ReplyTo),
		Preview:       validation.TruncateRunes(message.Snippet, 280),
		Keywords:      message.Flags,
		HasAttachment: message.HasAttach,
		Import:        &target,
	}
	envelope.ThreadID = importThreadID(raw, message.MessageID, envelope.ID)
	if !message.SentAt.IsZero() {
		sent := message.SentAt.UTC()
		envelope.Date = &sent
	}
	err := fitEnvelope(&envelope)
	return envelope, err
}

func truncateList(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = validation.TruncateRunes(value, 320)
	}
	return out
}

// fitEnvelope deja el sobre dentro de lo que admite la cola (ingress.MaxMetadataBytes)
// recortando a la mitad la lista de direcciones más larga hasta que cabe: un correo
// a quinientas personas no deja de importarse, y la lista entera sigue en el MIME,
// que es lo que el lector enseña al abrirlo.
func fitEnvelope(envelope *model.InboundEnvelope) error {
	for {
		data, err := json.Marshal(envelope)
		if err != nil {
			return err
		}
		clear(data)
		if len(data) <= ingress.MaxMetadataBytes {
			return nil
		}
		longest := &envelope.To
		for _, list := range []*[]string{&envelope.Cc, &envelope.Bcc, &envelope.ReplyTo} {
			if len(*list) > len(*longest) {
				longest = list
			}
		}
		if len(*longest) == 0 {
			return ingress.ErrContract
		}
		*longest = (*longest)[:len(*longest)/2]
	}
}

// importThreadID agrupa lo importado por conversación como lo hace el servidor: por
// la raíz de References (o In-Reply-To) y, sin ella, por el propio Message-ID. Va
// resumido para que no sea un identificador del correo de nadie a la vista, y sin
// nada de eso cada mensaje es su propio hilo.
func importThreadID(raw []byte, messageID, fallback string) string {
	root := ""
	if header, err := netmail.ReadMessage(bytes.NewReader(raw)); err == nil {
		for _, name := range []string{"References", "In-Reply-To"} {
			if fields := strings.Fields(header.Header.Get(name)); len(fields) > 0 {
				root = fields[0]
				break
			}
		}
	}
	if root == "" {
		root = messageID
	}
	root = strings.ToLower(strings.Trim(root, "<> \t"))
	if root == "" {
		return fallback
	}
	sum := sha256.Sum256([]byte(root))
	return "hilo-" + hex.EncodeToString(sum[:16])
}
