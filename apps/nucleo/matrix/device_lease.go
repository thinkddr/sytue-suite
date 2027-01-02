// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// ErrDeviceInUse keeps a second process from opening the same Olm device store.
// Callers can retry or hand the request to its existing authorized owner.
var ErrDeviceInUse = errors.New("matrix: private device is open in another process")

const deviceLeaseWait = 5 * time.Second

func (c *Client) acquireStore(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.storeMu.Lock()
	defer c.storeMu.Unlock()
	if c.closed.Load() {
		return ErrClosed
	}
	return c.lockStore(ctx)
}

func (c *Client) loadStoreMaster(ctx context.Context) error {
	if err := c.acquireStore(ctx); err != nil {
		return err
	}
	return c.loadMaster(false)
}

// The caller holds storeMu. This lock lives outside the account directory so
// deleting a retired device cannot unlink the inode another process waits on.
func (c *Client) lockStore(ctx context.Context) error { return c.lockStoreFor(ctx, false) }

func (c *Client) lockStoreFor(ctx context.Context, resuming bool) error {
	if c.releaseStore != nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Join(c.cfg.StoreDir, ".device-leases")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(dir, c.account+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err = file.Chmod(0o600); err != nil {
		_ = file.Close()
		return err
	}
	wait, cancel := context.WithTimeout(ctx, deviceLeaseWait)
	defer cancel()
	c.leaseLost.Store(false)
	release, err := ajustes.CerrojoFichero(ajustes.ConAvisoDePerdida(wait, func() { c.leaseLost.Store(true) }), file)
	if err != nil {
		if parentErr := ctx.Err(); parentErr != nil {
			return parentErr
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return ErrDeviceInUse
		}
		return err
	}
	if err := ctx.Err(); err != nil {
		release()
		return err
	}
	if err := c.stampLease(file, resuming); err != nil {
		release()
		return err
	}
	c.releaseStore = release
	trackSuspension(c)
	if !resuming && inBackground() {
		// The app left the foreground while this device was opening, so the running
		// suspension may not have seen it. The caller holds storeMu: this waits for it.
		go c.followForeground(context.WithoutCancel(ctx))
	}
	return nil
}

// stampLease writes a fresh token into the lease when the device is acquired. When
// it is taken back after an iOS suspension (suspension.go), the token must still be
// this client's: another one means another process opened this device meanwhile and
// the Olm state this client keeps in memory is stale.
func (c *Client) stampLease(file *os.File, resuming bool) error {
	if resuming && c.leaseToken != "" {
		held := make([]byte, len(c.leaseToken)+1)
		n, err := file.ReadAt(held, 0)
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if string(held[:n]) != c.leaseToken {
			return ErrDeviceLost
		}
		return nil
	}
	token := rand.Text()
	if err := file.Truncate(0); err != nil {
		return err
	}
	if _, err := file.WriteAt([]byte(token), 0); err != nil {
		return err
	}
	c.leaseToken = token
	return nil
}

func (c *Client) unlockStore() {
	if c.releaseStore != nil {
		c.releaseStore()
		c.releaseStore = nil
	}
}

// releasePreLoginStore drops the device lease and suspension tracking before handing
// off to the system browser during Login / LoginNative. No Olm store or sync loop is
// open yet; holding an App Group file lock across an external browser round-trip
// triggers unnecessary iOS suspension cycles and lets another process touching the
// lease permanently close this pre-login client with ErrDeviceLost.
func (c *Client) releasePreLoginStore() {
	c.opening.Lock()
	defer c.opening.Unlock()
	c.storeMu.Lock()
	defer c.storeMu.Unlock()
	untrackSuspension(c)
	c.unlockStore()
	c.leaseToken = ""
	c.suspended = false
	c.leaseLost.Store(false)
	c.resumeSync()
}
