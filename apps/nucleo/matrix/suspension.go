// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"errors"
	"sync"
)

// ErrDeviceLost ends a client whose device another process opened while this one
// was suspended (SetBackground). Its Olm state in memory is stale: open the device
// again instead of using it.
var ErrDeviceLost = errors.New("matrix: private device was opened by another process while suspended")

// iOS kills an app that is suspended while it holds a file lock in a shared
// container (0xdead10cc), and the device lease (device_lease.go) is one, held for
// the client's whole life, in the App Group. So while the app is out of the
// foreground each open client stops syncing and releases its lease, and takes it
// back on return. The token written in the lease tells whether another process
// (another suite app on the same device store) opened it meanwhile.
var suspension = struct {
	sync.Mutex
	background bool
	clients    map[*Client]struct{}
}{clients: map[*Client]struct{}{}}

func trackSuspension(c *Client) {
	suspension.Lock()
	suspension.clients[c] = struct{}{}
	suspension.Unlock()
}

func untrackSuspension(c *Client) {
	suspension.Lock()
	delete(suspension.clients, c)
	suspension.Unlock()
}

func inBackground() bool {
	suspension.Lock()
	defer suspension.Unlock()
	return suspension.background
}

// SetBackground records at once whether the app is leaving the foreground (true)
// or back in it (false) and returns what applies it to every open client. Run that
// off the UI thread: suspending waits for the current sync round, and resuming for
// the lease. Each client follows the latest call, so an older apply still running
// cannot leave it suspended in the foreground. A client whose device was opened
// meanwhile by another process is closed, and its Sync returns ErrDeviceLost.
func SetBackground(background bool) (apply func(context.Context)) {
	suspension.Lock()
	suspension.background = background
	suspension.Unlock()
	return func(ctx context.Context) {
		suspension.Lock()
		clients := make([]*Client, 0, len(suspension.clients))
		for c := range suspension.clients {
			clients = append(clients, c)
		}
		suspension.Unlock()
		for _, c := range clients {
			c.followForeground(ctx)
		}
	}
}

func (c *Client) followForeground(ctx context.Context) {
	c.storeMu.Lock()
	defer c.storeMu.Unlock()
	if c.closed.Load() {
		return
	}
	if inBackground() {
		if c.suspended || c.releaseStore == nil {
			return
		}
		c.pauseSync()
		c.suspended = true
		c.unlockStore()
		return
	}
	if !c.suspended {
		return
	}
	if err := c.lockStoreFor(ctx, true); err != nil {
		lost := errors.Join(ErrDeviceLost, err)
		if errors.Is(err, ErrDeviceLost) {
			lost = err
		}
		c.mu.Lock()
		c.lostErr = lost
		c.mu.Unlock()
		_ = c.closeStore()
		return
	}
	c.suspended = false
	c.resumeSync()
}

// pauseSync stops the running sync round and waits for it, so no sync response is
// being written to the device store once the lease is released.
func (c *Client) pauseSync() {
	c.mu.Lock()
	if c.syncPaused {
		c.mu.Unlock()
		return
	}
	c.syncPaused, c.syncResume = true, make(chan struct{})
	stop, done := c.stopRound, c.roundDone
	c.mu.Unlock()
	if stop != nil {
		stop()
		<-done
	}
}

func (c *Client) resumeSync() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.syncPaused {
		c.syncPaused = false
		close(c.syncResume)
	}
}

// syncRounds runs the SDK sync loop. A suspension stops the current round and the
// next one starts on resume, from the batch token the SDK saved.
func (c *Client) syncRounds(ctx context.Context) error {
	for {
		round, stop := context.WithCancel(ctx)
		done := make(chan struct{})
		c.mu.Lock()
		paused, resume := c.syncPaused, c.syncResume
		if !paused {
			c.stopRound, c.roundDone = stop, done
		}
		c.mu.Unlock()
		if paused {
			stop()
		} else {
			err := c.cli.SyncWithContext(round)
			stop()
			c.mu.Lock()
			c.stopRound = nil
			paused, resume = c.syncPaused, c.syncResume
			c.mu.Unlock()
			close(done)
			if !paused || ctx.Err() != nil {
				return c.syncEnd(ctx, err)
			}
		}
		select {
		case <-resume:
		case <-ctx.Done():
			return c.syncEnd(ctx, ctx.Err())
		}
	}
}

func (c *Client) syncEnd(ctx context.Context, err error) error {
	if ctx.Err() == nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lostErr != nil {
		return c.lostErr
	}
	return err
}
