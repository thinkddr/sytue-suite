// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"maunium.net/go/mautrix"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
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

func TestLoginNativeReleasesLeaseAcrossBrowserSuspension(t *testing.T) {
	const state = "state-ios-safari-roundtrip"
	const ticket = "ticket-ios-safari-roundtrip"
	roomsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/matrix/native/start":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"product":       "rooms",
				"tenant":        "org",
				"state":         state,
				"authorize_url": "https://rooms.sytue.eu/rooms/matrix/native/start?state=" + state,
			})
		case "/api/v1/matrix/native/finish":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"identity_version": 0,
				"login_token":      "one-use-matrix-login-token",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer roomsSrv.Close()

	var loggedDevice string
	matrixSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/login") && r.Method == http.MethodPost:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			loggedDevice, _ = body["device_id"].(string)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"user_id":      "@person:matrix.test",
				"device_id":    loggedDevice,
				"access_token": "fresh-access-token",
			})
		case strings.HasSuffix(r.URL.Path, "/account/whoami"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"user_id":   "@person:matrix.test",
				"device_id": loggedDevice,
			})
		case strings.HasSuffix(r.URL.Path, "/keys/upload"):
			_, _ = w.Write([]byte(`{"one_time_key_counts":{"signed_curve25519":50}}`))
		case strings.HasSuffix(r.URL.Path, "/keys/query"):
			_, _ = w.Write([]byte(`{"device_keys":{}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer matrixSrv.Close()

	cfg := configFor(t, matrixSrv)
	cfg.SytueApex = "sytue.eu"
	rooms := api.NewRooms(roomsSrv.URL, nil, roomsSrv.Client())

	client, err := LoginNative(t.Context(), cfg, rooms, func(_ context.Context, auth api.MatrixNativeAuthorization) (api.MatrixNativeCallback, error) {
		if !leaseIsFree(t, cfg) {
			t.Error("LoginNative kept holding the App Group device lease while waiting for Safari")
		}
		// Simulate leaving to Safari, another process opening/closing the lease, and returning.
		SetBackground(true)(t.Context())
		other := leaseClient(t, cfg)
		if acquireErr := other.acquireStore(t.Context()); acquireErr != nil {
			t.Errorf("other process could not open lease during Safari handoff: %v", acquireErr)
		}
		_ = other.Close()
		SetBackground(false)(t.Context())

		cbURL, _ := url.Parse("sytue-rooms://matrix/callback?state=" + auth.State + "&ticket=" + ticket)
		cb, ok := api.ParseMatrixNativeCallback(cbURL)
		if !ok {
			t.Fatal("failed to parse callback URL")
		}
		return cb, nil
	})
	if err != nil {
		t.Fatalf("LoginNative failed across iOS Safari suspension: %v", err)
	}
	defer func() { _ = client.Close() }()
	if client.closed.Load() || client.suspended || client.syncPaused {
		t.Fatalf("returned client has stale suspension state: closed=%v suspended=%v syncPaused=%v",
			client.closed.Load(), client.suspended, client.syncPaused)
	}
	if leaseIsFree(t, cfg) {
		t.Fatal("completed LoginNative client does not hold its device lease")
	}
}

func TestSyncRetriesTransientCreateFilterAndWaitReadyUnblocksOnFatalError(t *testing.T) {
	t.Run("transient CreateFilter retries until first sync succeeds", func(t *testing.T) {
		var filterCalls atomic.Int32
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case strings.HasSuffix(r.URL.Path, "/filter"):
				if filterCalls.Add(1) == 1 {
					w.WriteHeader(http.StatusServiceUnavailable)
					_, _ = w.Write([]byte(`{"errcode":"M_UNKNOWN","error":"upstream restarting"}`))
					return
				}
				_, _ = w.Write([]byte(`{"filter_id":"f1"}`))
			case strings.HasSuffix(r.URL.Path, "/sync"):
				_, _ = w.Write([]byte(`{"next_batch":"b1"}`))
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()
		holder := leaseClient(t, configFor(t, server))
		holder.cli.AccessToken = "artificial"
		holder.cli.Syncer = &guardedSyncer{DefaultSyncer: mautrix.NewDefaultSyncer(), owner: holder}

		syncDone := make(chan error, 1)
		go func() { syncDone <- holder.Sync(t.Context(), nil) }()
		waitCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		if err := holder.WaitReady(waitCtx); err != nil {
			t.Fatalf("WaitReady failed after transient CreateFilter error: %v", err)
		}
		if filterCalls.Load() < 2 {
			t.Fatalf("CreateFilter calls = %d, want >= 2", filterCalls.Load())
		}
		_ = holder.Close()
		<-syncDone
	})

	t.Run("fatal Sync error unblocks WaitReady instead of hanging forever", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errcode":"M_UNKNOWN_TOKEN","error":"invalid token"}`))
		}))
		defer server.Close()
		holder := leaseClient(t, configFor(t, server))
		holder.cli.AccessToken = "revoked"
		holder.cli.Syncer = &guardedSyncer{DefaultSyncer: mautrix.NewDefaultSyncer(), owner: holder}

		syncDone := make(chan error, 1)
		go func() { syncDone <- holder.Sync(t.Context(), nil) }()
		waitCtx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		err := holder.WaitReady(waitCtx)
		if !errors.Is(err, mautrix.MUnknownToken) {
			t.Fatalf("WaitReady err = %v, want M_UNKNOWN_TOKEN", err)
		}
		<-syncDone
	})
}
