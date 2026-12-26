// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

func backgroundForTest(t *testing.T, background bool) {
	t.Helper()
	t.Cleanup(func() { SetBackground(false)(context.Background()) })
	SetBackground(background)(t.Context())
}

func leaseIsFree(t *testing.T, cfg Config) bool {
	t.Helper()
	probe := leaseClient(t, cfg)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Millisecond)
	defer cancel()
	err := probe.acquireStore(ctx)
	_ = probe.Close()
	return err == nil
}

func TestSuspensionReleasesTheLeaseAndTakesItBack(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	cfg := configFor(t, server)
	holder := leaseClient(t, cfg)
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	if leaseIsFree(t, cfg) {
		t.Fatal("an open device must hold its lease")
	}
	backgroundForTest(t, true)
	if !holder.suspended || holder.releaseStore != nil {
		t.Fatal("a suspended device kept its lease (iOS 0xdead10cc)")
	}
	SetBackground(false)(t.Context())
	if holder.closed.Load() || holder.suspended || holder.releaseStore == nil {
		t.Fatalf("resume lost an untouched device: closed=%v suspended=%v", holder.closed.Load(), holder.suspended)
	}
	if leaseIsFree(t, cfg) {
		t.Fatal("a resumed device must hold its lease again")
	}
}

func TestSuspensionClosesADeviceAnotherProcessOpened(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	cfg := configFor(t, server)
	holder := leaseClient(t, cfg)
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	backgroundForTest(t, true)
	// Another suite app opens the same device while this one is suspended.
	other := leaseClient(t, cfg)
	if err := other.acquireStore(t.Context()); err != nil {
		t.Fatalf("a suspended device still blocks the store: %v", err)
	}
	_ = other.Close()
	SetBackground(false)(t.Context())
	if !holder.closed.Load() {
		t.Fatal("a device with stale Olm state kept running")
	}
	holder.mu.Lock()
	lost := holder.lostErr
	holder.mu.Unlock()
	if !errors.Is(lost, ErrDeviceLost) {
		t.Fatalf("lost=%v", lost)
	}
	if !leaseIsFree(t, cfg) {
		t.Fatal("the closed device kept the lease")
	}
}

func TestSuspensionPausesSyncUntilResume(t *testing.T) {
	var syncs atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/filter"):
			_, _ = w.Write([]byte(`{"filter_id":"f"}`))
		case strings.HasSuffix(r.URL.Path, "/sync"):
			syncs.Add(1)
			select {
			case <-r.Context().Done():
				return
			case <-time.After(5 * time.Millisecond):
			}
			_, _ = w.Write([]byte(`{"next_batch":"b"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	cfg := configFor(t, server)
	holder := leaseClient(t, cfg)
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	holder.cli.AccessToken = "artificial"
	ended := make(chan error, 1)
	go func() { ended <- holder.Sync(t.Context(), nil) }()
	waitFor := func(what string, ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !ok() {
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
			time.Sleep(time.Millisecond)
		}
	}
	waitFor("sync did not start", func() bool { return syncs.Load() > 2 })
	backgroundForTest(t, true)
	paused := syncs.Load()
	time.Sleep(50 * time.Millisecond)
	if got := syncs.Load(); got != paused {
		t.Fatalf("sync kept writing while suspended: %d requests after the pause", got-paused)
	}
	SetBackground(false)(t.Context())
	waitFor("sync did not resume", func() bool { return syncs.Load() > paused+2 })
	select {
	case err := <-ended:
		t.Fatalf("sync ended across a suspension: %v", err)
	default:
	}
	_ = holder.Close()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("close did not end sync")
	}
}

func TestSuspensionLostDeviceEndsSyncWithErrDeviceLost(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/filter") {
			_, _ = w.Write([]byte(`{"filter_id":"f"}`))
			return
		}
		<-r.Context().Done()
	}))
	defer server.Close()
	cfg := configFor(t, server)
	holder := leaseClient(t, cfg)
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	holder.cli.AccessToken = "artificial"
	ended := make(chan error, 1)
	go func() { ended <- holder.Sync(t.Context(), nil) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		holder.mu.Lock()
		running := holder.stopRound != nil
		holder.mu.Unlock()
		if running {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("sync did not start")
		}
		time.Sleep(time.Millisecond)
	}
	backgroundForTest(t, true)
	other := leaseClient(t, cfg)
	if err := other.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	_ = other.Close()
	SetBackground(false)(t.Context())
	select {
	case err := <-ended:
		if !errors.Is(err, ErrDeviceLost) {
			t.Fatalf("sync ended with %v, want ErrDeviceLost", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a lost device kept syncing")
	}
}

func TestSuspensionFollowsTheLatestCall(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	cfg := configFor(t, server)
	holder := leaseClient(t, cfg)
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { SetBackground(false)(context.Background()) })
	// The app goes to the background and straight back; the suspend applies last.
	suspend := SetBackground(true)
	resume := SetBackground(false)
	resume(t.Context())
	suspend(t.Context())
	if holder.suspended || holder.releaseStore == nil {
		t.Fatal("a late suspend left the device suspended in the foreground")
	}
}

// iosLocks makes the suite locks behave as on iOS (ajustes.AlSostenerCerrojo).
func iosLocks(t *testing.T) {
	t.Helper()
	ajustes.AlSostenerCerrojo(func(string) func() { return func() {} })
	t.Cleanup(func() {
		ajustes.AppEnPrimerPlano()
		ajustes.AlSostenerCerrojo(nil)
	})
}

func TestSuspensionCoversADeviceThatOpensInTheBackground(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	cfg := configFor(t, server)
	backgroundForTest(t, true) // nothing open yet: this suspends no client
	holder := leaseClient(t, cfg)
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	held := func() bool {
		holder.storeMu.Lock()
		defer holder.storeMu.Unlock()
		return holder.releaseStore != nil
	}
	for deadline := time.Now().Add(5 * time.Second); held(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("a device opened in the background keeps its lease (iOS 0xdead10cc)")
		}
	}
	// An open that was under way takes it once more (initialize), already suspended.
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); held(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("a suspended device took its lease again and keeps it")
		}
	}
	SetBackground(false)(t.Context())
	if holder.closed.Load() || !held() {
		t.Fatal("the device did not take its lease back on resume")
	}
}

func TestSuspensionWaitsForAStoreThatIsOpening(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	holder := leaseClient(t, configFor(t, server))
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	holder.opening.Lock() // initialize is creating the store
	suspended := make(chan struct{})
	t.Cleanup(func() { SetBackground(false)(context.Background()) })
	apply := SetBackground(true)
	go func() { defer close(suspended); apply(context.Background()) }()
	select {
	case <-suspended:
		t.Error("the suspension took the lease from a store being opened")
	case <-time.After(30 * time.Millisecond):
	}
	holder.opening.Unlock()
	<-suspended
	holder.storeMu.Lock()
	defer holder.storeMu.Unlock()
	if !holder.suspended || holder.releaseStore != nil {
		t.Fatal("once open, the device keeps its lease in the background")
	}
}

func TestSuspensionTakesBackALeaseTheSystemTookAway(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	for name, opened := range map[string]bool{"untouched": false, "opened by another process": true} {
		t.Run(name, func(t *testing.T) {
			iosLocks(t)
			cfg := configFor(t, server)
			holder := leaseClient(t, cfg)
			if err := holder.acquireStore(t.Context()); err != nil {
				t.Fatal(err)
			}
			// The background time ends before the suspension gets to this client.
			t.Cleanup(func() { SetBackground(false)(context.Background()) })
			SetBackground(true)
			ajustes.AppEnFondo()
			ajustes.FondoAgotado()
			ajustes.AppEnPrimerPlano()
			if opened {
				other := leaseClient(t, cfg)
				if err := other.acquireStore(t.Context()); err != nil {
					t.Fatalf("the system took the lease and it is still held: %v", err)
				}
				_ = other.Close()
			}
			SetBackground(false)(t.Context())
			if holder.closed.Load() != opened {
				t.Fatalf("closed=%v after the lease was opened elsewhere=%v", holder.closed.Load(), opened)
			}
			if leaseIsFree(t, cfg) != opened {
				t.Fatalf("lease free=%v, want %v", !opened, opened)
			}
		})
	}
}

// An open under way takes the lease again while suspended, and iOS takes it away before
// the suspension gets back to it: the client must not believe it still holds it.
func TestSuspensionDoesNotTrustALeaseLostWhileSuspended(t *testing.T) {
	iosLocks(t)
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	cfg := configFor(t, server)
	holder := leaseClient(t, cfg)
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	backgroundForTest(t, true)
	ajustes.AppEnFondo()
	holder.opening.Lock()
	if err := holder.acquireStore(t.Context()); err != nil {
		t.Fatal(err)
	}
	ajustes.FondoAgotado()
	ajustes.AppEnPrimerPlano()
	apply := SetBackground(false)
	holder.opening.Unlock()
	apply(t.Context())
	if holder.closed.Load() || holder.suspended {
		t.Fatalf("closed=%v suspended=%v after an untouched lease", holder.closed.Load(), holder.suspended)
	}
	if leaseIsFree(t, cfg) {
		t.Fatal("the device runs in the foreground without its lease")
	}
}
