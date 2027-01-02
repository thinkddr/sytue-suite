// SPDX-License-Identifier: Apache-2.0
package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/services/integrations/internal/domain"
)

const activeExternal = `status='active' AND external_chat_actor<>'' AND config->>'_external_alerts'='yes'
 AND template_key IN ('slack-chat','microsoft-teams-chat','google-chat-conversations','zoom-rooms')
 AND coalesce(config->>'_external_user_id','')<>''`

// ExternalCandidates enumerates IDs only. Enforce a read-only transaction
// on top of the SCIM maintenance policy. All account access and writes go
// through ClaimExternal / FinishExternal with a tenant selected.
func (s *Store) ExternalCandidates(ctx context.Context) ([]SyncCandidate, error) {
	var out []SyncCandidate
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET TRANSACTION READ ONLY`); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,org_id FROM app_instances
 WHERE current_setting('app.maintenance', true) = 'on' AND `+activeExternal+`
 AND (external_check_at IS NULL OR external_check_at<=now())
 ORDER BY external_check_at NULLS FIRST,id LIMIT 8`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[SyncCandidate])
		return err
	})
	return out, err
}

type ExternalCheckpoint struct {
	NextCheck    time.Time      `json:"-"`
	LastIncoming int64          `json:"last_incoming,omitempty"`
	At           int64          `json:"at"`
	Offset       int            `json:"offset"`
	Unread       map[string]int `json:"unread,omitempty"`
}
type ExternalLease struct {
	ID, Actor, Account string
	Next               time.Time
	Previous           ExternalCheckpoint
}

// A tenant transaction reserves work before any provider I/O. A concurrent
// replica checks the deadline again when it obtains the row lock.
func (s *Store) ClaimExternal(ctx context.Context, id string) (ExternalLease, error) {
	lease := ExternalLease{ID: id}
	if !s.cipher.Enabled() {
		return lease, ErrNoCipher
	}
	var enc string
	err := s.tenantTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `UPDATE app_instances SET external_check_at=now()+interval '60 seconds'
 WHERE org_id=current_setting('app.tenant',true) AND id=$1 AND `+activeExternal+`
 AND (external_check_at IS NULL OR external_check_at<=now())
 RETURNING external_chat_actor,config->>'_external_user_id',external_check_at,coalesce(external_counts_enc,'')`, id).Scan(&lease.Actor, &lease.Account, &lease.Next, &enc)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ExternalLease{}, domain.ErrNotFound
	}
	if err != nil {
		return ExternalLease{}, err
	}
	lease.Previous, err = s.externalCheckpoint(enc)
	return lease, err
}

func (s *Store) externalCheckpoint(enc string) (ExternalCheckpoint, error) {
	var cp ExternalCheckpoint
	if enc == "" {
		return cp, nil
	}
	plain, err := s.cipher.Decrypt(enc)
	if err != nil {
		return cp, err
	}
	err = json.Unmarshal([]byte(plain), &cp)
	return cp, err
}

// All devices belonging to the same personal account can reuse its last
// background check. Account replacement and selection edits clear the row.
func (s *Store) LatestExternal(ctx context.Context, id, actor, account string) (ExternalCheckpoint, error) {
	var enc string
	var next *time.Time
	err := s.tenantTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT coalesce(external_counts_enc,''),external_check_at FROM app_instances
 WHERE org_id=current_setting('app.tenant',true) AND id=$1 AND external_chat_actor=$2
 AND config->>'_external_user_id'=$3 AND `+activeExternal, id, actor, account).Scan(&enc, &next)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ExternalCheckpoint{}, domain.ErrNotFound
	}
	if err != nil {
		return ExternalCheckpoint{}, err
	}
	cp, err := s.externalCheckpoint(enc)
	if next != nil {
		cp.NextCheck = *next
	}
	return cp, err
}

// FinishExternal revalidates the consent, selected channels, tenant and
// ownership before an alert can leave the gateway. A failed poll never
// advances the checkpoint. Revocation and edits invalidate in-flight leases.
func (s *Store) FinishExternal(ctx context.Context, l ExternalLease, next *ExternalCheckpoint, delay time.Duration) (bool, error) {
	var sealed *string
	if next != nil {
		raw, err := json.Marshal(next)
		if err != nil {
			return false, err
		}
		encoded, err := s.cipher.Encrypt(string(raw))
		if err != nil {
			return false, err
		}
		sealed = &encoded
	}
	ok := false
	err := s.tenantTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE app_instances SET external_counts_enc=coalesce($5,external_counts_enc),
 external_check_at=now()+make_interval(secs=>$6)
 WHERE org_id=current_setting('app.tenant',true) AND id=$1 AND external_chat_actor=$2
 AND config->>'_external_user_id'=$3 AND external_check_at=$4 AND external_check_at>now() AND `+activeExternal+`
 AND EXISTS (SELECT 1 FROM app_templates WHERE key=app_instances.template_key AND enabled)
 AND NOT EXISTS (SELECT 1 FROM disabled_integrations WHERE org_id=current_setting('app.tenant',true)
 AND provider=CASE app_instances.template_key WHEN 'slack-chat' THEN 'slack' WHEN 'microsoft-teams-chat' THEN 'microsoft-teams' WHEN 'zoom-rooms' THEN 'zoom' ELSE 'google-chat' END)`, l.ID, l.Actor, l.Account, l.Next, sealed, max(delay.Seconds(), 30))
		ok = tag.RowsAffected() == 1
		return err
	})
	return ok, err
}
