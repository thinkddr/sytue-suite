// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"sync"

	"maunium.net/go/mautrix/event"
)

const (
	maxReceipts     = 600 // about twelve pages of a channel
	maxReceiptBytes = 16 << 10
)

// receipts keeps the last encrypted events exactly as the homeserver sent them, so
// that reloading a channel does not download again what it already has (ADR 0100).
//
// It holds ciphertext only, in memory, and only of events that already opened. Every
// read still decrypts and verifies the device, the identity and the provenance: what
// is saved is the round trip, never a trust decision. A message deleted in Rooms has
// no reference to read any more.
type receipts struct {
	mu     sync.Mutex
	events map[EventRef]*event.Event
	order  []EventRef
}

// wireCopy is the event without its parsed content, which the SDK fills only once.
func wireCopy(value *event.Event) *event.Event {
	out := *value
	out.Content = event.Content{VeryRaw: value.Content.VeryRaw, Raw: value.Content.Raw}
	return &out
}

func (r *receipts) get(reference EventRef) *event.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	if value := r.events[reference]; value != nil {
		return wireCopy(value)
	}
	return nil
}

// put takes the event as it came: what is opened is a wireCopy.
func (r *receipts) put(reference EventRef, wire *event.Event) {
	if len(wire.Content.VeryRaw) == 0 || len(wire.Content.VeryRaw) > maxReceiptBytes {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.events[reference] != nil {
		return
	}
	if r.events == nil {
		r.events = map[EventRef]*event.Event{}
	}
	if len(r.order) >= maxReceipts {
		delete(r.events, r.order[0])
		r.order = r.order[1:]
	}
	r.events[reference], r.order = wire, append(r.order, reference)
}

func (r *receipts) clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events, r.order = nil, nil
}
