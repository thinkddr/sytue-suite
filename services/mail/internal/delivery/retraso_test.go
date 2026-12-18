// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// El aviso de retraso sale una vez, a partir de QUEUE_DELAY_NOTICE_AFTER desde que
// se encoló, y nunca de lo que no lo merece: un mensaje automático (la respuesta de
// vacaciones: sería un aviso de un aviso), uno con remitente vacío (los avisos y
// los rebotes salen así) o uno del que ya se avisó.
//
// Tampoco de uno sin copia en Enviados (MessageID nulo): así son las respuestas
// automáticas encoladas antes de la migración 0046, que no dicen que lo son
// (auto_submitted nace false), y las que quien escribió ya ha borrado. En las dos,
// callar es lo inofensivo; un relleno en la migración tocaría filas de cuentas
// congeladas para pasar a la bóveda, cuyo guardián lo rechaza, y el servicio no
// arrancaría.
//
// VISTO EN ROJO (2026-12-07), quitando a mano la comprobación de AutoSubmitted: se
// avisa del retraso de una respuesta automática. Y quitando la de DelayNotifiedAt:
// se avisa otra vez de un retraso ya avisado. Y antes de mirar MessageID: se avisa
// del retraso de un mensaje sin copia en Enviados.
func TestElRetrasoSeAvisaUnaVezYSoloDeLoQueEscribioAlguien(t *testing.T) {
	q := NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{DelayNoticeAfter: 4 * time.Hour})
	encolado := time.Date(2026, 12, 7, 5, 0, 0, 0, time.UTC)
	normal := domain.OutboundMessage{From: "ana@acme.sytue.eu", Recipients: []string{"bea@example.test"}, CreatedAt: encolado, MessageID: uuid.New()}

	if q.tocaAvisarRetraso(normal, encolado.Add(4*time.Hour-time.Minute)) {
		t.Error("se avisa del retraso antes de las 4 h")
	}
	if !q.tocaAvisarRetraso(normal, encolado.Add(4*time.Hour)) {
		t.Fatal("a las 4 h sin entregarse no se avisa del retraso")
	}
	noSeAvisa := map[string]domain.OutboundMessage{}
	automatica := normal
	automatica.AutoSubmitted = true
	noSeAvisa["se avisa del retraso de una respuesta automática"] = automatica
	avisada := normal
	avisada.DelayNotifiedAt = encolado.Add(4 * time.Hour)
	noSeAvisa["se avisa otra vez de un retraso ya avisado"] = avisada
	sinCopia := normal
	sinCopia.MessageID = uuid.Nil
	noSeAvisa["se avisa del retraso de un mensaje sin copia en Enviados"] = sinCopia
	for _, vacio := range []string{"", "<>", " <> "} {
		sinRemitente := normal
		sinRemitente.From = vacio
		noSeAvisa[fmt.Sprintf("se avisa del retraso de un mensaje con remitente %q", vacio)] = sinRemitente
	}
	for porque, it := range noSeAvisa {
		if q.tocaAvisarRetraso(it, encolado.Add(5*time.Hour)) {
			t.Error(porque)
		}
	}

	// Con QUEUE_DELAY_NOTICE_AFTER=0 no se avisa nunca.
	apagado := NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{})
	if apagado.tocaAvisarRetraso(normal, encolado.Add(100*time.Hour)) {
		t.Error("con el aviso apagado (0) se avisa del retraso")
	}
}

// Un umbral que no llega antes que el plazo no avisaría nunca: el worker lo dice
// al arrancar.
//
// VISTO EN ROJO (2026-12-07), quitando a mano el aviso de NewQueueWorker: un aviso
// de retraso a las 200h con un plazo de 120h no se avisa al arrancar.
func TestUnAvisoDeRetrasoQueNoLlegaNuncaSeAvisaAlArrancar(t *testing.T) {
	var registro strings.Builder
	NewQueueWorker(nil, nil, nil, slog.New(slog.NewTextHandler(&registro, nil)), QueueConfig{DelayNoticeAfter: 200 * time.Hour})
	if !strings.Contains(registro.String(), "QUEUE_DELAY_NOTICE_AFTER no llega antes que QUEUE_RETRY_WINDOW") {
		t.Fatalf("un aviso de retraso a las 200h con un plazo de 120h no se avisa al arrancar:\n%s", registro.String())
	}
	registro.Reset()
	NewQueueWorker(nil, nil, nil, slog.New(slog.NewTextHandler(&registro, nil)), QueueConfig{DelayNoticeAfter: 4 * time.Hour})
	if registro.Len() != 0 {
		t.Fatalf("aviso sin motivo:\n%s", registro.String())
	}
}

// A un remitente vacío (<>) no se le avisa de nada, ni de un rebote ni de un
// retraso: un aviso de un aviso es como empiezan los bucles entre servidores. Y
// ni se le busca en la base.
//
// VISTO EN ROJO (2026-12-07), quitando a mano la guarda de notifySender: con el
// remitente «<>», notifySender va a la base a buscarlo (panic: runtime error:
// invalid memory address or nil pointer dereference).
func TestARemitenteVacioNoSeLeAvisaDeNada(t *testing.T) {
	q := NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{})
	for _, causa := range []causaDelAviso{avisoRechazo, avisoPlazo, avisoRetraso} {
		err := func() (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("panic: %v", r)
				}
			}()
			return q.notifySender(context.Background(), domain.OutboundMessage{From: "<>", Recipients: []string{"x@example.test"}}, aviso{causa: causa})
		}()
		if err != nil {
			t.Fatalf("con el remitente «<>», notifySender va a la base a buscarlo (%v)", err)
		}
	}
}

// Una respuesta automática (la de vacaciones, AutoSubmitted) la manda Sytue en nombre de
// la cuenta, no la cuenta. Si rebota o se queda a medias, avisarla es dejarle en la
// Entrada un «No se ha podido entregar» de algo que no escribió, cada vez que alguien le
// escribe desde una dirección que no existe. Por eso a esas filas no se les avisa de
// nada, igual que a un remitente vacío: ni del retraso, ni del rechazo, ni del plazo.
//
// VISTO EN ROJO (2026-12-07), quitando a mano la comprobación de AutoSubmitted de
// notifySender: con causa rechazo, el aviso va a la base a buscar al remitente.
func TestAUnaRespuestaAutomaticaNoSeLeAvisaDeNada(t *testing.T) {
	q := NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{})
	for _, causa := range []causaDelAviso{avisoRechazo, avisoPlazo, avisoRetraso} {
		err := func() (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("panic: %v", r)
				}
			}()
			it := domain.OutboundMessage{From: "ana@acme.sytue.eu", Recipients: []string{"x@example.test"}, AutoSubmitted: true}
			return q.notifySender(context.Background(), it, aviso{causa: causa})
		}()
		if err != nil {
			t.Fatalf("con una respuesta automática, notifySender va a la base a buscar al remitente (%v)", err)
		}
	}
}

// El rebote dice «espera a pasar a la bóveda» solo cuando es verdad: cuando quien
// contestó 450 4.2.1 fue nuestro MX a una cuenta de esta instalación. Gmail
// contesta también 4.2.1 a quien recibe demasiado correo, y eso no tiene nada que
// ver con la bóveda.
//
// VISTO EN ROJO (2026-12-07), quitando a mano la comprobación de que la dirección
// es nuestra: el 450 4.2.1 de un servidor de fuera se toma por la bóveda.
func TestLaBovedaDelDestinatarioSoloSiLoDiceNuestroMX(t *testing.T) {
	boveda := &gosmtp.SMTPError{Code: 450, EnhancedCode: gosmtp.EnhancedCode{4, 2, 1}, Message: "Mailbox temporarily unavailable, try again later"}
	otroAplazamiento := &gosmtp.SMTPError{Code: 451, EnhancedCode: gosmtp.EnhancedCode{4, 3, 0}, Message: "Temporary lookup failure"}
	nuestras := map[string]bool{"bea@acme.sytue.eu": true, "carl@acme.sytue.eu": true}
	esNuestra := func(d string) bool { return nuestras[d] }

	casos := []struct {
		porque     string
		quedan     []string
		respuestas []RechazoRCPT
		quiero     bool
	}{
		{
			"nuestro MX aplaza a una cuenta nuestra por la bóveda",
			[]string{"bea@acme.sytue.eu"},
			conLaMismaRespuesta([]string{"bea@acme.sytue.eu"}, fmt.Errorf("todos los MX fallaron: %w", boveda)), true,
		},
		{
			"el 450 4.2.1 de un servidor de fuera se toma por la bóveda",
			[]string{"ana@gmail.example"},
			conLaMismaRespuesta([]string{"ana@gmail.example"}, boveda), false,
		},
		{
			"otro aplazamiento de nuestro MX se toma por la bóveda",
			[]string{"bea@acme.sytue.eu"},
			conLaMismaRespuesta([]string{"bea@acme.sytue.eu"}, otroAplazamiento), false,
		},
		{
			"si a uno se le aplaza por otra cosa, el aviso no puede decir que es la bóveda",
			[]string{"bea@acme.sytue.eu", "carl@acme.sytue.eu"},
			[]RechazoRCPT{{"bea@acme.sytue.eu", boveda}, {"carl@acme.sytue.eu", otroAplazamiento}},
			false,
		},
		{"sin respuesta del servidor (una colgada) se toma por la bóveda", []string{"bea@acme.sytue.eu"}, nil, false},
		{"sin nadie pendiente se toma por la bóveda", nil, nil, false},
	}
	for _, c := range casos {
		if got := todosEsperanLaBoveda(c.quedan, c.respuestas, esNuestra); got != c.quiero {
			if c.quiero {
				t.Errorf("%s, y el aviso no lo dice", c.porque)
			} else {
				t.Error(c.porque)
			}
		}
	}
	// La consulta a la base solo se hace cuando la respuesta es la de la bóveda.
	preguntas := 0
	todosEsperanLaBoveda([]string{"bea@acme.sytue.eu"}, conLaMismaRespuesta([]string{"bea@acme.sytue.eu"}, errors.New("i/o timeout")),
		func(string) bool { preguntas++; return true })
	if preguntas != 0 {
		t.Errorf("un aplazamiento cualquiera pregunta %d veces a la base si la dirección es nuestra", preguntas)
	}
}

// Una fila que el barrido ha recogido QUEUE_MAX_RECOVERIES veces está envenenada:
// lo más probable es que el mensaje tumbe el proceso cada vez que se intenta, y
// rebota en vez de volver a la cola (D24). Con 0, sin tope.
//
// VISTO EN ROJO (2026-12-07), con `>` en vez de `>=` a mano: a la tercera recogida
// con QUEUE_MAX_RECOVERIES=3 la fila vuelve a la cola.
func TestUnaFilaRecogidaTresVecesEstaEnvenenada(t *testing.T) {
	q := NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{MaxRecoveries: 3})
	if q.envenenada(domain.OutboundMessage{Recoveries: 2}) {
		t.Error("a la segunda recogida la fila ya rebota")
	}
	if !q.envenenada(domain.OutboundMessage{Recoveries: 3}) {
		t.Error("a la tercera recogida con QUEUE_MAX_RECOVERIES=3 la fila vuelve a la cola")
	}
	sinTope := NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{})
	if sinTope.envenenada(domain.OutboundMessage{Recoveries: 1000}) {
		t.Error("con QUEUE_MAX_RECOVERIES=0 una fila rebota por quedarse a medias")
	}

	// Su motivo dice cuántas veces, y lo que contestó el destino antes, sin arrastrar
	// el de las colgadas anteriores.
	it := domain.OutboundMessage{Recoveries: 3, LastError: motivoColgada(domain.OutboundMessage{LastError: "450 4.2.1 espera"})}
	if got, quiero := motivoEnvenenada(it), "la entrega se quedó a medias 3 veces y se ha dejado de intentar; antes: 450 4.2.1 espera"; got != quiero {
		t.Errorf("motivo = %q; quiero %q", got, quiero)
	}
}
