// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

var importedAt = time.Date(2019, 5, 4, 3, 2, 1, 0, time.UTC)

// importedEnvelope es el sobre que sella el servicio para un correo importado: la
// red de un receptor de antes en la Entrada y la carpeta pedida en import.
func importedEnvelope(t *testing.T, id string, raw []byte, target model.ImportTarget) []byte {
	t.Helper()
	envelope, err := json.Marshal(model.InboundEnvelope{
		ID: id, MailboxID: "inbox", Size: int64(len(raw)), ReceivedAt: importedAt,
		Subject: "Importado " + id, From: "origen@example.test", Keywords: []string{api.MailFlagSeen},
		ThreadID: "hilo-" + id, Import: &target,
	})
	if err != nil {
		t.Fatal(err)
	}
	return envelope
}

func (f *fixture) storeImported(t *testing.T, id string, target model.ImportTarget) error {
	t.Helper()
	return f.repo.StoreMessage(t.Context(), "op-"+id, importedEnvelope(t, id, f.raw, target), bytes.NewReader(f.raw), int64(len(f.raw)))
}

// mailboxNamed devuelve las carpetas de la bóveda con ese nombre exacto.
func (f *fixture) mailboxNamed(t *testing.T, name string) []api.Mailbox {
	t.Helper()
	boxes, err := f.repo.Mailboxes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(boxes, func(b api.Mailbox) bool { return b.Name != name })
}

// El receptor lleva lo importado a la carpeta que pidió: la que se llama igual
// sin distinguir mayúsculas, una nueva si no hay (una sola, aunque lleguen varios),
// y la Entrada si la bóveda no tiene el papel pedido ni Archivo. Fecha, marcas y
// asunto son los del origen.
//
// VISTO EN ROJO (2026-12-06), tratando todo sobre como no importado en
// placeImport: «carpetas «Proyectos»: []».
func TestImportadoVaASuCarpeta(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	clientes, err := f.repo.CreateMailbox(t.Context(), "Clientes")
	if err != nil {
		t.Fatal(err)
	}
	// En orden y no en un map: la carpeta nueva toma el nombre del primero que llega,
	// y con el orden aleatorio de un map «PROYECTOS» llegaba antes una de cada diez
	// veces. VISTO EN ROJO (2026-12-06), -count=30 con el map: 3 de 30 con
	// «carpetas «Proyectos»: []».
	for _, c := range []struct {
		id     string
		target model.ImportTarget
	}{
		{"a", model.ImportTarget{MailboxName: "clientes"}},
		{"b", model.ImportTarget{MailboxName: "Proyectos"}},
		{"c", model.ImportTarget{MailboxName: "PROYECTOS"}},
		{"d", model.ImportTarget{MailboxRole: "archive"}},
	} {
		if err := f.storeImported(t, c.id, c.target); err != nil {
			t.Fatalf("%s: %v", c.id, err)
		}
	}
	proyectos := f.mailboxNamed(t, "Proyectos")
	if len(proyectos) != 1 || len(f.mailboxNamed(t, "PROYECTOS")) != 0 {
		t.Fatalf("carpetas «Proyectos»: %+v", proyectos)
	}
	want := map[string]string{"a": clientes.ID, "b": proyectos[0].ID, "c": proyectos[0].ID, "d": "inbox"}
	for id, mailbox := range want {
		messages, _, err := f.repo.Messages(t.Context(), mailbox, "", 50)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(messages, func(m api.MailMessage) bool { return m.ID == id })
		if i < 0 {
			t.Fatalf("%q acabó en %s, quería la carpeta %s", id, mailbox, map[string]string{"a": "Clientes", "b": "Proyectos", "c": "Proyectos", "d": "inbox"}[id])
		}
		m := messages[i]
		if !m.ReceivedAt.Equal(importedAt) || !m.Has(api.MailFlagSeen) || m.Subject != "Importado "+id || m.ThreadID != "hilo-"+id {
			t.Fatalf("%q perdió lo del origen: %+v", id, m)
		}
	}
}

// Si el receptor se corta después de decidir la carpeta, el reintento usa la que
// ya eligió aunque entre medias la hayan renombrado; y volver a entregar lo que ya
// está guardado no crea otra carpeta ni choca con el sobre guardado.
//
// VISTO EN ROJO (2026-12-06), sin adoptar lo ya decidido (decidedImport devolviendo
// siempre nil): «reintento tras el corte: mail: invalid private mailbox record»; y
// adoptando solo el diario: «reentrega: mail: concurrent private revisions require
// resolution».
func TestImportadoReanudaEnLaCarpetaQueYaEligio(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	target := model.ImportTarget{MailboxName: "Proyectos"}
	// 1: el índice de la carpeta nueva; 2: el del MIME, ya con el diario escrito.
	f.crypto.perderIndiceEn = f.crypto.indices + 2
	if err := f.storeImported(t, "x", target); err == nil {
		t.Fatal("el corte no cortó")
	}
	proyectos := f.mailboxNamed(t, "Proyectos")
	if len(proyectos) != 1 {
		t.Fatalf("carpeta creada antes del corte: %+v", proyectos)
	}
	if refusal, err := f.repo.RenameMailbox(t.Context(), proyectos[0].ID, "Trabajo"); err != nil || refusal != "" {
		t.Fatal(refusal, err)
	}
	if err := f.storeImported(t, "x", target); err != nil {
		t.Fatalf("reintento tras el corte: %v", err)
	}
	if refusal, err := f.repo.RenameMailbox(t.Context(), proyectos[0].ID, "Trabajo 2019"); err != nil || refusal != "" {
		t.Fatal(refusal, err)
	}
	if err := f.storeImported(t, "x", target); err != nil {
		t.Fatalf("reentrega: %v", err)
	}
	if again := f.mailboxNamed(t, "Proyectos"); len(again) != 0 {
		t.Fatalf("el reintento creó otra carpeta: %+v", again)
	}
	messages, _, err := f.repo.Messages(t.Context(), proyectos[0].ID, "", 50)
	if err != nil || len(messages) != 1 || messages[0].ID != "x" {
		t.Fatalf("el mensaje no está en la carpeta que se eligió: %+v %v", messages, err)
	}
}
