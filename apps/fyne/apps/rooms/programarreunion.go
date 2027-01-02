// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// En la web: apps/frontend/apps/rooms/src/lib/reunion.ts
//
// «Programar reunión» desde un canal o un directo: abre Sytue Calendar con el evento ya
// relleno —título, enlace de vuelta y la gente de la conversación—. Es el intent de crear
// que Calendar ya lee (`calendario.LeerIntencion`), el mismo que manda la ficha de Contacts.

// maxInvitadosCalendar es `MAX_INVITADOS`: Calendar recorta ahí, y más allá el enlace crece en balde.
const maxInvitadosCalendar = 100

// EsperaDirectorio es `ESPERA_DIRECTORIO_MS`: pasado este rato, Calendar se abre sin invitados.
const EsperaDirectorio = 4 * time.Second

// ParticipantesDeReunion son las OTRAS personas: en un directo, sus `peer_subs`; en un canal,
// su roster sin quien aún no ha aceptado. Yo no: quien organiza ya está en el evento.
func ParticipantesDeReunion(c api.RoomsChannel, roster []Miembro, yo string) []string {
	subs := slices.Clone(c.PeerSubs)
	if c.Kind != "direct" {
		subs = subs[:0]
		for _, m := range roster {
			if !m.Pendiente {
				subs = append(subs, m.ID)
			}
		}
	}
	var out []string
	for _, s := range subs {
		if s != "" && s != yo && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// CorreosDeInvitados son los de esas personas en el directorio, en minúsculas y sin repetir.
// Quien no tiene correo ahí —gente de otra organización— no entra: uno inventado sería peor.
func CorreosDeInvitados(subs []string, dir map[string]api.Miembro) []string {
	var out []string
	for _, s := range subs {
		c := strings.ToLower(strings.TrimSpace(dir[s].Email))
		if c != "" && !slices.Contains(out, c) {
			out = append(out, c)
		}
		if len(out) == maxInvitadosCalendar {
			break
		}
	}
	return out
}

// elementoReunion es la entrada del menú de la conversación abierta, o ninguna donde no hay
// un Calendar de la suite al que ir (Sytue Office).
func (sa *Sala) elementoReunion() []fyne.CanvasObject {
	if sa.Abridor == nil || sa.Apex == "" || sa.abierto == "" {
		return nil
	}
	return []fyne.CanvasObject{
		ui.NuevoElementoMenu(sa.P.T.T("channel.scheduleMeeting", nil), iconos.Calendario, sa.ProgramarReunion),
	}
}

// ProgramarReunion abre Calendar con la reunión de la conversación abierta. El directorio se
// pide si aún no se tiene; si falla o tarda, se abre igual, sin invitados.
func (sa *Sala) ProgramarReunion() {
	i := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == sa.abierto })
	if i < 0 || sa.Abridor == nil {
		return
	}
	titulo := "channel.meetingTitle"
	if sa.canales[i].Kind == "direct" {
		titulo = "dm.meetingTitle"
	}
	t := sa.P.T
	q := url.Values{
		"action":      {"create"},
		"title":       {t.T(titulo, i18n.Vars{"name": sa.P.Canal.Cabecera.Canal.Nombre})},
		"description": {t.T("channel.meetingDescription", i18n.Vars{"link": sa.enlaceDeCanal(sa.abierto)})},
	}
	subs := ParticipantesDeReunion(sa.canales[i], sa.roster, sa.Yo)
	hecho := false
	abrir := func() {
		if hecho {
			return // el directorio ha contestado con el plazo ya pasado
		}
		hecho = true
		if cs := CorreosDeInvitados(subs, sa.directorioOrg); len(cs) > 0 {
			q.Set("attendees", strings.Join(cs, ","))
		}
		if err := api.AbrirEn(sa.Abridor, sa.Apex, "calendar", sa.org(), "/?"+q.Encode()); err != nil {
			slog.Warn("rooms: no se pudo abrir Sytue Calendar", "error", err)
			sa.P.Avisar(ui.AvisoPeligro, t.T("error.loadFailed", nil))
		}
	}
	if len(subs) == 0 || sa.Directorio == nil || sa.directorioOrg != nil {
		abrir()
		return
	}
	parar := sa.Esperar(EsperaDirectorio, abrir)
	sa.cargarDirectorio(func(error) {
		parar()
		abrir()
	})
}

// cargarDirectorio pide la agenda de la organización, que se guarda para todas. Un fallo no
// se guarda: la siguiente vez se vuelve a pedir.
func (sa *Sala) cargarDirectorio(luego func(error)) {
	pedir(sa, func(ctx context.Context) ([]api.Miembro, error) { return sa.Directorio(ctx) },
		func(ms []api.Miembro, err error) {
			if err == nil {
				sa.directorioOrg = make(map[string]api.Miembro, len(ms))
				for _, m := range ms {
					sa.directorioOrg[m.ID] = m
				}
			}
			luego(err)
		})
}
