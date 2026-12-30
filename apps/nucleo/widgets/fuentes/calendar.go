// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// colorCalendarioPorDefecto es el acento de un calendario sin color válido: el
// `AcentoPorDefecto` de la pantalla de Calendar.
const colorCalendarioPorDefecto = "#1a6fbb"

// maxLargos es cuántos eventos largos (widgets.Item.Largo: de día completo o de varios
// días) entran en el widget mientras haya eventos con hora esperando plaza. Sin tope, unas
// vacaciones, un congreso y seis cumpleaños dejaban fuera la reunión de las diez.
const maxLargos = 3

// Calendar lee TODOS los calendarios (propios y compartidos) y sus ocurrencias del mes
// en curso, hasta al menos ocho días vista: el widget enseña hoy y lo próximo aunque
// la app esté mirando otro mes, otro día o con calendarios ocultos, y a medianoche ya
// tiene el «hoy» nuevo. La víspera del día 1 lee también el mes siguiente entero, para su
// rejilla. Peticiones: 2 + una por calendario, y otra a Sytue ID si alguna invitación de las
// leídas está rechazada por alguien (quitarRechazadas), con la cuenta de `id`.
func Calendar(c Comunes, cal *api.Calendars, id *api.Account) widgets.Fuente {
	return calendarDe(c, cal, func(ctx context.Context) (string, error) {
		yo, err := id.Me(ctx)
		return yo.Email, err
	})
}

func calendarDe(c Comunes, cal *api.Calendars, correo func(context.Context) (string, error)) widgets.Fuente {
	return func(ctx context.Context) (widgets.Detail, error) {
		var compartidos []api.Calendar
		var errC error
		var lecturas sync.WaitGroup
		lecturas.Go(func() { compartidos, errC = cal.SharedWithMe(ctx) })
		propios, err := cal.List(ctx)
		lecturas.Wait()
		if err != nil {
			return widgets.Detail{}, err
		}
		if errC != nil && !noEnPrivado(errC) {
			// Sin los compartidos el contador de calendarios mentiría. En el almacén privado o
			// en el de este equipo no los hay: contestan que no los tienen.
			return widgets.Detail{}, errC
		}
		todos := unicos(propios, compartidos)
		ahora := c.ahora()
		mes := inicioDelMes(ahora)
		hasta := mes.AddDate(0, 1, 0)
		if semana := inicioDelDia(ahora).AddDate(0, 0, 8); semana.After(hasta) {
			hasta = semana
		}
		if cambiaDeMes(ahora) {
			hasta = mes.AddDate(0, 2, 0)
		}
		porCal, err := instanciasDe(ctx, cal, todos, mes, hasta)
		if err != nil {
			return widgets.Detail{}, err
		}
		quitarRechazadas(ctx, porCal, correo)
		return detalleCalendar(c, todos, porCal, ahora), nil
	}
}

// cambiaDeMes: lo que se publica ahora puede seguir a la vista ya en el mes siguiente.
func cambiaDeMes(ahora time.Time) bool {
	return ahora.Add(widgets.Vigencia).In(ahora.Location()).Month() != ahora.Month()
}

// quitarRechazadas quita las invitaciones que la persona ha rechazado: no va a ir, y salían
// como su próximo evento. La pantalla de Calendar las quita igual (OcultoPorRechazo); aquí,
// siempre, también con «Mostrar los eventos que he rechazado», porque el widget no las puede
// tachar. Quién es solo se pregunta si hay algo rechazado; si no se puede saber, se enseñan.
func quitarRechazadas(ctx context.Context, porCal map[string][]api.Instance, correo func(context.Context) (string, error)) {
	rechazo := func(a api.Attendee) bool { return strings.EqualFold(strings.TrimSpace(a.PartStat), "DECLINED") }
	hay := false
	for _, inst := range porCal {
		hay = hay || slices.ContainsFunc(inst, func(i api.Instance) bool { return slices.ContainsFunc(i.Event.Attendees, rechazo) })
	}
	if !hay {
		return
	}
	yo, err := correo(ctx)
	yo = strings.ToLower(strings.TrimSpace(yo))
	if err != nil || yo == "" {
		return
	}
	for id, inst := range porCal {
		porCal[id] = slices.DeleteFunc(slices.Clone(inst), func(i api.Instance) bool {
			return slices.ContainsFunc(i.Event.Attendees, func(a api.Attendee) bool {
				return rechazo(a) && strings.TrimPrefix(strings.ToLower(strings.TrimSpace(a.Email)), "mailto:") == yo
			})
		})
	}
}

func unicos(listas ...[]api.Calendar) []api.Calendar {
	visto := map[string]bool{}
	var out []api.Calendar
	for _, l := range listas {
		for _, c := range l {
			if c.ID == "" || visto[c.ID] {
				continue
			}
			visto[c.ID] = true
			out = append(out, c)
		}
	}
	return out
}

// instanciasDe pide las ocurrencias de cada calendario a la vez. Un 403/404 de UN
// calendario (le han retirado la compartición) lo quita; otro error de uno tumba la
// ronda: publicar sin él enseñaría un día vacío que no lo está.
func instanciasDe(ctx context.Context, cal *api.Calendars, cals []api.Calendar, desde, hasta time.Time) (map[string][]api.Instance, error) {
	type par struct {
		id   string
		inst []api.Instance
		err  error
	}
	pares := make(chan par, len(cals))
	for _, c := range cals {
		go func() {
			inst, err := cal.Instances(ctx, c.ID, desde, hasta)
			pares <- par{c.ID, inst, err}
		}()
	}
	out := make(map[string][]api.Instance, len(cals))
	var primerError error
	for range cals {
		r := <-pares
		switch {
		case r.err == nil:
			out[r.id] = r.inst
		case sinAcceso(r.err):
		case primerError == nil:
			primerError = r.err
		}
	}
	return out, primerError
}

type ocurrencia struct {
	api.Instance
	color string
}

func ocurrenciasDe(cals []api.Calendar, porCal map[string][]api.Instance) []ocurrencia {
	var out []ocurrencia
	for _, c := range cals {
		for _, inst := range porCal[c.ID] {
			if strings.EqualFold(inst.Event.Status, "CANCELLED") {
				continue
			}
			color := widgets.SanitizeColor(inst.Event.Color)
			if color == "" {
				color = widgets.SanitizeColor(c.Color)
			}
			if color == "" {
				color = colorCalendarioPorDefecto
			}
			out = append(out, ocurrencia{Instance: inst, color: color})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Start.Equal(out[j].Start) {
			return out[i].Start.Before(out[j].Start)
		}
		return out[i].End.Before(out[j].End)
	})
	return out
}

// detalleCalendar es el widget: el número de calendarios, los eventos que quedan de hoy en
// adelante, en el orden en que los enseña el lector (widgets.Vigentes, elegirFilas), y la
// rejilla del mes de `ahora` (y la del siguiente, si está a punto de empezar). Sin contador
// de eventos: contaba lo que quedaba de mes, se rotulaba «12 Calendario» y mentía en cuanto
// terminaba uno; las propias filas ya lo dicen.
func detalleCalendar(c Comunes, cals []api.Calendar, porCal map[string][]api.Instance, ahora time.Time) widgets.Detail {
	zona := ahora.Location()
	hoy := inicioDelDia(ahora)
	este := nuevaRejilla(inicioDelMes(ahora))
	siguiente := nuevaRejilla(este.fin)
	var items []widgets.Item
	for _, oc := range ocurrenciasDe(cals, porCal) {
		ini, fin := oc.Start.In(zona), oc.End.In(zona)
		if oc.Event.AllDay {
			ini, fin = flotante(oc.Start, zona), flotante(oc.End, zona)
		}
		finInc := finInclusivo(ini, fin, oc.Event.AllDay)
		este.marcar(ini, finInc, oc.color)
		siguiente.marcar(ini, finInc, oc.color)
		if it, ok := widgets.SanitizeItem(itemDeEvento(c, oc, ini, hoy)); ok {
			items = append(items, it)
		}
	}
	d := widgets.Detail{
		Counters: []widgets.Counter{{Kind: "calendars", Value: int64(len(cals))}},
		Items:    elegirFilas(widgets.Vigentes(items, "calendar", ahora)),
		Calendar: este.grid(),
	}
	if cambiaDeMes(ahora) {
		d.CalendarNext = siguiente.grid()
	}
	return d
}

// elegirFilas son las MaxItems que se publican de `items`, ya ordenados. Lo largo se lleva
// como mucho maxLargos plazas, o las que dejen libres los eventos con hora.
func elegirFilas(items []widgets.Item) []widgets.Item {
	conHora := 0
	for _, it := range items {
		if !it.Largo() {
			conHora++
		}
	}
	largos := max(maxLargos, widgets.MaxItems-conHora)
	var out []widgets.Item
	for _, it := range items {
		if it.Largo() {
			if largos == 0 {
				continue
			}
			largos--
		}
		if out = append(out, it); llenos(out) {
			break
		}
	}
	return out
}

func inicioDelMes(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func inicioDelDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// flotante es el día de un evento de día completo en la zona local: el servicio lo
// guarda a medianoche UTC y cae el mismo día en cualquier zona (api.Instance.Day).
// Pasarlo sin más a la local lo corría una hora en Madrid —el final caía a la 01:00 del
// día siguiente y ese día salía ocupado y el evento, vigente— y a la víspera al oeste.
// Es la regla de widgets.Vigentes, con la que el lector recorta las filas.
func flotante(t time.Time, zona *time.Location) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, zona)
}

// finInclusivo descuenta el final exclusivo de un evento de día completo.
func finInclusivo(ini, fin time.Time, diaCompleto bool) time.Time {
	if diaCompleto && fin.After(ini) && fin.Hour() == 0 && fin.Minute() == 0 && fin.Second() == 0 {
		return fin.Add(-time.Nanosecond)
	}
	return fin
}

// rejilla junta los días ocupados de un mes, [ini, fin), con el color del primer evento de
// cada uno.
type rejilla struct {
	ini, fin time.Time
	ocupados []int
	colores  map[int]string
}

func nuevaRejilla(mes time.Time) *rejilla {
	return &rejilla{ini: mes, fin: mes.AddDate(0, 1, 0), colores: map[int]string{}}
}

func (r *rejilla) grid() *widgets.CalendarGrid {
	return widgets.BuildCalendarGrid(r.ini.Year(), r.ini.Month(), r.ocupados, r.colores)
}

// marcar añade los días del mes que ocupa [ini, finInc].
func (r *rejilla) marcar(ini, finInc time.Time, color string) {
	if finInc.Before(r.ini) || !ini.Before(r.fin) {
		return
	}
	primero, ultimo := ini, finInc
	if primero.Before(r.ini) {
		primero = r.ini
	}
	if limite := r.fin.Add(-time.Nanosecond); ultimo.After(limite) {
		ultimo = limite
	}
	for d := primero.Day(); d <= ultimo.Day(); d++ {
		r.ocupados = append(r.ocupados, d)
		if _, ok := r.colores[d]; !ok && color != "" {
			r.colores[d] = color
		}
	}
}

func itemDeEvento(c Comunes, oc ocurrencia, ini, hoy time.Time) widgets.Item {
	titulo := strings.TrimSpace(oc.Event.Summary)
	if titulo == "" {
		titulo = c.t("event.untitled")
	}
	insignia := ini.Format("15:04")
	if oc.Event.AllDay {
		insignia = ""
	}
	// Lo que empezó antes de hoy y sigue se abre en hoy, no en el día en que empezó.
	dia := ini
	if dia.Before(hoy) {
		dia = hoy
	}
	return widgets.Item{
		Title:    titulo,
		Subtitle: oc.Event.Location,
		Badge:    insignia,
		Color:    oc.color,
		StartAt:  max(oc.Start.Unix(), 0),
		EndAt:    max(oc.End.Unix(), 0),
		AllDay:   oc.Event.AllDay,
		// Su día, ya en la zona de la app (y flotante si es de día completo).
		Route: RutaDia(dia, oc.Event.AllDay),
	}
}
