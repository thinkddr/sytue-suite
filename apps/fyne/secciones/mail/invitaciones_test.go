// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
)

const correoInvitacion = "From: Luis <luis@ejemplo.eu>\r\nTo: ada@example.com\r\nMIME-Version: 1.0\r\n" +
	"Content-Type: text/calendar; charset=utf-8; method=METODO\r\n\r\n" +
	"BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Prueba//ES\r\nMETHOD:METODO\r\nBEGIN:VEVENT\r\nUID:evento-1@ejemplo.eu\r\n" +
	"DTSTAMP:20261120T090000Z\r\nDTSTART:20261201T090000Z\r\nDTEND:20261201T100000Z\r\nSUMMARY:Revisión\r\n" +
	"ORGANIZER;CN=Luis:mailto:luis@ejemplo.eu\r\nATTENDEE;RSVP=TRUE:mailto:ada@example.com\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

// VISTO EN ROJO: `nuevoBuzon` no enchufaba las invitaciones, así que la suite no enseñaba la
// tarjeta que la web y la edición local sí.
func TestLaInvitacionDeFueraSeContestaPorCalendar(t *testing.T) {
	m := montarBuzonDeAda(t)
	m.red.poner("mail", "GET /api/v1/messages/m1/raw", strings.ReplaceAll(correoInvitacion, "METODO", "REQUEST"))
	m.red.poner("mail", "GET /api/v1/messages/m2/raw", strings.ReplaceAll(correoInvitacion, "METODO", "CANCEL"))
	m.red.poner("calendar", "POST /api/v1/invitations/import", `{"uid":"evento-1@ejemplo.eu","partstat":"TENTATIVE","reply_sent":true}`)
	inv := m.buzon.Invitaciones
	if inv == nil {
		t.Fatal("el buzón montado no lee invitaciones: falta ConInvitaciones en nuevoBuzon")
	}
	r, ok, err := inv.LeerInvitacion(t.Context(), "m1")
	if err != nil || !ok || r.Resumen != "Revisión" || r.NombreOrganizador != "Luis" || !r.Contestable {
		t.Fatalf("%+v %v %v", r, ok, err)
	}
	if m.red.alServidor("calendar") {
		t.Error("leerla ya se lo cuenta al servidor")
	}
	if _, ok, err := inv.LeerInvitacion(t.Context(), "m2"); ok || err != nil {
		t.Errorf("una cancelación se ofrece contestar: %v %v", ok, err)
	}
	enviada, err := inv.ContestarInvitacion(t.Context(), "m1", "TENTATIVE")
	p, pedida := m.red.pedida("calendar", http.MethodPost, "/api/v1/invitations/import")
	var cuerpo struct{ ICS, Partstat string }
	if err != nil || !enviada || !pedida || p.token != tokenDeAda || json.Unmarshal([]byte(p.cuerpo), &cuerpo) != nil ||
		cuerpo.Partstat != "TENTATIVE" || !strings.Contains(cuerpo.ICS, "UID:evento-1@ejemplo.eu") {
		t.Errorf("la respuesta no llegó a Calendar con la sesión de la cuenta: %v %v %+v", enviada, err, p)
	}
}

type servicioConLimite struct {
	mailUI.Servicio
	limite int64
}

func (s servicioConLimite) MessageByteLimit() int64 { return s.limite }

func TestInvitacionRespetaMessageByteLimit(t *testing.T) {
	m := montarBuzonDeAda(t)
	m.red.poner("mail", "GET /api/v1/messages/m1/raw", strings.ReplaceAll(correoInvitacion, "METODO", "REQUEST"))
	inv := invitaciones{correo: servicioConLimite{Servicio: m.buzon.S, limite: 32}}
	if _, ok, err := inv.LeerInvitacion(t.Context(), "m1"); ok || err == nil {
		t.Fatalf("con MessageByteLimit=32 no respetó el tope: ok=%v err=%v", ok, err)
	}
}
