// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package imap

import (
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/auditlog"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// Lo que se entrega por FETCH deja traza de acceso con la IP de la conexión: el IMAP
// no pasa por el middleware HTTP, y Thunderbird podía bajarse el buzón entero sin
// que constara. El mismo correo, el mismo día y desde el mismo equipo, una vez; sin
// traza configurada (nil), nada.
func TestLoQueSeEntregaPorIMAPDejaTraza(t *testing.T) {
	reg, traza := auditlog.RegistroDePrueba()
	s := &session{be: &backend{traza: reg}, tenant: "acme", subject: "ana", remoteIP: "203.0.113.7"}
	m := domain.Message{ID: uuid.New()}
	s.leido(m)
	s.leido(m)
	got := traza()
	if len(got) != 1 {
		t.Fatalf("eventos: %d, quiero 1 (%+v)", len(got), got)
	}
	e := got[0]
	if e.Tenant != "acme" || e.Actor != "ana" || e.Accion != "acceso.mail.message.read" ||
		e.Objetivo != m.ID.String() || e.Detalle["via"] != "imap" || e.Detalle["ip"] != "203.0.113.7" {
		t.Fatalf("evento: %+v", e)
	}
	(&session{be: &backend{}, tenant: "acme", subject: "ana"}).leido(m)
}
