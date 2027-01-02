// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	integrationsdb "git.sytue.eu/sytue/one/services/integrations/db"
	"git.sytue.eu/sytue/one/services/integrations/internal/domain"
	"git.sytue.eu/sytue/one/services/integrations/internal/store"
)

func TestPersonalExternalAccountCannotBeDelegatedToOrgAdmin(t *testing.T) {
	h := pgtest.New(t, integrationsdb.Migrations, integrationsdb.MigrationsDir)
	st := store.New(h.Pool, newCipher(t))
	seedTemplate(t, h, "slack-chat")
	alice := authn.Into(tenantCtx("acme"), authn.Claims{Subject: "alice"})
	admin := authn.Into(tenantCtx("acme"), authn.Claims{Subject: "admin", Roles: []string{"owner"}})
	inst, err := st.CreateInstance(alice, "slack-chat", "Personal Slack", json.RawMessage(`{"_external_user_id":"U123"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.BindExternalChatActor(alice, inst.ID, "alice"); err != nil {
		t.Fatal(err)
	}
	if err := st.RequireExternalChatActor(admin, inst.ID, "admin"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin bypassed personal binding: %v", err)
	}
	if err := st.BindExternalChatActor(admin, inst.ID, "admin"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("admin reassigned account: %v", err)
	}
	if err := st.RequireExternalChatActor(tenantCtx("other"), inst.ID, "alice"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("cross-tenant account: %v", err)
	}
	if err := st.RequireExternalChatActor(alice, inst.ID, "alice"); err != nil {
		t.Fatal(err)
	}
	pref := store.ExternalChannelSelection{IDs: []string{"C111", "C222"}}
	if err := st.SaveChannelSelection(alice, inst.ID, "alice", "U123", pref); err != nil {
		t.Fatal(err)
	}
	if got, err := st.ChannelSelection(alice, inst.ID, "alice", "U123"); err != nil || got.All || len(got.IDs) != 2 {
		t.Fatalf("saved selection: %+v %v", got, err)
	}
	if got, err := st.ChannelSelection(alice, inst.ID, "alice", "U999"); err != nil || !got.All || len(got.IDs) != 0 {
		t.Fatal("selection followed another account")
	}
	if err := st.SaveChannelSelection(admin, inst.ID, "admin", "U123", pref); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("admin updated private selection")
	}
	if _, err := st.ChannelSelection(tenantCtx("other"), inst.ID, "alice", "U123"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("tenant crossover")
	}
	list, err := st.ListInstances(admin)
	if err != nil || len(list) != 0 {
		t.Fatalf("private metadata exposed: %+v %v", list, err)
	}
	own, err := st.ListExternalChatInstances(alice, "alice")
	if err != nil || len(own) != 1 || own[0].ID != inst.ID {
		t.Fatalf("own accounts=%+v err=%v", own, err)
	}
}

func TestExternalLeaseIsPersonalAndExpiresOnSelectionChange(t *testing.T) {
	for _, key := range []string{"slack-chat", "microsoft-teams-chat", "google-chat-conversations", "zoom-rooms"} {
		t.Run(key, func(t *testing.T) { checkExternalLease(t, key) })
	}
}

func checkExternalLease(t *testing.T, key string) {
	h := pgtest.New(t, integrationsdb.Migrations, integrationsdb.MigrationsDir)
	st := store.New(h.Pool, newCipher(t))
	seedTemplate(t, h, key)
	ctx := authn.Into(tenantCtx("acme"), authn.Claims{Subject: "alice"})
	cfg := json.RawMessage(`{"_external_user_id":"U123","_external_alerts":"yes"}`)
	inst, err := st.CreateInstance(ctx, key, "Personal", cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = st.BindExternalChatActor(ctx, inst.ID, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err = st.CommitInstanceConnection(ctx, inst.ID, "Personal", cfg, domain.StatusActive, nil, map[string]string{store.SecretKeyBearer: "fixture"}); err != nil {
		t.Fatal(err)
	}
	items, err := st.ExternalCandidates(t.Context())
	if err != nil || len(items) != 1 || items[0].ID != inst.ID || items[0].OrgID != "acme" {
		t.Fatalf("candidates %v %v", items, err)
	}
	if _, err = st.ClaimExternal(tenantCtx("other"), inst.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other tenant could claim: %v", err)
	}
	first, err := st.ClaimExternal(ctx, inst.ID)
	if err != nil || first.Actor != "alice" || first.Account != "U123" {
		t.Fatalf("claim: %v", err)
	}
	if _, err = st.ClaimExternal(ctx, inst.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("concurrent claim: %v", err)
	}
	if err = st.SaveChannelSelection(ctx, inst.ID, "alice", "U123", store.ExternalChannelSelection{All: true}); err != nil {
		t.Fatal(err)
	}
	page := store.ExternalCheckpoint{At: 100, Unread: map[string]int{"D123": 3}}
	if ok, err := st.FinishExternal(ctx, first, &page, time.Minute); err != nil || ok {
		t.Fatalf("stale claim: %v", err)
	}
	second, err := st.ClaimExternal(ctx, inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := st.FinishExternal(tenantCtx("other"), second, &page, time.Minute); err != nil || ok {
		t.Fatalf("cross-tenant finish: ok=%v err=%v", ok, err)
	}
	if ok, err := st.FinishExternal(ctx, second, &page, time.Minute); err != nil || !ok {
		t.Fatalf("finish: %v", err)
	}
	if err = h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE app_instances SET external_check_at=now() WHERE id=$1`, inst.ID)
		if err == nil && tag.RowsAffected() != 1 {
			return errors.New("lease reset did not reach the tenant's row")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.LatestExternal(tenantCtx("other"), inst.ID, "alice", "U123"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross-tenant read: %v", err)
	}
	cp, err := st.LatestExternal(ctx, inst.ID, "alice", "U123")
	if err != nil || cp.At != page.At || cp.NextCheck.IsZero() {
		t.Fatal("missing shared activity", err)
	}
	for _, wrong := range [][2]string{{"alice", "other"}, {"other", "U123"}} {
		if _, err := st.LatestExternal(ctx, inst.ID, wrong[0], wrong[1]); !errors.Is(err, domain.ErrNotFound) {
			t.Fatal("unexpected access to shared activity", err)
		}
	}
	third, err := st.ClaimExternal(ctx, inst.ID)
	if err != nil || third.Previous.Unread["D123"] != 3 {
		t.Fatalf("checkpoint: %v", err)
	}
	if ok, err := st.FinishExternal(ctx, third, nil, time.Minute); err != nil || !ok {
		t.Fatalf("retry: %v", err)
	}
}

// The same subject and provider account can exist in two organizations.
// The global scheduler must not make their individual leases interchangeable.
func TestExternalLeaseMaintenanceOnlyEnumeratesRoutes(t *testing.T) {
	h := pgtest.New(t, integrationsdb.Migrations, integrationsdb.MigrationsDir)
	st := store.New(h.Pool, newCipher(t))
	const key = "slack-chat"
	seedTemplate(t, h, key)
	owners := map[string]string{}
	for _, org := range []string{"acme", "other"} {
		ctx := authn.Into(tenantCtx(org), authn.Claims{Subject: "alice"})
		cfg := json.RawMessage(`{"_external_user_id":"U123","_external_alerts":"yes"}`)
		inst, err := st.CreateInstance(ctx, key, "Personal", cfg, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.BindExternalChatActor(ctx, inst.ID, "alice"); err != nil {
			t.Fatal(err)
		}
		if _, err := st.CommitInstanceConnection(ctx, inst.ID, "Personal", cfg, domain.StatusActive, nil, map[string]string{store.SecretKeyBearer: "fixture"}); err != nil {
			t.Fatal(err)
		}
		owners[inst.ID] = org
	}
	candidates, err := st.ExternalCandidates(t.Context())
	if err != nil || len(candidates) != len(owners) {
		t.Fatal("missing candidates", err)
	}
	for _, item := range candidates {
		if owners[item.ID] != item.OrgID {
			t.Fatal("misrouted instance")
		}
		delete(owners, item.ID)
		org := tenantCtx(item.OrgID)
		wrong := tenantCtx("acme")
		if item.OrgID == "acme" {
			wrong = tenantCtx("other")
		}
		if _, err := st.ClaimExternal(wrong, item.ID); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("cross-org reservation: %v", err)
		}
		lease, err := st.ClaimExternal(org, item.ID)
		if err != nil {
			t.Fatal(err)
		}
		cp := store.ExternalCheckpoint{At: 100, LastIncoming: 99}
		if ok, err := st.FinishExternal(wrong, lease, &cp, time.Minute); err != nil || ok {
			t.Fatal("cross-org write", err)
		}
		if ok, err := st.FinishExternal(org, lease, &cp, time.Minute); err != nil || !ok {
			t.Fatal("owner failed to finish", err)
		}
		if _, err := st.LatestExternal(wrong, item.ID, "alice", "U123"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatal("cross-org read", err)
		}
		if got, err := st.LatestExternal(org, item.ID, "alice", "U123"); err != nil || got.LastIncoming != 99 {
			t.Fatal("missing activity", err)
		}
	}
	if more, err := st.ExternalCandidates(t.Context()); err != nil || len(more) != 0 {
		t.Fatal("completed work repeated", err)
	}
}
