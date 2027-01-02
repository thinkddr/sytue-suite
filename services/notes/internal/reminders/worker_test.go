// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package reminders

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/services/notes/internal/store"
)

// El aviso lleva a la nota dentro de su cuaderno y dice cuál es; sin título (una nota
// cifrada o sin nombre) va con el tipo que no lo pide, y no lleva ninguno.
func TestAvisoDeRecordatorio(t *testing.T) {
	v := store.RecordatorioVencido{
		Tenant: "acme", OwnerSub: "ada", NoteID: uuid.New(), NotebookID: uuid.New(),
		Title: "Llamar al fontanero", DueAt: time.Date(2026, 10, 1, 7, 0, 0, 0, time.UTC),
	}
	n := Aviso("https://notes.sytue.eu", v)
	if n.Type != TipoAviso || n.Params["title"] != v.Title || n.Subject != "ada" || n.Tenant != "acme" ||
		n.Params["start"] != "2026-10-01T07:00:00Z" || !strings.Contains(n.Title, v.Title) {
		t.Errorf("aviso con título: %+v", n)
	}
	if !strings.HasPrefix(n.URL, "https://notes.sytue.eu/notes/acme/?") ||
		!strings.Contains(n.URL, "note="+v.NoteID.String()) || !strings.Contains(n.URL, "notebook="+v.NotebookID.String()) {
		t.Errorf("el enlace no abre la nota: %q", n.URL)
	}
	// Solo por compartida: el cuaderno no lo ve, así que se abre en «Compartido conmigo».
	v.SoloCompartida = true
	if n := Aviso("https://notes.sytue.eu", v); !strings.Contains(n.URL, "shared="+v.NoteID.String()) ||
		strings.Contains(n.URL, v.NotebookID.String()) {
		t.Errorf("el enlace de una nota solo compartida: %q", n.URL)
	}
	v.SoloCompartida = false
	v.Title = ""
	n = Aviso("https://notes.sytue.eu", v)
	if n.Type != TipoAvisoSinNom || n.Params["title"] != "" || strings.Contains(n.Title, "fontanero") {
		t.Errorf("aviso sin título: %+v", n)
	}
}

// colaFalsa da un lote por llamada; con `falla`, avisa y luego no confirma.
type colaFalsa struct {
	lotes [][]store.RecordatorioVencido
	falla bool
}

func (c *colaFalsa) ReclamarRecordatorios(_ context.Context, _ time.Time, _ int, avisar func(store.RecordatorioVencido)) (int, error) {
	if len(c.lotes) == 0 {
		return 0, nil
	}
	lote := c.lotes[0]
	for _, v := range lote {
		avisar(v)
	}
	if c.falla {
		c.falla = false
		return 0, errors.New("sin confirmar")
	}
	c.lotes = c.lotes[1:]
	return len(lote), nil
}

// Con el Hub caído el aviso no se pierde: sale en el ciclo siguiente, una vez, salvo que
// ya sea viejo. Y una transacción que no confirma no ha avisado de nada.
func TestUnHubCaidoNoPierdeRecordatorios(t *testing.T) {
	var mu sync.Mutex
	var recibidos []string
	caido := true
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if caido {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		var n hubnotify.Notification
		_ = json.NewDecoder(r.Body).Decode(&n)
		recibidos = append(recibidos, n.Params["title"])
		w.WriteHeader(http.StatusCreated)
	}))
	defer hub.Close()
	ahora := time.Date(2026, 10, 1, 7, 0, 30, 0, time.UTC)
	vencido := func(titulo string, hace time.Duration) store.RecordatorioVencido {
		return store.RecordatorioVencido{Tenant: "acme", OwnerSub: "ada", NoteID: uuid.New(), NotebookID: uuid.New(), Title: titulo, DueAt: ahora.Add(-hace)}
	}
	cola := &colaFalsa{falla: true, lotes: [][]store.RecordatorioVencido{{vencido("Fontanero", time.Minute), vencido("De anoche", 9*time.Hour)}}}
	w := NewWorker(cola, time.Minute, hubnotify.New(hub.URL, "s"), "https://notes.sytue.eu")
	w.ahora = func() time.Time { return ahora }

	w.Vaciar(t.Context()) // no confirma: ni avisa ni lo apunta
	if len(w.pendientes) != 0 {
		t.Fatalf("lo que no se confirmó queda pendiente: %+v", w.pendientes)
	}
	w.Vaciar(t.Context())
	if len(w.pendientes) != 1 || w.pendientes[0].Title != "Fontanero" {
		t.Fatalf("pendientes con el Hub caído: %+v", w.pendientes)
	}
	mu.Lock()
	caido = false
	mu.Unlock()
	w.Vaciar(t.Context())
	w.Vaciar(t.Context())
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(recibidos, []string{"Fontanero"}) || len(w.pendientes) != 0 {
		t.Errorf("al volver el Hub: %v, quedan %+v", recibidos, w.pendientes)
	}
}
