// SPDX-License-Identifier: Apache-2.0
package web

import (
	"context"
	"errors"
	"io"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/webport"
)

type attachmentView struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Size   int64  `json:"size"`
	CID    string `json:"cid,omitempty"`
	Inline bool   `json:"inline,omitempty"`
}
type messageView struct {
	Text string   `json:"text"`
	HTML string   `json:"html"`
	To   []string `json:"to"`
	CC   []string `json:"cc"`
	BCC  []string `json:"bcc"`
	// Names son los nombres de To, CC y BCC, por su dirección en minúsculas.
	Names map[string]string `json:"names,omitempty"`
	// Calendar es el iCalendar de su primera parte de calendario: la invitación que el lector
	// ofrece contestar.
	Calendar    string           `json:"calendar,omitempty"`
	Subject     string           `json:"subject"`
	Attachments []attachmentView `json:"attachments"`
	// Unsubscribe: los métodos de baja que anuncia el mensaje. Aquí solo se leen; abrir
	// el enlace o escribir a la dirección lo decide la persona.
	Unsubscribe unsubscribeView `json:"unsubscribe"`
}
type unsubscribeView struct {
	URL     string `json:"url,omitempty"`
	Mailto  string `json:"mailto,omitempty"`
	Subject string `json:"subject,omitempty"`
}

// Display metadata and a selected attachment share the maintained Go MIME
// reader. Unselected parts are drained; they never become JSON/base64 bodies.
func readMessageView(ctx context.Context, r *privateMail.Repository, id string, index int) (messageView, []byte, error) {
	reader, err := r.Raw(ctx, id)
	if err != nil {
		return messageView{}, nil, err
	}
	return viewOf(ctx, reader, r.MessageByteLimit(), index)
}

// maxCalendar es el tope del iCalendar que se devuelve: el mismo que sin bóveda
// (MAX_CALENDAR en packages/api-clients/src/mail/jmap.ts).
const maxCalendar = 256 << 10

func viewOf(ctx context.Context, reader io.ReadCloser, limit int64, index int) (messageView, []byte, error) {
	var view messageView
	var selected []byte
	count := 0
	parsed, readErr := eml.LeerConAdjuntos(ctx, reader, limit, func(_ context.Context, part eml.Adjunto, body io.Reader) error {
		var size int64
		var err error
		switch {
		case index == count:
			selected, err = io.ReadAll(body)
			size = int64(len(selected))
		case view.Calendar == "" && (part.Tipo == "text/calendar" || part.Tipo == "application/ics"):
			var ics []byte
			if ics, err = io.ReadAll(io.LimitReader(body, maxCalendar+1)); err == nil {
				size, err = io.Copy(io.Discard, body)
			}
			if size += int64(len(ics)); size <= maxCalendar {
				view.Calendar = strings.ToValidUTF8(string(ics), "\uFFFD")
			}
		default:
			size, err = io.Copy(io.Discard, body)
		}
		view.Attachments = append(view.Attachments, attachmentView{Name: part.Nombre, Type: part.Tipo, Size: size, CID: part.CID, Inline: part.Inline || part.CID != ""})
		count++
		return err
	})
	if err := errors.Join(readErr, reader.Close()); err != nil {
		clear(selected)
		return messageView{}, nil, err
	}
	if index >= count {
		clear(selected)
		return messageView{}, nil, webport.ErrRejected
	}
	view.Text, view.HTML, view.To, view.CC, view.BCC, view.Subject = parsed.Texto, parsed.HTML, parsed.Para, parsed.Cc, parsed.Cco, parsed.Asunto
	view.Names = parsed.Nombres
	view.Unsubscribe = unsubscribeView{URL: parsed.Baja.HTTPS, Mailto: parsed.Baja.Mailto, Subject: parsed.Baja.MailtoSubject}
	return view, selected, nil
}
