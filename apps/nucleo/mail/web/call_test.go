// SPDX-License-Identifier: Apache-2.0
package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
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
