// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Un documento de un tipo que este núcleo no conoce lo escribe una versión más
// nueva de la app. Una app vieja tiene que seguir abriendo el buzón: si lo tomara
// por un fallo de lo guardado, ofrecería vaciar, que es la pérdida que se evita.
//
// VISTO EN ROJO (2026-12-07): con el `switch` de antes, Messages, Changes,
// Scheduled y CommitDraftRevision daban ErrRecord.
func TestUnTipoDeDocumentoDesconocidoNoCierraElBuzon(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	f.crypto.seed(t, "ajustes", "deshacer", map[string]any{"segundos": 10})

	if _, _, err := f.repo.Messages(t.Context(), "inbox", "", 20); err != nil {
		t.Fatal("un tipo desconocido cerró el listado del buzón:", err)
	}
	if _, err := f.repo.Changes(t.Context(), "estado-anterior"); err != nil {
		t.Fatal("un tipo desconocido cerró los cambios:", err)
	}
	if _, err := f.repo.Scheduled(t.Context()); err != nil {
		t.Fatal("un tipo desconocido cerró «Programados»:", err)
	}
	input := api.MailDraftRevision{Editor: uuid.NewString(), Revision: uuid.NewString(), From: "writing@example.test", MIME: revisionMIME(t, "Borrador junto a un tipo nuevo")}
	attempt, err := f.repo.PrepareDraftRevision(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := f.repo.CommitDraftRevision(t.Context(), attempt)
	if err != nil {
		t.Fatal("un tipo desconocido en el historial cerró la revisión de un borrador:", err)
	}
	// Con la intención ya cerrada, volver a confirmarla reconcilia contra el
	// historial entero (findDraftRevision), donde también está el tipo nuevo.
	if again, err := f.repo.CommitDraftRevision(t.Context(), attempt); err != nil || again.ID != saved.ID {
		t.Fatal("reconciliar contra el historial tropezó con el tipo desconocido:", again.ID, err)
	}
}

// Una intención de escritura de un tipo nuevo en el diario (la dejó una pestaña con
// una versión más nueva) no se publica ni se borra: se queda para que la termine
// quien la entiende. Antes rompía cada operación del buzón en esta pestaña.
//
// VISTO EN ROJO (2026-12-07): sin la rama de errTipoDesconocido en
// recoverAcceptedDocumentIntent, Messages daba ErrRecord.
func TestUnaIntencionDeTipoDesconocidoSeQuedaEnElDiario(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t)
	desired := header{Kind: kind, Type: "ajustes", ID: "deshacer"}
	raw, err := json.Marshal(desired)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(`{"segundos":10}`)
	key := documentIntentKey(raw, payload, "live", "")
	owner := testScope.Tenant + "\x00" + testScope.Subject + "\x00mail"
	work := writeIntent{Version: 1, Scope: testScope, Target: f.crypto.binding.Target, Header: desired, Revision: "revision-nueva", Payload: payload}
	if err := f.repo.cfg.Journal.Write(owner, writesNamespace, key, work); err != nil {
		t.Fatal(err)
	}
	puts := f.crypto.puts
	if _, _, err := f.repo.Messages(t.Context(), "inbox", "", 20); err != nil {
		t.Fatal("una intención de tipo desconocido cerró el buzón:", err)
	}
	if _, err := f.repo.Changes(t.Context(), "estado-anterior"); err != nil {
		t.Fatal(err)
	}
	if f.crypto.puts != puts {
		t.Fatal("se publicó una intención de un tipo que este núcleo no conoce")
	}
	var kept writeIntent
	found, err := f.repo.cfg.Journal.Read(owner, writesNamespace, key, &kept)
	if err != nil || !found || kept.Header != desired {
		t.Fatal("la intención de tipo desconocido no siguió en el diario", found, err)
	}
}

// Guardián: tolerar un tipo desconocido no es tolerar una cabecera rota. Lo que no se sabe
// qué es no se confunde con un tipo nuevo: se aparta y se dice, y el resto abre.
//
// VISTO EN ROJO (2026-12-07): quitando la comprobación de storage.Identifier, el
// tipo «a/b» y el vacío salían como errTipoDesconocido y Messages los saltaba sin decirlo.
func TestUnaCabeceraMalFormadaSeApartaYSeDice(t *testing.T) {
	t.Parallel()
	version := func(object string, h header) storage.ObjectVersion {
		raw, _ := json.Marshal(h)
		return storage.ObjectVersion{ObjectID: object, Commit: storage.ObjectCommit{Metadata: raw}}
	}
	casos := map[string]storage.ObjectVersion{
		"otro kind":            version(objectID("ajustes", "x"), header{Kind: "org.sytue.otra.cosa.v1", Type: "ajustes", ID: "x"}),
		"objeto que no casa":   version(objectID("message", "x"), header{Kind: kind, Type: "ajustes", ID: "x"}),
		"tipo con barra":       version(objectID("a/b", "x"), header{Kind: kind, Type: "a/b", ID: "x"}),
		"tipo vacío":           version(objectID("", "x"), header{Kind: kind, Type: "", ID: "x"}),
		"metadatos que no son": {ObjectID: objectID("ajustes", "x"), Commit: storage.ObjectCommit{Metadata: []byte("no es json")}},
	}
	for nombre, v := range casos {
		_, err := decodeHeader(v)
		if !errors.Is(err, ErrRecord) || errors.Is(err, errTipoDesconocido) {
			t.Errorf("%s: %v; se esperaba ErrRecord y no un tipo desconocido", nombre, err)
		}
	}
	if _, err := decodeHeader(version(objectID("ajustes", "x"), header{Kind: kind, Type: "ajustes", ID: "x"})); !errors.Is(err, errTipoDesconocido) || !errors.Is(err, ErrRecord) {
		t.Fatal("un tipo bien formado y desconocido no se distinguió:", err)
	}

	f := setupDrafts(t)
	f.crypto.seed(t, "a/b", "x", map[string]any{})
	f.crypto.seed(t, "ajustes", "x", map[string]any{}) // de una versión más nueva: no se cuenta
	if _, _, err := f.repo.Messages(t.Context(), "inbox", "", 20); err != nil {
		t.Fatal("una cabecera mal formada cierra el listado:", err)
	}
	if n, err := f.repo.Ilegibles(t.Context()); err != nil || n != 1 {
		t.Fatal("no se dice que hay algo que no se puede leer:", n, err)
	}
}

// Trinquete: añadir un tipo de documento al núcleo es la fase 2 de la enmienda del
// 2026-12-07 a la ADR 0087, y no se hace sin querer.
//
// VISTO EN ROJO (2026-12-07): con un 13.º tipo («ajustes») en tiposConocidos.
func TestLosTiposDelNucleoSonLosDoce(t *testing.T) {
	t.Parallel()
	doce := []string{"mailbox", "message", "label", "signature", "templates", "migration", "mime", "source", "filter", "vacation", "outbound", "routing"}
	if !slices.Equal(tiposConocidos, doce) {
		t.Fatalf("los tipos del núcleo cambiaron: %v.\n"+
			"Un tipo nuevo solo se ESCRIBE en una versión posterior a la primera publicada con la\n"+
			"tolerancia a tipos desconocidos (decodeHeader → errTipoDesconocido) en TODAS las tiendas\n"+
			"y desplegada en la web, nunca en la misma; solo por una acción explícita de la persona,\n"+
			"nunca por la importación ni en un recibo. Cuándo se cumple lo decide el dueño (ADR 0087).", tiposConocidos)
	}
}
