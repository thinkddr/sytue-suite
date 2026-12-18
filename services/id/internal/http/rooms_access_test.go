// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

func TestRoomsAccessGuardRequiresRevocationAcknowledgement(t *testing.T) {
	status := http.StatusNoContent
	var mu sync.Mutex
	var paths []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer lifecycle-secret" {
			t.Error("missing lifecycle authentication")
		}
		var body store.MatrixAccessChange
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Subject != "subject" || body.Version <= 0 {
			t.Errorf("bad request body: %+v, %v", body, err)
		}
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/internal/matrix/tenant-access" && (body.Tenant != "acme" || body.Status != "removed") {
			t.Errorf("bad organization departure: %+v", body)
		}
		w.Header().Set("Location", "/must-not-follow")
		w.WriteHeader(status)
	}))
	defer upstream.Close()
	guard, err := RoomsAccessGuard(upstream.URL, "lifecycle-secret")
	if err != nil {
		t.Fatal(err)
	}
	change := store.MatrixAccessChange{Subject: "subject", Status: "suspended", Version: 1}
	if err := guard.Apply(t.Context(), change); err != nil {
		t.Fatal(err)
	}
	if err := guard.Apply(t.Context(), store.MatrixAccessChange{Subject: "subject", Tenant: "acme", Status: "removed", Version: 2}); err != nil {
		t.Fatal(err)
	}
	for _, code := range []int{http.StatusTemporaryRedirect, http.StatusForbidden, http.StatusServiceUnavailable, http.StatusOK} {
		mu.Lock()
		status = code
		mu.Unlock()
		if err := guard.Apply(t.Context(), change); err == nil {
			t.Fatalf("accepted incomplete revocation: %d", code)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(paths) != 6 {
		t.Fatalf("lifecycle request followed a redirect: %+v", paths)
	}
}

// Un fallo de Rooms tiene que poder distinguirse de cualquier otro: las
// operaciones de administración que siguen fallando cerradas lo dicen con un 503
// matrix_revocation_unconfirmed y no con un 500 sin causa, y el registro y el
// last_error del outbox dicen si Rooms no respondió o qué respondió (un 409 no se
// arregla solo).
//
// VISTO EN ROJO (2026-12-07): con los dos fallos del guardián sin envolver,
// «Rooms respondió 503 y el error no lleva ErrRoomsNoContesta», y lo mismo con
// Rooms caído.
func TestRoomsAccessGuardDiceLaCausa(t *testing.T) {
	ocupado := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer ocupado.Close()
	caido := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	caido.Close()
	cambio := store.MatrixAccessChange{Subject: "subject", Status: "suspended", Version: 1}
	for _, c := range []struct {
		nombre, url, dice string
	}{
		{"Rooms respondió 503", ocupado.URL, "503"},
		{"Rooms caído", caido.URL, "sin respuesta"},
	} {
		guard, err := RoomsAccessGuard(c.url, "lifecycle-secret")
		if err != nil {
			t.Fatal(err)
		}
		err = guard.Apply(t.Context(), cambio)
		if !errors.Is(err, store.ErrRoomsNoContesta) {
			t.Fatalf("%s y el error no lleva ErrRoomsNoContesta: %v", c.nombre, err)
		}
		if !strings.Contains(err.Error(), c.dice) {
			t.Fatalf("%s: el error %q no dice %q", c.nombre, err, c.dice)
		}
		if e := errorDeRevocacion(err); e.Status != http.StatusServiceUnavailable || e.Code != "matrix_revocation_unconfirmed" {
			t.Fatalf("errorDeRevocacion = %d %s; quiero 503 matrix_revocation_unconfirmed", e.Status, e.Code)
		}
	}
	if e := errorDeRevocacion(errors.New("la base no contesta")); e.Status != http.StatusInternalServerError {
		t.Fatalf("un fallo que no es de Rooms dio %d %s; quiero el 500 de siempre", e.Status, e.Code)
	}
}

// Una baja pedida por la persona deja la revocación de Matrix en el outbox si
// Rooms no contesta, y la purga espera a que se entregue. Si su tipo no está en
// la lista del repartidor, no la reclama nadie: la cuenta queda revocada solo en
// Sytue ID y la ficha sin anonimizar para siempre.
//
// VISTO EN ROJO (2026-12-07): «el repartidor de Matrix no entrega
// "id.matrix.access.revoked"», con la lista de antes (solo activaciones).
func TestElRepartidorEntregaLasRevocacionesAplazadas(t *testing.T) {
	cfg := configRepartidorMatrix()
	for _, tipo := range []string{store.MatrixAccessActive, store.MatrixAccessRevoked} {
		if !slices.Contains(cfg.Types, tipo) {
			t.Errorf("el repartidor de Matrix no entrega %q: tipos %v", tipo, cfg.Types)
		}
	}
	if !slices.Contains(cfg.Channels, store.MatrixAccessChannel) {
		t.Errorf("el repartidor no escucha %q: %v", store.MatrixAccessChannel, cfg.Channels)
	}
	if cfg.MaxAttempts >= 0 {
		t.Errorf("MaxAttempts = %d: con un límite, una revocación que no llega se da por perdida", cfg.MaxAttempts)
	}
}

// Lo que el repartidor hace con cada fila del outbox es lo mismo que una
// revocación en el momento: el cambio que se encoló llega a Rooms por el guardián
// de verdad, a account-access si es de la cuenta entera y a tenant-access si es
// de una organización, con su misma versión. Y una fila que no se puede leer no
// llega a Rooms: el error se queda en la fila (last_error).
//
// VISTO EN ROJO (2026-12-07): con el handler pasando al guardián el cambio sin su
// Tenant, «activación de una organización: Rooms recibió
// /internal/matrix/account-access …; quiero /internal/matrix/tenant-access …».
func TestElRepartidorEntregaARoomsLoQueDejaElOutbox(t *testing.T) {
	type entrega struct {
		ruta   string
		cambio store.MatrixAccessChange
	}
	var mu sync.Mutex
	var recibidas []entrega
	rooms := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c store.MatrixAccessChange
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			t.Errorf("cuerpo ilegible: %v", err)
		}
		mu.Lock()
		recibidas = append(recibidas, entrega{r.URL.Path, c})
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer rooms.Close()
	guard, err := RoomsAccessGuard(rooms.URL, "lifecycle-secret")
	if err != nil {
		t.Fatal(err)
	}
	entregar := entregarAccesoMatrix(guard)

	const cuenta, organizacion = "/internal/matrix/account-access", "/internal/matrix/tenant-access"
	for _, caso := range []struct {
		nombre, tipo string
		quiero       entrega
	}{
		{
			nombre: "revocación aplazada de una baja", tipo: store.MatrixAccessRevoked,
			quiero: entrega{cuenta, store.MatrixAccessChange{Subject: "subject", Status: "suspended", Version: 7}},
		},
		{
			nombre: "borrado de lo que Rooms custodia", tipo: store.MatrixAccessRevoked,
			quiero: entrega{cuenta, store.MatrixAccessChange{Subject: "subject", Status: "deleted", Version: 8}},
		},
		{
			nombre: "activación de una organización", tipo: store.MatrixAccessActive,
			quiero: entrega{organizacion, store.MatrixAccessChange{Subject: "subject", Tenant: "acme", Status: "active", Version: 9}},
		},
	} {
		// Como la escribe el store (encolarRevocacion, encolarActivacion).
		ev, err := events.NewEvent(store.MatrixAccessChannel, caso.tipo, "", caso.quiero.cambio)
		if err != nil {
			t.Fatal(err)
		}
		if err := entregar(t.Context(), ev); err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		mu.Lock()
		ultima := recibidas[len(recibidas)-1]
		mu.Unlock()
		if ultima != caso.quiero {
			t.Errorf("%s: Rooms recibió %s %+v; quiero %s %+v", caso.nombre, ultima.ruta, ultima.cambio, caso.quiero.ruta, caso.quiero.cambio)
		}
	}

	if err := entregar(t.Context(), events.Event{Payload: json.RawMessage(`no es json`)}); err == nil {
		t.Fatal("una fila ilegible se dio por entregada")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(recibidas) != 3 {
		t.Fatalf("Rooms recibió %d peticiones; una fila ilegible no tiene que llegarle", len(recibidas))
	}
}

// Una revocación síncrona se lo dice a Rooms en una cabecera, para que deshaga lo
// que marcó si Synapse falla; ninguna otra la lleva, tampoco lo que entrega el
// outbox, que ya está decidido. Y el cuerpo sigue siendo el de siempre: un Rooms
// anterior lo decodifica rechazando los campos que no conoce, y con uno de más
// contestaría 400 a todas las revocaciones.
//
// VISTO EN ROJO (2026-12-13): sin marcar la petición en el guardián, «revocación
// síncrona: cabecera = false; quiero true»; con la etiqueta `json:"sincrona"` en
// vez de `json:"-"`, «revocación síncrona: el cuerpo lleva [sincrona], que un Rooms
// anterior rechaza» y «la que entrega el outbox: cabecera = true; quiero false».
func TestSoloLaRevocacionSincronaLlevaLaCabecera(t *testing.T) {
	type vista struct {
		sincrona bool
		campos   []string
	}
	var mu sync.Mutex
	var vistas []vista
	rooms := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var cuerpo map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("cuerpo ilegible: %v", err)
		}
		var campos []string
		for campo := range cuerpo {
			if !slices.Contains([]string{"subject", "tenant", "status", "version"}, campo) {
				campos = append(campos, campo)
			}
		}
		mu.Lock()
		vistas = append(vistas, vista{httpx.EsOrdenSincrona(r), campos})
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer rooms.Close()
	guard, err := RoomsAccessGuard(rooms.URL, "lifecycle-secret")
	if err != nil {
		t.Fatal(err)
	}
	sincrona := store.MatrixAccessChange{Subject: "subject", Status: "suspended", Version: 3, Sincrona: true}
	// Aunque alguien encolara el cambio con la marca puesta, el outbox no la guarda.
	ev, err := events.NewEvent(store.MatrixAccessChannel, store.MatrixAccessRevoked, "", sincrona)
	if err != nil {
		t.Fatal(err)
	}
	for _, caso := range []struct {
		nombre string
		mandar func() error
		quiero bool
	}{
		{"revocación síncrona", func() error { return guard.Apply(t.Context(), sincrona) }, true},
		{"revocación de una baja propia", func() error {
			return guard.Apply(t.Context(), store.MatrixAccessChange{Subject: "subject", Status: "suspended", Version: 4})
		}, false},
		{"la que entrega el outbox", func() error { return entregarAccesoMatrix(guard)(t.Context(), ev) }, false},
	} {
		if err := caso.mandar(); err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		mu.Lock()
		ultima := vistas[len(vistas)-1]
		mu.Unlock()
		if len(ultima.campos) != 0 {
			t.Errorf("%s: el cuerpo lleva %v, que un Rooms anterior rechaza", caso.nombre, ultima.campos)
		}
		if ultima.sincrona != caso.quiero {
			t.Errorf("%s: cabecera = %v; quiero %v", caso.nombre, ultima.sincrona, caso.quiero)
		}
	}
}

func TestRoomsAccessGuardRejectsIncompleteConfiguration(t *testing.T) {
	for _, c := range [][2]string{{"http://rooms", ""}, {"", "secret"}, {"http://user:password@rooms", "secret"}, {"https://rooms?token=x", "secret"}} {
		if _, err := RoomsAccessGuard(c[0], c[1]); err == nil {
			t.Fatal("accepted incomplete or credential-bearing lifecycle configuration")
		}
	}
}
