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
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

func completar(ref string) widgets.Accion {
	return widgets.Accion{Ref: ref, Action: widgets.AccionCompletar}
}

// servicioDeTareas contesta el cuaderno, las notas y el modo de la fuente, y apunta las
// escrituras que recibe.
type servicioDeTareas struct {
	modo       string
	cuaderno   api.Notebook
	notas      []api.Note
	escrituras []string
	cuerpo     map[string]any
}

func (s *servicioDeTareas) url(t *testing.T) func(string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ruta := strings.TrimPrefix(r.URL.Path, "/api/v1")
		var cuerpo any = map[string]any{}
		switch {
		case r.Method != http.MethodGet:
			s.escrituras = append(s.escrituras, r.Method+" "+ruta)
			_ = json.NewDecoder(r.Body).Decode(&s.cuerpo)
		case ruta == "/notebooks":
			cuerpo = map[string]any{"notebooks": []api.Notebook{s.cuaderno}}
		case ruta == "/notebooks/nb/notes/page":
			cuerpo = map[string]any{"notes": s.notas}
		case ruta == "/private-storage/migration":
			scope, _ := storage.DecodeScopeHeader(r.Header.Get(storage.ScopeHeader))
			estado := storage.AppMigrationState{Version: 1, Scope: scope, Mode: s.modo}
			if s.modo != "legacy" {
				empezada := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
				estado.Epoch, estado.StartedAt = "1b5c6f3e-1d2a-4c8e-9f00-112233445566", &empezada
			}
			cuerpo = estado
		}
		_ = json.NewEncoder(w).Encode(cuerpo)
	}))
	t.Cleanup(srv.Close)
	return func(string) string { return srv.URL }
}

func TestCompletarNotaReenviaLaTareaEnteraMarcada(t *testing.T) {
	cuando := time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)
	s := &servicioDeTareas{cuaderno: api.Notebook{ID: "nb"}, notas: []api.Note{
		{ID: "t1", Kind: "task", Title: "Llamar", UpdatedAt: cuando, Links: []api.NoteLink{{TargetKind: "url", URL: "https://sytue.eu"}}},
		{ID: "hecha", Kind: "task", Title: "Ya está", Checked: true},
	}}
	hacer := CompletarNota(api.NewNotes(s.url(t)("notes"), nil, nil))
	if err := hacer(context.Background(), completar("t1")); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.escrituras, []string{"PUT /notes/t1"}) || s.cuerpo["checked"] != true || s.cuerpo["title"] != "Llamar" ||
		s.cuerpo["notebook_id"] != "nb" || s.cuerpo["expected_updated_at"] == nil || s.cuerpo["links"] == nil {
		t.Fatalf("escrituras: %v %v", s.escrituras, s.cuerpo)
	}
	for _, ref := range []string{"hecha", "otra"} {
		if err := hacer(context.Background(), completar(ref)); !errors.Is(err, widgets.ErrAccionNoDisponible) {
			t.Errorf("%s: %v", ref, err)
		}
	}
	s.cuaderno.ReadOnly = true
	if err := hacer(context.Background(), completar("t1")); !errors.Is(err, widgets.ErrAccionNoDisponible) || len(s.escrituras) != 1 {
		t.Fatalf("en un cuaderno de solo lectura: %v %v", err, s.escrituras)
	}
}

func TestCompletarActividadLaDaPorHecha(t *testing.T) {
	s := &servicioDeTareas{modo: "legacy"}
	hacer := EjecutorDe("erp", Comunes{}, s.url(t), sesionDe{yo: auth.IdentitySnapshot{Subject: "ana", Organization: "org"}})
	if err := hacer(context.Background(), completar("a7")); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.escrituras, []string{"POST /actividades/a7/hecha"}) {
		t.Fatalf("escrituras: %v", s.escrituras)
	}
}

// notasPrivadas es el repositorio de Notes de una cuenta en Matrix.
type notasPrivadas struct {
	api.NotesData
	notas  []api.Note
	hechas []string
}

func (*notasPrivadas) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "ana", Product: "notes"}
}

func (*notasPrivadas) ListNotebooks(context.Context) ([]api.Notebook, error) {
	return []api.Notebook{{ID: "nb"}}, nil
}

func (p *notasPrivadas) ListNotes(context.Context, string) ([]api.Note, error) { return p.notas, nil }

func (p *notasPrivadas) UpdateNote(_ context.Context, id, _ string, in api.NoteInput) (api.Note, error) {
	if in.Checked != nil && *in.Checked {
		p.hechas = append(p.hechas, id)
	}
	return api.Note{}, nil
}

// TestCompletarEscribeDondeSeLee: con la cuenta en Matrix, la acción va al repositorio que
// la app tiene abierto; sin él, no se escribe en el servidor congelado y vuelve a la cola.
func TestCompletarEscribeDondeSeLee(t *testing.T) {
	s := &servicioDeTareas{modo: "frozen", cuaderno: api.Notebook{ID: "nb"}, notas: []api.Note{{ID: "t1", Kind: "task", Title: "Vieja"}}}
	url := s.url(t)
	repositorio := &notasPrivadas{notas: []api.Note{{ID: "t1", Kind: "task", Title: "Llamar"}}}
	fachada, err := api.NewNotes(url("notes"), nil, nil).WithPrivateData(repositorio)
	if err != nil {
		t.Fatal(err)
	}
	fuente, ok := Privados("notes", Comunes{}, fachada, url, nil)
	if !ok {
		t.Fatal("Notes no tiene Fuente privada")
	}
	var p Privada
	p.Respaldar(sinDatosPrivados(), EjecutorDe("notes", Comunes{}, url, sesionDe{yo: auth.IdentitySnapshot{Subject: "ana", Organization: "org"}}))
	soltar := p.Montar(fuente, EjecutorPrivado("notes", fachada))
	if err := p.Ejecutor()(context.Background(), completar("t1")); err != nil || !slices.Equal(repositorio.hechas, []string{"t1"}) {
		t.Fatalf("en el repositorio abierto: %v %v", err, repositorio.hechas)
	}
	soltar()
	if err := p.Ejecutor()(context.Background(), completar("t1")); !errors.Is(err, ErrSinDatosPrivados) {
		t.Fatalf("sin el repositorio: %v", err)
	}
	if len(s.escrituras) != 0 {
		t.Fatalf("se escribe en el servidor congelado: %v", s.escrituras)
	}
}

// TestLasTareasDelWidgetLlevanSuCasilla: cada tarea que se puede completar lleva su id y
// «complete», y nada más la lleva.
func TestLasTareasDelWidgetLlevanSuCasilla(t *testing.T) {
	cancelada := time.Now()
	notas := []api.Note{
		{ID: "abierta", Kind: "task", Title: "Llamar"},
		{ID: "hecha", Kind: "task", Title: "Ya está", Checked: true},
		{ID: "cancelada", Kind: "task", Title: "No", CancelledAt: &cancelada},
		{ID: "texto", Kind: "text", Title: "Ideas"},
	}
	con := func(c api.Notebook) (out []string) {
		for _, it := range itemsDeNotas(c, notas) {
			if it.Action != "" {
				out = append(out, it.Ref+" "+it.Action)
			}
		}
		return out
	}
	if got := con(api.Notebook{ID: "nb"}); !slices.Equal(got, []string{"abierta complete"}) {
		t.Fatalf("con casilla: %v", got)
	}
	if got := con(api.Notebook{ID: "nb", ReadOnly: true}); len(got) != 0 {
		t.Fatalf("un cuaderno de solo lectura ofrece completar: %v", got)
	}
	base := servidor(t, map[string]any{"/actividades": map[string]any{"actividades": []api.ERPActividad{
		{ID: "hoy", Resumen: "Llamar", Vence: "2026-11-06"},
		{ID: "sin", Resumen: "Ordenar"},
		{ID: "ayer", Resumen: "Enviar", Vence: "2026-11-05"},
	}}})
	c := Comunes{Ahora: func() time.Time { return time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC) }}
	d, err := ERP(c, api.NewERP(base, nil, nil, "es"))(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	refs := make([]string, 0, len(d.Items))
	for _, it := range d.Items {
		refs = append(refs, it.Ref+" "+it.Action)
	}
	if !slices.Equal(refs, []string{"ayer complete", "hoy complete", "sin complete"}) {
		t.Fatalf("tareas del ERP: %v", refs)
	}
}

func TestLoPendienteVaDelante(t *testing.T) {
	canales := []api.RoomsChannel{
		{ID: "a", Kind: "public", Name: "a"},
		{ID: "b", Kind: "public", Name: "b"},
		{ID: "c", Kind: "public", Name: "c"},
		{ID: "d", Kind: "public", Name: "d", Muted: true},
	}
	pend := []api.RoomsUnread{{ChannelID: "b", Unread: 9}, {ChannelID: "c", Unread: 1, Mentions: 1}, {ChannelID: "d", Unread: 50}}
	titulos := func(d widgets.Detail) (out []string) {
		for _, it := range d.Items {
			out = append(out, it.Title)
		}
		return out
	}
	if got := titulos(detalleRooms(canales, pend, true, sinNotas)); !slices.Equal(got, []string{"#c", "#b", "#a", "#d"}) {
		t.Fatalf("canales: %v", got)
	}
	if got := titulos(detalleRooms(canales, pend, false, sinNotas)); !slices.Equal(got, []string{"#a", "#b", "#c", "#d"}) {
		t.Fatalf("sin saber lo pendiente, en su orden: %v", got)
	}
	ahora := time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)
	base := servidor(t, map[string]any{"/bases": []api.BasesBase{{ID: "v", Name: "Vieja", UpdatedAt: ahora.Add(-time.Hour)}, {ID: "n", Name: "Nueva", UpdatedAt: ahora}}})
	d, err := Bases(Comunes{}, api.NewBases(base, nil, nil))(context.Background())
	if err != nil || !slices.Equal(titulos(d), []string{"Nueva", "Vieja"}) {
		t.Fatalf("bases: %v %v", titulos(d), err)
	}
}
