// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"time"
	"unicode/utf8"
)

// InboundEnvelope es el sobre que viaja CIFRADO con el MIME por la entrada privada
// del correo (la tarea `mail.receive`: los metadatos de agecipher.Seal) y que el
// receptor guarda TAL CUAL como sobre del mensaje en la bóveda (apps/nucleo/mail lo
// lee como api.MailMessage). Lo que vaya aquí con el nombre JSON de un campo de
// api.MailMessage es lo que la bóveda enseña, también en un receptor de antes que no
// sepa nada del resto: por eso la importación lleva la fecha original, las marcas
// y el sobre en estos campos y no en otros nuevos.
//
// Los cuatro primeros son los del correo que llega por SMTP, en este orden y sin
// más: su JSON no cambia. Los demás van con omitempty y solo los rellena la
// importación («Trae tus datos», POST /jmap/import del servicio de correo).
//
// Es el contrato entre el servicio y los receptores, que viven en módulos distintos:
// por eso está en este paquete, el de los valores de Mail compartidos, y no copiado
// a cada lado.
type InboundEnvelope struct {
	ID         string    `json:"id"`
	MailboxID  string    `json:"mailbox_id"`
	Size       int64     `json:"size"`
	ReceivedAt time.Time `json:"received_at"`

	ThreadID      string     `json:"thread_id,omitempty"`
	MessageID     string     `json:"message_id,omitempty"`
	InReplyTo     string     `json:"in_reply_to,omitempty"`
	Subject       string     `json:"subject,omitempty"`
	From          string     `json:"from,omitempty"`
	FromName      string     `json:"from_name,omitempty"`
	To            []string   `json:"to,omitempty"`
	Cc            []string   `json:"cc,omitempty"`
	Bcc           []string   `json:"bcc,omitempty"`
	ReplyTo       []string   `json:"reply_to,omitempty"`
	Preview       string     `json:"preview,omitempty"`
	Keywords      []string   `json:"keywords,omitempty"`
	HasAttachment bool       `json:"has_attachment,omitempty"`
	Date          *time.Time `json:"date,omitempty"`
	// Import solo lo lleva lo importado: la carpeta que se pidió. Un receptor de
	// antes lo ignora y guarda en MailboxID; uno de ahora la busca (o la crea) en la
	// bóveda con PlaceImport (apps/nucleo/mail/import_folder.go).
	Import *ImportTarget `json:"import,omitempty"`
}

// ImportTarget es la carpeta a la que iba un mensaje importado, tal como la
// describe el origen: su papel (inbox, sent, drafts, trash, junk, archive) si lo
// tiene y su nombre. Dónde acaba lo decide PlaceImport en el receptor, porque el
// servidor no puede crear carpetas en la bóveda ni debe saber cuáles tiene allí la
// persona. MailboxID, en el sobre, es solo la red de un receptor de antes: el buzón
// del servidor con ese papel, o el Archivo, o la Entrada, que son de sistema y la
// bóveda los capturó al congelar con el mismo id.
type ImportTarget struct {
	MailboxRole string `json:"mailbox_role,omitempty"`
	MailboxName string `json:"mailbox_name,omitempty"`
}

// MailboxRef es lo que hace falta de una carpeta para decidir adónde va un mensaje
// importado: la de PostgreSQL en el servicio y la de la bóveda en el núcleo.
type MailboxRef struct {
	ID   string
	Name string
	Role string
	// Nested marca una subcarpeta: con dos carpetas del mismo nombre gana la de
	// arriba, que es la que la persona ve primero.
	Nested bool
}

// PlaceImport decide la carpeta de un mensaje importado entre las que hay. Es la
// MISMA regla en el servicio (buzón en claro) y en el receptor de la bóveda, para
// que un buzón se importe igual esté o no cifrado:
//
//  1. Con papel, la carpeta de ese papel.
//  2. Con nombre, la que se llame así sin distinguir mayúsculas (lo que hacía la
//     pasarela cuando creaba las carpetas por JMAP) y, si no hay ninguna y
//     creatable lo admite, una nueva con ese nombre: la devuelve en create, sin id.
//  3. Si nada de eso se puede, el Archivo y, sin Archivo, la Entrada. Un buzón
//     migrado es correo viejo: en la Entrada enterraría el que llega de verdad.
//
// Con varias candidatas gana la de arriba y, entre ellas, la de id menor: la
// decisión no depende del orden en que se listen. Sin Archivo ni Entrada devuelve
// los dos vacíos, y quien llama falla.
func PlaceImport(boxes []MailboxRef, target ImportTarget, creatable func(string) bool) (id, create string) {
	if role := target.MailboxRole; role != "" {
		if box, ok := pickMailbox(boxes, func(b MailboxRef) bool { return strings.EqualFold(b.Role, role) }); ok {
			return box.ID, ""
		}
	}
	if name := target.MailboxName; name != "" {
		if box, ok := pickMailbox(boxes, func(b MailboxRef) bool { return strings.EqualFold(b.Name, name) }); ok {
			return box.ID, ""
		}
		if creatable != nil && creatable(name) {
			return "", name
		}
	}
	for _, role := range []string{"archive", "inbox"} {
		if box, ok := pickMailbox(boxes, func(b MailboxRef) bool { return strings.EqualFold(b.Role, role) }); ok {
			return box.ID, ""
		}
	}
	return "", ""
}

func pickMailbox(boxes []MailboxRef, match func(MailboxRef) bool) (MailboxRef, bool) {
	var best MailboxRef
	found := false
	for _, box := range boxes {
		if box.ID == "" || !match(box) {
			continue
		}
		better := box.Nested != best.Nested && !box.Nested || box.Nested == best.Nested && box.ID < best.ID
		if !found || better {
			best, found = box, true
		}
	}
	return best, found
}

// ValidMailboxName es la regla de nombre de una carpeta (y de una etiqueta) de la
// bóveda: UTF-8, no vacío, hasta 255 bytes y sin NUL ni saltos de línea. La usan el
// núcleo al crear la carpeta y el servicio al aceptar la que pide una importación,
// para que lo que uno acepta el otro lo pueda crear.
func ValidMailboxName(value string) bool {
	return utf8.ValidString(value) && strings.TrimSpace(value) != "" && len(value) <= 255 && !strings.ContainsAny(value, "\x00\r\n")
}
