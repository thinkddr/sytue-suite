// SPDX-License-Identifier: Apache-2.0
package model

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

// La regla de la carpeta de lo importado, la misma en el servicio y en la bóveda.
//
// VISTO EN ROJO (2026-12-06), probando la Entrada antes que el Archivo en el último
// paso: «papel desconocido: fue a inbox (crear ""), quería archive (crear "")». Y
// quitando la preferencia por la carpeta de arriba en pickMailbox: «"Clientes"
// repetida: fue a b-sub (crear ""), quería z-top (crear "")».
func TestPlaceImport(t *testing.T) {
	boxes := []MailboxRef{
		{ID: "inbox", Name: "Inbox", Role: "inbox"},
		{ID: "archive", Name: "Archivo", Role: "archive"},
		{ID: "sent", Name: "Enviados", Role: "sent"},
		{ID: "z-top", Name: "Clientes"},
		{ID: "b-sub", Name: "clientes", Nested: true},
	}
	creatable := func(name string) bool { return name != "No/Creable" }
	cases := []struct {
		label      string
		target     ImportTarget
		id, create string
	}{
		{"papel", ImportTarget{MailboxRole: "SENT", MailboxName: "Sent Mail"}, "sent", ""},
		{"papel desconocido", ImportTarget{MailboxRole: "despensa"}, "archive", ""},
		{`"Clientes" repetida`, ImportTarget{MailboxName: "CLIENTES"}, "z-top", ""},
		{"nueva", ImportTarget{MailboxName: "Proyectos"}, "", "Proyectos"},
		{"papel sin carpeta, con nombre", ImportTarget{MailboxRole: "junk", MailboxName: "Spam"}, "", "Spam"},
		{"no se puede crear", ImportTarget{MailboxName: "No/Creable"}, "archive", ""},
		{"nada", ImportTarget{}, "archive", ""},
	}
	for _, tc := range cases {
		id, create := PlaceImport(boxes, tc.target, creatable)
		if id != tc.id || create != tc.create {
			t.Errorf("%s: fue a %s (crear %q), quería %s (crear %q)", tc.label, id, create, tc.id, tc.create)
		}
	}
	// El orden en que se listan no cambia nada.
	reversed := slices.Clone(boxes)
	slices.Reverse(reversed)
	if id, _ := PlaceImport(reversed, ImportTarget{MailboxName: "clientes"}, creatable); id != "z-top" {
		t.Errorf("con otro orden fue a %s", id)
	}
	if id, _ := PlaceImport(boxes[:1], ImportTarget{MailboxRole: "archive"}, nil); id != "inbox" {
		t.Errorf("sin Archivo fue a %q, quería la Entrada", id)
	}
	if id, create := PlaceImport(nil, ImportTarget{MailboxName: "x"}, nil); id != "" || create != "" {
		t.Errorf("sin carpetas eligió %q / %q", id, create)
	}
}

// El sobre del SMTP no cambia ni un byte: los receptores de antes y la
// reconciliación del núcleo, que compara el sobre guardado byte a byte, lo leen
// como siempre.
//
// VISTO EN ROJO (2026-12-06), quitando el omitempty de Subject: «el sobre del SMTP
// cambió: {"id":"m","mailbox_id":"inbox","size":3,"received_at":"2026-12-06T10:00:00Z","subject":""}».
func TestInboundEnvelopeDelSMTPNoCambia(t *testing.T) {
	raw, err := json.Marshal(InboundEnvelope{ID: "m", MailboxID: "inbox", Size: 3, ReceivedAt: time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)})
	if err != nil || string(raw) != `{"id":"m","mailbox_id":"inbox","size":3,"received_at":"2026-12-06T10:00:00Z"}` {
		t.Fatalf("el sobre del SMTP cambió: %s", raw)
	}
}
