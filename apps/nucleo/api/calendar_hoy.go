// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"errors"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La agenda de hoy de la suite
//
// Es el `/api/hoy` del BFF de la web (`pages/api/hoy.ts`) hecho desde el cliente. Lo
// leen DOS sitios que tienen que decir lo mismo: la tarjeta «Hoy» del Hub
// (apps/fyne/apps/hub) y el widget nativo del Hub (apps/nucleo/widgets/fuentes). Por
// eso vive aquí y no en ninguno de los dos (CONVENTIONS §13.2).

// MaxEventosHoy es el `MAX_EVENTOS` del BFF: la tarjeta «Hoy» enseña seis como mucho.
const MaxEventosHoy = 6

// MaxEventosSemana es el `MAX_EVENTOS_SEMANA`: los de «Esta semana». Seis no dan ni para
// dos días.
const MaxEventosSemana = 20

// EventoDeHoy es lo que la tarjeta «Hoy» enseña de un evento: lo mismo que `resumir`
// deja en el BFF de la web.
type EventoDeHoy struct {
	ID        string
	Resumen   string
	Inicio    time.Time
	Fin       time.Time
	TodoElDia bool
	// Lugar es el `location` del evento: la tarjeta lo pinta, apagado, tras el resumen.
	Lugar string
	// Reunion es el enlace de la videollamada, ya pasado por EnlaceDeReunion.
	Reunion string
}

// reReunion es el `REUNION` de `lib/hoy.ts`: `https://`, un host de letras y cifras (nada
// de `usuario@`) y el resto en ASCII sin lo que iCalendar usa de separador.
var reReunion = expresion.Perezosa(`^(?i)https://([a-z0-9](?:[a-z0-9.-]*[a-z0-9])?(?::[0-9]{1,5})?)(?:[/?#][\x21\x23-\x2b\x2d-\x3a\x3d\x3f-\x5b\x5d-\x7e]*)?$`)

// EnlaceDeReunion es el destino de «Unirse»: el enlace y a dónde va, o "" si no es uno que
// se deba abrir. El evento lo ha podido escribir otra persona, así que lo que no encaja no
// se ofrece. Es el `enlaceDeReunion` de la web.
func EnlaceDeReunion(crudo string) (href, host string) {
	if len(crudo) > 512 {
		return "", ""
	}
	m := reReunion.FindStringSubmatch(crudo)
	if m == nil {
		return "", ""
	}
	return crudo, strings.ToLower(m[1])
}

// HaTerminado es el `haTerminado` de la web: un evento ya pasado se apaga en la
// lista, pero no desaparece.
func (e EventoDeHoy) HaTerminado(ahora time.Time) bool {
	return !e.TodoElDia && !e.Fin.IsZero() && e.Fin.Before(ahora)
}

// LimitesDelDia es el `limitesDelDia` de `lib/hoy.ts`: de la medianoche local a la
// siguiente. Los pone el CLIENTE y no el servidor, porque es quien sabe en qué zona
// horaria vive la persona.
func LimitesDelDia(ahora time.Time) (desde, hasta time.Time) {
	a, m, d := ahora.Date()
	desde = time.Date(a, m, d, 0, 0, 0, 0, ahora.Location())
	return desde, desde.AddDate(0, 0, 1)
}

// AlcanceDeAgenda es lo que enseña la tarjeta «Hoy»: el `Alcance` de la web.
type AlcanceDeAgenda string

// Los tres alcances, en el orden de sus pestañas.
const (
	AgendaDeHoyMismo AlcanceDeAgenda = "hoy"
	AgendaDeManana   AlcanceDeAgenda = "manana"
	AgendaDeSemana   AlcanceDeAgenda = "semana"
)

// AlcancesDeAgenda son los `ALCANCES`.
var AlcancesDeAgenda = []AlcanceDeAgenda{AgendaDeHoyMismo, AgendaDeManana, AgendaDeSemana}

// semanaEnDomingo es `SEMANA_EN_DOMINGO`: los idiomas de la suite cuya semana empieza en
// domingo según CLDR; en los demás, en lunes.
var semanaEnDomingo = []i18n.Locale{"pt", "mt", "is"}

// Rango es el `rangoDe` de `lib/hoy.ts`: de cuándo a cuándo es ese alcance en la zona
// horaria de `ahora`. Se suman DÍAS y no 24 horas: el del cambio de hora tiene 23 o 25.
// «Esta semana» es lo que queda de ella, desde hoy.
func (a AlcanceDeAgenda) Rango(ahora time.Time, l i18n.Locale) (desde, hasta time.Time) {
	primero := time.Monday
	if slices.Contains(semanaEnDomingo, l) {
		primero = time.Sunday
	}
	de, hastaDia := 0, 1
	switch a {
	case AgendaDeManana:
		de, hastaDia = 1, 2
	case AgendaDeSemana:
		hastaDia = 7 - int(ahora.Weekday()-primero+7)%7
	case AgendaDeHoyMismo:
	}
	y, m, d := ahora.Date()
	return time.Date(y, m, d+de, 0, 0, 0, 0, ahora.Location()),
		time.Date(y, m, d+hastaDia, 0, 0, 0, 0, ahora.Location())
}

// Tope son los eventos que caben en ese alcance.
func (a AlcanceDeAgenda) Tope() int {
	if a == AgendaDeSemana {
		return MaxEventosSemana
	}
	return MaxEventosHoy
}

// EsDeEsosDias es el `esDeEsosDias` de la web: si el evento es de los días que van de
// `desde` a `hasta` (`AAAA-MM-DD`, el segundo sin contar). Solo puede sobrar uno de todo
// el día: Calendar los guarda en UTC, y al este de Greenwich el de ayer pisa las primeras
// horas de hoy.
func (e EventoDeHoy) EsDeEsosDias(desde, hasta string) bool {
	if !e.TodoElDia {
		return true
	}
	inicio, fin := e.Inicio.Format(time.DateOnly), ""
	if !e.Fin.IsZero() {
		fin = e.Fin.Format(time.DateOnly)
	}
	if fin > inicio {
		return inicio < hasta && fin > desde
	}
	return inicio < hasta && inicio >= desde
}

// CuentaAtras es el `cuentaAtras` de la web: cuánto falta para que empiece, redondeado
// hacia arriba en minutos («en 12 min») y, desde una hora, en horas. ok es falso si ya ha
// empezado o falta un día o más, que es cuando la hora dice más que la cuenta.
func (e EventoDeHoy) CuentaAtras(ahora time.Time) (valor int, unidad i18n.Unidad, ok bool) {
	minutos := int(math.Ceil(e.Inicio.Sub(ahora).Minutes()))
	switch {
	case minutos <= 0 || minutos >= 24*60:
		return 0, "", false
	case minutos < 60:
		return minutos, i18n.Minuto, true
	}
	return (minutos + 30) / 60, i18n.Hora, true
}

// EstadoDeEvento es el `estadoDelEvento` de `lib/hoy.ts`. El valor cero es «ninguno»:
// un evento de todo el día, o uno empezado sin fin, que no se sabe si sigue.
type EstadoDeEvento uint8

// Los estados de un evento respecto a la hora actual.
const (
	EventoSinEstado EstadoDeEvento = iota
	EventoPasado
	EventoAhora
	EventoSiguiente
)

// Estado dice si el evento ya terminó, está en curso o falta por empezar. El instante
// exacto del inicio ya cuenta como en curso.
func (e EventoDeHoy) Estado(ahora time.Time) EstadoDeEvento {
	switch {
	case e.TodoElDia || e.Inicio.IsZero():
		return EventoSinEstado
	case e.Inicio.After(ahora):
		return EventoSiguiente
	case e.HaTerminado(ahora):
		return EventoPasado
	case e.Fin.IsZero():
		return EventoSinEstado
	default:
		return EventoAhora
	}
}

// MarcasDeLaAgenda es el `marcasDeLaAgenda` de la web: «Ahora» en los eventos en curso
// y «Siguiente» SOLO en el primero que falta por empezar, en el orden de la lista. El
// resto, EventoSinEstado.
func MarcasDeLaAgenda(eventos []EventoDeHoy, ahora time.Time) []EstadoDeEvento {
	out := make([]EstadoDeEvento, len(eventos))
	haySiguiente := false
	for i, e := range eventos {
		switch e.Estado(ahora) {
		case EventoAhora:
			out[i] = EventoAhora
		case EventoSiguiente:
			if !haySiguiente {
				out[i], haySiguiente = EventoSiguiente, true
			}
		case EventoSinEstado, EventoPasado:
			// Sin marca: ni lo de todo el día ni lo ya terminado se señala.
		}
	}
	return out
}

// AgendaDeHoy es lo que el BFF de la web devuelve de la agenda: los primeros
// MaxEventosHoy, cuántos tiene el día (`total`, el «+N más») y si falta algún
// calendario que no contestó (`parcial`).
type AgendaDeHoy struct {
	Eventos []EventoDeHoy
	Total   int
	Parcial bool
}

// ErrAgendaSinCalendarios: no contestó NINGUNO de los calendarios. No es un día vacío,
// es una agenda que no se puede enseñar (la web devuelve `eventos: null`).
var ErrAgendaSinCalendarios = errors.New("ningún calendario ha contestado")

// Hoy son los eventos de AgendaCompleta: lo que lee el widget del Hub, que no pinta ni
// el «+N» ni el aviso de agenda incompleta.
func (c *Calendars) Hoy(ctx context.Context, desde, hasta time.Time) ([]EventoDeHoy, error) {
	a, err := c.AgendaCompleta(ctx, desde, hasta)
	return a.Eventos, err
}

// AgendaCompleta es AgendaDe con el tope de un día.
func (c *Calendars) AgendaCompleta(ctx context.Context, desde, hasta time.Time) (AgendaDeHoy, error) {
	return c.AgendaDe(ctx, desde, hasta, MaxEventosHoy)
}

// AgendaDe son las ocurrencias entre `desde` y `hasta` de TODOS los calendarios, por hora
// de inicio y cortadas a `tope`. Es el `listEventsDetallado` de la web:
// si la lista de calendarios falla, falla la agenda; si falla UN calendario, se sigue con
// los demás y la agenda sale `Parcial`; si fallan todos, ErrAgendaSinCalendarios.
func (c *Calendars) AgendaDe(ctx context.Context, desde, hasta time.Time, tope int) (AgendaDeHoy, error) {
	calendarios, err := c.List(ctx)
	if err != nil {
		return AgendaDeHoy{}, err
	}
	// Cada calendario en su hueco: el orden de llegada no cambia el resultado.
	porCalendario := make([][]EventoDeHoy, len(calendarios))
	fallidos := make([]bool, len(calendarios))
	var wg sync.WaitGroup
	for i, cal := range calendarios {
		wg.Go(func() {
			ocurrencias, err := c.Instances(ctx, cal.ID, desde, hasta)
			if err != nil {
				// Antes se tiraba aquí sin decirlo: la agenda parecía un día tranquilo.
				fallidos[i] = true
				return
			}
			eventos := make([]EventoDeHoy, 0, len(ocurrencias))
			for _, o := range ocurrencias {
				reunion, _ := EnlaceDeReunion(o.Event.ConferenceURL)
				// El servicio contesta en UTC y la hora se escribe en la zona del instante: se
				// pasa a la de la persona. Un día completo se queda en su fecha.
				zona := desde.Location()
				if o.Event.AllDay {
					zona = time.UTC
				}
				e := EventoDeHoy{
					ID: o.Event.ID, Resumen: o.Event.Summary,
					Inicio: o.Start.In(zona), TodoElDia: o.Event.AllDay,
					Lugar: o.Event.Location, Reunion: reunion,
				}
				if !o.End.IsZero() {
					e.Fin = o.End.In(zona)
				}
				if e.EsDeEsosDias(desde.Format(time.DateOnly), hasta.Format(time.DateOnly)) {
					eventos = append(eventos, e)
				}
			}
			porCalendario[i] = eventos
		})
	}
	wg.Wait()
	var out []EventoDeHoy
	caidos := 0
	for i, eventos := range porCalendario {
		if fallidos[i] {
			caidos++
		}
		out = append(out, eventos...)
	}
	if len(calendarios) > 0 && caidos == len(calendarios) {
		return AgendaDeHoy{}, ErrAgendaSinCalendarios
	}
	eventos, total := recortarAgenda(out, tope)
	return AgendaDeHoy{Eventos: eventos, Total: total, Parcial: caidos > 0}, nil
}

// RecortarHoy ordena por inicio y se queda con los seis primeros, que es lo que hace el
// BFF ANTES de que el lanzador ponga delante los de todo el día. Devuelve también
// cuántos había, que es el «+N más en el calendario» de la tarjeta.
func RecortarHoy(eventos []EventoDeHoy) ([]EventoDeHoy, int) {
	return recortarAgenda(eventos, MaxEventosHoy)
}

func recortarAgenda(eventos []EventoDeHoy, tope int) ([]EventoDeHoy, int) {
	sort.SliceStable(eventos, func(i, j int) bool { return eventos[i].Inicio.Before(eventos[j].Inicio) })
	return eventos[:min(len(eventos), tope)], len(eventos)
}
