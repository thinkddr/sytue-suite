// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
)

// TestDecidirEstadoEsElDeLaWeb: los mismos casos que packages/shell/src/estado.test.ts.
func TestDecidirEstadoEsElDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/estado.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Decidir []struct {
			Caso     string
			Vivo     *mensajeVivo
			Propio   *string
			Previo   *mensajeAnunciado
			Texto    string
			Adoptado bool
			Olvidar  bool
		}
		Recortar []struct{ Texto, Quiero string }
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Decidir) == 0 || len(v.Recortar) == 0 {
		t.Fatal(err, len(v.Decidir), len(v.Recortar))
	}
	for _, c := range v.Decidir {
		var propio *estadoPropio
		if c.Propio != nil {
			propio = &estadoPropio{Texto: *c.Propio}
		}
		m, olvidar := decidirEstado(c.Vivo, propio, c.Previo)
		if m.Texto != c.Texto || m.Adoptado != c.Adoptado || olvidar != c.Olvidar {
			t.Errorf("%s: %+v, olvidar %v", c.Caso, m, olvidar)
		}
	}
	for _, c := range v.Recortar {
		if got := recortarEstado(c.Texto); got != c.Quiero {
			t.Errorf("recortar %q = %q", c.Texto, got)
		}
	}
}

// hubDeUna es el /presence del Hub con una sola persona dentro.
type hubDeUna struct {
	mu    sync.Mutex
	ahora *api.Presencia // nil: caducó
}

func (h *hubDeUna) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r.Method == http.MethodPut {
		var p struct{ State, Status string }
		cuerpo, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(cuerpo, &p)
		h.ahora = &api.Presencia{Estado: api.EstadoPresencia(p.State), Mensaje: p.Status}
		_, _ = w.Write([]byte(`{"heartbeat_seconds":22}`))
		return
	}
	p := api.Presencia{Estado: api.Desconectado}
	if h.ahora != nil {
		p = *h.ahora
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"presence": []api.Presencia{p}})
}

func (h *hubDeUna) poner(p *api.Presencia) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.ahora = p
}

func (h *hubDeUna) mensaje() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ahora == nil {
		return ""
	}
	return h.ahora.Mensaje
}

// TestElMensajeDeEstadoVuelveYCaduca: puesto en esta app, cambiar de presencia no lo
// quita; con todo cerrado el Hub lo suelta y al volver a abrir se repone; el que se
// cambia en otro sitio manda; al llegar su hora se queda vacío, también si la app estaba
// cerrada; y no lo hereda otra persona.
//
// VISTO EN ROJO (2026-12-22) sin mirar la caducidad en `estadoPropio`.
func TestElMensajeDeEstadoVuelveYCaduca(t *testing.T) {
	aparte(t)
	a := test.NewTempApp(t)
	hub := &hubDeUna{}
	srv := httptest.NewServer(hub)
	t.Cleanup(srv.Close)
	abrir := func(quien string) *Suite {
		s := Abrir(a, "sytue.invalid")
		s.Hub = api.NewHub(srv.URL, s.Sesion, nil)
		s.Sesion.Adoptar(auth.Tokens{Access: "tok", Refresh: "r", Subject: quien, Expiry: time.Now().Add(time.Hour)})
		return s
	}
	ctx := t.Context()
	s := abrir("ada")
	s.latido(ctx)
	hasta := time.Now().Add(time.Hour).Truncate(time.Millisecond)
	if err := s.PonerEstado(ctx, api.EnLinea, " De feria ", hasta); err != nil {
		t.Fatal(err)
	}
	if err := s.PonerPresencia(ctx, api.Ausente); err != nil {
		t.Fatal(err)
	}
	s.latido(ctx)
	if e := s.Estado(); hub.mensaje() != "De feria" || e.Presencia != api.Ausente || !e.MensajeCaduca.Equal(hasta) {
		t.Fatalf("tras cambiar de presencia: %q, %+v", hub.mensaje(), e)
	}

	// Todo cerrado más de 45 s, y se vuelve a abrir.
	hub.poner(nil)
	s = abrir("ada")
	s.latido(ctx)
	if hub.mensaje() != "De feria" || !s.Estado().MensajeCaduca.Equal(hasta) {
		t.Fatalf("al volver a abrir: %q, hasta %v", hub.mensaje(), s.Estado().MensajeCaduca)
	}
	hub.poner(nil)
	otra := abrir("bea")
	otra.latido(ctx)
	if hub.mensaje() != "" {
		t.Fatalf("lo hereda otra persona: %q", hub.mensaje())
	}

	// Se cambia desde el teléfono: manda lo último, y aquí se olvida.
	s = abrir("ada")
	s.latido(ctx)
	hub.poner(&api.Presencia{Estado: api.EnLinea, Mensaje: "En el tren"})
	s.latido(ctx)
	s.latido(ctx)
	if hub.mensaje() != "En el tren" || s.estadoPropio(time.Now()) != nil {
		t.Fatalf("lo de otro sitio no manda: %q", hub.mensaje())
	}

	// Llega su hora con la app abierta, y con la app cerrada.
	corto := time.Now().Add(30 * time.Millisecond)
	if err := s.PonerEstado(ctx, api.EnLinea, "Café", corto); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	s.latido(ctx)
	if hub.mensaje() != "" || s.Estado().Mensaje != "" {
		t.Errorf("caducado sigue: %q", hub.mensaje())
	}
	if err := s.PonerEstado(ctx, api.EnLinea, "Café", time.Now().Add(30*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	hub.poner(nil)
	s = abrir("ada")
	s.latido(ctx)
	if hub.mensaje() != "" {
		t.Errorf("caducado con la app cerrada vuelve: %q", hub.mensaje())
	}
}

// TestElMensajeNoDeshaceLaPresencia: guardar o quitar el mensaje deja la presencia recién elegida,
// y con quien está desconectado lo vuelve a poner en línea.
//
// VISTO EN ROJO (2026-12-24): el menú mandaba la que él tenía, que aún no era la confirmada.
func TestElMensajeNoDeshaceLaPresencia(t *testing.T) {
	aparte(t)
	hub := &hubDeUna{}
	srv := httptest.NewServer(hub)
	t.Cleanup(srv.Close)
	s := Abrir(test.NewTempApp(t), "sytue.invalid")
	s.Hub = api.NewHub(srv.URL, s.Sesion, nil)
	s.Sesion.Adoptar(auth.Tokens{Access: "tok", Refresh: "r", Subject: "ada", Expiry: time.Now().Add(time.Hour)})
	poner := func(texto string, quiere api.EstadoPresencia) {
		t.Helper()
		if err := s.PonerEstado(t.Context(), "", texto, time.Time{}); err != nil {
			t.Fatal(err)
		}
		if e := s.Estado(); e.Presencia != quiere || e.Mensaje != texto || hub.mensaje() != texto {
			t.Errorf("con %q queda %q con %q", texto, e.Presencia, e.Mensaje)
		}
	}
	poner("De feria", api.EnLinea)
	for elegida, conMensaje := range map[api.EstadoPresencia]api.EstadoPresencia{
		api.NoMolestar: api.NoMolestar, api.Desconectado: api.EnLinea,
	} {
		if err := s.PonerPresencia(t.Context(), elegida); err != nil {
			t.Fatal(err)
		}
		poner("", elegida)
		poner("De feria", conMensaje)
	}
}

// TestElEstadoDeRoomsSeMuda: lo que Sytue Rooms guardaba con su clave pasa a la común.
func TestElEstadoDeRoomsSeMuda(t *testing.T) {
	aparte(t)
	s := Abrir(test.NewTempApp(t), "sytue.invalid")
	s.Sesion.Adoptar(auth.Tokens{Access: "tok", Refresh: "r", Subject: "ada", Expiry: time.Now().Add(time.Hour)})
	s.PorPersona().Poner(claveEstadoRooms, `{"status":"De feria","expiresAt":null}`)
	if p := s.estadoPropio(time.Now()); p == nil || p.Texto != "De feria" || p.Caduca != nil {
		t.Fatalf("se lee %+v", p)
	}
	if s.PorPersona().Leer(claveEstadoRooms) != "" || s.PorPersona().Leer(claveEstado) == "" {
		t.Error("no se ha mudado")
	}
}
