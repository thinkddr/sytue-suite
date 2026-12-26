// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package smtp

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/emersion/go-sasl"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/delivery"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

type buzonFijo struct {
	modo string
	err  error
}

func (b buzonFijo) PrivateStorageState(ctx context.Context, owner string) (storage.LegacyMigrationState, error) {
	t, err := tenancy.From(ctx)
	if err != nil || t.Slug != "acme" || owner != "sub-1" {
		return storage.LegacyMigrationState{}, errors.New("se preguntó por otra persona")
	}
	return storage.LegacyMigrationState{Mode: b.modo}, b.err
}

type encoladorCongelado struct{}

func (encoladorCongelado) Submit(context.Context, delivery.SubmitMessage) error {
	return store.ErrPrivateStorageFrozen
}

// Con el correo en la bóveda no se envía por SMTP: la copia de Enviados se quedaría sin
// cifrar en el buzón antiguo. Es un rechazo permanente en AUTH y en MAIL —antes, un 451 en
// DATA que el cliente reintentaba para siempre—; si no se puede saber, temporal.
//
// VISTO EN ROJO (2026-12-22): sin la comprobación, «AUTH con {modo:frozen}: <nil>
// (autenticada=true)» y «MAIL con {modo:frozen}: <nil>»; sin el caso de DATA, «SMTP error
// 451: Could not queue message».
func TestConElCorreoEnLaBovedaNoSeEnviaPorSMTP(t *testing.T) {
	for _, tc := range []struct {
		buzon  buzonFijo
		quiero int
	}{
		{buzonFijo{modo: "legacy"}, 0},
		{buzonFijo{modo: "building"}, 550},
		{buzonFijo{modo: "frozen"}, 550},
		{buzonFijo{modo: "legacy", err: errors.New("base caída")}, 454},
	} {
		s := sesionAutenticada(t, "ana@acme.eu", 5)
		s.tenant, s.d.Buzones = "acme", tc.buzon
		if err := s.Mail("ana@acme.eu", nil); codigoSMTP(err) != tc.quiero {
			t.Errorf("MAIL con %+v: %v; quiero %d", tc.buzon, err, tc.quiero)
		}
		s.authenticated = false
		s.d.Verifier = verificador{subject: "sub-1", tenant: "acme", address: "ana@acme.eu"}
		srv, err := s.Auth(sasl.Plain)
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = srv.Next([]byte("\x00ana@acme.eu\x00contraseña"))
		if codigoSMTP(err) != tc.quiero || s.authenticated != (tc.quiero == 0) {
			t.Errorf("AUTH con %+v: %v (autenticada=%v); quiero %d", tc.buzon, err, s.authenticated, tc.quiero)
		}
	}
	s := sesionAutenticada(t, "ana@acme.eu", 5)
	s.d.Outbound = encoladorCongelado{}
	if err := s.Mail("ana@acme.eu", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Rcpt("bea@otra.eu", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Data(strings.NewReader("From: ana@acme.eu\r\n\r\nhola")); codigoSMTP(err) != 550 {
		t.Errorf("DATA: %v; quiero 550", err)
	}
}
