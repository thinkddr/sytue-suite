// SPDX-License-Identifier: Apache-2.0
package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/webport"
)

type borraHasta struct {
	hechos int
	err    error
	ids    []string
}

func (b *borraHasta) DeleteMany(_ context.Context, ids []string) (int, error) {
	b.ids = ids
	return b.hechos, b.err
}

// `messages.delete` es un contrato con la web (purgeEmails en privateMailApi.ts): recibe
// `ids` y contesta `deleted` y `failed`. Es un error solo si no se eliminó ninguno.
func TestLoQueContestaEliminarVariosEsLoQueLeeLaWeb(t *testing.T) {
	fallo := errors.New("retención legal")
	repo := &borraHasta{hechos: 2, err: fallo}
	value, _, err := eliminados(t.Context(), repo, []string{"b", "a", "b", "c"})
	raw, _ := json.Marshal(value)
	if err != nil || string(raw) != `{"deleted":2,"failed":1}` || !slices.Equal(repo.ids, []string{"a", "b", "c"}) {
		t.Errorf("a medias: %s %v (se pidió %v)", raw, err, repo.ids)
	}
	if _, _, err := eliminados(t.Context(), &borraHasta{err: fallo}, []string{"a"}); !errors.Is(err, fallo) {
		t.Error("sin eliminar ninguno no dice por qué:", err)
	}
	if _, _, err := invoke(t.Context(), nil, Call{Action: "messages.delete", Params: []byte(`{"id":"a"}`)}, nil); !errors.Is(err, webport.ErrRejected) {
		t.Error("parámetros de otra llamada:", err)
	}
	muchos := make([]string, maxEliminar+1)
	for i := range muchos {
		muchos[i] = fmt.Sprintf("m%d", i)
	}
	params, _ := json.Marshal(map[string]any{"ids": muchos})
	if _, _, err := invoke(t.Context(), nil, Call{Action: "messages.delete", Params: params}, nil); !errors.Is(err, privateMail.ErrRecord) {
		t.Error("más de los que caben:", err)
	}
}

// Lo que contestan `outbound.commit` y `scheduled.cancel` es un contrato con la web
// (privateMailApi.ts), que lo lee con estos nombres exactos: con el recibo cancelado,
// `draft` es el borrador al que volvió el mensaje, y el redactor lo adopta como suyo.
// Si el nombre o la forma cambiaran aquí, la web dejaría de adoptarlo sin que nada
// fallara: volverían a quedar dos copias en Borradores.
//
// VISTO EN ROJO (2026-12-14), con la etiqueta `json:"Draft"` en confirmado: «outbound.commit
// cancelado contesta las claves [Attempt Draft Queued Receipt ReleaseAt]».
func TestLoQueContestanConfirmarYCancelarEsLoQueLeeLaWeb(t *testing.T) {
	op := uuid.NewString()
	claves := func(value any) (map[string]json.RawMessage, []string) {
		t.Helper()
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var campos map[string]json.RawMessage
		if err := json.Unmarshal(raw, &campos); err != nil {
			t.Fatal(err)
		}
		return campos, slices.Sorted(maps.Keys(campos))
	}
	estado := api.MailOutgoingStatus{
		Attempt:   api.MailOutgoingAttempt{Epoch: uuid.NewString(), Operation: op},
		Receipt:   model.SubmissionReceipt{Operation: op, Canceled: true, States: []string{"canceled"}},
		ReleaseAt: time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC),
	}

	campos, nombres := claves(confirmado(estado, op))
	if !slices.Equal(nombres, []string{"Attempt", "Queued", "Receipt", "ReleaseAt", "draft"}) {
		t.Fatalf("outbound.commit cancelado contesta las claves %v", nombres)
	}
	var draft string
	if err := json.Unmarshal(campos["draft"], &draft); err != nil || draft != api.MailOutboundMessageID(op) {
		t.Errorf("el borrador devuelto es %q y no %q (%v)", draft, api.MailOutboundMessageID(op), err)
	}
	var recibo struct {
		Canceled bool     `json:"canceled"`
		States   []string `json:"states"`
	}
	if err := json.Unmarshal(campos["Receipt"], &recibo); err != nil || !recibo.Canceled || !slices.Equal(recibo.States, []string{"canceled"}) {
		t.Errorf("el recibo no dice que se canceló: %s (%v)", campos["Receipt"], err)
	}
	var intento struct {
		Operation string `json:"operation"`
	}
	if err := json.Unmarshal(campos["Attempt"], &intento); err != nil || intento.Operation != op {
		t.Errorf("el intento no lleva su operación: %s (%v)", campos["Attempt"], err)
	}

	estado.Receipt = model.SubmissionReceipt{Operation: op, States: []string{"accepted"}}
	if _, nombres := claves(confirmado(estado, op)); slices.Contains(nombres, "draft") {
		t.Errorf("un envío que no se canceló dice a qué borrador volvió: %v", nombres)
	}

	if campos, nombres := claves(cancelado("outgoing_x")); !slices.Equal(nombres, []string{"draft"}) || string(campos["draft"]) != `"outgoing_x"` {
		t.Errorf("scheduled.cancel contesta %v", campos)
	}
	if _, nombres := claves(cancelado("")); len(nombres) != 0 {
		t.Errorf("scheduled.cancel sin borrador contesta las claves %v", nombres)
	}
}

// VISTO EN ROJO: salía «luis@obra.example» a secas, y con «Prado» a medio escribir no se
// guardaba el borrador.
func TestLoCompuestoEnLaWebLlevaLosNombres(t *testing.T) {
	in := composeInput{
		From: "Ada@example.org", FromName: "Ada Lovelace", Subject: "Obra",
		To: []string{`"Prado, Luis" <luis@obra.example>`, "ana@obra.example"}, Bcc: []string{`"Zoë" <zoe@obra.example>`},
	}
	s, err := in.salida("ada@example.org")
	if err != nil {
		t.Fatal(err)
	}
	if s.DeNombre != "Ada Lovelace" || s.Nombres["luis@obra.example"] != "Prado, Luis" || s.Nombres["zoe@obra.example"] != "Zoë" ||
		!slices.Equal(s.Para, []string{"luis@obra.example", "ana@obra.example"}) || !slices.Equal(s.Cco, []string{"zoe@obra.example"}) {
		t.Errorf("sin los nombres: %+v", s)
	}
	// El nombre de la persona no es el del alias.
	in.From = "ventas@example.org"
	if s, _ := in.salida("ada@example.org"); s.DeNombre != "" {
		t.Errorf("el alias sale como %q", s.DeNombre)
	}
	in.To = append(in.To, "Prado")
	if _, err := in.salida("ada@example.org"); err == nil {
		t.Error("se envía a «Prado», que no es una dirección")
	}
	in.Draft = true
	if s, err := in.salida("ada@example.org"); err != nil || len(s.Para) != 2 {
		t.Errorf("con una dirección a medias no se guarda el borrador: %v %v", s.Para, err)
	}
}

func TestLaVistaDelMensajeLlevaNombresEInvitacion(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nMETHOD:REQUEST\r\nEND:VCALENDAR\r\n"
	crudo := func(calendario string) io.ReadCloser {
		return io.NopCloser(strings.NewReader("From: a@example.org\r\nTo: \"Prado, Luis\" <Luis@obra.example>\r\nMIME-Version: 1.0\r\n" +
			"Content-Type: multipart/mixed; boundary=X\r\n\r\n--X\r\nContent-Type: text/plain\r\n\r\nHola\r\n" +
			"--X\r\nContent-Type: text/calendar; method=REQUEST; name=invite.ics\r\n\r\n" + calendario + "\r\n--X--\r\n"))
	}
	v, _, err := viewOf(t.Context(), crudo(ics), 1<<20, -1)
	if err != nil || v.Names["luis@obra.example"] != "Prado, Luis" || strings.TrimSpace(v.Calendar) != strings.TrimSpace(ics) {
		t.Errorf("%v %+v", err, v)
	}
	if n := len(v.Attachments); n != 1 || v.Attachments[0].Size != int64(len(ics)) {
		t.Errorf("el .ics deja de contarse como adjunto: %+v", v.Attachments)
	}
	// Bajarlo como adjunto da sus bytes, y uno enorme no viaja en la vista.
	if _, cuerpo, err := viewOf(t.Context(), crudo(ics), 1<<20, 0); err != nil || string(cuerpo) != ics {
		t.Errorf("%v %q", err, cuerpo)
	}
	grande := strings.Repeat("X", maxCalendar+1)
	if v, _, err := viewOf(t.Context(), crudo(grande), 1<<20, -1); err != nil || v.Calendar != "" || v.Attachments[0].Size != int64(len(grande)) {
		t.Errorf("%v, %d de calendario", err, len(v.Calendar))
	}
}
