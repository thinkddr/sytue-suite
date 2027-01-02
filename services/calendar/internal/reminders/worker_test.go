// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package reminders

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/calendar/internal/store"
)

type dummyQuerier struct{}

func (d *dummyQuerier) Exec(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

var errNotImplemented = errors.New("not implemented")

func (d *dummyQuerier) Query(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
	return nil, errNotImplemented
}

func (d *dummyQuerier) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row {
	return nil
}

// colaFalsa entrega una vez lo que tenga y apunta lo que le devuelven.
type colaFalsa struct {
	vencidos  []store.DueReminder
	devueltos []uuid.UUID
	faltan    [][]string
}

func (c *colaFalsa) ClaimDueReminders(ctx context.Context, _ time.Time, _ int, publish func(context.Context, pg.Querier, store.DueReminder) error) (int, error) {
	lote := c.vencidos
	c.vencidos = nil
	for _, r := range lote {
		if err := publish(ctx, &dummyQuerier{}, r); err != nil {
			return 0, err
		}
	}
	return len(lote), nil
}

func (c *colaFalsa) DevolverRecordatorios(_ context.Context, l []store.DueReminder) error {
	for _, r := range l {
		c.devueltos, c.faltan = append(c.devueltos, r.ID), append(c.faltan, r.Para)
	}
	return nil
}

func (c *colaFalsa) RepasarSeries(context.Context, time.Time) (int, error) { return 0, nil }

func vencido(trigger time.Time) store.DueReminder {
	return store.DueReminder{
		ID: uuid.New(), Tenant: "acme", OwnerSub: "user-sub-123", EventID: uuid.New(), UID: "event-uid-1",
		Summary: "Reunión de equipo", Location: "Sala 2", DTStart: trigger.Add(10 * time.Minute), TriggerAt: trigger, Action: "DISPLAY",
		Para: []string{"user-sub-123"},
	}
}

func TestElWorkerEntregaElAvisoAlHub(t *testing.T) {
	received := make(chan hubnotify.Notification, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/notifications" {
			http.NotFound(w, r)
			return
		}
		var notif hubnotify.Notification
		_ = json.NewDecoder(r.Body).Decode(&notif)
		received <- notif
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	r := vencido(time.Now())
	c := &colaFalsa{vencidos: []store.DueReminder{r}}
	NewWorker(c, time.Minute, hubnotify.New(srv.URL, "test-secret"), "https://calendar.sytue.eu").drain(t.Context())

	n := <-received // entregado antes de que drain vuelva
	if n.Source != "calendar" || n.Type != "calendar.reminder.due" || n.Subject != "user-sub-123" || n.Tenant != "acme" {
		t.Errorf("tipo, origen o destinatario inesperado: %+v", n)
	}
	if !strings.Contains(n.Title, "Reunión de equipo") {
		t.Errorf("título no contiene resumen: %q", n.Title)
	}
	// El evento, en el host de Calendar, con el prefijo de la app y la organización
	// del recordatorio detrás de él (ADR 0056): antes era
	// `https://calendar.sytue.localhost/#event-…`, que no abre nada.
	if quiero := "https://calendar.sytue.eu/calendar/acme/events/" + r.EventID.String(); n.URL != quiero {
		t.Errorf("enlace = %q, quiero %q", n.URL, quiero)
	}
	quiero := map[string]string{
		"title": "Reunión de equipo", "location": "Sala 2",
		"start": r.DTStart.UTC().Format(time.RFC3339), "at": r.TriggerAt.UTC().Format(time.RFC3339),
	}
	if !maps.Equal(n.Params, quiero) {
		t.Errorf("params = %v, quiero %v", n.Params, quiero)
	}
	if len(c.devueltos) != 0 {
		t.Errorf("entregado y devuelto a la cola: %v", c.devueltos)
	}
}

func TestElDiaCompletoLoDiceElAviso(t *testing.T) {
	r := vencido(time.Now())
	r.AllDay, r.Location, r.Summary = true, "  ", ""
	n := Aviso("https://calendar.sytue.eu", r)
	if _, hay := n.Params["location"]; n.Params["all_day"] != "1" || hay || n.Title != "Recordatorio de evento" {
		t.Errorf("aviso = %+v", n)
	}
}

// Con el Hub caído el aviso no se pierde: vuelve a la cola, salvo el que ya llega tan
// tarde que no sirve. Antes se daba por entregado antes de mandarlo.
func TestSinHubElRecordatorioVuelveALaCola(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar() // sin esperar a los reintentos: es también el caso del servicio que se apaga

	reciente, antiguo := vencido(time.Now().Add(-time.Minute)), vencido(time.Now().Add(-2*time.Hour))
	c := &colaFalsa{vencidos: []store.DueReminder{reciente, antiguo}}
	NewWorker(c, time.Minute, hubnotify.New(srv.URL, "test-secret"), "https://calendar.sytue.eu").drain(ctx)
	if len(c.devueltos) != 1 || c.devueltos[0] != reciente.ID {
		t.Fatalf("devueltos = %v, quiero solo %s", c.devueltos, reciente.ID)
	}
}

// Un calendario compartido avisa a todos los que lo ven, y lo que el Hub no recoge se
// reintenta solo con quien falta: repetírselo a los demás sería avisarles dos veces.
//
// VISTO EN ROJO (2026-12-28): mandándolo solo al dueño, «avisados = [user-sub-123],
// devueltos = []; quiero [email:ana@ex.com user-sub-123] y ninguno».
func TestLoCompartidoAvisaATodosYReintentaSoloConQuienFalta(t *testing.T) {
	var mu sync.Mutex
	var avisados []string
	caido := "bea"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var n hubnotify.Notification
		_ = json.NewDecoder(r.Body).Decode(&n)
		mu.Lock()
		defer mu.Unlock()
		if n.Subject == caido {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		avisados = append(avisados, n.Subject)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	r := vencido(time.Now())
	r.Para = []string{"user-sub-123", hubnotify.PorCorreo("ana@ex.com")}
	c := &colaFalsa{vencidos: []store.DueReminder{r}}
	w := NewWorker(c, time.Minute, hubnotify.New(srv.URL, "test-secret"), "https://calendar.sytue.eu")
	w.drain(t.Context())
	slices.Sort(avisados)
	if quiero := []string{hubnotify.PorCorreo("ana@ex.com"), "user-sub-123"}; !slices.Equal(avisados, quiero) || len(c.devueltos) != 0 {
		t.Fatalf("avisados = %v, devueltos = %v; quiero %v y ninguno", avisados, c.devueltos, quiero)
	}

	r.Para = []string{"bea"}
	otro := vencido(time.Now())
	c.vencidos = []store.DueReminder{otro, r}
	avisados = nil
	// Uno a uno, para que el primero ya esté entregado cuando el Hub deje de contestar.
	w.entregar(t.Context(), c.vencidos[:1])
	w.entregar(t.Context(), c.vencidos[1:])
	if !slices.Equal(avisados, []string{"user-sub-123"}) || !slices.Equal(c.devueltos, []uuid.UUID{r.ID}) || !slices.Equal(c.faltan[0], []string{"bea"}) {
		t.Fatalf("avisados = %v, devueltos = %v, faltan = %v", avisados, c.devueltos, c.faltan)
	}
}

// El que falla de varios del mismo recordatorio vuelve una sola vez, con todos los que
// faltan y ninguno más.
func TestVariosPendientesDeUnRecordatorioVuelvenJuntos(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	uno, dos := vencido(time.Now()), vencido(time.Now())
	uno.Para = []string{"ana", "bea"}
	c := &colaFalsa{}
	NewWorker(c, time.Minute, hubnotify.New(srv.URL, "test-secret"), "https://calendar.sytue.eu").entregar(ctx, []store.DueReminder{uno, dos})
	if !slices.Equal(c.devueltos, []uuid.UUID{uno.ID, dos.ID}) || !slices.Equal(c.faltan[0], []string{"ana", "bea"}) || !slices.Equal(c.faltan[1], []string{"user-sub-123"}) {
		t.Fatalf("devueltos = %v, faltan = %v", c.devueltos, c.faltan)
	}
}

// El evento del bus es uno por recordatorio y a nombre del dueño: ni el que ya descartó ni
// la copia de otra persona.
func TestElBusNoLlevaCopiasNiDescartados(t *testing.T) {
	w := NewWorker(&colaFalsa{}, time.Minute, nil, "")
	q := &cuentaEscrituras{}
	descartado, copia := vencido(time.Now()), vencido(time.Now())
	descartado.Descartado, copia.Copia = true, true
	escribe := func(r store.DueReminder) bool {
		antes := q.n
		if err := w.publish(t.Context(), q, r); err != nil {
			t.Fatal(err)
		}
		return q.n > antes
	}
	if !escribe(vencido(time.Now())) || escribe(descartado) || escribe(copia) {
		t.Error("el bus lleva el del dueño, y no el descartado ni la copia")
	}
}

type cuentaEscrituras struct {
	dummyQuerier
	n int
}

func (c *cuentaEscrituras) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	c.n++
	return pgconn.CommandTag{}, nil
}
