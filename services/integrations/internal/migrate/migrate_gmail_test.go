// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package migrate_test

// Tests OFFLINE del buzón: un Gmail simulado y un Sytue Mail simulado que habla
// su ruta de importación. Lo que se prueba es lo que hace que una mudanza de
// correo sea creíble: que cada mensaje aterriza en SU carpeta (lo enviado en
// Enviados, no en la bandeja), que conserva la fecha y el estado de leído, que una
// segunda pasada no duplica el buzón, y que da igual que el buzón esté en la
// bóveda.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/domain"
	"git.sytue.eu/sytue/one/services/integrations/internal/migrate"
	"git.sytue.eu/sytue/one/services/integrations/internal/policy"
)

// googleConsentInstance es una conexión hecha por CONSENTIMIENTO: sin cuenta de
// servicio, con el token que inyecta la pasarela. Es el camino del asistente de
// un solo inicio de sesión.
func googleConsentInstance(base string) connector.Instance {
	return connector.Instance{
		ID: "inst-1", OrgID: "org-1", TemplateKey: "google-workspace",
		Config: map[string]string{
			migrate.ConfigGmailBase:       base,
			migrate.ConfigGoogleDriveBase: base,
		},
		Secrets:   map[string]string{"bearer": "goog-token"},
		HasBearer: true,
	}
}

// gmailRuntime inyecta el token del consentimiento, como en producción.
func gmailRuntime() connector.Runtime {
	return policy.BuildRuntime(policy.RuntimeParams{
		OrgID: "org-1", InstanceID: "inst-1", Bearer: "goog-token", Log: slog.Default(),
	})
}

// --- Gmail simulado ----------------------------------------------------------

func gmailServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	raw := func(subject string) string {
		msg := "From: ana@old.example\r\nTo: grace@acme.test\r\nSubject: " + subject +
			"\r\nDate: Fri, 01 Mar 2024 09:12:00 +0000\r\n\r\ncuerpo\r\n"
		return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString([]byte(msg))
	}

	mux.HandleFunc("/gmail/v1/users/me/labels", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"labels": []map[string]any{
			{"id": "INBOX", "name": "INBOX", "type": "system"},
			{"id": "SENT", "name": "SENT", "type": "system"},
			{"id": "UNREAD", "name": "UNREAD", "type": "system"},
			{"id": "CATEGORY_PROMOTIONS", "name": "CATEGORY_PROMOTIONS", "type": "system"},
			{"id": "Label_7", "name": "Trabajo/Clientes", "type": "user"},
		}})
	})
	mux.HandleFunc("/gmail/v1/users/me/messages", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"messages": []map[string]any{
			{"id": "m1"}, {"id": "m2"}, {"id": "m3"},
		}})
	})
	mux.HandleFunc("/gmail/v1/users/me/messages/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/gmail/v1/users/me/messages/")
		if r.URL.Query().Get("format") == "raw" {
			writeJSON(w, map[string]any{"id": id, "raw": raw("asunto de " + id)})
			return
		}
		meta := map[string]any{
			"id": id, "sizeEstimate": 1024, "internalDate": "1709283120000",
			"payload": map[string]any{"headers": []map[string]any{{"name": "Subject", "value": "asunto de " + id}}},
		}
		switch id {
		case "m1": // en la bandeja y SIN leer
			meta["labelIds"] = []string{"INBOX", "UNREAD", "CATEGORY_PROMOTIONS"}
		case "m2": // enviado (y por tanto leído)
			meta["labelIds"] = []string{"SENT"}
		case "m3": // etiqueta propia, leído y destacado
			meta["labelIds"] = []string{"Label_7", "STARRED"}
		}
		writeJSON(w, meta)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// --- Sytue Mail simulado -----------------------------------------------------

type importedMail struct {
	folder     string
	keywords   map[string]bool
	receivedAt string
	body       string
}

// fakeMail es POST /api/v1/messages/import: la carpeta se elige por papel y, si
// no, por nombre (o se crea), como hace Sytue Mail (model.PlaceImport). Con
// vault, contesta como un buzón en la bóveda: 202, el mensaje sellado en la cola.
// status, si no es 0, es lo que contesta a todo.
type fakeMail struct {
	srv      *httptest.Server
	vault    bool
	status   int
	folders  map[string]string // nombre → papel
	imported map[string]importedMail
	headers  []string
	nextID   int
}

func newFakeMail(t *testing.T) *fakeMail {
	t.Helper()
	f := &fakeMail{
		// El buzón de destino ya existe con sus carpetas de sistema.
		folders:  map[string]string{"Inbox": "inbox", "Enviados": "sent"},
		imported: map[string]importedMail{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/messages/import", func(w http.ResponseWriter, r *http.Request) {
		if f.status != 0 {
			http.Error(w, "rechazado por el destino", f.status)
			return
		}
		f.headers = append(f.headers, r.Header.Get("X-Sytue-Import"))
		params, err := url.ParseQuery(r.Header.Get("X-Sytue-Import"))
		body, _ := io.ReadAll(r.Body)
		if err != nil || r.Header.Get("Content-Type") != "message/rfc822" || len(body) == 0 {
			http.Error(w, "petición mal formada", http.StatusBadRequest)
			return
		}
		folder := ""
		for name, role := range f.folders {
			if role != "" && role == params.Get("mailboxRole") {
				folder = name
			}
		}
		if folder == "" {
			folder = params.Get("mailboxName")
			if _, ok := f.folders[folder]; !ok {
				f.folders[folder] = ""
			}
		}
		keywords := map[string]bool{}
		for _, k := range params["keyword"] {
			keywords[k] = true
		}
		f.nextID++
		id := fmt.Sprintf("msg-%d", f.nextID)
		f.imported[id] = importedMail{folder: folder, keywords: keywords, receivedAt: params.Get("receivedAt"), body: string(body)}
		w.Header().Set("Content-Type", "application/json")
		if f.vault {
			w.WriteHeader(http.StatusAccepted)
		} else {
			w.WriteHeader(http.StatusCreated)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
	})

	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

// --- Tests -------------------------------------------------------------------

// TestGmailLlegaACadaCarpetaConSuEstado: el buzón se muda entero y cada mensaje
// mantiene dónde estaba, cuándo llegó y cómo estaba.
func TestGmailLlegaACadaCarpetaConSuEstado(t *testing.T) {
	allowLoopback(t)
	gsrv := gmailServer(t)
	mail := newFakeMail(t)

	inst := googleConsentInstance(gsrv.URL)

	j := job("job-mail", domain.SourceGoogle, domain.DomainMail)
	j.SourceUser = "" // el asistente automático migra la cuenta que autorizó
	st := newMemStore("org-1")
	st.put(j)
	src, err := migrate.NewSource(context.Background(), gmailRuntime(), inst, j)
	if err != nil {
		t.Fatalf("NewSource: %v", err)
	}
	deps := migrate.Deps{
		Src:   src,
		Mail:  migrate.NewSytueMail(mail.srv.URL, migrate.StaticToken("tok"), nil),
		Store: st,
	}
	if err := migrate.Run(context.Background(), deps, j); err != nil {
		t.Fatalf("Run: %v", err)
	}

	got, _ := st.get("job-mail")
	if got.Status != domain.MigrationDone {
		t.Fatalf("estado final = %q (%s)", got.Status, got.LastError)
	}
	if len(mail.imported) != 3 {
		t.Fatalf("mensajes importados = %d, quiero 3", len(mail.imported))
	}

	// Cada mensaje, en su sitio.
	porAsunto := map[string]importedMail{}
	for _, im := range mail.imported {
		for _, id := range []string{"m1", "m2", "m3"} {
			if strings.Contains(im.body, "asunto de "+id) {
				porAsunto[id] = im
			}
		}
	}
	if porAsunto["m1"].folder != "Inbox" {
		t.Errorf("el correo de la bandeja acabó en %q", porAsunto["m1"].folder)
	}
	if porAsunto["m2"].folder != "Enviados" {
		t.Errorf("el correo ENVIADO acabó en %q; ese es el fallo que arruina una mudanza", porAsunto["m2"].folder)
	}
	if porAsunto["m3"].folder != "Clientes" {
		t.Errorf("la etiqueta propia no se convirtió en carpeta: %q", porAsunto["m3"].folder)
	}

	// Estado: m1 sin leer, m2 leído, m3 leído y destacado.
	if porAsunto["m1"].keywords["$seen"] {
		t.Error("un correo SIN leer llegó marcado como leído")
	}
	if !porAsunto["m2"].keywords["$seen"] {
		t.Error("un correo leído llegó como no leído")
	}
	if !porAsunto["m3"].keywords["$flagged"] {
		t.Error("se perdió el destacado")
	}
	// Fecha ORIGINAL (internalDate), no la de la migración.
	if !strings.HasPrefix(porAsunto["m1"].receivedAt, "2024-03-01") {
		t.Errorf("fecha de recepción = %q; debía ser la del origen", porAsunto["m1"].receivedAt)
	}

	// Segunda pasada: idempotente.
	before := len(mail.imported)
	j2, _ := st.get("job-mail")
	if err := migrate.Run(context.Background(), deps, *j2); err != nil {
		t.Fatalf("Run (2.ª pasada): %v", err)
	}
	if len(mail.imported) != before {
		t.Errorf("la segunda pasada duplicó el buzón (%d → %d)", before, len(mail.imported))
	}
}

// TestGmailSinDestinoLoDiceClaro: sin Sytue Mail configurado, el trabajo se
// cierra con un motivo legible en vez de fallar a mitad.
func TestGmailSinDestinoLoDiceClaro(t *testing.T) {
	allowLoopback(t)
	gsrv := gmailServer(t)
	inst := googleConsentInstance(gsrv.URL)

	j := job("job-sin-mail", domain.SourceGoogle, domain.DomainMail)
	j.SourceUser = ""
	st := newMemStore("org-1")
	st.put(j)
	src, err := migrate.NewSource(context.Background(), gmailRuntime(), inst, j)
	if err != nil {
		t.Fatalf("NewSource: %v", err)
	}
	err = migrate.Run(context.Background(), migrate.Deps{Src: src, Store: st}, j)
	if err == nil || !strings.Contains(err.Error(), "Sytue Mail") {
		t.Fatalf("error = %v; debía explicar que falta el destino", err)
	}
}

// runGmailInto migra el Gmail simulado a mail y devuelve cómo acabó el trabajo.
func runGmailInto(t *testing.T, mail *fakeMail, id string) (*domain.MigrationJob, *memStore, error) {
	t.Helper()
	gsrv := gmailServer(t)
	j := job(id, domain.SourceGoogle, domain.DomainMail)
	j.SourceUser = ""
	st := newMemStore("org-1")
	st.put(j)
	src, err := migrate.NewSource(context.Background(), gmailRuntime(), googleConsentInstance(gsrv.URL), j)
	if err != nil {
		t.Fatalf("NewSource: %v", err)
	}
	deps := migrate.Deps{Src: src, Mail: migrate.NewSytueMail(mail.srv.URL, migrate.StaticToken("tok"), nil), Store: st}
	err = migrate.Run(context.Background(), deps, j)
	got, _ := st.get(id)
	return got, st, err
}

// Con el buzón de destino en la bóveda la mudanza es la misma: la pasarela manda
// exactamente lo mismo y da el 202 («en la cola de la bóveda») por hecho, igual
// que el 201.
//
// VISTO EN ROJO (2026-12-06), aceptando solo 200 y 201 en SytueMail.call: «a la
// bóveda: migrate: 3 entidades no se pudieron copiar; reanuda el trabajo para
// reintentarlas. Último fallo: migrate: Sytue Mail respondió HTTP 202:
// {"id":"msg-3"}». Y, antes de fijar el orden de las marcas en ImportMessage, «la
// pasarela mandó otra cosa al buzón en la bóveda» por «keyword=%24flagged&keyword=%24seen»
// contra «keyword=%24seen&keyword=%24flagged».
func TestGmailALaBovedaEsLaMismaMudanza(t *testing.T) {
	allowLoopback(t)
	plain := newFakeMail(t)
	if _, _, err := runGmailInto(t, plain, "job-claro"); err != nil {
		t.Fatal(err)
	}
	vault := newFakeMail(t)
	vault.vault = true
	got, st, err := runGmailInto(t, vault, "job-boveda")
	if err != nil {
		t.Fatalf("a la bóveda: %v", err)
	}
	migrated := 0
	for _, it := range st.items[st.key("job-boveda")] {
		if it.Kind == domain.KindMessage && it.SytueID != "" {
			migrated++
		}
	}
	if got.Status != domain.MigrationDone || migrated != 3 || got.Counts.Errors != 0 {
		t.Fatalf("a la bóveda: estado %q, %d importados de 3, %d errores", got.Status, migrated, got.Counts.Errors)
	}
	slices.Sort(plain.headers)
	slices.Sort(vault.headers)
	if !slices.Equal(plain.headers, vault.headers) {
		t.Fatalf("la pasarela mandó otra cosa al buzón en la bóveda:\n%v\n%v", plain.headers, vault.headers)
	}
}

// Lo que el destino rechaza por el propio mensaje (no cabe en la cuota) se omite
// con su motivo; lo que es pasajero (ningún dispositivo de la bóveda puede recibir
// aún) cuenta como error y NO se apunta, para que otra pasada lo traiga.
//
// VISTO EN ROJO (2026-12-06), tratando el 503 como definitivo en
// definitiveImport: «503: el trabajo acabó con <nil>».
func TestGmailRechazoDefinitivoYPasajero(t *testing.T) {
	allowLoopback(t)
	for _, tc := range []struct {
		status          int
		skipped, errors int
	}{
		{http.StatusInsufficientStorage, 3, 0},
		{http.StatusServiceUnavailable, 0, 3},
	} {
		mail := newFakeMail(t)
		mail.status = tc.status
		_, st, err := runGmailInto(t, mail, fmt.Sprintf("job-%d", tc.status))
		if (err != nil) != (tc.errors > 0) {
			t.Fatalf("%d: el trabajo acabó con %v", tc.status, err)
		}
		skipped, recorded := 0, 0
		for _, it := range st.items[st.key(fmt.Sprintf("job-%d", tc.status))] {
			if it.Kind != domain.KindMessage {
				continue
			}
			recorded++
			if it.SkipReason != "" {
				skipped++
			}
		}
		got, _ := st.get(fmt.Sprintf("job-%d", tc.status))
		if skipped != tc.skipped || recorded != tc.skipped || got.Counts.Errors != tc.errors {
			t.Fatalf("%d: %d omitidos y %d errores; quería %d y %d", tc.status, skipped, got.Counts.Errors, tc.skipped, tc.errors)
		}
	}
}
