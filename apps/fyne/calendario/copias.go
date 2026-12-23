// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// «Duplicar en otro día», sin pasar por el formulario (`lib/copias.ts`). Va SIN las
// personas invitadas (guardarla con ellas les mandaría una invitación por un clic) y sin la
// repetición: se copia el día que se está mirando, no la serie.

// CopiaEnDia es el evento en el día `dia` (de quien mira, en `loc`), listo para crearlo.
func CopiaEnDia(o Ocurrencia, dia time.Time, loc *time.Location) api.EventInput {
	in := copiaContenido(o.Event.Input())
	in.Attendees, in.Send = nil, false
	in.Transparency = o.Event.Transparency
	// Se mueven los días que hay desde donde se VE, no desde la fecha escrita: una reunión
	// de Tokio a las 07:00 se ve en Madrid el día anterior. Y se mueve la hora de pared del
	// evento, para que siga siendo a las 07:00 al otro lado de un cambio de hora.
	visto, _ := ocurrenciaInstantes(o, loc)
	dias := diasEntre(visto.In(loc), dia.In(loc))
	suya := zonaDeEvento(o.Event.TZID, o.Event.AllDay)
	if !o.Event.AllDay && o.Event.TZID == "" {
		suya = loc
	}
	in.Start = o.Start.In(suya).AddDate(0, 0, dias)
	if !o.End.IsZero() {
		in.End = o.End.In(suya).AddDate(0, 0, dias)
	}
	return in
}

// duplicarEn guarda la copia y avisa con «Deshacer», que la borra. Los recordatorios se
// leen antes: la ocurrencia no los trae.
func (a *App) duplicarEn(o Ocurrencia, dia time.Time) {
	p := a.P
	if p.SinConexion {
		return
	}
	cal := o.CalendarioID
	if o.SoloLectura {
		cal = p.calendarioNuevos(a.destinos())
	}
	if cal == "" {
		a.avisar(ui.AvisoPeligro, "toast.selectCalendar")
		return
	}
	in := CopiaEnDia(o, dia, p.zona())
	var creado api.Event
	a.escribir(func(ctx context.Context) error {
		// Si no se pueden leer, la copia nace sin ellos: es lo que se ve en la vista rápida.
		if ev, err := a.Cal.GetEvent(ctx, o.Event.ID); err == nil {
			in.Reminders = ev.Reminders
		}
		var err error
		creado, err = a.Cal.CreateEvent(ctx, cal, in)
		return err
	}, func(err error) {
		if err != nil {
			a.avisar(ui.AvisoPeligro, "toast.duplicateFailed")
			return
		}
		// La copia no lleva invitados: ni crearla ni quitarla escribe a nadie.
		a.avisarTextoConDeshacer(p.t("toast.duplicated", i18n.Vars{"date": i18n.FormatDayMonthLong(p.locale(), dia.In(p.zona()))}),
			func() { a.borrarCreado(creado.ID) })
		a.Recargar()
	})
}

// borrarCreado es el «Deshacer» de algo recién creado.
func (a *App) borrarCreado(id string) {
	if a.P.SinConexion || id == "" {
		return
	}
	a.escribir(func(ctx context.Context) error { return a.Cal.DeleteEvent(ctx, id) }, func(err error) {
		if err != nil {
			a.avisar(ui.AvisoPeligro, "cal.error.deleteEvent")
		}
		a.Recargar()
	})
}
