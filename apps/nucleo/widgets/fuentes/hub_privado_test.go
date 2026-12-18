// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// calendarioPrivado es el repositorio de Calendar de una cuenta en Matrix, que One abre
// para su agenda como Mail abre la libreta.
type calendarioPrivado struct {
	api.CalendarData
	cuando time.Time
}

func (calendarioPrivado) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "ana", Product: "calendar"}
}

func (calendarioPrivado) List(context.Context) ([]api.Calendar, error) {
	return []api.Calendar{{ID: "personal"}}, nil
}

func (c calendarioPrivado) Instances(context.Context, string, time.Time, time.Time) ([]api.Instance, error) {
	return []api.Instance{{Event: api.Event{ID: "e1", Summary: "Nuevo"}, Start: c.cuando, End: c.cuando.Add(time.Hour)}}, nil
}

// TestElWidgetDeOneNoEnseñaLaAgendaCongelada: el caso del roadmap «el widget de One no
// lee aún del repositorio privado». Su agenda es la de Calendar: con la cuenta de Calendar
// en `legacy` la registrada la lee del servidor; en cuanto pasa a Matrix, el servidor está
// congelado y no la lee —ErrSinDatosPrivados conserva lo publicado— y One monta la suya
// sobre el calendario que abre (Privados con la fachada de Calendar).
//
// VISTO EN ROJO con la registrada de One de antes: «con Calendar en Matrix: <nil>
// (lecturas de la agenda 1 → 2); quiero ErrSinDatosPrivados sin leerla».
func TestElWidgetDeOneNoEnseñaLaAgendaCongelada(t *testing.T) {
	ana := auth.IdentitySnapshot{Subject: "ana", Organization: "org"}
	scope := storage.Scope{Tenant: "org", Subject: "ana", Product: "calendar"}
	reloj := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	var modo atomic.Value
	modo.Store("legacy")
	var preguntas, agendas atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch p := strings.TrimPrefix(r.URL.Path, "/api/v1"); {
		case p == "/private-storage/migration":
			preguntas.Add(1)
			cabecera, _ := storage.EncodeScopeHeader(scope)
			if r.Header.Get(storage.ScopeHeader) != cabecera {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			estado := storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: scope, Mode: modo.Load().(string)}}
			if estado.Mode != "legacy" {
				empezada := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
				estado.Epoch, estado.StartedAt = "1b5c6f3e-1d2a-4c8e-9f00-112233445566", &empezada
			}
			_ = json.NewEncoder(w).Encode(estado)
		case p == "/calendars":
			agendas.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"calendars": []api.Calendar{{ID: "personal"}}})
		case strings.HasSuffix(p, "/instances"):
			_ = json.NewEncoder(w).Encode(map[string]any{"instances": []api.Instance{{
				Event: api.Event{ID: "e0", Summary: "Congelado"}, Start: reloj.Add(time.Hour), End: reloj.Add(2 * time.Hour),
			}}})
		default:
			// El correo y la actividad reciente caen: la agenda basta para publicar.
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	t.Cleanup(srv.Close)
	ctx, parar := context.WithTimeout(context.Background(), 5*time.Second)
	defer parar()
	c := Comunes{Ahora: func() time.Time { return reloj }}
	url := func(string) string { return srv.URL }
	fabrica, _ := Registrada("one")

	if d, err := fabrica(c, url, sesionDe{yo: ana})(ctx); err != nil || len(d.Items) != 1 || d.Items[0].Title != "Congelado" {
		t.Fatalf("con Calendar en legacy no lee su agenda: %+v, %v", d, err)
	}

	modo.Store("frozen")
	antes := agendas.Load()
	if _, err := fabrica(c, url, sesionDe{yo: ana})(ctx); !errors.Is(err, ErrSinDatosPrivados) || agendas.Load() != antes {
		t.Fatalf("con Calendar en Matrix: %v (lecturas de la agenda %d → %d); quiero ErrSinDatosPrivados sin leerla",
			err, antes, agendas.Load())
	}

	privado, err := api.NewCalendars(srv.URL, nil, nil).WithPrivateData(calendarioPrivado{cuando: reloj.Add(3 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	f, ok := Privados("one", c, privado, url, sesionDe{yo: ana})
	if !ok {
		t.Fatal("One no tiene Fuente sobre el calendario que abre")
	}
	var p Privada
	p.Respaldar(fabrica(c, url, sesionDe{yo: ana}))
	soltar := p.Montar(f)
	d, err := p.Fuente()(ctx)
	if err != nil || len(d.Items) != 1 || d.Items[0].Title != "Nuevo" || !d.SoloConLaApp {
		t.Fatalf("con el calendario abierto: %+v, %v", d, err)
	}
	if d.Items[0].Route != RutaAgenda(reloj.Add(3*time.Hour), false) {
		t.Fatalf("la fila abre %q, no su día en Calendar", d.Items[0].Route)
	}
	soltar()
	if _, err := p.Fuente()(ctx); !errors.Is(err, ErrSinDatosPrivados) {
		t.Fatalf("al cerrar el calendario cae en la registrada: %v", err)
	}
	// La fachada de otro producto no es la agenda de One.
	if _, ok := Privados("one", c, api.NewNotes(srv.URL, nil, nil), url, nil); ok {
		t.Error("la fachada de Notes da la Fuente de One")
	}
}

// El widget de One enseña la actividad que One lee de los repositorios privados que ha
// abierto (DeOne con api.HubConPrivados), junto a la del servidor: con Notes fuera del
// servidor, el Hub ya no la da.
//
// VISTO EN ROJO (2026-12-06): sin el caso DeOne en Privados, «One no tiene Fuente sobre
// lo que monta»; y con el Hub del servidor en vez de DeOne.Recientes, «el widget enseña
// [Nuevo]; quiero la agenda y la nota del repositorio privado».
func TestElWidgetDeOneEnseñaLaActividadDeLosRepositoriosPrivados(t *testing.T) {
	reloj := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/recent" {
			w.WriteHeader(http.StatusServiceUnavailable) // el correo cae: no hace falta
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(api.HubBusqueda{Sources: []api.HubOrigen{{Source: "notes", Private: true}}})
	}))
	t.Cleanup(srv.Close)
	actividad := api.NewHubConPrivados(api.NewHub(srv.URL, nil, nil))
	nota := reloj.Add(-time.Hour)
	actividad.Poner("notes", func(context.Context, int) ([]api.HubHit, error) {
		return []api.HubHit{{Source: "notes", ID: "n1", Title: "Acta", Timestamp: &nota, DelDispositivo: true}}, nil
	})
	cal, err := api.NewCalendars(srv.URL, nil, nil).WithPrivateData(calendarioPrivado{cuando: reloj.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	c := Comunes{Ahora: func() time.Time { return reloj }}
	f, ok := Privados("one", c, DeOne{Calendario: cal, Recientes: actividad}, func(string) string { return srv.URL }, nil)
	if !ok {
		t.Fatal("One no tiene Fuente sobre lo que monta")
	}
	d, err := f(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	titulos := make([]string, 0, len(d.Items))
	for _, it := range d.Items {
		titulos = append(titulos, it.Title)
	}
	if !slices.Contains(titulos, "Acta") || !slices.Contains(titulos, "Nuevo") {
		t.Fatalf("el widget enseña %v; quiero la agenda y la nota del repositorio privado", titulos)
	}
}
