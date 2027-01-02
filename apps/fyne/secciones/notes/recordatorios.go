// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"context"
	"net/url"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/avisos"
)

// recordar deja en el sistema los recordatorios de las notas, mientras dure la cuenta. Con
// `privada` (en Matrix) no dicen de qué nota son: se leen en la pantalla bloqueada.
func recordar(vida context.Context, s *sesion.Suite, t *i18n.Translator, svc *api.Notes, privada bool) {
	titulos := &titulosDeNotas{svc: svc}
	s.ProgramarRecordatorios(vida, func(ctx context.Context, reservado bool) ([]avisos.Aviso, error) {
		l, err := svc.ListReminders(ctx)
		if err != nil {
			return nil, err
		}
		if reservado || privada {
			return avisosDeNotas(t, l, nil, time.Now()), nil
		}
		return avisosDeNotas(t, l, func(r api.NoteReminder) string { return titulos.de(ctx, r) }, time.Now()), nil
	})
}

// avisosDeNotas son los avisos de los recordatorios que quedan por sonar, con cada
// repetición de los próximos días. Sin `titulo` no
// dicen nada de la nota, ni su hora.
func avisosDeNotas(t *i18n.Translator, l []api.NoteReminder, titulo func(api.NoteReminder) string, ahora time.Time) []avisos.Aviso {
	var out []avisos.Aviso
	for _, r := range l {
		for _, vence := range r.Vencimientos(ahora, ahora.Add(avisos.Ventana)) {
			id := avisos.IDDeNota(r.NoteID, vence)
			a := avisos.Aviso{
				Clave: id, ID: id, Cuando: vence, Titulo: t.T("notifications.kind.notes.reminder.untitled", nil),
				Enlace: api.Esquema("notes") + ":/?" + url.Values{"notebook": {r.NotebookID}, "note": {r.NoteID}}.Encode(),
			}
			if titulo != nil {
				a.Titulo = cmp.Or(titulo(r), a.Titulo)
				a.Cuerpo = ui.CuandoYDonde(t.Locale(), vence, false, "")
			}
			out = append(out, a)
		}
	}
	return out
}

// releerTitulos es cada cuánto se vuelve a leer un cuaderno. El servicio no da una nota suelta,
// y hay una ronda tras cada autoguardado.
const releerTitulos = 10 * time.Minute

// titulosDeNotas guarda los títulos entre rondas, que van de una en una.
type titulosDeNotas struct {
	svc     *api.Notes
	leido   map[string]time.Time // por cuaderno
	titulos map[string]string    // por nota
}

// de es el título de la nota, o vacío: el de una cifrada no lo sabe nadie sin la clave, y si
// el cuaderno no se deja leer se avisa igual.
func (c *titulosDeNotas) de(ctx context.Context, r api.NoteReminder) string {
	titulo, sabida := c.titulos[r.NoteID]
	if sabida && time.Since(c.leido[r.NotebookID]) < releerTitulos {
		return titulo
	}
	notas, err := c.svc.ListNotes(ctx, r.NotebookID)
	if err != nil {
		return titulo
	}
	if c.titulos == nil {
		c.titulos, c.leido = map[string]string{}, map[string]time.Time{}
	}
	c.leido[r.NotebookID] = time.Now()
	c.titulos[r.NoteID] = ""
	for _, n := range notas {
		c.titulos[n.ID] = ""
		if n.ContentCipher == "" {
			c.titulos[n.ID] = strings.TrimSpace(n.Title)
		}
	}
	return c.titulos[r.NoteID]
}
