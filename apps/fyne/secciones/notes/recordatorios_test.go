// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// El título de una nota va a la pantalla bloqueada solo si el servidor ya lo conoce: ni el de
// un cuaderno cifrado, ni ninguno con la sesión reservada.
func TestElRecordatorioDeUnaNotaCifradaNoDiceSuTitulo(t *testing.T) {
	ahora := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	leidos := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leidos++
		if strings.Contains(r.URL.Path, "/claro/") {
			_, _ = io.WriteString(w, `{"notes":[{"id":"n1","title":"Llamar a la gestoría"}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"notes":[{"id":"n2","title":"Resultados médicos","content_cipher":"abc"}]}`)
	}))
	t.Cleanup(srv.Close)
	tr := traductorDeArranque(t)
	nota := func(id, cuaderno string, en time.Duration) api.NoteReminder {
		return api.NoteReminder{NoteID: id, NotebookID: cuaderno, DueAt: ahora.Add(en)}
	}
	l := []api.NoteReminder{
		nota("n1", "claro", time.Hour), nota("n2", "cifrado", 2*time.Hour),
		nota("n1", "claro", -time.Hour), nota("n1", "claro", 200*24*time.Hour),
	}
	titulos := &titulosDeNotas{svc: api.NewNotes(srv.URL, nil, nil)}
	titulo := func(r api.NoteReminder) string { return titulos.de(context.Background(), r) }
	sin := tr.T("notifications.kind.notes.reminder.untitled", nil)

	claros := avisosDeNotas(tr, l, titulo, ahora)
	if len(claros) != 2 {
		t.Fatalf("%d avisos, quiero los dos que quedan por sonar en 30 días", len(claros))
	}
	if claros[0].Titulo != "Llamar a la gestoría" || claros[0].Cuerpo == "" || claros[1].Titulo != sin {
		t.Errorf("dicen %q (%q) y %q", claros[0].Titulo, claros[0].Cuerpo, claros[1].Titulo)
	}
	if claros[0].Enlace != "sytue-notes:/?note=n1&notebook=claro" {
		t.Errorf("abre %q", claros[0].Enlace)
	}
	avisosDeNotas(tr, l, titulo, ahora)
	if leidos != 2 {
		t.Errorf("dos rondas leen %d veces los dos cuadernos", leidos)
	}
	// Una nota que repite deja puesta cada vez del mes, y cada una con su identificador.
	diaria := nota("n1", "claro", time.Hour)
	diaria.RRule, diaria.DTStart = "FREQ=DAILY", diaria.DueAt
	ids := map[string]bool{}
	for _, a := range avisosDeNotas(tr, []api.NoteReminder{diaria}, titulo, ahora) {
		ids[a.ID] = true
	}
	if len(ids) != 30 {
		t.Errorf("de una nota diaria se dejan %d, quiero 30", len(ids))
	}
	for _, a := range avisosDeNotas(tr, l, nil, ahora) {
		if a.Titulo != sin || a.Cuerpo != "" {
			t.Errorf("reservado dice %q, %q", a.Titulo, a.Cuerpo)
		}
	}
}
