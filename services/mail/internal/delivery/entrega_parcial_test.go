// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/smtptest"
)

// destinoQueAplazaYRechaza es un servidor de destino que aplaza a carl (450, lo
// que contesta nuestro MX a una cuenta que tiene que pasar a la bóveda) y no
// conoce a dave (550). Al resto lo acepta.
func destinoQueAplazaYRechaza(address string) string {
	switch address {
	case "carl@example.test", "erin@example.test":
		return "450 4.2.1 Mailbox temporarily unavailable"
	case "dave@example.test":
		return "550 5.1.1 No such user"
	}
	return ""
}

func enviarA(t *testing.T, destinatarios ...string) (*smtptest.Server, bool, error) {
	t.Helper()
	sender, server := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: destinoQueAplazaYRechaza})
	permanente, err := sender.Send(t.Context(), "ana@example.test", destinatarios,
		strings.NewReader("From: ana@example.test\r\nSubject: x\r\n\r\nhola\r\n"))
	return server, permanente, err
}

// Un mensaje a varias personas del mismo dominio sale en una sola fila de la cola
// y en una sola transacción SMTP. Que el destino aplace a una o no conozca a otra
// no puede dejar sin el mensaje a las demás, y lo que queda pendiente es solo de
// quien no lo recibió.
//
// VISTO EN ROJO (2026-12-06): a quién ha llegado el mensaje: [] (err = todos los MX
// fallaron: SMTP error 450: Mailbox temporarily unavailable).
func TestUnRCPTRechazadoNoDejaSinElMensajeALosDemas(t *testing.T) {
	server, permanente, err := enviarA(t, "bea@example.test", "carl@example.test", "dave@example.test")
	if got := server.AcceptedRecipients(); len(got) != 1 || !slices.Equal(got[0], []string{"bea@example.test"}) {
		t.Fatalf("a quién ha llegado el mensaje: %v (err = %v)", got, err)
	}
	var parcial *EntregaParcial
	if permanente || !errors.As(err, &parcial) {
		t.Fatalf("Send = (%v, %v), quiero una entrega parcial", permanente, err)
	}
	if got := destinatariosDe(parcial.Aplazados); !slices.Equal(got, []string{"carl@example.test"}) {
		t.Errorf("aplazados = %v, quiero solo a carl", got)
	}
	if got := destinatariosDe(parcial.Rechazados); !slices.Equal(got, []string{"dave@example.test"}) {
		t.Errorf("rechazados = %v, quiero solo a dave", got)
	}
}

// Sin nadie aceptado, pero con un 4xx y un 5xx, no hay DATA; y no se puede
// devolver un solo resultado para los dos sin equivocarse con uno: la fila entera
// temporal reintentaría a quien no existe hasta agotar intentos, y la fila entera
// permanente rebotaría a quien solo tenía que esperar. Sale como entrega parcial
// sin aceptados.
//
// VISTO EN ROJO (2026-12-06), devolviendo a mano el primer rechazo en vez de la
// entrega parcial: Send = (false, todos los MX fallaron: SMTP error 450: Mailbox
// temporarily unavailable), quiero una entrega parcial sin aceptados.
func TestSinAceptadosYConLasDosClasesSeSeparan(t *testing.T) {
	server, permanente, err := enviarA(t, "carl@example.test", "dave@example.test")
	if got := server.AcceptedRecipients(); len(got) != 0 {
		t.Fatalf("sin destinatarios aceptados se ha mandado el mensaje: %v", got)
	}
	var parcial *EntregaParcial
	if permanente || !errors.As(err, &parcial) {
		t.Fatalf("Send = (%v, %v), quiero una entrega parcial sin aceptados", permanente, err)
	}
	if !slices.Equal(destinatariosDe(parcial.Aplazados), []string{"carl@example.test"}) ||
		!slices.Equal(destinatariosDe(parcial.Rechazados), []string{"dave@example.test"}) {
		t.Fatalf("aplazados %v, rechazados %v", destinatariosDe(parcial.Aplazados), destinatariosDe(parcial.Rechazados))
	}
}

// Si todos fallan igual, el resultado es el de siempre y no una entrega parcial:
// todo temporal deja probar el siguiente MX y reintentar la fila; todo permanente
// la rebota entera.
//
// VISTO EN ROJO (2026-12-06), devolviendo a mano la entrega parcial también en
// este caso: todos aplazados: Send = (false, entrega parcial: 2 aplazados
// (carl@example.test: SMTP error 450: Mailbox temporarily unavailable;
// erin@example.test: SMTP error 450: Mailbox temporarily unavailable), 0
// rechazados ()), quiero el error temporal de siempre.
func TestSiTodosFallanIgualElResultadoEsElDeSiempre(t *testing.T) {
	_, permanente, err := enviarA(t, "carl@example.test", "erin@example.test")
	var parcial *EntregaParcial
	if err == nil || permanente || errors.As(err, &parcial) {
		t.Fatalf("todos aplazados: Send = (%v, %v), quiero el error temporal de siempre", permanente, err)
	}
	_, permanente, err = enviarA(t, "dave@example.test")
	if err == nil || !permanente || errors.As(err, &parcial) {
		t.Fatalf("todos rechazados: Send = (%v, %v), quiero el rebote de siempre", permanente, err)
	}
}

// Si el destino no acepta a ninguno y a todos les contesta de la misma clase, el
// resultado es el de siempre (temporal o permanente), pero el aviso a quien
// escribió tiene que decir lo que le contestó a CADA UNO: con la respuesta del
// primero para todos, un 451 a carl salía como el 450 4.2.1 de bea, y el aviso
// decía que carl esperaba a pasar su correo a la bóveda.
//
// VISTO EN ROJO (2026-12-07), con respuestasDe repartiendo a todos la respuesta
// del primero (lo de antes): a carl le contestó 451 4.3.0 y el aviso dice «450
// 4.2.1 Mailbox temporarily unavailable»; y con los dos rechazados, a erin le
// contestó 5.2.2 y el aviso dice 5.1.1.
func TestSinAceptadosElAvisoDiceLoQueSeLeContestoACadaUno(t *testing.T) {
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(address string) string {
		switch address {
		case "bea@acme.sytue.eu":
			return "450 4.2.1 Mailbox temporarily unavailable"
		case "carl@acme.sytue.eu":
			return "451 4.3.0 Temporary lookup failure"
		case "dave@acme.sytue.eu":
			return "550 5.1.1 No such user"
		case "erin@acme.sytue.eu":
			return "552 5.2.2 Mailbox full"
		}
		return ""
	}})
	enviar := func(destinatarios ...string) (bool, []RechazoRCPT, error) {
		permanente, err := sender.Send(t.Context(), "ana@acme.sytue.eu", destinatarios,
			strings.NewReader("From: ana@acme.sytue.eu\r\nSubject: x\r\n\r\nhola\r\n"))
		return permanente, respuestasDe(destinatarios, err), err
	}

	permanente, respuestas, err := enviar("bea@acme.sytue.eu", "carl@acme.sytue.eu")
	var parcial *EntregaParcial
	if err == nil || permanente || errors.As(err, &parcial) {
		t.Fatalf("todos aplazados: Send = (%v, %v), quiero el error temporal de siempre", permanente, err)
	}
	if got := diagnosticoSMTP(respuestaA(respuestas, "carl@acme.sytue.eu")); got != "451 4.3.0 Temporary lookup failure" {
		t.Errorf("a carl le contestó 451 4.3.0 y el aviso dice %q", got)
	}
	if todosEsperanLaBoveda([]string{"bea@acme.sytue.eu", "carl@acme.sytue.eu"}, respuestas, func(string) bool { return true }) {
		t.Error("el aviso dice que carl, a quien se le contestó 451 4.3.0, espera a pasar su correo a la bóveda")
	}
	// El motivo que queda en last_error y en el aviso nombra a cada uno.
	for _, quiero := range []string{"bea@acme.sytue.eu: ", "carl@acme.sytue.eu: "} {
		if !strings.Contains(err.Error(), quiero) {
			t.Errorf("el motivo no dice qué se le contestó a %s: %v", strings.TrimSuffix(quiero, ": "), err)
		}
	}

	permanente, respuestas, err = enviar("dave@acme.sytue.eu", "erin@acme.sytue.eu")
	if err == nil || !permanente || errors.As(err, &parcial) {
		t.Fatalf("todos rechazados: Send = (%v, %v), quiero el rebote de siempre", permanente, err)
	}
	if got := estadoDe(avisoRechazo, respuestaA(respuestas, "erin@acme.sytue.eu")); got != "5.2.2" {
		t.Errorf("a erin le contestó 5.2.2 y el aviso dice %s", got)
	}

	// Con un solo destinatario, el motivo es el de siempre, sin su dirección delante.
	_, respuestas, err = enviar("carl@acme.sytue.eu")
	if strings.Contains(err.Error(), "carl@acme.sytue.eu") || diagnosticoSMTP(respuestaA(respuestas, "carl@acme.sytue.eu")) != "451 4.3.0 Temporary lookup failure" {
		t.Errorf("un solo destinatario: motivo %q, respuestas %v", err, respuestas)
	}
}
