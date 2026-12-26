// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package imap

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

type buzonFijo struct {
	modo string
	err  error
}

func (b buzonFijo) PrivateStorageState(ctx context.Context, owner string) (storage.LegacyMigrationState, error) {
	t, err := tenancy.From(ctx)
	if err != nil || t.Slug != "acme" || owner != "ana" {
		return storage.LegacyMigrationState{}, errors.New("se preguntó por otra persona")
	}
	return storage.LegacyMigrationState{Mode: b.modo}, b.err
}

type identidadFija struct{}

func (identidadFija) Authenticate(context.Context, string, string) (subject, tenant, address string, err error) {
	return "ana", "acme", "ana@acme.eu", nil
}

// Con el correo en la bóveda, IMAP no lo sirve: ni se entra, con un motivo claro, ni una
// sesión abierta de antes sigue leyendo o cambiando el buzón antiguo. A medio pasar, igual,
// y si no se puede saber, tampoco. El store es nil a propósito: si una orden llegara a la
// base, la prueba caería.
//
// VISTO EN ROJO (2026-12-22): sin la comprobación de Login, o sin la de carpetas o
// mensajes, la orden llega al store y la prueba cae con un puntero nulo.
func TestConElCorreoEnLaBovedaNoHayIMAP(t *testing.T) {
	for _, tc := range []struct {
		buzon buzonFijo
		code  imap.ResponseCode
		texto string
	}{
		{buzonFijo{modo: "frozen"}, imap.ResponseCodeNoPerm, "end-to-end encrypted"},
		{buzonFijo{modo: "building"}, imap.ResponseCodeNoPerm, "end-to-end encrypted"},
		{buzonFijo{modo: "legacy", err: errors.New("base caída")}, imap.ResponseCodeUnavailable, "try again later"},
	} {
		be := &backend{auth: identidadFija{}, buzones: tc.buzon, logger: slog.New(slog.DiscardHandler)}
		sesion := func() *session {
			return &session{be: be, tenant: "acme", subject: "ana", selected: &domain.Mailbox{}}
		}
		seq := imap.SeqSetNum(1)
		for orden, hacer := range map[string]func(*session) error{
			"LOGIN":   func(s *session) error { return s.Login("ana@acme.eu", "contraseña") },
			"LIST":    func(s *session) error { return s.List(nil, "", []string{"*"}, nil) },
			"SELECT":  func(s *session) error { _, err := s.Select("INBOX", nil); return err },
			"STATUS":  func(s *session) error { _, err := s.Status("INBOX", nil); return err },
			"CREATE":  func(s *session) error { return s.Create("Nueva", nil) },
			"DELETE":  func(s *session) error { return s.Delete("Vieja") },
			"RENAME":  func(s *session) error { return s.Rename("Vieja", "Nueva", nil) },
			"FETCH":   func(s *session) error { return s.Fetch(nil, seq, nil) },
			"SEARCH":  func(s *session) error { _, err := s.Search(0, nil, nil); return err },
			"STORE":   func(s *session) error { return s.Store(nil, seq, nil, nil) },
			"COPY":    func(s *session) error { _, err := s.Copy(seq, "Otra"); return err },
			"MOVE":    func(s *session) error { return s.Move(nil, seq, "Otra") },
			"EXPUNGE": func(s *session) error { return s.Expunge(nil, nil) },
		} {
			err, ok := errors.AsType[*imap.Error](hacer(sesion()))
			if !ok || err.Type != imap.StatusResponseTypeNo || err.Code != tc.code || !strings.Contains(err.Text, tc.texto) {
				t.Errorf("%s con %+v: %v", orden, tc.buzon, err)
			}
		}
	}
	be := &backend{buzones: buzonFijo{modo: "legacy"}, logger: slog.New(slog.DiscardHandler)}
	if err := be.servible((&session{be: be}).tenantCtx("acme"), "ana"); err != nil {
		t.Errorf("con el correo en el servidor: %v", err)
	}
}
