// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// UpdateBindings accepts only another authenticated bootstrap for this identity.
// It extends routing after channel creation without replacing the crypto device.
func (c *Client) UpdateBindings(next Bootstrap) error {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	if c.closed.Load() {
		return ErrClosed
	}
	if c.cfg.ResourceProduct != "" {
		return ErrIdentity
	}
	if next.StorageIdentityVersion.Normalized() != c.cfg.Bootstrap.StorageIdentityVersion.Normalized() || next.StorageProduct != c.cfg.Bootstrap.StorageProduct || (next.StorageProduct != "" && !validStorageBindings(next)) || next.ControllerUserID != c.cfg.Bootstrap.ControllerUserID || next.Actor != c.cfg.Subject || next.Tenant != c.cfg.Tenant || next.MatrixUserID != c.cfg.Bootstrap.MatrixUserID || strings.TrimRight(next.HomeserverURL, "/") != c.cfg.Bootstrap.HomeserverURL || next.Encryption != c.cfg.Bootstrap.Encryption {
		return ErrIdentity
	}
	next.Channels = slices.Clone(next.Channels)
	next.DraftRoomIDs = slices.Clone(next.DraftRoomIDs)
	next.StorageRoomIDs = slices.Clone(next.StorageRoomIDs)
	// Identity fields are immutable after construction. Replacing the entire
	// struct would also write those fields while private-key lookups read them.
	c.cfg.Bootstrap.Channels = next.Channels
	c.cfg.Bootstrap.DraftRoomID = next.DraftRoomID
	c.cfg.Bootstrap.DraftRoomIDs = next.DraftRoomIDs
	c.cfg.Bootstrap.StorageRoomID = next.StorageRoomID
	c.cfg.Bootstrap.StorageRoomIDs = next.StorageRoomIDs
	c.cfg.Bootstrap.SSOProviderID = next.SSOProviderID
	return nil
}

func (c *Client) RoomID(channel string) (string, error) {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	for _, binding := range c.cfg.Bootstrap.Channels {
		if binding.ChannelID == channel {
			return binding.RoomID, nil
		}
	}
	return "", ErrIdentity
}

func (c *Client) DraftRooms() (string, []string) {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.cfg.Bootstrap.DraftRoomID, slices.Clone(c.cfg.Bootstrap.DraftRoomIDs)
}

// Identity and DeviceID contain public identifiers, never keys or bearer tokens.
func (c *Client) Identity() (string, string) {
	return c.session.UserID.String(), c.session.Tenant
}
func (c *Client) DeviceID() string { return c.session.DeviceID.String() }

// WaitReady blocks until the maintained syncer has processed the first response,
// or until Sync stops or the client is closed.
func (c *Client) WaitReady(ctx context.Context) error {
	if c.closed.Load() {
		return ErrClosed
	}
	select {
	case <-c.firstSync:
		if c.closed.Load() {
			return ErrClosed
		}
		c.mu.Lock()
		err := c.syncErr
		c.mu.Unlock()
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// StorageIdentityVersion lets application initialization distinguish a verified
// isolated catalog from the historical SQL import path. It exposes no secrets.
func (c *Client) StorageIdentityVersion() storage.IdentityVersion {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.cfg.Bootstrap.StorageIdentityVersion.Normalized()
}
