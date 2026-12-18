// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// synapseFalso es un Synapse con salas que se borran: el DELETE de la v2 deja la
// sala viva durante `tarda` comprobaciones más, como el borrado en segundo plano.
type synapseFalso struct {
	mu        sync.Mutex
	salas     map[string][]string // sala → sus alias
	alias     map[string]string   // alias → sala
	borrando  map[string]int
	tarda     int
	peticion  []string
	cuerpos   []map[string]any
	caido     bool
	sinListar bool
}

func (s *synapseFalso) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.peticion = append(s.peticion, r.Method+" "+r.URL.EscapedPath())
		if r.Header.Get("Authorization") != "Bearer server-secret" {
			t.Errorf("%s %s sin el token de administración", r.Method, r.URL.Path)
		}
		if s.caido {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		switch path := r.URL.Path; {
		case r.Method == http.MethodGet && strings.HasPrefix(path, "/_synapse/admin/v1/rooms/"):
			sala := strings.TrimPrefix(path, "/_synapse/admin/v1/rooms/")
			if _, ok := s.salas[sala]; !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if n, ok := s.borrando[sala]; ok {
				if n <= 0 {
					s.quitar(sala)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				s.borrando[sala] = n - 1
			}
			encode(t, w, map[string]string{"room_id": sala})
		case r.Method == http.MethodDelete && strings.HasPrefix(path, "/_synapse/admin/v2/rooms/"):
			sala := strings.TrimPrefix(path, "/_synapse/admin/v2/rooms/")
			var cuerpo map[string]any
			if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
				t.Error(err)
			}
			s.cuerpos = append(s.cuerpos, cuerpo)
			if _, ok := s.borrando[sala]; ok {
				w.WriteHeader(http.StatusBadRequest) // ya en curso
				return
			}
			s.borrando[sala] = s.tarda
			encode(t, w, map[string]string{"delete_id": "d"})
		case r.Method == http.MethodGet && strings.HasSuffix(path, "/aliases"):
			sala := strings.TrimSuffix(strings.TrimPrefix(path, "/_matrix/client/v3/rooms/"), "/aliases")
			if s.sinListar {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			encode(t, w, map[string][]string{"aliases": s.salas[sala]})
		case r.Method == http.MethodDelete && strings.HasPrefix(path, "/_matrix/client/v3/directory/room/"):
			delete(s.alias, strings.TrimPrefix(path, "/_matrix/client/v3/directory/room/"))
		default:
			t.Errorf("petición inesperada: %s %s", r.Method, path)
			w.WriteHeader(http.StatusTeapot)
		}
	}
}

func (s *synapseFalso) quitar(sala string) {
	delete(s.salas, sala)
	delete(s.borrando, sala)
}

func nuevoSynapseFalso(t *testing.T, salas map[string][]string) (*Client, *synapseFalso) {
	t.Helper()
	s := &synapseFalso{salas: salas, alias: map[string]string{}, borrando: map[string]int{}}
	for sala, as := range salas {
		for _, a := range as {
			s.alias[a] = sala
		}
	}
	c := testClient(t, s.handler(t))
	c.esperaBorrado, c.cadaBorrado = 200*time.Millisecond, time.Millisecond
	return c, s
}

const (
	salaModerna = "!AbCdEfGhIjKlMnOpQrStUvWxYz0123456789-_abcde"
	salaVieja   = "!vieja:matrix.sytue.eu"
)

// TestBorrarSalaLaQuitaDeSynapse: la sala se borra con purga, sin bloquearla, sus
// alias se van antes y solo se da por borrada cuando Synapse ya no la conoce.
// VISTO EN ROJO sin esperar al 404 (la daba por borrada con el borrado en curso),
// sin borrar los alias y con purge=false.
func TestBorrarSalaLaQuitaDeSynapse(t *testing.T) {
	alias := []string{"#drafts_acme_x:matrix.sytue.eu", "#ajeno:otro.example"}
	c, s := nuevoSynapseFalso(t, map[string][]string{salaModerna: alias})
	s.tarda = 3
	if err := c.BorrarSala(context.Background(), salaModerna); err != nil {
		t.Fatal(err)
	}
	if _, queda := s.salas[salaModerna]; queda {
		t.Fatal("BorrarSala volvió antes de que Synapse terminara")
	}
	if _, queda := s.alias["#drafts_acme_x:matrix.sytue.eu"]; queda {
		t.Error("el alias de la sala sigue en el directorio")
	}
	if _, queda := s.alias["#ajeno:otro.example"]; !queda {
		t.Error("borró un alias de otro servidor")
	}
	if len(s.cuerpos) != 1 || s.cuerpos[0]["purge"] != true || s.cuerpos[0]["block"] != false {
		t.Errorf("cuerpos del borrado: %v", s.cuerpos)
	}
}

// TestBorrarSalaQueYaNoEstaEsUnExito: repetir la orden es seguro. VISTO EN ROJO
// tratando el 404 como un error: la orden no se cerraba nunca.
func TestBorrarSalaQueYaNoEstaEsUnExito(t *testing.T) {
	c, s := nuevoSynapseFalso(t, map[string][]string{})
	if err := c.BorrarSala(context.Background(), salaVieja); err != nil {
		t.Fatal(err)
	}
	if len(s.cuerpos) != 0 {
		t.Errorf("pidió borrar una sala que no existe: %v", s.peticion)
	}
}

// TestBorrarSalaQueNoTerminaDejaLaOrdenAbierta: si Synapse sigue borrando al acabar
// la espera, o no contesta, es un error, y la pasada siguiente lo vuelve a mirar (y
// el DELETE repetido, 400 por estar en curso, no lo estropea). VISTO EN ROJO dando
// por bueno el DELETE aceptado, y tragándose el fallo de Synapse.
func TestBorrarSalaQueNoTerminaDejaLaOrdenAbierta(t *testing.T) {
	c, s := nuevoSynapseFalso(t, map[string][]string{salaModerna: nil})
	s.tarda = 1 << 30
	if err := c.BorrarSala(context.Background(), salaModerna); err == nil {
		t.Fatal("dio por borrada una sala que Synapse sigue borrando")
	}
	s.borrando[salaModerna] = 2 // en la pasada siguiente, termina mientras espera
	if err := c.BorrarSala(context.Background(), salaModerna); err != nil {
		t.Fatalf("la pasada siguiente: %v", err)
	}
	if len(s.cuerpos) != 2 {
		t.Errorf("borrados pedidos: %d", len(s.cuerpos))
	}

	c, s = nuevoSynapseFalso(t, map[string][]string{salaModerna: nil})
	s.caido = true
	if err := c.BorrarSala(context.Background(), salaModerna); err == nil {
		t.Fatal("con Synapse caído dio la sala por borrada")
	}
}

// TestBorrarSalaSinListarAliasSigue: si no puede listar los alias (403), borra la
// sala igual: la purga de Synapse se los lleva. VISTO EN ROJO parando ahí.
func TestBorrarSalaSinListarAliasSigue(t *testing.T) {
	c, s := nuevoSynapseFalso(t, map[string][]string{salaModerna: {"#x:matrix.sytue.eu"}})
	s.sinListar = true
	if err := c.BorrarSala(context.Background(), salaModerna); err != nil {
		t.Fatal(err)
	}
	if _, queda := s.salas[salaModerna]; queda {
		t.Fatal("la sala sigue")
	}
}

// TestBorrarSalaRechazaIdsAjenos: el id va en la ruta de la API de administración,
// así que solo se aceptan los de esta instalación. VISTO EN ROJO sin validar: los de
// otro servidor llegaban a Synapse, contestaban 404 y se daban por borrados.
func TestBorrarSalaRechazaIdsAjenos(t *testing.T) {
	c, s := nuevoSynapseFalso(t, map[string][]string{})
	for _, id := range []string{"", "!corta", "!x:otro.example", "!x/..:matrix.sytue.eu", "#alias:matrix.sytue.eu", "!x\n:matrix.sytue.eu"} {
		if err := c.BorrarSala(context.Background(), id); err == nil {
			t.Errorf("aceptó %q", id)
		}
	}
	if len(s.peticion) != 0 {
		t.Errorf("llegó a Synapse con un id no válido: %v", s.peticion)
	}
}

type salasAnotadas struct{ borradas []string }

func (s *salasAnotadas) BorrarSala(_ context.Context, room string) error {
	s.borradas = append(s.borradas, room)
	return nil
}

type objetosAnotados struct{ claves, prefijos, tenants []string }

func (o *objetosAnotados) BorrarTenant(_ context.Context, t tenancy.Tenant) (int, error) {
	o.tenants = append(o.tenants, t.Slug)
	return 0, nil
}

func (o *objetosAnotados) BorrarPrefijo(_ context.Context, p string) (int, error) {
	o.prefijos = append(o.prefijos, p)
	return 0, nil
}

func (o *objetosAnotados) BorrarClave(_ context.Context, k string) error {
	o.claves = append(o.claves, k)
	return nil
}

// TestAlmacenDePurgaReparteLasClaves: `matrix-room:` va a Synapse y el resto al
// almacén de objetos; sin Synapse configurado una sala anotada es un error, no un
// éxito. VISTO EN ROJO mandándolo todo al almacén (las salas se daban por borradas
// sin tocar Synapse) y devolviendo nil sin cliente.
func TestAlmacenDePurgaReparteLasClaves(t *testing.T) {
	salas, objetos := &salasAnotadas{}, &objetosAnotados{}
	a := AlmacenDePurga{Objetos: objetos, Salas: salas}
	ctx := context.Background()
	for _, k := range []string{PrefijoSala + salaModerna, "recordings/acme/x.webm"} {
		if err := a.BorrarClave(ctx, k); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(salas.borradas, []string{salaModerna}) || !slices.Equal(objetos.claves, []string{"recordings/acme/x.webm"}) {
		t.Fatalf("salas %v, objetos %v", salas.borradas, objetos.claves)
	}
	tenant, err := tenancy.New("acme")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.BorrarTenant(ctx, tenant); err != nil || !slices.Equal(objetos.tenants, []string{"acme"}) {
		t.Fatalf("BorrarTenant: %v %v", err, objetos.tenants)
	}
	if _, err := a.BorrarPrefijo(ctx, "p/"); err != nil || !slices.Equal(objetos.prefijos, []string{"p/"}) {
		t.Fatalf("BorrarPrefijo: %v %v", err, objetos.prefijos)
	}

	sin := NuevoAlmacenDePurga(objetos, nil)
	if err := sin.BorrarClave(ctx, PrefijoSala+salaModerna); err == nil {
		t.Fatal("sin cliente de Matrix dio la sala por borrada")
	}
	if err := sin.BorrarClave(ctx, "otra"); err != nil {
		t.Fatal(err)
	}
}
