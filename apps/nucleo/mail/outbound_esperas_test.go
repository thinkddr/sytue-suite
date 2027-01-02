// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// envioDePrueba prepara el repositorio para enviar por un relevo de prueba.
func envioDePrueba(t *testing.T, f *importFixture, asunto string) (api.MailOutgoing, *outboundTransportFixture) {
	t.Helper()
	raw := revisionMIME(t, asunto)
	transport := &outboundTransportFixture{raw: raw}
	f.repo.cfg.Submission = transport
	f.repo.cfg.AuthorizeSubmission = func(context.Context) error { return nil }
	return api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: raw, Consent: model.SMTPConsent}, transport
}

// Un envío que no avanza (el relevo no lo acepta, o su recibo se queda sin decidir)
// se reintentaba en cada paso del trabajador, cada 5 s y para siempre. Ahora espera
// el doble tras cada intento sin avance, con tope, y no se pierde ni se deja de
// intentar: sigue pendiente, y en cuanto avanza vuelve al paso normal.
//
// VISTO EN ROJO (2026-12-14), con `toca` siempre cierto (sin esperas): «en 5 s,
// intentos 1 y no 0» y «tras el segundo fallo no espera 20 s: 1».
func TestLoQueNoAvanzaEsperaCadaVezMas(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	input, transport := envioDePrueba(t, f, "No avanza")
	caido := errors.New("el relevo no contesta")
	intentos := 0
	f.repo.cfg.AuthorizeSubmission = func(context.Context) error {
		intentos++
		return caido
	}
	if _, err := f.repo.PrepareOutbound(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	ahora := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	esperas := nuevasEsperas(func() time.Time { return ahora })
	paso := func(tras time.Duration) int {
		t.Helper()
		ahora = ahora.Add(tras)
		antes := intentos
		if err := f.repo.pasoDeEnvios(t.Context(), nil, esperas); err != nil {
			t.Fatal(err)
		}
		return intentos - antes
	}
	if n := paso(0); n != 1 {
		t.Fatalf("el primer paso no lo intenta: %d", n)
	}
	if n := paso(5 * time.Second); n != 0 {
		t.Errorf("en 5 s, intentos %d y no 0", n)
	}
	if n := paso(5 * time.Second); n != 1 {
		t.Errorf("a los 10 s no lo vuelve a intentar: %d", n)
	}
	if n := paso(15 * time.Second); n != 0 {
		t.Errorf("tras el segundo fallo no espera 20 s: %d", n)
	}
	if n := paso(5 * time.Second); n != 1 {
		t.Errorf("a los 20 s no lo vuelve a intentar: %d", n)
	}
	for range 10 {
		paso(topeDeEspera)
	}
	if espera := esperas.porEnvio[input.Operation].siguiente.Sub(ahora); espera != topeDeEspera {
		t.Errorf("tras muchos fallos espera %v y no el tope, %v", espera, topeDeEspera)
	}
	if n := paso(topeDeEspera); n != 1 {
		t.Errorf("con el tope de espera ya no lo intenta: %d", n)
	}
	if pending, err := f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 1 {
		t.Fatalf("esperar perdió el envío: %d %v", len(pending), err)
	}

	f.repo.cfg.AuthorizeSubmission = func(context.Context) error { intentos++; return nil }
	if n := paso(topeDeEspera); n == 0 || transport.sent != 1 {
		t.Fatalf("al volver el relevo no sale: intentos %d, enviados %d", n, transport.sent)
	}
	if pending, err := f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Errorf("salió y sigue pendiente: %d %v", len(pending), err)
	}
	if len(esperas.porEnvio) != 0 {
		t.Errorf("la espera de lo que ya salió sigue apuntada: %v", esperas.porEnvio)
	}
}

// Un fallo temporal del servidor de destino (buzón lleno, MX caído, greylisting) deja
// el destino otra vez en «ready» en el relevo (deliverPrivateRecipient en
// services/mail), y Submit devuelve ese recibo sin error. Es el reintento real más
// común, y el trabajador lo daba por avance: volvía a entregarlo cada 5 s mientras la
// app estuviera abierta, desde la IP de salida compartida contra el MX de destino.
// Ahora un «ready» que vuelve igual espera como cualquier otro envío que no avanza.
//
// VISTO EN ROJO (2026-12-14), con el avance de antes (cualquier «ready» o «sending»
// avanza): «a los 5 s lo vuelve a entregar: 1» y «tras el segundo fallo temporal no
// espera 20 s: 1».
func TestUnFalloTemporalDelDestinoEsperaCadaVezMas(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	input, transport := envioDePrueba(t, f, "Buzón lleno")
	transport.state = "ready"
	if _, err := f.repo.PrepareOutbound(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	ahora := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	esperas := nuevasEsperas(func() time.Time { return ahora })
	paso := func(tras time.Duration) int {
		t.Helper()
		ahora = ahora.Add(tras)
		antes := transport.sent
		if err := f.repo.pasoDeEnvios(t.Context(), nil, esperas); err != nil {
			t.Fatal(err)
		}
		return transport.sent - antes
	}
	if n := paso(0); n != 1 {
		t.Fatalf("el primer paso no lo entrega: %d", n)
	}
	if n := paso(5 * time.Second); n != 0 {
		t.Errorf("a los 5 s lo vuelve a entregar: %d", n)
	}
	if n := paso(5 * time.Second); n != 1 {
		t.Errorf("a los 10 s no lo vuelve a intentar: %d", n)
	}
	if n := paso(15 * time.Second); n != 0 {
		t.Errorf("tras el segundo fallo temporal no espera 20 s: %d", n)
	}
	if n := paso(5 * time.Second); n != 1 {
		t.Errorf("a los 20 s no lo vuelve a intentar: %d", n)
	}

	transport.state = "accepted"
	if n := paso(40 * time.Second); n != 1 {
		t.Fatalf("cuando el destino lo acepta no sale: %d", n)
	}
	if pending, err := f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Errorf("salió y sigue pendiente: %d %v", len(pending), err)
	}
	if len(esperas.porEnvio) != 0 {
		t.Errorf("la espera de lo que ya salió sigue apuntada: %v", esperas.porEnvio)
	}
}

// Qué cuenta como avance sin error: lo que espera su hora (Queued), lo que acabó
// (aceptado o cancelado) y un recibo distinto del que vio el intento anterior (algún
// destino pasó de «sending» o «ready» a otro estado). Un recibo que vuelve igual no
// avanza, sea dudoso, mezclado o con destinos que siguen en «ready» o «sending»: un
// «sending» colgado (el relevo cayó entre Claim y Finish) preguntaba al relevo cada 5 s.
//
// VISTO EN ROJO (2026-12-14), con el avance de antes: «un «sending» que se queda igual
// no espera 10s: 0s» y «un «ready» que vuelve tras entregar no espera 10s: 0s».
func TestSoloAvanzaElReciboQueCambia(t *testing.T) {
	t.Parallel()
	ahora := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	e := nuevasEsperas(func() time.Time { return ahora })
	const op = "op"
	recibo := func(estados ...string) api.MailOutgoingStatus {
		return api.MailOutgoingStatus{Receipt: model.SubmissionReceipt{States: estados}}
	}
	espera := func() time.Duration {
		if w, ok := e.porEnvio[op]; ok && w.siguiente.After(ahora) {
			return w.siguiente.Sub(ahora)
		}
		return 0
	}
	for _, caso := range []struct {
		que    string
		status api.MailOutgoingStatus
		espera time.Duration
	}{
		{"un «sending» que se queda igual", recibo("sending"), 10 * time.Second},
		{"el mismo «sending» otra vez", recibo("sending"), 20 * time.Second},
		{"un destino que pasa a aceptado", recibo("accepted", "sending"), 0},
		{"el mismo recibo mezclado otra vez", recibo("accepted", "sending"), 10 * time.Second},
		{"el que falla después", recibo("accepted", "failed"), 0},
		{"un mezclado definitivo", recibo("accepted", "failed"), 10 * time.Second},
		{"el mismo mezclado otra vez", recibo("accepted", "failed"), 20 * time.Second},
		{"lo que espera su hora", api.MailOutgoingStatus{Queued: true, Receipt: model.SubmissionReceipt{States: []string{"ready"}}}, 0},
		{"un «ready» que vuelve tras entregar", recibo("ready"), 10 * time.Second},
		{"el aceptado", recibo("accepted", "accepted"), 0},
	} {
		e.apuntar(op, caso.status, nil)
		if got := espera(); got != caso.espera {
			t.Errorf("%s no espera %v: %v", caso.que, caso.espera, got)
		}
	}
	if _, ok := e.porEnvio[op]; ok {
		t.Error("lo aceptado sigue apuntado")
	}
	e.apuntar(op, recibo("ready"), nil)
	e.apuntar(op, api.MailOutgoingStatus{Receipt: model.SubmissionReceipt{Canceled: true, States: []string{"canceled"}}}, nil)
	if _, ok := e.porEnvio[op]; ok {
		t.Error("lo cancelado sigue apuntado")
	}
}

// La espera es para lo que no avanza por sí mismo (un 5xx que no se va, un registro que
// no vale, un recibo que se queda), no para lo que solo espera a otro: la valla de una
// fusión (503 `private_storage_admission_closed`) o la red. Con el tope de 10 min, un
// envío pedido durante una fusión larga (`compose.sendAfterMerge`: «saldrá cuando
// termine») podía salir hasta 10 min después de acabar, y nada reiniciaba la espera. Ahora
// eso espera como mucho topeAnteLaValla: sale, como mucho, medio minuto después.
//
// VISTO EN ROJO (2026-12-14), sin distinguir la valla ni la red: «fusión: espera 10m0s y
// no 30s» (y lo mismo para la valla del relevo y sin red).
func TestLaFusionYLaRedNoFrenanMasDeMedioMinuto(t *testing.T) {
	t.Parallel()
	ahora := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	const op = "op"
	tras := func(err error, veces int) time.Duration {
		e := nuevasEsperas(func() time.Time { return ahora })
		for range veces {
			e.apuntar(op, api.MailOutgoingStatus{}, err)
		}
		return e.porEnvio[op].siguiente.Sub(ahora)
	}
	for que, err := range map[string]error{
		"fusión":           fmt.Errorf("guardar el envío: %w", api.ErrFusionEnCurso),
		"valla del relevo": &api.Error{Status: 503, Body: `{"error":{"code":"private_storage_admission_closed"}}`},
		"sin red":          &url.Error{Op: "Post", URL: "https://mail.example.test", Err: errors.New("connection refused")},
	} {
		if got := tras(err, 1); got != 10*time.Second {
			t.Errorf("%s: el primer intento espera %v y no 10s", que, got)
		}
		if got := tras(err, 20); got != topeAnteLaValla {
			t.Errorf("%s: espera %v y no %v", que, got, topeAnteLaValla)
		}
	}
	for que, err := range map[string]error{
		"5xx del relevo":  &api.Error{Status: 502},
		"otro 503":        &api.Error{Status: 503, Body: `{"error":{"code":"unavailable"}}`},
		"registro dañado": ErrRecord,
	} {
		if got := tras(err, 20); got != topeDeEspera {
			t.Errorf("%s: espera %v y no %v", que, got, topeDeEspera)
		}
	}
}
