// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build cgo

package matrix

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

const liveRoom = "!room:matrix.test"

// liveHomeserver añade a resetHomeserver lo que hace falta para sincronizar y leer: las
// respuestas de /sync que la prueba encola, los eventos sueltos y la copia por sesión.
type liveHomeserver struct {
	*resetHomeserver
	responses chan string
	mu        sync.Mutex
	since     []string
	events    map[string]json.RawMessage
	backup    struct {
		Rooms map[string]struct {
			Sessions map[string]json.RawMessage `json:"sessions"`
		} `json:"rooms"`
	}
	backupReads int
	failSync    bool
	beforeQuery func()
}

func (h *liveHomeserver) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	w.Header().Set("Content-Type", "application/json")
	last := path[strings.LastIndex(path, "/")+1:]
	switch {
	case strings.HasSuffix(path, "/filter"):
		_, _ = io.WriteString(w, `{"filter_id":"f"}`)
	case strings.HasSuffix(path, "/sync"):
		h.mu.Lock()
		h.since = append(h.since, r.URL.Query().Get("since"))
		fail := h.failSync
		h.mu.Unlock()
		if fail {
			http.Error(w, `{"errcode":"M_UNKNOWN"}`, http.StatusBadGateway)
			return
		}
		select {
		case body := <-h.responses:
			_, _ = io.WriteString(w, body)
		case <-time.After(20 * time.Millisecond):
			_, _ = io.WriteString(w, `{"next_batch":"idle"}`)
		case <-r.Context().Done():
		}
	case strings.Contains(path, "/state/m.room.encryption"):
		_, _ = io.WriteString(w, `{"algorithm":"m.megolm.v1.aes-sha2"}`)
	case strings.Contains(path, "/event/"):
		h.mu.Lock()
		body := h.events[last]
		h.mu.Unlock()
		if body == nil {
			http.Error(w, `{"errcode":"M_NOT_FOUND"}`, http.StatusNotFound)
			return
		}
		_, _ = w.Write(body)
	case strings.HasSuffix(path, "/room_keys/keys") && r.Method == http.MethodPut:
		h.mu.Lock()
		_ = json.NewDecoder(r.Body).Decode(&h.backup)
		h.mu.Unlock()
		_, _ = io.WriteString(w, `{"count":1,"etag":"1"}`)
	case strings.Contains(path, "/room_keys/keys/"):
		h.mu.Lock()
		h.backupReads++
		body := h.backup.Rooms[liveRoom].Sessions[path[strings.Index(path, liveRoom)+len(liveRoom)+1:]]
		h.mu.Unlock()
		if body == nil {
			http.Error(w, `{"errcode":"M_NOT_FOUND"}`, http.StatusNotFound)
			return
		}
		_, _ = w.Write(body)
	default:
		if strings.HasSuffix(path, "/keys/query") {
			h.mu.Lock()
			before := h.beforeQuery
			h.mu.Unlock()
			if before != nil {
				before()
			}
		}
		h.resetHomeserver.ServeHTTP(w, r)
	}
}

// newLiveClient abre un dispositivo ya verificado y con su copia de seguridad creada.
func newLiveClient(t *testing.T) (*Client, *liveHomeserver) {
	t.Helper()
	h := &liveHomeserver{
		resetHomeserver: &resetHomeserver{accountData: map[string]json.RawMessage{}, deviceKeys: map[string]json.RawMessage{}, bodies: map[string]json.RawMessage{}},
		responses:       make(chan string, 8), events: map[string]json.RawMessage{},
	}
	server := httptest.NewTLSServer(h)
	t.Cleanup(server.Close)
	c := newResetClient(t, server, "")
	if _, err := c.BootstrapRecovery(t.Context(), dummyUIA); err != nil {
		t.Fatal(err)
	}
	if err := c.AcknowledgeRecoverySetup(t.Context()); err != nil {
		t.Fatal(err)
	}
	c.cli.StateStoreSyncHandler(t.Context(), &event.Event{RoomID: liveRoom, Type: event.StateEncryption, StateKey: new(""), Content: event.Content{Parsed: &event.EncryptionEventContent{Algorithm: id.AlgorithmMegolmV1}}})
	return c, h
}

// message cifra un mensaje y lo deja en el servidor, como si lo hubiera mandado otro.
func (h *liveHomeserver) message(t *testing.T, c *Client, name, body string) (EventRef, json.RawMessage) {
	t.Helper()
	payload, err := c.crypto.Encrypt(t.Context(), liveRoom, event.EventMessage, event.MessageEventContent{MsgType: event.MsgText, Body: body})
	if err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(map[string]any{"event_id": name, "room_id": liveRoom, "sender": "@sytue_person:matrix.test", "origin_server_ts": 1, "type": "m.room.encrypted", "content": payload})
	if err != nil {
		t.Fatal(err)
	}
	h.mu.Lock()
	h.events[name] = wire
	h.mu.Unlock()
	return EventRef{RoomID: liveRoom, EventID: name}, wire
}

func syncWith(next string, timeline ...json.RawMessage) string {
	body, _ := json.Marshal(map[string]any{"next_batch": next, "rooms": map[string]any{"join": map[string]any{liveRoom: map[string]any{"timeline": map[string]any{"events": timeline}}}}})
	return string(body)
}

// Un mensaje que llega por /sync tiene que salir descifrado: es lo que avisa a la
// pantalla de que un mensaje que pintó antes de tener su clave ya se puede leer.
func TestLiveMessageIsDeliveredDecrypted(t *testing.T) {
	c, h := newLiveClient(t)
	reference, wire := h.message(t, c, "$live", "recién llegado")
	type delivery struct {
		value DecryptedEvent
		err   error
	}
	delivered := make(chan delivery, 8)
	go func() {
		_ = c.Sync(t.Context(), func(value DecryptedEvent, err error) { delivered <- delivery{value, err} })
	}()
	h.responses <- syncWith("b1", wire)
	select {
	case got := <-delivered:
		if got.err != nil || got.value.Reference != reference || got.value.ChannelID != "channel" {
			t.Fatalf("live message: %+v %v", got.value.Reference, got.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("live message never delivered")
	}
}

func waitUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(8 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal(what)
		}
	}
}

// Recover importa la copia entera una sola vez. La clave que otro dispositivo guardó
// después, y que aquí no llegó, se busca al leer, como en la web.
func TestReadBringsAMissingKeyFromTheBackup(t *testing.T) {
	c, h := newLiveClient(t)
	c.ready.Store(true)
	reference, wire := h.message(t, c, "$saved", "guardado por la web")
	if err := c.Backup(t.Context()); err != nil {
		t.Fatal(err)
	}
	var sealed struct {
		Content event.EncryptedEventContent `json:"content"`
	}
	if err := json.Unmarshal(wire, &sealed); err != nil {
		t.Fatal(err)
	}
	lose := func() {
		t.Helper()
		if err := c.crypto.Machine().CryptoStore.RedactGroupSession(t.Context(), liveRoom, sealed.Content.SessionID, "test"); err != nil {
			t.Fatal(err)
		}
	}
	lose()
	results, err := c.ReadMany(t.Context(), liveRoom, []EventRef{reference})
	if err != nil || results[0].Err != nil {
		t.Fatalf("a key kept in the backup was not restored: %v %v", err, results[0].Err)
	}
	if content, err := DecodeMessage(results[0].Event); err != nil || content.Body != "guardado por la web" || results[0].Event.Trust != id.TrustStateBackup {
		t.Fatalf("restored message: %q %v trust=%v", content.Body, err, results[0].Event.Trust)
	}

	// Una clave que la copia no tiene se pregunta una vez, no con cada recarga.
	lose()
	h.mu.Lock()
	h.backup.Rooms, h.backupReads = nil, 0
	h.mu.Unlock()
	c.sought = soughtKeys{}
	for range 3 {
		if _, err := c.Read(t.Context(), reference); err == nil {
			t.Fatal("a message without its key was opened")
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.backupReads != 1 {
		t.Fatalf("backup asked %d times for the same missing key", h.backupReads)
	}
}

// Un corte de red no puede volver ilegible lo que se lee mientras tanto. Enviar sí
// espera, y al volver la sincronización se avisa para reintentar lo que no abrió.
func TestReadsGoOnWhileSyncReconnects(t *testing.T) {
	c, h := newLiveClient(t)
	readable := make(chan struct{}, 8)
	c.cfg.Readable = func() { readable <- struct{}{} }
	reference, _ := h.message(t, c, "$read", "sigue legible")
	if _, err := c.Read(t.Context(), reference); !errors.Is(err, ErrNotReady) {
		t.Fatalf("read before the first sync: %v", err)
	}
	go func() { _ = c.Sync(t.Context(), nil) }()
	waitUntil(t, "never ready", c.ready.Load)
	for len(readable) > 0 {
		<-readable
	}
	h.mu.Lock()
	h.failSync = true
	h.mu.Unlock()
	waitUntil(t, "sync did not fail", func() bool { return !c.ready.Load() })
	if _, err := c.Read(t.Context(), reference); err != nil {
		t.Fatalf("read while reconnecting: %v", err)
	}
	if _, err := c.SendText(t.Context(), liveRoom, "espera"); !errors.Is(err, ErrNotReady) {
		t.Fatalf("send while reconnecting: %v", err)
	}
	h.mu.Lock()
	h.failSync = false
	h.mu.Unlock()
	select {
	case <-readable:
	case <-time.After(5 * time.Second):
		t.Fatal("nobody was told that reading works again")
	}
}

// iOS para la ronda al dejar la app. Una respuesta a medio procesar puede traer claves
// que el servidor ya no repite: su punto solo se guarda al acabar con ella.
func TestInterruptedSyncResponseComesBack(t *testing.T) {
	grace := interruptedSyncGrace
	interruptedSyncGrace = 50 * time.Millisecond
	t.Cleanup(func() { interruptedSyncGrace = grace })
	c, h := newLiveClient(t)
	// Solo se vuelven a pedir los dispositivos de quien ya se sigue.
	if _, err := c.crypto.Machine().FetchKeys(t.Context(), []id.UserID{c.cli.UserID}, true); err != nil {
		t.Fatal(err)
	}
	go func() { _ = c.Sync(t.Context(), nil) }()
	waitUntil(t, "never ready", c.ready.Load)
	processing, release := make(chan struct{}, 8), make(chan struct{})
	h.mu.Lock()
	h.beforeQuery = func() { processing <- struct{}{}; <-release }
	h.mu.Unlock()
	h.responses <- `{"next_batch":"with-keys","device_lists":{"changed":["@sytue_person:matrix.test"]}}`
	select {
	case <-processing:
	case <-time.After(5 * time.Second):
		t.Fatal("the response never asked for the changed devices")
	}
	backgroundForTest(t, true)
	close(release)
	h.mu.Lock()
	h.beforeQuery, h.since = nil, nil
	h.mu.Unlock()
	SetBackground(false)(t.Context())
	waitUntil(t, "sync did not resume", func() bool { h.mu.Lock(); defer h.mu.Unlock(); return len(h.since) > 0 })
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.since[0] == "with-keys" {
		t.Fatal("a half processed response was given up as read")
	}
}

// La raíz ilegible de un hilo no esconde sus respuestas.
func TestThreadShowsItsRepliesWhenTheRootDoesNotOpen(t *testing.T) {
	c, h := newLiveClient(t)
	c.ready.Store(true)
	reply, _ := h.message(t, c, "$reply", "la respuesta")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		message := func(id string, reference EventRef) map[string]any {
			return map[string]any{"id": id, "channel_id": "channel", "author_sub": "person", "matrix_event": reference}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"root": message("root", EventRef{RoomID: liveRoom, EventID: "$gone"}), "replies": []any{message("reply", reply)}})
	}))
	defer server.Close()
	service := NewRoomsService(api.NewRooms(server.URL, nil, server.Client()), func(context.Context) (*Client, error) { return c, nil })
	thread, err := service.Thread(t.Context(), "root")
	if err != nil || !thread.Root.EncryptionError || len(thread.Replies) != 1 || thread.Replies[0].Body != "la respuesta" {
		t.Fatalf("thread: %+v %v", thread, err)
	}
}
