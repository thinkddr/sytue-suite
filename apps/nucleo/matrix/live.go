// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"time"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

// The live half of a Rooms device: what arrives by /sync, and telling the screen that
// a message it could not open may open now (ADR 0105).

// liveArrived keeps a decrypted sync event for liveLoop. The syncer calls it with
// stateMu held for writing, so it cannot authenticate the event there.
func (c *Client) liveArrived(evt *event.Event) {
	c.mu.Lock()
	c.live = append(c.live, evt)
	c.mu.Unlock()
	wake(c.liveSignal)
}

// liveLoop authenticates and delivers the live events once their sync response is
// done, one state lock per event like any other reader.
func (c *Client) liveLoop(ctx context.Context) {
	for {
		select {
		case <-c.liveSignal:
			c.mu.Lock()
			events := c.live
			c.live = nil
			c.mu.Unlock()
			for _, evt := range events {
				c.deliver(c.openLive(ctx, evt))
			}
		case <-c.readableSignal:
			if c.cfg.Readable != nil && !c.closed.Load() {
				c.cfg.Readable()
			}
		case <-ctx.Done():
			return
		}
	}
}

func (c *Client) openLive(ctx context.Context, evt *event.Event) (DecryptedEvent, error) {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.decryptedEvent(lockedReadContext(ctx), evt)
}

// wake wakes a loop without waiting for it; several in a row count as one.
func wake(loop chan struct{}) {
	select {
	case loop <- struct{}{}:
	default:
	}
}

// interruptedSyncGrace (a variable for its test) is how long a response being processed may go on once its round
// is stopped. Cutting it at once could leave a room key half stored.
var interruptedSyncGrace = 3 * time.Second

// processedBatches saves a sync token once its response has been processed. The SDK
// saves it before, so a suspension (iOS) or an exit in between lost that response for
// good and the room keys in it: the server deletes them once the token is used.
type processedBatches struct {
	mautrix.SyncStore
	pending string // only the sync goroutine uses it
}

func (p *processedBatches) SaveNextBatch(_ context.Context, _ id.UserID, token string) error {
	p.pending = token
	return nil
}

func (p *processedBatches) processed(ctx context.Context, user id.UserID) error {
	return p.SyncStore.SaveNextBatch(ctx, user, p.pending)
}

// uninterrupted outlives ctx by interruptedSyncGrace.
func uninterrupted(ctx context.Context) (context.Context, func()) {
	work, stop := context.WithCancel(context.WithoutCancel(ctx))
	release := context.AfterFunc(ctx, func() { time.AfterFunc(interruptedSyncGrace, stop) })
	return work, func() { release(); stop() }
}
