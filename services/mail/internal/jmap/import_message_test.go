// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jmap

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// fakeLegacy es la admisión en claro: las carpetas de la cuenta, las que se crean y
// el mensaje que se guarda.
type fakeLegacy struct {
	mailboxes []domain.Mailbox
	created   []string
	inserted  *domain.Message
}

func (f *fakeLegacy) Mailboxes(context.Context) ([]domain.Mailbox, error) { return f.mailboxes, nil }

func (f *fakeLegacy) CreateMailbox(_ context.Context, name string) (domain.Mailbox, error) {
	f.created = append(f.created, name)
	mailbox := domain.Mailbox{ID: uuid.New(), Name: name}
	f.mailboxes = append(f.mailboxes, mailbox)
	return mailbox, nil
}

func (f *fakeLegacy) Insert(_ context.Context, message *domain.Message) error {
	message.ID = uuid.New()
	copied := *message
	f.inserted = &copied
	return nil
}

func (f *fakeLegacy) ReservarBlobCompartido(context.Context, string, string, int64) (bool, bool, error) {
	return false, false, nil
}
func (f *fakeLegacy) MarcarBlobListo(context.Context, string) error       { return nil }
func (f *fakeLegacy) LiberarBlobCompartido(context.Context, string) error { return nil }

// fakeImporter decide como store.AdmitImport: con plan, la cuenta está en la
// bóveda y se sella; sin él, se llama a la admisión en claro.
type fakeImporter struct {
	plan      *store.PrivateInboundPlan
	admitErr  error
	legacy    *fakeLegacy
	recipient store.ResolvedAddress
	roles     []domain.SpecialUse
	size      int64
	sealed    *model.InboundEnvelope
	sealedRaw []byte
}

func (f *fakeImporter) AdmitImport(_ context.Context, recipient store.ResolvedAddress, roles []domain.SpecialUse, size int64, legacy func(store.LegacyImport) error) (*store.PrivateInboundPlan, error) {
	f.recipient, f.roles, f.size = recipient, roles, size
	if f.admitErr != nil {
		return nil, f.admitErr
	}
	if f.plan != nil {
		return f.plan, nil
	}
	return nil, legacy(f.legacy)
}

func (f *fakeImporter) PersistPrivateInbound(_ context.Context, _ objectstore.PrivateIngressObjects, _ store.PrivateInboundPlan, envelope model.InboundEnvelope, raw []byte) error {
	f.sealed, f.sealedRaw = &envelope, bytes.Clone(raw)
	return nil
}

var _ messageImporter = (*fakeImporter)(nil)

var (
	importAccount = domain.Account{ID: uuid.New(), Subject: "user-1", Address: "ada@sytue.eu"}
	importInbox   = domain.Mailbox{ID: uuid.New(), Name: "Inbox", Role: domain.RoleInbox}
	importArchive = domain.Mailbox{ID: uuid.New(), Name: "Archivo", Role: domain.RoleArchive}
	importSent    = domain.Mailbox{ID: uuid.New(), Name: "Enviados", Role: domain.RoleSent}
	importClients = domain.Mailbox{ID: uuid.New(), Name: "Clientes"}
)

const importMIME = "From: Ana <ana@example.org>\r\nTo: ada@sytue.eu\r\nSubject: Presupuesto\r\n" +
	"Date: Fri, 01 Mar 2024 10:00:00 +0000\r\nMessage-ID: <respuesta@example.org>\r\n" +
	"In-Reply-To: <medio@example.org>\r\nReferences: <raiz@example.org> <medio@example.org>\r\n\r\nCuerpo del correo\r\n"

func importAPI(importer *fakeImporter, blobs *fakeBlobs) *API {
	api := newAPI(&fakeStore{acc: importAccount, bySubject: importAccount}, blobs, nil)
	api.cfg.MaxMessageBytes = 64 << 10
	api.importer = importer
	return api
}

func importRequestFor(header url.Values, body string) *http.Request {
	r := req(http.MethodPost, "/api/v1/messages/import", body, true, nil)
	r.Header.Set(importHeader, header.Encode())
	return r
}

func importHeaderValues(role, name string, keywords ...string) url.Values {
	values := url.Values{"receivedAt": {"2023-12-24T18:30:00Z"}, "keyword": keywords}
	if role != "" {
		values.Set("mailboxRole", role)
	}
	if name != "" {
		values.Set("mailboxName", name)
	}
	return values
}

// Con el buzón en claro, la carpeta se elige con la regla de la bóveda: la que se
// llama igual sin distinguir mayúsculas, una nueva si no hay ninguna, y el Archivo
// si el nombre no se puede crear en el servidor. Fecha y marcas, las del origen.
//
// VISTO EN ROJO (2026-12-06), comparando el nombre con == en model.PlaceImport:
// «"clientes": acabó en clientes con [clientes] creadas; quería Clientes y []». Y
// pasando creatable nil en legacyImportMailbox: «"Proyectos": acabó en Archivo con
// [] creadas; quería Proyectos y [Proyectos]».
func TestImportarEnClaroEligeLaCarpetaYConservaFechaYMarcas(t *testing.T) {
	cases := []struct {
		role, name string
		want       string
		created    []string
	}{
		{name: "clientes", want: "Clientes"},
		{role: "sent", name: "Sent Mail", want: "Enviados"},
		{name: "Proyectos", want: "Proyectos", created: []string{"Proyectos"}},
		// «/» es legal en la bóveda pero no en el servidor: al Archivo, no a la basura.
		{name: "Trabajo/2023", want: "Archivo"},
		{role: "despensa", want: "Archivo"},
	}
	for _, tc := range cases {
		t.Run(tc.role+tc.name, func(t *testing.T) {
			legacy := &fakeLegacy{mailboxes: []domain.Mailbox{importInbox, importArchive, importSent, importClients}}
			importer := &fakeImporter{legacy: legacy}
			blobs := &fakeBlobs{}
			rec := httptest.NewRecorder()
			importAPI(importer, blobs).importMessage(rec, importRequestFor(importHeaderValues(tc.role, tc.name, "$seen", "$flagged", "$seen"), importMIME))
			if rec.Code != http.StatusCreated || legacy.inserted == nil {
				t.Fatalf("estado %d: %s", rec.Code, rec.Body.String())
			}
			var got string
			for _, mailbox := range legacy.mailboxes {
				if mailbox.ID == legacy.inserted.MailboxID {
					got = mailbox.Name
				}
			}
			if got != tc.want || !slices.Equal(legacy.created, tc.created) {
				t.Fatalf("%q: acabó en %s con %v creadas; quería %s y %v", tc.name, got, legacy.created, tc.want, tc.created)
			}
			m := legacy.inserted
			if !m.ReceivedAt.Equal(time.Date(2023, 12, 24, 18, 30, 0, 0, time.UTC)) || !slices.Equal(m.Flags, []string{domain.FlagFlagged, domain.FlagSeen}) {
				t.Fatalf("fecha %v y marcas %v: no son las del origen", m.ReceivedAt, m.Flags)
			}
			if m.AccountID != importAccount.ID || m.SizeBytes != int64(len(importMIME)) || blobs.putKey == "" || m.BlobKey != blobs.putKey {
				t.Fatalf("mensaje guardado: %+v (blob %q)", m, blobs.putKey)
			}
			if importer.recipient.AccountID != importAccount.ID || importer.recipient.Subject != importAccount.Subject || importer.size != int64(len(importMIME)) {
				t.Fatalf("admisión: %+v tamaño %d", importer.recipient, importer.size)
			}
		})
	}
}

// Con el buzón en la bóveda, el mensaje se sella con su sobre y nada se guarda en
// claro: ni sobre en PostgreSQL ni blob en S3. El sobre lleva lo que la lista de la
// bóveda enseña, la fecha y las marcas del origen y la carpeta pedida.
//
// VISTO EN ROJO (2026-12-06), guardando el blob antes de la admisión: «el mensaje
// de la bóveda se guardó también en claro: blob
// "shared/mensajes/acme/786bed2b….eml", sobre <nil>, carpetas []».
func TestImportarALaBovedaSellaSinTocarElBuzonEnClaro(t *testing.T) {
	plan := &store.PrivateInboundPlan{TaskID: "tarea", MailboxID: importArchive.ID, ReceivedAt: time.Now()}
	importer := &fakeImporter{plan: plan, legacy: &fakeLegacy{}}
	blobs := &fakeBlobs{}
	rec := httptest.NewRecorder()
	importAPI(importer, blobs).importMessage(rec, importRequestFor(importHeaderValues("", "Proyectos", "$seen"), importMIME))
	if rec.Code != http.StatusAccepted || importer.sealed == nil {
		t.Fatalf("estado %d: %s", rec.Code, rec.Body.String())
	}
	if blobs.putKey != "" || importer.legacy.inserted != nil || len(importer.legacy.created) != 0 {
		t.Fatalf("el mensaje de la bóveda se guardó también en claro: blob %q, sobre %v, carpetas %v", blobs.putKey, importer.legacy.inserted, importer.legacy.created)
	}
	var body map[string]string
	if json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["id"] != importer.sealed.ID {
		t.Fatalf("la respuesta no da el id del sobre: %s", rec.Body.String())
	}
	e := importer.sealed
	if !bytes.Equal(importer.sealedRaw, []byte(importMIME)) || e.Size != int64(len(importMIME)) || e.MailboxID != importArchive.ID.String() {
		t.Fatalf("sobre: %+v", e)
	}
	if e.Import == nil || *e.Import != (model.ImportTarget{MailboxName: "Proyectos"}) {
		t.Fatalf("la carpeta pedida no viaja en el sobre: %+v", e.Import)
	}
	if !e.ReceivedAt.Equal(time.Date(2023, 12, 24, 18, 30, 0, 0, time.UTC)) || e.Date == nil || !e.Date.Equal(time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC)) || !slices.Equal(e.Keywords, []string{domain.FlagSeen}) {
		t.Fatalf("fecha %v / %v y marcas %v", e.ReceivedAt, e.Date, e.Keywords)
	}
	if e.Subject != "Presupuesto" || e.From != "ana@example.org" || e.FromName != "Ana" || !slices.Equal(e.To, []string{"ada@sytue.eu"}) {
		t.Fatalf("lo que enseña la lista: %+v", e)
	}
	if !slices.Equal(importer.roles, []domain.SpecialUse{domain.RoleArchive, domain.RoleInbox}) {
		t.Fatalf("cadena de buzones de sistema: %v", importer.roles)
	}
}

// El hilo de lo importado sale de la raíz de References: la respuesta y el
// original importados por separado quedan en la misma conversación.
//
// VISTO EN ROJO (2026-12-06), leyendo In-Reply-To antes que References: «la
// respuesta (hilo-4ed2bcf4…) y su raíz (hilo-b219aece…) quedaron en hilos
// distintos».
func TestImportarAgrupaPorLaRaizDeReferences(t *testing.T) {
	root := "From: ada@sytue.eu\r\nMessage-ID: <RAIZ@example.org>\r\nSubject: Presupuesto\r\n\r\nHola\r\n"
	reply := importThreadID([]byte(importMIME), "<respuesta@example.org>", "a")
	original := importThreadID([]byte(root), "<RAIZ@example.org>", "b")
	if reply != original || !strings.HasPrefix(reply, "hilo-") || strings.Contains(reply, "raiz") {
		t.Fatalf("la respuesta (%s) y su raíz (%s) quedaron en hilos distintos", reply, original)
	}
	if alone := importThreadID([]byte("Subject: suelto\r\n\r\nx"), "", "propio"); alone != "propio" {
		t.Fatalf("un mensaje sin Message-ID ni referencias se juntó con otros: %s", alone)
	}
}

// Un correo a cientos de personas no deja de importarse por no caber su sobre en
// la cola: se recortan las listas, que siguen enteras en el MIME.
//
// VISTO EN ROJO (2026-12-06), devolviendo ingress.ErrContract sin recortar en
// fitEnvelope: «un sobre de 37977 bytes no cabe: ingress: invalid or changed
// delivery binding».
func TestImportarRecortaElSobreHastaQueCabe(t *testing.T) {
	to := make([]string, 600)
	for i := range to {
		to[i] = "persona" + strings.Repeat("x", 40) + "@example.org"
	}
	envelope := model.InboundEnvelope{ID: uuid.NewString(), MailboxID: uuid.NewString(), To: to, Cc: to[:10]}
	if raw, _ := json.Marshal(envelope); len(raw) <= ingress.MaxMetadataBytes {
		t.Fatal("el caso no pasa del límite: no prueba nada")
	}
	if err := fitEnvelope(&envelope); err != nil {
		raw, _ := json.Marshal(envelope)
		t.Fatalf("un sobre de %d bytes no cabe: %v", len(raw), err)
	}
	raw, _ := json.Marshal(envelope)
	if len(raw) > ingress.MaxMetadataBytes || len(envelope.To) == 0 || len(envelope.Cc) != 10 {
		t.Fatalf("recorte: %d bytes, %d To, %d Cc", len(raw), len(envelope.To), len(envelope.Cc))
	}
}

// La cabecera no hace perder un mensaje por la carpeta (papel desconocido o
// nombre imposible: al Archivo), pero sí rechaza marcas que no son marcas.
//
// VISTO EN ROJO (2026-12-06), saltándose validKeyword: «marca
// "$seen\r\nX-Inyectada: 1" aceptada».
func TestImportarLeeLaCabecera(t *testing.T) {
	got, err := parseImportHeader(url.Values{"mailboxRole": {" SENT "}, "mailboxName": {"línea\nrota"}, "keyword": {"$seen"}}.Encode())
	if err != nil || got.target != (model.ImportTarget{MailboxRole: "sent"}) || !got.keywords["$seen"] {
		t.Fatalf("cabecera: %+v %v", got, err)
	}
	if got, _ := parseImportHeader("mailboxRole=snoozed"); got.target.MailboxRole != "" {
		t.Fatal("se aceptó «Pospuestos» como carpeta de destino")
	}
	for _, keyword := range []string{"$seen\r\nX-Inyectada: 1", "con espacio", strings.Repeat("k", 65)} {
		if _, err := parseImportHeader(url.Values{"keyword": {keyword}}.Encode()); err == nil {
			t.Fatalf("marca %q aceptada", keyword)
		}
	}
	if _, err := parseImportHeader(url.Values{"keyword": slices.Repeat([]string{"$seen"}, maxImportKeywords+1)}.Encode()); err == nil {
		t.Fatal("se aceptaron más marcas que el tope")
	}
	if roles := systemRoles(model.ImportTarget{MailboxRole: "archive"}); !slices.Equal(roles, []domain.SpecialUse{domain.RoleArchive, domain.RoleInbox}) {
		t.Fatalf("cadena con el Archivo pedido: %v", roles)
	}
}

// La guarda de la bóveda deja pasar la importación: decide ella, bajo el cerrojo de
// la admisión. Con la guarda delante, un buzón en la bóveda no podría traerse nada.
//
// VISTO EN ROJO (2026-12-06), quitando la ruta de legacyMailControlPath: «con la
// cuenta congelada la importación no llegó al handler: 409».
func TestImportarPasaLaGuardaDeLaBoveda(t *testing.T) {
	source := &privateSourceFixture{state: storage.LegacyMigrationState{Scope: mailHTTPSourceScope, Mode: "frozen"}}
	api := &API{privateSource: source}
	called := false
	handler := api.guardLegacyPrivateMail(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called = true; w.WriteHeader(http.StatusAccepted) }))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, sourceRequest(t, http.MethodPost, "/api/v1/messages/import", importMIME))
	if !called {
		t.Fatalf("con la cuenta congelada la importación no llegó al handler: %d", rec.Code)
	}
}

// Que ningún dispositivo pueda recibir aún no es culpa del mensaje: 503 para que la
// pasarela lo reintente, no un 4xx que lo daría por imposible.
//
// VISTO EN ROJO (2026-12-06), quitando el caso de pg.ErrPrivateIngressMissing en
// importError: «sin clave de entrada contestó 500».
func TestImportarSinClaveDeEntradaEsReintentable(t *testing.T) {
	importer := &fakeImporter{admitErr: pg.ErrPrivateIngressMissing}
	rec := httptest.NewRecorder()
	importAPI(importer, &fakeBlobs{}).importMessage(rec, importRequestFor(importHeaderValues("inbox", ""), importMIME))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("sin clave de entrada contestó %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	importAPI(&fakeImporter{legacy: &fakeLegacy{}}, &fakeBlobs{}).importMessage(rec, importRequestFor(importHeaderValues("inbox", ""), "no es un correo"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("un cuerpo que no es RFC 5322 contestó %d", rec.Code)
	}
}
