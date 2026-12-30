// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/resource"
)

var ErrUnsupported = errors.New("matrix: this action is unavailable for encrypted content")

//nolint:tagliatelle // The shared web/Fyne encrypted envelope uses camelCase.
type MessageAttachment struct {
	FileID      string                  `json:"fileId"`
	Name        string                  `json:"name"`
	ContentType string                  `json:"contentType"`
	SizeBytes   int64                   `json:"sizeBytes"`
	MatrixFile  event.EncryptedFileInfo `json:"matrixFile"`
}

//nolint:tagliatelle // The shared web/Fyne encrypted envelope uses camelCase.
type MessageContent struct {
	Version     int                 `json:"version"`
	Body        string              `json:"body"`
	Mentions    []string            `json:"mentions,omitempty"`
	Attachments []MessageAttachment `json:"attachments,omitempty"`
	Card        *api.RoomsCard      `json:"card,omitempty"`
	Priority    string              `json:"priority,omitempty"`
	RequiresAck bool                `json:"requiresAck,omitempty"`
}
type Relation struct {
	Thread   *EventRef
	Replaces *EventRef
}

func (c *Client) SendContent(ctx context.Context, roomID string, content MessageContent, relation Relation) (EventRef, error) {
	return c.SendContentWithTxn(ctx, roomID, content, relation, "")
}

// SendContentWithTxn retains the Matrix transaction across an explicit retry, so
// an accepted event whose receipt was lost cannot become a second message.
func (c *Client) SendContentWithTxn(ctx context.Context, roomID string, content MessageContent, relation Relation, transaction string) (EventRef, error) {
	return c.sendContentWithAdmission(ctx, roomID, content, relation, transaction, nil)
}

// SendContentWithAdmission uses the same message/relation codec and exact SDK
// preparation as every normal send, with a durable hook for this operation.
func (c *Client) SendContentWithAdmission(ctx context.Context, roomID string, content MessageContent, relation Relation, transaction string, hook PublicationAdmissionHook) (EventRef, error) {
	return c.sendContentWithAdmission(ctx, roomID, content, relation, transaction, hook)
}

func (c *Client) sendContentWithAdmission(ctx context.Context, roomID string, content MessageContent, relation Relation, transaction string, hook PublicationAdmissionHook) (EventRef, error) {
	content.Version = 1
	if err := validateContent(content); err != nil {
		return EventRef{}, err
	}
	payload := map[string]any{"msgtype": "m.text", "body": content.Body, "org.sytue.rooms": content}
	for kind, reference := range map[string]*EventRef{"m.thread": relation.Thread, "m.replace": relation.Replaces} {
		if reference == nil {
			continue
		}
		if reference.RoomID != roomID || reference.EventID == "" {
			return EventRef{}, ErrIdentity
		}
		if kind == "m.replace" {
			payload["m.new_content"] = map[string]any{"msgtype": "m.text", "body": content.Body, "org.sytue.rooms": content}
		}
		relationContent := map[string]any{"rel_type": kind, "event_id": reference.EventID}
		if kind == "m.thread" {
			relationContent["is_falling_back"] = false
		}
		payload["m.relates_to"] = relationContent
	}
	return c.sendEventWithTxnAdmission(ctx, roomID, event.EventMessage, payload, transaction, hook)
}

func validateContent(content MessageContent) error {
	if content.Version != 1 || len(content.Attachments) > 10 || len(content.Body) > 1<<20 {
		return ErrIdentity
	}
	var total int64
	for _, file := range content.Attachments {
		if file.FileID != string(file.MatrixFile.URL) || file.Name == "" || file.ContentType == "" || file.SizeBytes < 0 || file.SizeBytes > MaxAttachmentBytes || file.MatrixFile.URL == "" {
			return ErrIdentity
		}
		total += file.SizeBytes
	}
	if total > MaxAttachmentBytes {
		return ErrIdentity
	}
	return nil
}

func DecodeMessage(value DecryptedEvent) (MessageContent, error) {
	if value.Type != event.EventMessage.Type {
		return MessageContent{}, ErrIdentity
	}
	var payload struct {
		Body     string                   `json:"body"`
		Own      *MessageContent          `json:"org.sytue.rooms"` //nolint:tagliatelle // Matrix namespaced extension.
		File     *event.EncryptedFileInfo `json:"file"`
		FileName string                   `json:"filename"`
		Info     *event.FileInfo          `json:"info"`
	}
	if err := json.Unmarshal(value.Content, &payload); err != nil {
		return MessageContent{}, err
	}
	content := MessageContent{Version: 1, Body: payload.Body}
	if payload.Own != nil {
		content = *payload.Own
		content.Body = payload.Body
	}
	if payload.File != nil && payload.Info != nil {
		content.Attachments = append(content.Attachments, MessageAttachment{FileID: string(payload.File.URL), Name: payload.FileName, ContentType: payload.Info.MimeType, SizeBytes: int64(payload.Info.Size), MatrixFile: *payload.File})
	}
	return content, validateContent(content)
}

// Read fetches one opaque receipt and authenticates/decrypts it locally.
func (c *Client) Read(ctx context.Context, reference EventRef) (DecryptedEvent, error) {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	if err := c.requireReadable(ctx, reference.RoomID); err != nil {
		return DecryptedEvent{}, err
	}
	encrypted, err := c.fetchEncryptedEvent(ctx, reference)
	if err != nil {
		return DecryptedEvent{}, err
	}
	results := make([]ReadResult, 1)
	c.openPage(ctx, id.RoomID(reference.RoomID), []EventRef{reference}, []*event.Event{encrypted}, results)
	return results[0].Event, results[0].Err
}

// parallelReads bounds the receipts of one page in flight at a time.
const parallelReads = 8

// ReadResult preserves the receipt order and isolates an unavailable or invalid
// event from the rest of a page. An error never carries decrypted content.
type ReadResult struct {
	Event DecryptedEvent
	Err   error
}

// ReadMany authenticates one bounded page in the same room. Like History, the
// room's encryption state is fetched once while sync/binding changes are locked;
// every receipt is still decrypted and device-verified independently, and no
// encryption state or trust decision is retained between calls.
//
// Receipts not read before (see receipts) are fetched in parallel: one request after
// another made a page of 50 cost 50 round trips. Decryption keeps the page order, one
// receipt at a time, as the SDK's ratchets and device store expect.
func (c *Client) ReadMany(ctx context.Context, roomID string, references []EventRef) ([]ReadResult, error) {
	if len(references) < 1 || len(references) > 100 {
		return nil, errors.New("matrix: invalid receipt page size")
	}
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	if err := c.requireReadable(ctx, roomID); err != nil {
		return nil, err
	}
	results := make([]ReadResult, len(references))
	fetched := make([]*event.Event, len(references))
	slots := make(chan struct{}, parallelReads)
	var pending sync.WaitGroup
	for i, reference := range references {
		if reference.RoomID != roomID {
			results[i].Err = ErrIdentity
			continue
		}
		if fetched[i] = c.receipts.get(reference); fetched[i] != nil {
			continue
		}
		slots <- struct{}{}
		pending.Go(func() {
			defer func() { <-slots }()
			fetched[i], results[i].Err = c.fetchEncryptedEvent(ctx, reference)
		})
	}
	pending.Wait()
	c.openPage(ctx, id.RoomID(roomID), references, fetched, results)
	for i, reference := range references {
		if fetched[i] != nil && results[i].Err == nil {
			c.receipts.put(reference, fetched[i])
		}
	}
	return results, nil
}

// openPage opens the fetched receipts in order. Those that lack their room key get a
// second chance after looking for it in the key backup.
func (c *Client) openPage(ctx context.Context, roomID id.RoomID, references []EventRef, fetched []*event.Event, results []ReadResult) {
	open := func(i int, reference EventRef) {
		results[i].Event, results[i].Err = c.openEncryptedEvent(ctx, reference, wireCopy(fetched[i]))
	}
	for i, reference := range references {
		if fetched[i] != nil {
			open(i, reference)
		}
	}
	if !c.restoreMissing(ctx, roomID, results) {
		return
	}
	for i, reference := range references {
		var missing *missingKeyError
		if errors.As(results[i].Err, &missing) {
			open(i, reference)
		}
	}
}

// fetchEncryptedEvent only brings the opaque receipt; openEncryptedEvent decides
// whether it is the one asked for. The caller holds stateMu.
func (c *Client) fetchEncryptedEvent(ctx context.Context, reference EventRef) (*event.Event, error) {
	if reference.EventID == "" {
		return nil, ErrIdentity
	}
	if err := c.readReady(ctx); err != nil {
		return nil, err
	}
	return c.cli.GetEvent(ctx, id.RoomID(reference.RoomID), id.EventID(reference.EventID))
}

// The caller holds stateMu and has authenticated this room's encryption state.
func (c *Client) openEncryptedEvent(ctx context.Context, reference EventRef, encrypted *event.Event) (DecryptedEvent, error) {
	if err := c.readReady(ctx); err != nil {
		return DecryptedEvent{}, err
	}
	if encrypted.Type != event.EventEncrypted || encrypted.ID.String() != reference.EventID || encrypted.RoomID != "" && encrypted.RoomID.String() != reference.RoomID {
		return DecryptedEvent{}, ErrIdentity
	}
	encrypted.RoomID = id.RoomID(reference.RoomID)
	if err := encrypted.Content.ParseRaw(encrypted.Type); err != nil {
		return DecryptedEvent{}, err
	}
	wire := encrypted.Content.AsEncrypted()
	var outerDigest string
	if c.cfg.ResourceProduct != "" {
		raw, err := eventContentBytes(encrypted)
		if err != nil {
			return DecryptedEvent{}, err
		}
		outerDigest, err = resource.OuterCipherDigest(raw)
		clear(raw)
		if err != nil {
			return DecryptedEvent{}, err
		}
	}
	if c.cfg.ResourceProduct != "" {
		if err := c.validateResourceReadCipher(ctx, reference, encrypted.Sender, outerDigest, wire); err != nil {
			return DecryptedEvent{}, err
		}
	}
	clearEvent, err := c.crypto.Decrypt(ctx, encrypted)
	if err != nil {
		return DecryptedEvent{}, missingKey(wire.SessionID, err)
	}
	value, err := c.decryptedEvent(encryptedWireContext(ctx, encrypted), clearEvent)
	if err == nil && wire != nil {
		value.SessionID = wire.SessionID.String()
		value.SenderKey = wire.SenderKey.String()
		value.OuterCipherSHA256 = outerDigest
	}
	return value, err
}

func (c *Client) readReady(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.closed.Load() {
		return ErrClosed
	}
	if !c.readable() {
		return ErrNotReady
	}
	return nil
}

// requireReadable is requireEncrypted for reading.
func (c *Client) requireReadable(ctx context.Context, roomID string) error {
	if err := c.readReady(ctx); err != nil {
		return err
	}
	return c.checkEncryptedRoom(ctx, roomID)
}

// readable lets Rooms go on reading while sync reconnects. Only sending depends on the
// membership and devices sync brings; every read asks the server for its receipt and
// the room, and authenticates here. Private storage keeps waiting for sync.
func (c *Client) readable() bool {
	if c.ready.Load() {
		return true
	}
	if c.cfg.ResourceProduct != "" || c.cfg.Bootstrap.StorageProduct != "" {
		return false
	}
	select {
	case <-c.firstSync:
		return true
	default:
		return false
	}
}
