// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/smtptest"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// Un mensaje a tres dominios que se retrasan da UN aviso, que nombra todas las
// direcciones (D22, H4): en el texto para la persona, con el motivo de cada
// dominio, y en la parte que leen los programas, una entrada «delayed» por
// dirección. Antes eran tres avisos iguales, uno por fila de la cola.
//
// VISTO EN ROJO (2026-12-14), con la fila «Direcciones» sacada de it.Recipients a
// mano: el aviso no dice «Direcciones: bea@example.test, eva@otro.example.test,
// fil@tercero.example.test, gus@tercero.example.test». Y sin el bucle de las
// hermanas en informeDeEntrega: la parte message/delivery-status tiene 2 bloques;
// quiero 5.
func TestUnAvisoDeRetrasoNombraTodasLasFilasDelMensaje(t *testing.T) {
	t.Parallel()
	encolado := time.Date(2026, 12, 7, 5, 0, 0, 0, time.UTC)
	ultimo := encolado.Add(3*time.Hour + 50*time.Minute)
	it := domain.OutboundMessage{
		From: "ana@acme.sytue.eu", Recipients: []string{"bea@example.test"}, Subject: "Acta",
		CreatedAt: encolado, Attempts: 4,
	}
	a := aviso{
		causa: avisoRetraso, motivo: "SMTP error 451: greylisted", hasta: encolado.Add(PlazoDeReintentos),
		respuestas: conLaMismaRespuesta(it.Recipients, aplazamiento451),
		otras: []domain.OutboundMessage{
			{
				ID: uuid.New(), Recipients: []string{"eva@otro.example.test"}, Attempts: 7, UpdatedAt: ultimo,
				LastError: "dial tcp: lookup mx.otro.example.test: no such host",
			},
			{
				ID: uuid.New(), Recipients: []string{"fil@tercero.example.test", "gus@tercero.example.test"}, Attempts: 2, UpdatedAt: ultimo,
				LastError: "fil@tercero.example.test: SMTP error 452: Mailbox over quota; gus@tercero.example.test: SMTP error 451: Temporary lookup failure",
			},
		},
	}
	raw := buildBounceNotice(it, a, "mx.acme.sytue.eu", encolado.Add(4*time.Hour))

	texto := enUnaLinea(textoParaLaPersona(raw))
	for _, quiero := range []string{
		"Direcciones: bea@example.test, eva@otro.example.test, fil@tercero.example.test, gus@tercero.example.test",
		"Intentos: 7",
		"Motivo: example.test: SMTP error 451: greylisted",
		"otro.example.test: dial tcp: lookup mx.otro.example.test: no such host",
		// El motivo que ya nombra cada dirección va sin el dominio delante.
		"fil@tercero.example.test: SMTP error 452: Mailbox over quota; gus@tercero.example.test",
	} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("el aviso agrupado no dice %q:\n%s", quiero, texto)
		}
	}
	if strings.Contains(texto, "tercero.example.test: fil@") {
		t.Errorf("el motivo que ya nombra sus direcciones lleva el dominio delante:\n%s", texto)
	}
	if n := strings.Count(texto, "Asunto: Acta"); n != 1 {
		t.Errorf("el aviso agrupado dice el asunto %d veces:\n%s", n, texto)
	}

	bloques := informe(t, raw)
	if len(bloques) != 5 {
		t.Fatalf("la parte message/delivery-status tiene %d bloques; quiero 5 (el del mensaje y uno por dirección):\n%s", len(bloques), raw)
	}
	nombradas := make([]string, 0, len(bloques)-1)
	for _, d := range bloques[1:] {
		nombradas = append(nombradas, strings.TrimPrefix(d["Final-Recipient"], "rfc822; "))
		if d["Action"] != "delayed" || !strings.HasPrefix(d["Status"], "4.") || d["Will-Retry-Until"] == "" {
			t.Errorf("%s: Action %q, Status %q, Will-Retry-Until %q; quiero delayed, 4.x.x y la fecha",
				d["Final-Recipient"], d["Action"], d["Status"], d["Will-Retry-Until"])
		}
	}
	if !slices.Equal(nombradas, a.direcciones(it)) {
		t.Errorf("el informe nombra %v; quiero %v", nombradas, a.direcciones(it))
	}
	// El último intento de una hermana es el de su fila, no el de esta.
	if got := bloques[2]["Last-Attempt-Date"]; got != fechaRFC(ultimo) {
		t.Errorf("Last-Attempt-Date de la hermana = %q; quiero %q", got, fechaRFC(ultimo))
	}
}

// El worker manda el aviso de retraso con las filas hermanas que la reserva se ha
// llevado, y si el aviso no sale, suelta la reserva en TODAS: si soltara solo la
// suya, de las hermanas no se avisaría nunca, porque su reserva seguiría puesta.
//
// VISTO EN ROJO (2026-12-14), soltando a mano solo []uuid.UUID{it.ID}: se sueltan
// 1 filas de 3. Y sin pasar reserva.Hermanas al aviso: el aviso de retraso nombra
// 0 filas hermanas; quiero 2.
func TestUnAvisoDeRetrasoAgrupadoSeSueltaEnTodasSusFilas(t *testing.T) {
	hermanas := []domain.OutboundMessage{
		{ID: uuid.New(), Recipients: []string{"eva@otro.example.test"}, LastError: "SMTP error 451: greylisted"},
		{ID: uuid.New(), Recipients: []string{"fil@tercero.example.test"}, LastError: "SMTP error 451: greylisted"},
	}
	cola := &colaQueRecuerda{hermanas: hermanas}
	q, avisos := workerConCola(cola, emisorQueContesta{err: aplazamiento451}, QueueConfig{DelayNoticeAfter: 4 * time.Hour})
	fila := filaDeAna(5*time.Hour, 0)
	q.deliver(context.Background(), fila)
	if len(*avisos) != 1 || len((*avisos)[0].otras) != len(hermanas) {
		n := -1
		if len(*avisos) == 1 {
			n = len((*avisos)[0].otras)
		}
		t.Fatalf("el aviso de retraso nombra %d filas hermanas; quiero %d (%d avisos)", n, len(hermanas), len(*avisos))
	}

	cola = &colaQueRecuerda{hermanas: hermanas}
	q, _ = workerConCola(cola, emisorQueContesta{err: aplazamiento451}, QueueConfig{DelayNoticeAfter: 4 * time.Hour})
	q.avisar = func(context.Context, domain.OutboundMessage, aviso) error { return errors.New("S3 caído") }
	fila = filaDeAna(5*time.Hour, 0)
	q.deliver(context.Background(), fila)
	sueltas := make([]uuid.UUID, 0, len(cola.sueltas))
	for _, s := range cola.sueltas {
		sueltas = append(sueltas, s.id)
	}
	for _, quiero := range []uuid.UUID{fila.ID, hermanas[0].ID, hermanas[1].ID} {
		if !slices.Contains(sueltas, quiero) {
			t.Fatalf("se sueltan %d filas de 3: falta %s", len(sueltas), quiero)
		}
	}
}

// lastErrorTrasAplazar es lo que el worker deja en last_error de una fila de Ana a
// `destinatarios` cuando el servidor de destino contesta `rcpt` en RCPT (vacío:
// lo acepta). Por el camino de verdad, SMTPSender.Send contra un servidor SMTP y
// deliver hasta MarkDeferred, y no un texto escrito a mano: la primera versión de
// esta prueba usaba un last_error sin el «todos los MX fallaron: » que Send pone
// delante, y probaba un formato que el worker no escribe nunca.
func lastErrorTrasAplazar(t *testing.T, rcpt func(string) string, destinatarios ...string) string {
	t.Helper()
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: rcpt})
	cola := &colaQueRecuerda{}
	q, _ := workerConCola(cola, sender, QueueConfig{BaseBackoff: time.Minute})
	fila := filaDeAna(time.Minute, 0)
	fila.Recipients = destinatarios
	q.deliver(t.Context(), fila)
	if len(cola.diferidas) != 1 {
		t.Fatalf("la fila a %v no se ha aplazado: %+v", destinatarios, cola.diferidas)
	}
	return cola.diferidas[0].motivo
}

// De una fila hermana no hay respuesta con su código ampliado, solo el texto que
// quedó en last_error, y aun así el aviso tiene que decir que el correo de quien
// espera a pasar a la bóveda está en Sytue: antes de agrupar, el aviso de esa fila
// lo decía. Nuestro MX solo contesta 450 a quien espera a la bóveda, y la dirección
// tiene que ser de esta instalación. Los last_error son los que escribe el worker:
// el de una fila que el destino aplaza entera (con «todos los MX fallaron: »
// delante, que es lo más corriente), el de una entrega parcial y el de una colgada.
//
// VISTO EN ROJO (2026-12-14), con el last_error de verdad y esperaLaBovedaSegun sin
// quitar el «todos los MX fallaron: »: con una sola dirección, bea@acme.sytue.eu no
// espera a la bóveda según «todos los MX fallaron: SMTP error 450: Mailbox
// temporarily unavailable, try again later»; con dos, se pierde la primera.
// Antes, buscando con strings.Contains en vez de partir last_error por
// direcciones: x@acme.sytue.eu se tomaba por la bóveda porque el 450 era para
// ox@acme.sytue.eu; y sin esNuestra en las hermanas, dora@gmail.example se tomaba
// por la bóveda con un 450 de otro servidor.
func TestLaBovedaDeLasHermanasSeLeeDeSuLastError(t *testing.T) {
	t.Parallel()
	const vault = "450 4.2.1 Mailbox temporarily unavailable, try again later"
	rcpt := func(d string) string {
		switch d {
		case "bea@acme.sytue.eu", "carl@acme.sytue.eu", "ox@acme.sytue.eu", "dora@gmail.example":
			return vault
		case "dani@acme.sytue.eu":
			return "451 4.3.0 Temporary lookup failure"
		}
		return ""
	}
	sola := lastErrorTrasAplazar(t, rcpt, "bea@acme.sytue.eu")
	dos := lastErrorTrasAplazar(t, rcpt, "bea@acme.sytue.eu", "carl@acme.sytue.eu")
	mezcla := lastErrorTrasAplazar(t, rcpt, "bea@acme.sytue.eu", "dani@acme.sytue.eu")
	parcial := lastErrorTrasAplazar(t, rcpt, "bea@acme.sytue.eu", "eli@acme.sytue.eu", "dani@acme.sytue.eu")
	parecida := lastErrorTrasAplazar(t, rcpt, "ox@acme.sytue.eu", "eli@acme.sytue.eu")
	otro := lastErrorTrasAplazar(t, rcpt, "dani@acme.sytue.eu")
	colgada := motivoColgada(domain.OutboundMessage{LastError: sola})
	if !strings.HasPrefix(sola, prefijoTodosLosMX) {
		t.Fatalf("el last_error de una fila aplazada entera ya no empieza por %q: %q; revisa esta prueba", prefijoTodosLosMX, sola)
	}

	casos := []struct {
		lastError, destinatario string
		quiero                  bool
	}{
		{sola, "bea@acme.sytue.eu", true},
		{dos, "bea@acme.sytue.eu", true},
		{dos, "carl@acme.sytue.eu", true},
		{mezcla, "bea@acme.sytue.eu", true},
		{mezcla, "dani@acme.sytue.eu", false},
		{parcial, "bea@acme.sytue.eu", true},
		{parcial, "dani@acme.sytue.eu", false},
		{parecida, "x@acme.sytue.eu", false},
		{otro, "dani@acme.sytue.eu", false},
		{colgada, "bea@acme.sytue.eu", true},
		{"dial tcp: i/o timeout", "bea@acme.sytue.eu", false},
		{"", "bea@acme.sytue.eu", false},
	}
	for _, c := range casos {
		if got := esperaLaBovedaSegun(c.lastError, c.destinatario); got != c.quiero {
			t.Errorf("%s espera a la bóveda = %v según %q; quiero %v", c.destinatario, got, c.lastError, c.quiero)
		}
	}

	boveda := &gosmtp.SMTPError{Code: 450, EnhancedCode: gosmtp.EnhancedCode{4, 2, 1}, Message: "Mailbox temporarily unavailable, try again later"}
	nuestras := map[string]bool{"bea@acme.sytue.eu": true, "carl@acme.sytue.eu": true, "x@acme.sytue.eu": true}
	it := domain.OutboundMessage{Recipients: []string{"x@acme.sytue.eu"}}
	a := aviso{
		respuestas: conLaMismaRespuesta(it.Recipients, boveda),
		otras: []domain.OutboundMessage{
			{Recipients: []string{"bea@acme.sytue.eu", "carl@acme.sytue.eu"}, LastError: dos},
			{Recipients: []string{"dora@gmail.example"}, LastError: lastErrorTrasAplazar(t, rcpt, "dora@gmail.example")},
		},
	}
	got := direccionesQueEsperanLaBoveda(it, a, func(d string) bool { return nuestras[d] })
	if quiero := []string{"x@acme.sytue.eu", "bea@acme.sytue.eu", "carl@acme.sytue.eu"}; !slices.Equal(got, quiero) {
		t.Errorf("esperan la bóveda %v; quiero %v", got, quiero)
	}
}
