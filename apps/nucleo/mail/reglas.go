// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Las reglas con el buzón en la bóveda. El servidor no puede aplicarlas: no ve ni el
// remitente ni el asunto. Las aplica el dispositivo, en dos momentos:
//
//   - al recibir, dentro de la MISMA escritura que guarda el mensaje. La cola entrega
//     cada tarea a un solo dispositivo y lo decidido se toma una vez: un reintento, u
//     otro dispositivo que retome la tarea, adopta lo que ya se guardó (adoptEnvelope)
//     y no vuelve a evaluar las reglas. No hay un «guardado sin mover» intermedio;
//   - cuando la persona pide «Aplicar a lo que ya tengo» (ApplyFilter), un mensaje por
//     escritura y solo sobre lo que sigue en la Entrada.
//
// Como en el servicio, gana la PRIMERA regla que casa y ninguna borra: lo más lejos que
// llega un mensaje es a la papelera.

func (r *Repository) mailboxRole(ctx context.Context, s storage.AtomicCatalogSnapshot, id string) string {
	raw, err := r.document(ctx, s, "mailbox", id)
	if err != nil {
		return ""
	}
	defer clear(raw)
	var box api.Mailbox
	if json.Unmarshal(raw, &box) != nil {
		return ""
	}
	return box.Role
}

func casaRegla(f api.MailFilter, m api.MailMessage) bool {
	return model.Filter{MatchFrom: f.MatchFrom, MatchSubject: f.MatchSubject}.Matches(m.From, m.FromName, m.Subject)
}

// aplicarRegla es el mensaje con las acciones de la regla. Aplicarla otra vez da lo mismo.
func aplicarRegla(f api.MailFilter, m api.MailMessage) api.MailMessage {
	m.Keywords = slices.Clone(m.Keywords)
	if f.MarkRead && !m.Has(api.MailFlagSeen) {
		m.Keywords = append(m.Keywords, api.MailFlagSeen)
	}
	if f.MarkFlagged && !m.Has(api.MailFlagFlagged) {
		m.Keywords = append(m.Keywords, api.MailFlagFlagged)
	}
	if f.MoveTo != "" {
		m.MailboxID = f.MoveTo
	}
	return m
}

// reglaQueCasa es la primera regla activa que casa con un mensaje que llega. Unas reglas
// que no se dejan leer, o una carpeta de destino que ya no está, no impiden recibir el
// correo: se queda donde iba.
func (r *Repository) reglaQueCasa(ctx context.Context, s storage.AtomicCatalogSnapshot, m api.MailMessage) (api.MailFilter, bool) {
	reglas, err := r.filters(ctx, s)
	if err != nil {
		return api.MailFilter{}, false
	}
	for _, f := range reglas {
		if !f.Enabled || !casaRegla(f, m) {
			continue
		}
		if f.MoveTo != "" {
			raw, err := r.document(ctx, s, "mailbox", f.MoveTo)
			clear(raw)
			if err != nil {
				f.MoveTo = ""
			}
		}
		return f, true
	}
	return api.MailFilter{}, false
}

// placeReceived es el sobre con el que se guarda un correo recibido: el de la cola, más
// lo que dice su MIME si vino pelado y lo que decida la primera regla que case. nil: se
// guarda tal cual. Lo ya decidido para esa operación no se decide otra vez.
func (r *Repository) placeReceived(ctx context.Context, s storage.AtomicCatalogSnapshot, operation, id string, envelope []byte, source io.ReaderAt, size int64) ([]byte, error) {
	decided, err := r.decidedImport(ctx, s, operation, id)
	if err != nil {
		return nil, err
	}
	if decided != nil {
		defer clear(decided)
		return adoptEnvelope(envelope, decided)
	}
	var recibido api.MailMessage
	if json.Unmarshal(envelope, &recibido) != nil {
		return nil, ErrRecord
	}
	m := recibido
	if sobrePelado(m) && size <= r.messageLimit() {
		parsed, err := leerSobre(ctx, io.NewSectionReader(source, 0, size), size, r.messageLimit())
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err == nil {
			m = conSobre(m, sobreDe(parsed, size))
			// Con varios hilos posibles, o uno que no se puede mirar, el mensaje abre el
			// suyo: no se deja de recibir por eso.
			if m.ThreadID, err = r.draftThread(ctx, s, id, parsed); err != nil {
				m.ThreadID = id
			}
		}
	}
	// Solo lo que iba a la Entrada: lo que el servicio mandó a Spam se queda en Spam.
	if r.mailboxRole(ctx, s, m.MailboxID) == "inbox" {
		if f, casa := r.reglaQueCasa(ctx, s, m); casa {
			m = aplicarRegla(f, m)
		}
	}
	return parchearSobre(envelope, recibido, m)
}

// parchearSobre cambia en el sobre los campos que difieren entre antes y despues. Los
// demás se quedan con sus bytes. nil si no cambia ninguno, o si el resultado no cabría
// en un documento.
func parchearSobre(envelope []byte, antes, despues api.MailMessage) ([]byte, error) {
	viejos, nuevos := map[string]json.RawMessage{}, map[string]json.RawMessage{}
	for m, campos := range map[*api.MailMessage]*map[string]json.RawMessage{&antes: &viejos, &despues: &nuevos} {
		raw, err := json.Marshal(m)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, campos); err != nil {
			return nil, err
		}
	}
	out := bytes.Clone(envelope)
	cambio := false
	for nombre, valor := range nuevos {
		if bytes.Equal(viejos[nombre], valor) {
			continue
		}
		next, err := patchField(out, nombre, valor)
		clear(out)
		if err != nil {
			return nil, err
		}
		out, cambio = next, true
	}
	if !cambio || len(out) > storage.MaxRecordBytes/2 {
		clear(out)
		return nil, nil
	}
	return out, nil
}

// adoptReceived es el sobre guardado, si es el que corresponde al de la cola: el mismo
// salvo lo que decide quien recibe —la carpeta, las marcas y los campos sacados del
// MIME, que el de la cola no traía—. Si difiere en algo que el servidor selló, se
// devuelve el de la cola, y quien compara verá el conflicto.
func adoptReceived(metadata, stored []byte) ([]byte, error) {
	var sellado, guardado map[string]json.RawMessage
	if json.Unmarshal(metadata, &sellado) != nil || json.Unmarshal(stored, &guardado) != nil {
		return nil, ErrRecord
	}
	for nombre, valor := range sellado {
		if nombre == "mailbox_id" || nombre == "keywords" {
			continue
		}
		if !mismoJSON(valor, guardado[nombre]) {
			return bytes.Clone(metadata), nil
		}
	}
	return bytes.Clone(stored), nil
}

func mismoJSON(a, b json.RawMessage) bool {
	var x, y bytes.Buffer
	return json.Compact(&x, a) == nil && json.Compact(&y, b) == nil && bytes.Equal(x.Bytes(), y.Bytes())
}

// ApplyFilter aplica UNA regla a lo que ya está en la Entrada, porque la persona lo pide.
//
// Un mensaje, una escritura, con mover y marcar juntos: no queda nada a medio aplicar.
// Si algo falla se para ahí, lo hecho se queda hecho y pedirlo otra vez termina el
// resto. No se toca lo que está en otra carpeta ni lo que ya estuvo en la de destino y
// volvió a la Entrada: eso lo sacó la persona a mano.
func (r *Repository) ApplyFilter(parent context.Context, id string) (api.MailFilterApplied, error) {
	regla, entrada, ids, out, err := r.porAplicar(parent, id)
	if err != nil {
		return out, err
	}
	tipo := ""
	if regla.MoveTo != "" {
		tipo = "mailbox"
	}
	var fallo error
	for _, mensaje := range ids {
		cambiado := false
		err := r.changeMessage(parent, []string{mensaje}, tipo, regla.MoveTo, func(m api.MailMessage) (api.MailMessage, error) {
			// Entre mirar y escribir pudo moverlo la persona u otro dispositivo.
			if m.MailboxID != entrada {
				return m, nil
			}
			despues := aplicarRegla(regla, m)
			cambiado = despues.MailboxID != m.MailboxID || len(despues.Keywords) != len(m.Keywords)
			return despues, nil
		})
		if err != nil && !errors.Is(err, ErrNotFound) {
			fallo = err
			break
		}
		if err == nil && cambiado {
			out.Changed++
		}
	}
	// Otro dispositivo pudo aplicar la misma regla a la vez: el resultado es el mismo
	// documento publicado dos veces, y se une ya —también si algo falló después—, sin
	// esperar a la próxima apertura.
	if out.Changed > 0 {
		if err := r.unirLoRepetido(parent); fallo == nil {
			fallo = err
		}
	}
	return out, fallo
}

// porAplicar es la regla, la Entrada y los mensajes que siguen en ella y les toca.
func (r *Repository) porAplicar(parent context.Context, id string) (regla api.MailFilter, entrada string, ids []string, out api.MailFilterApplied, err error) {
	err = r.conSobres(parent, func(ctx context.Context, s storage.AtomicCatalogSnapshot, values []api.MailMessage) error {
		out, ids = api.MailFilterApplied{}, nil
		reglas, err := r.filters(ctx, s)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(reglas, func(f api.MailFilter) bool { return f.ID == id })
		if i < 0 {
			return ErrNotFound
		}
		regla = reglas[i]
		if regla.MoveTo != "" {
			raw, err := r.document(ctx, s, "mailbox", regla.MoveTo)
			clear(raw)
			if err != nil {
				return err
			}
		}
		if entrada, err = r.roleMailbox(ctx, s, "inbox"); err != nil {
			return err
		}
		for _, m := range values {
			if m.MailboxID != entrada || !casaRegla(regla, m) {
				continue
			}
			out.Matched++
			sacado, err := r.estuvoEn(ctx, s, m.ID, regla.MoveTo)
			if err != nil {
				return err
			}
			if sacado {
				out.Skipped++
				continue
			}
			ids = append(ids, m.ID)
		}
		return nil
	})
	return regla, entrada, ids, out, err
}

func (r *Repository) unirLoRepetido(parent context.Context) error {
	return r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		_, err := r.unirDuplicados(ctx, s)
		return err
	})
}

// estuvoEn dice si alguna versión anterior del mensaje estaba en esa carpeta.
func (r *Repository) estuvoEn(ctx context.Context, s storage.AtomicCatalogSnapshot, id, mailbox string) (bool, error) {
	if mailbox == "" {
		return false, nil
	}
	object := objectID("message", id)
	for _, version := range s.History {
		if version.ObjectID != object || version.Commit.State != "live" {
			continue
		}
		raw, err := r.readDocument(ctx, version)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return false, err
		}
		m, document, err := decodeMessage(raw, id)
		clear(raw)
		clear(document.Envelope)
		if err != nil {
			return false, err
		}
		if m.MailboxID == mailbox {
			return true, nil
		}
	}
	return false, nil
}

// conSobres llama a fn con todos los mensajes ya completos. Si faltan sobres por leer,
// los lee por tandas en operaciones aparte, para no tener el buzón cogido.
func (r *Repository) conSobres(parent context.Context, fn func(context.Context, storage.AtomicCatalogSnapshot, []api.MailMessage) error) error {
	antes := -1
	for {
		quedan := 0
		err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
			values, pelados, err := r.mensajes(ctx, s)
			if err != nil {
				return err
			}
			// Sin red, la tanda no avanza: se sigue con lo que hay en vez de repetirla.
			quedan = r.completar(ctx, s, values, pelados)
			if quedan == antes {
				quedan = 0
			}
			if quedan > 0 {
				return ctx.Err()
			}
			return fn(ctx, s, values)
		})
		if err != nil || quedan == 0 {
			return err
		}
		antes = quedan
	}
}

// casaConsulta es la búsqueda del servicio (store.SearchMessages) sobre un mensaje de la
// bóveda: cada criterio que se escribió tiene que cumplirse. El remitente se busca
// también por su nombre, que es lo que se ve en la lista.
func casaConsulta(q model.SearchQuery, terminos []string, m api.MailMessage) bool {
	contiene := func(valores []string, s string) bool {
		return slices.ContainsFunc(valores, func(v string) bool { return buscar.Contiene(v, s) })
	}
	switch {
	case q.From != "" && !contiene([]string{m.From, m.FromName}, q.From),
		q.To != "" && !contiene(m.To, q.To),
		q.Subject != "" && !contiene([]string{m.Subject}, q.Subject),
		q.HasAttachment && !m.HasAttachment,
		q.Unseen && m.Has(api.MailFlagSeen),
		q.Seen && !m.Has(api.MailFlagSeen),
		q.Flagged && !m.Has(api.MailFlagFlagged),
		!q.After.IsZero() && m.ReceivedAt.Before(q.After),
		!q.Before.IsZero() && !m.ReceivedAt.Before(q.Before):
		return false
	}
	if len(terminos) == 0 {
		return true
	}
	texto := strings.Join([]string{m.Subject, m.From, m.FromName, m.Preview, strings.Join(m.To, " "), strings.Join(m.Cc, " ")}, " ")
	return !slices.ContainsFunc(terminos, func(t string) bool { return !buscar.Contiene(texto, t) })
}
