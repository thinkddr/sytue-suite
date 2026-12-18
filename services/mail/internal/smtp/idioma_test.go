// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package smtp

import (
	"context"
	"io"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/emersion/go-sasl"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/config"
	"git.sytue.eu/sytue/one/services/mail/internal/delivery"
)

// encoladorQueRecuerda hace del encolado de salida: apunta con qué contexto y qué
// mensaje se le pidió encolar.
type encoladorQueRecuerda struct {
	ctx context.Context
	msg delivery.SubmitMessage
}

func (e *encoladorQueRecuerda) Submit(ctx context.Context, msg delivery.SubmitMessage) error {
	e.ctx, e.msg = ctx, msg
	_, err := io.Copy(io.Discard, msg.Body)
	return err
}

// El encolado de un envío por SMTP lleva quién envía y en qué idioma, que es lo que
// delivery.recordarIdioma lee para apuntar en la cuenta el idioma de los avisos de
// la cola (ADR 0087, D22). Antes la sesión ponía solo el tenant, y quien enviaba
// desde Thunderbird o el móvil recibía los avisos en el idioma que hubiera dejado
// la web, o en castellano.
//
// Y nada más que eso: unos claims con roles, scopes u organización harían pasar
// esta sesión por una petición de la API con más de lo que acreditó el AUTH.
//
// Se prueba la conversación entera (AUTH, MAIL, RCPT, DATA) contra un encolado
// falso: lo que cuenta es el contexto con que DATA encola, no el que sabría montar
// la sesión.
//
// VISTO EN ROJO (2026-12-14), con DATA montando a mano el contexto solo con el
// tenant, como antes de D22: «el encolado no lleva claims: recordarIdioma no puede
// apuntar el idioma».
func TestElEncoladoPorSMTPLlevaQuienEnviaYSuIdioma(t *testing.T) {
	encolado := &encoladorQueRecuerda{}
	s := &submissionSession{d: Deps{
		Cfg:      config.Config{MaxRecipients: 10},
		Logger:   slog.New(slog.DiscardHandler),
		Outbound: encolado,
		Verifier: verificador{subject: "sub-ana", tenant: "acme", address: "Ana@acme.sytue.eu", locale: "de"},
	}}
	srv, err := s.Auth(sasl.Plain)
	if err != nil {
		t.Fatalf("Auth(PLAIN): %v", err)
	}
	if _, _, err := srv.Next([]byte("\x00ana@acme.sytue.eu\x00abcd-efgh-ijkl-mnpq-rstu")); err != nil {
		t.Fatalf("credenciales válidas rechazadas: %v", err)
	}
	if err := s.Mail("ana@acme.sytue.eu", nil); err != nil {
		t.Fatalf("MAIL FROM: %v", err)
	}
	if err := s.Rcpt("bea@example.test", nil); err != nil {
		t.Fatalf("RCPT TO: %v", err)
	}
	if err := s.Data(strings.NewReader("From: ana@acme.sytue.eu\r\nSubject: hola\r\n\r\nhola\r\n")); err != nil {
		t.Fatalf("DATA: %v", err)
	}

	ctx := encolado.ctx
	if ctx == nil {
		t.Fatal("DATA no ha encolado nada")
	}
	if tn, err := tenancy.From(ctx); err != nil || tn.Slug != "acme" {
		t.Fatalf("tenant del encolado = %+v, %v; se esperaba acme (RLS)", tn, err)
	}
	c, ok := authn.FromContext(ctx)
	if !ok {
		t.Fatal("el encolado no lleva claims: recordarIdioma no puede apuntar el idioma")
	}
	if c.Subject != "sub-ana" || c.Locale != "de" {
		t.Fatalf("claims del encolado: sub %q, idioma %q; se esperaba sub-ana y de", c.Subject, c.Locale)
	}
	if quiere := (authn.Claims{Subject: "sub-ana", Locale: "de"}); !reflect.DeepEqual(c, quiere) {
		t.Fatalf("el encolado lleva más claims de los que acreditó el AUTH: %+v", c)
	}
	if encolado.msg.Subject != "sub-ana" || encolado.msg.From != "ana@acme.sytue.eu" || !reflect.DeepEqual(encolado.msg.Recipients, []string{"bea@example.test"}) {
		t.Fatalf("lo encolado: %+v", encolado.msg)
	}
}
