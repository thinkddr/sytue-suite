// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// correoSMTP es un correo de verdad y el sobre con el que lo entrega el servidor: el
// mínimo (services/mail/internal/delivery/private_ingress.go).
func correoSMTP(t *testing.T, id, buzon string, cabeceras ...string) (envelope, raw []byte) {
	t.Helper()
	raw = []byte(strings.Join(append(cabeceras, "MIME-Version: 1.0", "Content-Type: text/plain; charset=utf-8", "", "Hola,\r\nte adjunto lo de marzo."), "\r\n"))
	envelope, err := json.Marshal(model.InboundEnvelope{ID: id, MailboxID: buzon, Size: int64(len(raw)), ReceivedAt: importedAt})
	if err != nil {
		t.Fatal(err)
	}
	return envelope, raw
}

func (f *fixture) recibir(t *testing.T, id, buzon string, cabeceras ...string) error {
	t.Helper()
	envelope, raw := correoSMTP(t, id, buzon, cabeceras...)
	return f.repo.StoreMessage(t.Context(), "op-"+id, envelope, bytes.NewReader(raw), int64(len(raw)))
}

func (f *fixture) mensaje(t *testing.T, id string) api.MailMessage {
	t.Helper()
	var out api.MailMessage
	err := f.repo.conSobres(t.Context(), func(_ context.Context, _ storage.AtomicCatalogSnapshot, values []api.MailMessage) error {
		for _, m := range values {
			if m.ID == id {
				out = m
			}
		}
		return nil
	})
	if err != nil || out.ID == "" {
		t.Fatalf("%s: %+v %v", id, out, err)
	}
	return out
}

func (f *fixture) carpeta(t *testing.T, nombre string) string {
	t.Helper()
	box, err := f.repo.CreateMailbox(t.Context(), nombre)
	if err != nil {
		t.Fatal(err)
	}
	return box.ID
}

func (f *fixture) regla(t *testing.T, r api.MailFilter) api.MailFilter {
	t.Helper()
	r.Enabled = true
	creada, err := f.repo.CreateFilter(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	return creada
}

// versiones cuenta cuántas veces se ha escrito un mensaje.
func (f *fixture) versiones(t *testing.T, id string) int {
	t.Helper()
	n := 0
	err := f.repo.run(t.Context(), true, func(_ context.Context, s storage.AtomicCatalogSnapshot) error {
		for _, v := range s.History {
			if v.ObjectID == objectID("message", id) {
				n++
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// El correo que llega por SMTP se guarda con su remitente, su asunto, su extracto y su
// hilo: sin ellos la lista salía «(Sin asunto)» y la búsqueda no lo encontraba.
//
// VISTO EN ROJO (2026-12-22), sin placeReceived en StoreMessage: «hilos: "uno" y "dos"».
func TestLoRecibidoSeGuardaConSuSobre(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	if err := f.recibir(t, "uno", "inbox", "From: Ana Ruiz <ana@example.eu>", "To: yo@example.test", "Subject: =?utf-8?q?Factura_n=C2=BA_7?=", "Message-ID: <uno@example.eu>", "Date: Mon, 21 Dec 2026 10:00:00 +0000"); err != nil {
		t.Fatal(err)
	}
	if err := f.recibir(t, "dos", "inbox", "From: ana@example.eu", "To: yo@example.test", "Subject: Re: Factura", "Message-ID: <dos@example.eu>", "In-Reply-To: <uno@example.eu>"); err != nil {
		t.Fatal(err)
	}
	uno, dos := f.mensaje(t, "uno"), f.mensaje(t, "dos")
	if uno.Subject != "Factura nº 7" || uno.From != "ana@example.eu" || uno.FromName != "Ana Ruiz" || uno.Preview != "Hola, te adjunto lo de marzo." || !uno.ReceivedAt.Equal(importedAt) || uno.Has(api.MailFlagSeen) {
		t.Fatalf("sobre: %+v", uno)
	}
	if uno.ThreadID != "uno" || dos.ThreadID != uno.ThreadID {
		t.Fatalf("hilos: %q y %q", uno.ThreadID, dos.ThreadID)
	}
	if n := f.versiones(t, "uno"); n != 1 {
		t.Fatalf("se escribió %d veces", n)
	}
}

// Un MIME que no se entiende no impide recibir: se guarda como llegó.
func TestLoRecibidoIlegibleSeGuardaIgual(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	raw := []byte("esto no es un correo")
	envelope, _ := json.Marshal(model.InboundEnvelope{ID: "roto", MailboxID: "inbox", Size: int64(len(raw)), ReceivedAt: importedAt})
	if err := f.repo.StoreMessage(t.Context(), "op-roto", envelope, bytes.NewReader(raw), int64(len(raw))); err != nil {
		t.Fatal(err)
	}
	if m := f.mensaje(t, "roto"); m.MailboxID != "inbox" || m.Subject != "" || m.ThreadID != "roto" {
		t.Fatalf("%+v", m)
	}
}

// Lo que se guardó pelado antes de esto se completa al leer, sin reescribirlo, y el
// dispositivo lo recuerda: la segunda vez no vuelve a bajar el MIME.
func TestElSobrePeladoSeCompletaAlLeerSinReescribirlo(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	envelope, raw := correoSMTP(t, "viejo", "inbox", "From: Ana <ana@example.eu>", "Subject: Factura antigua")
	file := storage.Reference{RoomID: f.crypto.binding.Target.RoomID, EventID: "$viejo-file"}
	request := storage.FileRequest{ObjectID: objectID("mime", "viejo"), RevisionID: "viejo-revision", SizeBytes: int64(len(raw)), Metadata: []byte(`{"type":"message/rfc822"}`)}
	f.crypto.files[file] = fileFixture{request: request, data: raw}
	metadata, _ := json.Marshal(header{Kind: kind, Type: "mime", ID: "viejo"})
	body, err := f.crypto.PutStorageObjectAt(t.Context(), f.crypto.binding.Target, "viejo-index", request.ObjectID, "viejo-index", storage.ObjectCommit{Kind: storage.ObjectKind, State: "live", Metadata: metadata, Content: &storage.ContentPointer{Kind: "file", RevisionID: request.RevisionID, Reference: file}})
	if err != nil {
		t.Fatal(err)
	}
	f.crypto.seed(t, "message", "viejo", MessageDocument{Kind: messageKind, Envelope: envelope, MIME: body.Reference})
	f.open(t)
	for range 2 {
		found, err := f.repo.Search(t.Context(), "from:ana subject:antigua", 0, 10)
		if err != nil || len(found) != 1 || found[0].Subject != "Factura antigua" || found[0].Preview == "" {
			t.Fatalf("%+v %v", found, err)
		}
	}
	if n := f.crypto.downloads[file]; n != 1 {
		t.Fatalf("bajó el MIME %d veces", n)
	}
	if n := f.versiones(t, "viejo"); n != 1 {
		t.Fatalf("reescribió el mensaje: %d versiones", n)
	}
	// Otra sesión en el mismo dispositivo lo tiene en su diario.
	f.repo.sobres.vaciar()
	if list, _, err := f.repo.Messages(t.Context(), "inbox", "", 50); err != nil || !strings.Contains(fmt.Sprint(list), "Factura antigua") {
		t.Fatalf("%+v %v", list, err)
	}
	if n := f.crypto.downloads[file]; n != 1 {
		t.Fatalf("volvió a bajar el MIME: %d", n)
	}
}

// Los operadores del servicio, sobre la bóveda. Ninguna consulta sale del dispositivo:
// el banco no tiene red (la pasarela es https://unused.invalid).
//
// VISTO EN ROJO (2026-12-22), sin mirar HasAttachment en casaConsulta:
// «"has:attachment": [b a message], quería [b]».
func TestBuscarConOperadoresEnLaBoveda(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	sobre := func(id, from, name, subject string, to, marcas []string, adjunto bool, dia int) {
		m := api.MailMessage{ID: id, MailboxID: "inbox", ThreadID: id, From: from, FromName: name, Subject: subject, To: to, Keywords: marcas, HasAttachment: adjunto, Preview: "Nos vemos el lunes", Size: 1, ReceivedAt: time.Date(2027, 3, dia, 12, 0, 0, 0, time.UTC)}
		envelope, _ := json.Marshal(m)
		f.crypto.seed(t, "message", id, MessageDocument{Kind: messageKind, Envelope: envelope, MIME: f.body})
	}
	sobre("a", "ana@example.eu", "Ana Núñez", "Informe anual", []string{"yo@example.test"}, []string{api.MailFlagSeen}, false, 1)
	sobre("b", "luis@example.eu", "Luis", "Factura de marzo", []string{"otro@example.test", "equipo@example.test"}, []string{api.MailFlagFlagged}, true, 2)
	f.open(t)
	for consulta, want := range map[string]string{
		"from:ana":                           "a",
		"from:nunez":                         "a", // por el nombre y sin acento
		"from:luis@example.eu":               "b",
		"to:equipo":                          "b",
		`subject:"informe anual"`:            "a",
		"has:attachment":                     "b",
		"is:unread":                          "b message",
		"is:read":                            "a",
		"is:starred":                         "b",
		"after:2027-03-02":                   "b",
		"before:2027-03-02":                  "a message",
		"after:2027-03-01 before:2027-03-02": "a",
		"from:ana factura":                   "",
		"lunes informe":                      "a", // todas las palabras, en cualquier orden
		`"informe lunes"`:                    "",  // la frase, no
		"nota:reunión":                       "",  // un operador que no existe es texto
		"reunion":                            "message",
	} {
		found, err := f.repo.Search(t.Context(), consulta, 0, 50)
		if err != nil {
			t.Fatalf("%q: %v", consulta, err)
		}
		var ids []string
		for _, m := range found {
			ids = append(ids, m.ID)
		}
		if got := strings.Join(ids, " "); got != want {
			t.Errorf("%q: [%s], quería [%s]", consulta, got, want)
		}
	}
}

// Una regla actúa en la misma escritura que guarda el mensaje, solo sobre lo que va a la
// Entrada, y una sola vez: volver a entregar la tarea después de que la persona lo haya
// movido no lo mueve otra vez.
//
// VISTO EN ROJO (2026-12-22), sin decidedImport en placeReceived: «la reentrega dio mail:
// concurrent private revisions require resolution».
func TestLaReglaActuaAlLlegarYUnaSolaVez(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	facturas, spam := f.carpeta(t, "Facturas"), f.carpeta(t, "Otra")
	f.regla(t, api.MailFilter{Name: "facturas", MatchFrom: "ana@", MatchSubject: "factura", MoveTo: facturas, MarkRead: true, MarkFlagged: true})
	f.regla(t, api.MailFilter{Name: "segunda", Priority: 5, MatchFrom: "ana@", MoveTo: spam})
	cabeceras := []string{"From: ana@example.eu", "Subject: Tu FACTURA"}
	if err := f.recibir(t, "uno", "inbox", cabeceras...); err != nil {
		t.Fatal(err)
	}
	m := f.mensaje(t, "uno")
	if m.MailboxID != facturas || !m.Has(api.MailFlagSeen) || !m.Has(api.MailFlagFlagged) || f.versiones(t, "uno") != 1 {
		t.Fatalf("regla: %+v (%d versiones)", m, f.versiones(t, "uno"))
	}
	// Lo que el servicio dejó en otra carpeta (Spam) no pasa por las reglas.
	if err := f.recibir(t, "dos", spam, cabeceras...); err != nil {
		t.Fatal(err)
	}
	if m := f.mensaje(t, "dos"); m.MailboxID != spam || len(m.Keywords) != 0 {
		t.Fatalf("fuera de la Entrada: %+v", m)
	}
	if err := f.repo.MoveMany(t.Context(), []string{"uno"}, "inbox"); err != nil {
		t.Fatal(err)
	}
	if err := f.recibir(t, "uno", "inbox", cabeceras...); err != nil {
		t.Fatalf("la reentrega dio %v", err)
	}
	if m := f.mensaje(t, "uno"); m.MailboxID != "inbox" {
		t.Fatalf("la reentrega lo volvió a mover: %+v", m)
	}
}

// Un corte entre decidir y guardar no pierde el mensaje ni lo decide dos veces: el
// reintento guarda lo decidido aunque la regla ya no exista.
func TestLaReglaSobreviveAUnCorte(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	facturas := f.carpeta(t, "Facturas")
	regla := f.regla(t, api.MailFilter{Name: "facturas", MatchFrom: "ana@", MoveTo: facturas})
	f.crypto.perderIndiceEn = f.crypto.indices + 1
	if err := f.recibir(t, "uno", "inbox", "From: ana@example.eu", "Subject: x"); err == nil {
		t.Fatal("el corte no cortó")
	}
	if err := f.repo.DeleteFilter(t.Context(), regla.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.recibir(t, "uno", "inbox", "From: ana@example.eu", "Subject: x"); err != nil {
		t.Fatal(err)
	}
	if m := f.mensaje(t, "uno"); m.MailboxID != facturas || m.Subject != "x" {
		t.Fatalf("%+v", m)
	}
}

// Una regla que apunta a una carpeta que ya no está, o unas reglas que no se dejan leer,
// no impiden recibir.
func TestSinReglasLegiblesElCorreoLlegaALaEntrada(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	f.crypto.seed(t, "filter", "rota", map[string]any{"id": "otra"})
	if err := f.recibir(t, "uno", "inbox", "From: ana@example.eu", "Subject: x"); err != nil {
		t.Fatal(err)
	}
	if m := f.mensaje(t, "uno"); m.MailboxID != "inbox" || m.From != "ana@example.eu" {
		t.Fatalf("%+v", m)
	}
}

// «Aplicar a lo que ya tengo»: solo la Entrada, una escritura por mensaje, repetible, y
// sin volver a mover lo que la persona sacó a mano.
//
// VISTO EN ROJO (2026-12-22), sin estuvoEn en ApplyFilter: «segunda vez:
// {Matched:1 Changed:1 Skipped:0}».
func TestAplicarUnaReglaALoQueYaHay(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	facturas, otra := f.carpeta(t, "Facturas"), f.carpeta(t, "Otra")
	for _, id := range []string{"a", "b", "c"} {
		if err := f.recibir(t, id, "inbox", "From: ana@example.eu", "Subject: Factura "+id); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.repo.MoveMany(t.Context(), []string{"c"}, otra); err != nil {
		t.Fatal(err)
	}
	regla := f.regla(t, api.MailFilter{Name: "facturas", MatchSubject: "factura", MoveTo: facturas, MarkRead: true})
	aplicar := func(paso string, want api.MailFilterApplied) {
		t.Helper()
		got, err := f.repo.ApplyFilter(t.Context(), regla.ID)
		if err != nil || got != want {
			t.Fatalf("%s: %+v %v", paso, got, err)
		}
	}
	aplicar("primera vez", api.MailFilterApplied{Matched: 2, Changed: 2})
	if m := f.mensaje(t, "a"); m.MailboxID != facturas || !m.Has(api.MailFlagSeen) || f.versiones(t, "a") != 2 {
		t.Fatalf("a: %+v (%d versiones)", m, f.versiones(t, "a"))
	}
	if m := f.mensaje(t, "c"); m.MailboxID != otra {
		t.Fatalf("tocó lo que estaba en otra carpeta: %+v", m)
	}
	if err := f.repo.MoveMany(t.Context(), []string{"a"}, "inbox"); err != nil {
		t.Fatal(err)
	}
	aplicar("segunda vez", api.MailFilterApplied{Matched: 1, Skipped: 1})
	if m := f.mensaje(t, "a"); m.MailboxID != "inbox" {
		t.Fatalf("volvió a mover lo que se sacó a mano: %+v", m)
	}
	if _, err := f.repo.ApplyFilter(t.Context(), uuid.NewString()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("una regla que no existe: %v", err)
	}
}

// aLaVez es el almacén con otro dispositivo escribiendo en medio: alPublicar corre justo
// antes de que se publique la siguiente versión de un mensaje y alListar, al pedir el
// historial por vez número listados.
type aLaVez struct {
	*cryptoFixture
	alPublicar, alListar func()
	listados             int
}

func (c *aLaVez) PutStorageObjectAt(ctx context.Context, target storage.PublicationTarget, transaction, object, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	if f := c.alPublicar; f != nil && object == objectID("message", "uno") {
		c.alPublicar = nil
		f()
	}
	return c.cryptoFixture.PutStorageObjectAt(ctx, target, transaction, object, revision, commit)
}

func (c *aLaVez) StorageObjectHistory(ctx context.Context, room, cursor string, limit int) (storage.ObjectPage, error) {
	if c.alListar != nil {
		c.listados--
		if c.listados == 0 {
			f := c.alListar
			c.alListar = nil
			f()
		}
	}
	return c.cryptoFixture.StorageObjectHistory(ctx, room, cursor, limit)
}

// enOtroDispositivo es una escritura de «uno» que otro dispositivo hace partiendo de lo que
// hay ahora, con esos campos del sobre.
func (f *fixture) enOtroDispositivo(t *testing.T, campos map[string]any) func() {
	t.Helper()
	var antes storage.ObjectVersion
	var doc MessageDocument
	if err := f.repo.run(t.Context(), true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		antes = heads(s, objectID("message", "uno"))[0]
		raw, err := f.repo.readDocument(ctx, antes)
		if err != nil {
			return err
		}
		_, doc, err = decodeMessage(raw, "uno")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for campo, valor := range campos {
		var err error
		if doc.Envelope, err = patchField(doc.Envelope, campo, valor); err != nil {
			t.Fatal(err)
		}
	}
	return func() { f.crypto.seed(t, "message", "uno", doc, antes.Reference) }
}

// Dos dispositivos que aplican la misma regla a la vez publican el mismo documento: se une
// al terminar y el buzón se sigue listando en los dos.
//
// VISTO EN ROJO (2026-12-22), sin unirLoRepetido al final de ApplyFilter: «el buzón deja de
// listarse: mail: concurrent private revisions require resolution».
func TestDosDispositivosAplicanLaMismaRegla(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	c := &aLaVez{cryptoFixture: f.crypto}
	f.repo.cfg.Crypto = c
	f.open(t)
	facturas := f.carpeta(t, "Facturas")
	for _, id := range []string{"uno", "dos", "tres"} {
		if err := f.recibir(t, id, "inbox", "From: ana@example.eu", "Subject: Factura", "Message-ID: <"+id+"@example.eu>"); err != nil {
			t.Fatal(err)
		}
	}
	regla := f.regla(t, api.MailFilter{Name: "facturas", MatchSubject: "factura", MoveTo: facturas, MarkRead: true})
	c.alPublicar = f.enOtroDispositivo(t, map[string]any{"mailbox_id": facturas, "keywords": []string{api.MailFlagSeen}})
	if got, err := f.repo.ApplyFilter(t.Context(), regla.ID); err != nil || got.Matched != 3 {
		t.Fatalf("%+v %v", got, err)
	}
	if c.alPublicar != nil {
		t.Fatal("el otro dispositivo no llegó a escribir")
	}
	if _, err := f.repo.Mailboxes(t.Context()); err != nil {
		t.Fatalf("el buzón deja de listarse: %v", err)
	}
	for _, id := range []string{"uno", "dos", "tres"} {
		if m := f.mensaje(t, id); m.MailboxID != facturas || !m.Has(api.MailFlagSeen) {
			t.Fatalf("%+v", m)
		}
	}
}

// Lo que la persona mueve desde otro dispositivo mientras la regla se aplica se queda donde
// lo puso.
//
// VISTO EN ROJO (2026-12-22), sin mirar en changeMessage que siga en la Entrada:
// «{Matched:1 Changed:1 Skipped:0}».
func TestLoMovidoAManoMientrasSeAplicaNoSeToca(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	c := &aLaVez{cryptoFixture: f.crypto}
	f.repo.cfg.Crypto = c
	f.open(t)
	facturas, otra := f.carpeta(t, "Facturas"), f.carpeta(t, "Otra")
	if err := f.recibir(t, "uno", "inbox", "From: ana@example.eu", "Subject: Factura"); err != nil {
		t.Fatal(err)
	}
	regla := f.regla(t, api.MailFilter{Name: "facturas", MatchSubject: "factura", MoveTo: facturas})
	c.alListar, c.listados = f.enOtroDispositivo(t, map[string]any{"mailbox_id": otra}), 2
	got, err := f.repo.ApplyFilter(t.Context(), regla.ID)
	if err != nil || got != (api.MailFilterApplied{Matched: 1}) {
		t.Fatalf("%+v %v", got, err)
	}
	if m := f.mensaje(t, "uno"); m.MailboxID != otra {
		t.Fatalf("la regla se lo ha llevado a %q", m.MailboxID)
	}
}

func otroDispositivo(t *testing.T, f *fixture) *Repository {
	t.Helper()
	journal, err := offline.OpenWithSecrets(t.TempDir(), &authtest.Secrets{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := f.repo.cfg
	cfg.Journal, cfg.Files = journal, nil
	repo, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := repo.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	return repo
}

// Otro dispositivo que retoma una tarea ya guardada adopta lo que decidió el primero,
// aunque sus reglas digan otra cosa.
func TestOtroDispositivoAdoptaLoDecidido(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	facturas := f.carpeta(t, "Facturas")
	regla := f.regla(t, api.MailFilter{Name: "facturas", MatchFrom: "ana@", MoveTo: facturas})
	if err := f.recibir(t, "uno", "inbox", "From: ana@example.eu", "Subject: x"); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.DeleteFilter(t.Context(), regla.ID); err != nil {
		t.Fatal(err)
	}
	otro := otroDispositivo(t, f)
	envelope, raw := correoSMTP(t, "uno", "inbox", "From: ana@example.eu", "Subject: x")
	if err := otro.StoreMessage(t.Context(), "op-uno", envelope, bytes.NewReader(raw), int64(len(raw))); err != nil {
		t.Fatal(err)
	}
	if m := f.mensaje(t, "uno"); m.MailboxID != facturas || f.versiones(t, "uno") != 1 {
		t.Fatalf("%+v (%d versiones)", m, f.versiones(t, "uno"))
	}
	// Lo que el servidor selló no se adopta si no coincide.
	mal, _ := patchField(envelope, "received_at", importedAt.Add(time.Hour))
	if err := otro.StoreMessage(t.Context(), "op-uno", mal, bytes.NewReader(raw), int64(len(raw))); !errors.Is(err, ErrConflict) {
		t.Fatalf("adoptó un sobre distinto: %v", err)
	}
}
