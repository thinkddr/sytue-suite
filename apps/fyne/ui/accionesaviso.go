// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/avisos"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Los botones del aviso del sistema
//
// Qué botones lleva cada aviso se decide aquí, por su tipo. Dos clases:
//
//   - los que sabe hacer cualquier app con la barra, porque solo hablan con un servicio:
//     marcar como leído, posponer un recordatorio y unirse a su reunión. Los ofrece también
//     el Hub cuando avisa por una app cerrada;
//   - los que necesitan a la app por dentro —archivar y contestar un correo, contestar en
//     un canal, que va cifrado—: salen solo si ella se ha apuntado
//     ([BarraSuite.AlActuarEnAviso]).
//
// Un botón que no se ha podido hacer abre el destino, como pulsar el aviso: la persona
// termina allí lo que quería, en vez de quedarse creyendo que está hecho.

// Los identificadores que recibe [BarraSuite.AlActuarEnAviso].
const (
	AccionLeer      = "leer"
	AccionArchivar  = "archivar"
	AccionResponder = "responder"
	accionPosponer  = "posponer"
	accionUnirse    = "unirse"
)

const (
	tipoCorreo       = "mail.message.received"
	tipoRecordatorio = "calendar.reminder.due"
)

// AlActuarEnAviso apunta a la app a los botones de sus avisos de ese tipo. A `f` le llega
// el aviso, cuál se ha pulsado (AccionLeer, AccionArchivar, AccionResponder) y, al
// contestar, lo escrito; en el hilo de la interfaz. Si dice que no lo ha hecho, se abre el
// destino del aviso.
func (b *BarraSuite) AlActuarEnAviso(tipo string, f func(n api.HubNotification, id, texto string) bool) {
	a := b.avisos
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.alActuar == nil {
		a.alActuar = map[string]func(api.HubNotification, string, string) bool{}
	}
	a.alActuar[tipo] = f
}

// idsDeAcciones es la tabla: los botones de un aviso, en orden. `conApp` es que la app se ha
// apuntado; `texto`, que en este sistema se puede escribir en el aviso; `reunion`, que el
// evento tiene videollamada.
func idsDeAcciones(tipo string, conApp, texto, reunion bool) []string {
	switch tipo {
	case tipoCorreo:
		if conApp {
			return []string{AccionArchivar, AccionLeer, AccionResponder}
		}
	case "rooms.message", "rooms.mention":
		// Sin dónde escribir, «Responder» sería lo mismo que pulsar el aviso.
		if conApp && texto {
			return []string{AccionResponder, AccionLeer}
		}
	case tipoRecordatorio:
		if reunion {
			return []string{accionUnirse, accionPosponer}
		}
		return []string{accionPosponer}
	}
	return []string{AccionLeer}
}

// accionesDe son los botones de `n`, ya traducidos; ninguno donde el sistema no los pinta.
func (a *avisosBarra) accionesDe(n api.HubNotification, reunion bool) []escritorio.Accion {
	botones, texto := accionesDeAviso()
	if !botones {
		return nil
	}
	a.mu.Lock()
	conApp := a.alActuar[n.Type] != nil
	a.mu.Unlock()
	// La respuesta rápida solo existe si la app puede entregar el texto en
	// un canal nativo. El selector de una cuenta externa no es un destinatario.
	if conApp && (n.Type == "rooms.message" || n.Type == "rooms.mention") {
		conApp = a.canalDeRooms(n)
	}
	var r []escritorio.Accion
	for _, id := range idsDeAcciones(n.Type, conApp, texto, reunion) {
		// Unirse y contestar un correo siguen en la ventana; lo demás se hace sin ella delante.
		x := escritorio.Accion{ID: id, Titulo: rotuloDeAccion(a.t, id), Abre: id == accionUnirse || (id == AccionResponder && n.Type == tipoCorreo)}
		// Un correo se contesta en su redactor, no en una línea.
		if id == AccionResponder && n.Type != tipoCorreo {
			x.Texto, x.Sugerencia = true, a.t.T("shell.os.replyHint", nil)
		}
		r = append(r, x)
	}
	return r
}

func (a *avisosBarra) canalDeRooms(n api.HubNotification) bool {
	if n.Source != "rooms" || (n.Organization != "" && n.Organization != a.org()) {
		return false
	}
	u, err := api.EnLaApp("rooms", n.URL)
	_, _, canal := api.LeerCanal(u)
	return err == nil && canal
}

func rotuloDeAccion(t *i18n.Translator, id string) string {
	switch id {
	case AccionArchivar:
		return t.T("shell.os.archive", nil)
	case AccionResponder:
		return t.T("shell.os.reply", nil)
	case accionPosponer:
		return t.T("shell.os.snooze", nil)
	case accionUnirse:
		return t.T("shell.os.join", nil)
	}
	return t.T("shell.os.markRead", nil)
}

// accionesDeAviso es la puerta al sistema; los guardianes la sustituyen.
var accionesDeAviso = escritorio.AccionesDeAviso

// actuar hace lo que dice el botón, en el hilo de la interfaz.
func (a *avisosBarra) actuar(n api.HubNotification, id, texto, reunion string) {
	a.mu.Lock()
	f := a.alActuar[n.Type]
	a.mu.Unlock()
	if (n.Type == "rooms.message" || n.Type == "rooms.mention") && !a.canalDeRooms(n) {
		// Incluye acciones antiguas, guardadas antes de actualizar la app.
		f = nil
	}
	switch {
	case f != nil && f(n, id, texto):
		go a.leido(n.ID)
	case id == AccionLeer:
		go a.leido(n.ID)
	case id == accionUnirse && reunion != "":
		go a.leido(n.ID)
		a.unirse(reunion)
	case id == accionPosponer:
		go func() {
			if a.posponer(n) != nil {
				fyne.Do(func() { a.pulsar(n) })
				return
			}
			a.leido(n.ID)
		}()
	default:
		a.pulsar(n)
	}
}

// unirse entra en la reunión: una de Rooms, en su app; las demás, en el navegador.
func (a *avisosBarra) unirse(enlace string) {
	if u, err := url.Parse(enlace); err == nil {
		if _, esReunion := api.LeerReunion(a.apex(), u); esReunion {
			a.irA("rooms", enlace)
			return
		}
	}
	_ = api.AbrirFuera(fyne.CurrentApp(), enlace)
}

// plazoReunion es lo que espera un recordatorio a saber si hay reunión: sin saberlo, sale
// sin «Unirse».
const plazoReunion = 3 * time.Second

// reunionDe es el enlace de la videollamada del evento de un recordatorio, o "". El aviso
// dice de qué evento es y no si la tiene.
func (a *avisosBarra) reunionDe(n api.HubNotification) string {
	if n.Type != tipoRecordatorio || a.s == nil {
		return ""
	}
	if botones, _ := accionesDeAviso(); !botones {
		return ""
	}
	id, ok := eventoDe(n)
	if !ok {
		return ""
	}
	ctx, parar := context.WithTimeout(context.Background(), plazoReunion)
	defer parar()
	ev, err := a.calendario().GetEvent(ctx, id)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(ev.ConferenceURL)
}

var errSinRecordatorio = errors.New("ui: el aviso no es de ningún recordatorio pendiente")

// posponer retrasa el recordatorio del aviso. El aviso trae el evento y su hora, y el
// servicio pospone por recordatorio: se busca entre los vencidos.
func (a *avisosBarra) posponer(n api.HubNotification) error {
	id, ok := eventoDe(n)
	if !ok || a.s == nil {
		return errSinRecordatorio
	}
	ctx, parar := context.WithTimeout(context.Background(), 10*time.Second)
	defer parar()
	cal := a.calendario()
	vencidos, err := cal.Reminders(ctx)
	if err != nil {
		return err
	}
	inicio, errInicio := time.Parse(time.RFC3339, n.Params["start"])
	err = errSinRecordatorio
	for _, r := range vencidos {
		if r.EventID != id || (errInicio == nil && !r.DTStart.Equal(inicio)) {
			continue
		}
		// Un evento con dos alarmas vencidas a la vez son dos: posponer una sola dejaría la
		// otra en la campana.
		if _, err = cal.SnoozeReminder(ctx, r.ID, avisos.MinutosPosponer); err != nil {
			return err
		}
	}
	return err
}

func eventoDe(n api.HubNotification) (string, bool) {
	u, err := url.Parse(n.URL)
	if err != nil {
		return "", false
	}
	return api.LeerEvento(u)
}
