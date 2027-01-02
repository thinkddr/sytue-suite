// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"errors"
	"sync"
	"time"

	"maunium.net/go/mautrix"
	mxcrypto "maunium.net/go/mautrix/crypto"
	"maunium.net/go/mautrix/crypto/backup"
	"maunium.net/go/mautrix/crypto/olm"
	"maunium.net/go/mautrix/id"
)

// missingKeyError is a message whose room key this device lacks, or has only from a
// later message on.
type missingKeyError struct {
	session id.SessionID
	err     error
}

func (e *missingKeyError) Error() string { return e.err.Error() }
func (e *missingKeyError) Unwrap() error { return e.err }

func missingKey(session id.SessionID, err error) error {
	if errors.Is(err, mxcrypto.ErrNoSessionFound) || errors.Is(err, mxcrypto.ErrGroupSessionWithheld) || errors.Is(err, olm.ErrUnknownMessageIndex) {
		return &missingKeyError{session: session, err: err}
	}
	return err
}

// missingKeyRetry is how long the backup's answer about one session counts. A screen
// reads its page again with every new message.
const missingKeyRetry = time.Minute

// soughtKeys are the sessions already looked up in the key backup, and when.
type soughtKeys struct {
	mu sync.Mutex
	at map[id.SessionID]time.Time
}

func (s *soughtKeys) recently(session id.SessionID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Since(s.at[session]) < missingKeyRetry
}

func (s *soughtKeys) answered(session id.SessionID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.at == nil {
		s.at = map[id.SessionID]time.Time{}
	}
	s.at[session] = time.Now()
}

// restoreMissing brings from the key backup the sessions these results lack and tells
// whether any arrived, as the web client does. Recover imports the whole backup, but only
// once: a key another device of this person saved later never reached this one.
//
// It only imports. Such a session still has to prove its provenance to open anything
// (verifyRoomsEventProvenance). The caller holds stateMu, so it must not take backupMu.
func (c *Client) restoreMissing(ctx context.Context, roomID id.RoomID, results []ReadResult) bool {
	if c.cfg.ResourceProduct != "" { // its rooms restore under their own grant
		return false
	}
	sessions := map[id.SessionID]struct{}{}
	for _, result := range results {
		var missing *missingKeyError
		if errors.As(result.Err, &missing) && !c.sought.recently(missing.session) {
			sessions[missing.session] = struct{}{}
		}
	}
	if len(sessions) == 0 {
		return false
	}
	key, version, err := c.readBackup(ctx)
	if err != nil {
		return false
	}
	var pending sync.WaitGroup
	slots := make(chan struct{}, parallelReads)
	restored := make(chan struct{}, len(sessions))
	for session := range sessions {
		slots <- struct{}{}
		pending.Go(func() {
			defer func() { <-slots }()
			if c.restoreSession(ctx, key, version, roomID, session) {
				restored <- struct{}{}
			}
		})
	}
	pending.Wait()
	return len(restored) > 0
}

func (c *Client) restoreSession(ctx context.Context, key *backup.MegolmBackupKey, version id.KeyBackupVersion, roomID id.RoomID, session id.SessionID) bool {
	stored, err := c.cli.GetKeyBackupForRoomAndSession(ctx, version, roomID, session)
	if err == nil || errors.Is(err, mautrix.MNotFound) {
		c.sought.answered(session)
	}
	if err != nil {
		return false
	}
	data, err := stored.SessionData.Decrypt(key)
	if err != nil {
		return false
	}
	_, err = c.crypto.Machine().ImportRoomKeyFromBackup(ctx, version, roomID, session, data)
	return err == nil
}
