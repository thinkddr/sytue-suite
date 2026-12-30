// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"cmp"
	"context"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/avisos"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Los recordatorios que Calendar deja puestos en el sistema (sesion/recordatorios.go) y lo que
// pasa al pulsar uno: se abre el evento, en la repetición de la que avisa.

// AvisosDelSistema son los avisos de esos recordatorios. Con `reservado` —la cuenta en Matrix,
// o la sesión con Touch ID— dicen que hay un recordatorio y nada más: se leen en la pantalla
// bloqueada.
func AvisosDelSistema(t *i18n.Translator, l []api.Reminder, reservado bool) []avisos.Aviso {
	out := make([]avisos.Aviso, 0, len(l))
	for _, r := range l {
		id := avisos.IDDeEvento(r.EventID, r.DTStart, r.TriggerAt)
		a := avisos.Aviso{
			Clave: id, ID: id, Titulo: t.T("reminders.fallbackTitle", nil), Cuando: r.Suena(time.Local),
			Enlace: api.Esquema("calendar") + ":/events/" + url.PathEscape(r.EventID) + "?" +
				url.Values{"start": {r.DTStart.UTC().Format(time.RFC3339)}}.Encode(),
		}
		if !reservado {
			a.Titulo = cmp.Or(strings.TrimSpace(r.Summary), a.Titulo)
			a.Cuerpo = ui.CuandoYDonde(t.Locale(), r.DTStart, r.AllDay, r.Location)
		}
		out = append(out, a)
	}
	return out
}

// retirarAviso quita del sistema el de un recordatorio que se acaba de atender aquí, también
// si estaba pospuesto desde el propio aviso. No se llama desde el hilo de la interfaz.
func retirarAviso(r api.Reminder) {
	id, clave := fyne.CurrentApp().Metadata().ID, avisos.IDDeEvento(r.EventID, r.DTStart, r.TriggerAt)
	_ = escritorio.Retirar(id, clave)
	_ = escritorio.Desprogramar(id, clave)
}

// abrirEvento va al día del evento de un enlace. Con `inicio` —el de la repetición de un
// recordatorio— abre además su vista rápida, en hoja: no hay bloque del que colgarla.
func (a *App) abrirEvento(id, inicio string) {
	if a.Cal == nil {
		return
	}
	a.lanzar(func(vida context.Context) {
		ctx, parar := context.WithTimeout(vida, plazo)
		defer parar()
		ev, err := a.Cal.GetEvent(ctx, id)
		if err != nil || ev.DTStart.IsZero() {
			return
		}
		desde, errInicio := time.Parse(time.RFC3339, inicio)
		if errInicio == nil {
			ev = enRepeticion(ev, desde)
		}
		a.enUI(func() {
			a.irAlDia(inicioResultado(ev, a.P.zona()))
			if errInicio != nil {
				return
			}
			abrir := func() {
				if c := a.lienzo(); c != nil {
					a.cerrarVistaRapida()
					a.abrirVistaRapidaHoja(c, a.P.ocurrenciaDe(ev))
				}
			}
			if a.cargandoCal { // recién abierta por el aviso: aún no se sabe de qué calendario es
				a.trasCalendarios = abrir
				return
			}
			abrir()
		})
	})
}

// enRepeticion es el evento con el inicio y el fin de una de sus repeticiones, como los trae
// /instances.
func enRepeticion(ev api.Event, inicio time.Time) api.Event {
	if !ev.DTEnd.IsZero() {
		ev.DTEnd = inicio.Add(ev.DTEnd.Sub(ev.DTStart))
	}
	ev.DTStart = inicio
	return ev
}

// ocurrenciaDe sitúa un evento suelto. Uno de un calendario que no está entre los cargados
// solo se puede mirar.
func (p *Pantalla) ocurrenciaDe(ev api.Event) Ocurrencia {
	c, ok := p.calendarioDe(ev.CalendarID)
	fin := ev.DTEnd
	if fin.IsZero() {
		fin = ev.DTStart
	}
	return Ocurrencia{
		Instance: api.Instance{Event: ev, Start: ev.DTStart, End: fin}, Color: colorDe(cmp.Or(ev.Color, c.Color)),
		CalendarioID: ev.CalendarID, SoloLectura: !ok || c.ReadOnly || p.SinConexion,
	}
}
