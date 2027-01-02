// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Las series: `buildRRule`/`parseRecurrence` de lib/ical.ts y la edición y el borrado
// POR ALCANCE de lib/recurrence.ts —«solo este», «este y los siguientes», «todos»—,
// sobre la API REST del servicio en vez de sobre CalDAV. El orden es el de la web:
// crear SIEMPRE antes de recortar el maestro, para que un fallo a mitad deje como mucho
// un duplicado, nunca una pérdida.

// Recurrencia es `Recurrence`: el subconjunto de RRULE que la interfaz crea y sabe
// leer (DAILY, WEEKLY, MONTHLY, YEARLY; INTERVAL; los días de una semanal; la posición
// de una mensual; COUNT o UNTIL).
type Recurrencia struct {
	Freq      string
	Intervalo int
	// Dias es el BYDAY de una semanal («MO», «WE»), de lunes a domingo; nil, el día
	// del inicio.
	Dias []string
	// Posicion es la de una mensual que no cae siempre en el mismo día: «2TU» es el
	// segundo martes, «-1FR» el último viernes (BYDAY con ordinal) y «-1» el último día
	// del mes (BYMONTHDAY). Vacía, el mismo día del mes que el inicio.
	Posicion string
	Cuenta   int
	// Hasta es la fecha del UNTIL, «2026-12-31», o "".
	Hasta string
}

// DiasSemana son `WEEKDAYS`: los códigos BYDAY de lunes a domingo, el orden de las
// columnas y de `i18n.WeekdaysNarrow`.
var DiasSemana = []string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"}

// Laborables son `WORKWEEK`: «cada día laborable», de lunes a viernes.
var Laborables = []string{"MO", "TU", "WE", "TH", "FR"}

// normalizarDias es `normalizeWeekdays`: los días válidos, sin repetir y de lunes a
// domingo, para que el orden en que se eligen no cambie la regla.
func normalizarDias(dias []string) []string {
	var out []string
	for _, d := range DiasSemana {
		if slices.Contains(dias, d) {
			out = append(out, d)
		}
	}
	return out
}

// diaDe es el código BYDAY del día de la semana de `t`.
func diaDe(t time.Time) string { return DiasSemana[(int(t.Weekday())+6)%7] }

// posicionValida son las que el formulario ofrece y sabe releer: del 1.º al 4.º y el
// último. El 5.º no: hay meses sin él, y quien lo quiere suele querer decir «el último».
var posicionValida = expresion.Perezosa(`^(?:-1|(?:[1-4]|-1)(?:MO|TU|WE|TH|FR|SA|SU))$`)

// PosicionesMensuales son aquellas en las que cae `t`: el 27 de enero de 2026 es el
// cuarto martes y también el último; el 31, el último sábado y el último día. Salen de la
// fecha de inicio, así que la primera repetición es el propio evento
// (`posicionesMensuales` de lib/ical.ts).
func PosicionesMensuales(t time.Time) []string {
	ultimo := ultimoDiaDelMes(t.Year(), t.Month())
	var out []string
	if n := (t.Day() + 6) / 7; n <= 4 {
		out = append(out, strconv.Itoa(n)+diaDe(t))
	}
	if t.Day()+7 > ultimo {
		out = append(out, "-1"+diaDe(t))
	}
	if t.Day() == ultimo {
		out = append(out, "-1")
	}
	return out
}

// mismaPosicion es `pos` llevada a otra fecha, "" si esa fecha no tiene una así: «el
// segundo martes» sigue al evento, y movido al jueves 19 es el tercer jueves.
func mismaPosicion(pos string, t time.Time) string {
	hay := PosicionesMensuales(t)
	if pos == "-1" {
		if slices.Contains(hay, "-1") {
			return pos
		}
		return ""
	}
	var ordinal, ultima string
	for _, p := range hay {
		switch {
		case p[0] != '-':
			ordinal = p
		case p != "-1":
			ultima = p
		}
	}
	if strings.HasPrefix(pos, "-") {
		return cmp.Or(ultima, ordinal)
	}
	return cmp.Or(ordinal, ultima)
}

func ultimoDiaDelMes(anio int, mes time.Month) int {
	return time.Date(anio, mes+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// diaPorPosicion es el día del mes de una posición: «2TU» es el 13 en enero de 2026, «-1»
// el 31.
func diaPorPosicion(anio int, mes time.Month, posicion string) int {
	ultimo := ultimoDiaDelMes(anio, mes)
	if posicion == "-1" {
		return ultimo
	}
	semana := slices.Index(DiasSemana, posicion[len(posicion)-2:])
	lunes := func(dia int) int { // el día de la semana contando desde el lunes
		return (int(time.Date(anio, mes, dia, 0, 0, 0, 0, time.UTC).Weekday()) + 6) % 7
	}
	if posicion[0] == '-' {
		return ultimo - (lunes(ultimo)-semana+7)%7
	}
	return 1 + (semana-lunes(1)+7)%7 + int(posicion[0]-'1')*7
}

// EsLaborable dice si la regla es «cada día laborable»: semanal, cada semana, de lunes
// a viernes.
func (r Recurrencia) EsLaborable() bool {
	return r.Freq == "WEEKLY" && r.Intervalo <= 1 && slices.Equal(r.Dias, Laborables)
}

// Los tres alcances de ScopeDialog.
const (
	AlcanceEste       = "this"
	AlcanceSiguientes = "following"
	AlcanceTodos      = "all"
)

// LeerRRule es `parseRecurrence` sobre el valor de la RRULE: una FREQ que no sea de
// las cuatro, o un BY* que no sea el BYDAY sin ordinales de una semanal, no se sabe
// editar y el formulario la enseña como «Personalizada».
func LeerRRule(s string) (Recurrencia, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "RRULE:")
	if s == "" {
		return Recurrencia{}, false
	}
	m := map[string]string{}
	for kv := range strings.SplitSeq(s, ";") {
		k, v, ok := strings.Cut(kv, "=")
		if ok && k != "" && v != "" {
			m[strings.ToUpper(k)] = strings.TrimSpace(v)
		}
	}
	r := Recurrencia{Freq: m["FREQ"]}
	if r.Freq != "DAILY" && r.Freq != "WEEKLY" && r.Freq != "MONTHLY" && r.Freq != "YEARLY" {
		return Recurrencia{}, false
	}
	if n, _ := strconv.Atoi(m["INTERVAL"]); n > 1 {
		r.Intervalo = n
	}
	if !r.leerBY(m) {
		return Recurrencia{}, false
	}
	if n, _ := strconv.Atoi(m["COUNT"]); n > 0 {
		r.Cuenta = n
	}
	if u := m["UNTIL"]; len(u) >= 8 {
		r.Hasta = u[:4] + "-" + u[4:6] + "-" + u[6:8]
	}
	return r, true
}

// leerBY pone los días o la posición de los BY* de la regla; false si hay alguno que el
// formulario no sabe editar.
func (r *Recurrencia) leerBY(m map[string]string) bool {
	var por []string
	for k := range m {
		if strings.HasPrefix(k, "BY") {
			por = append(por, k)
		}
	}
	switch {
	case len(por) == 0:
		return true
	case len(por) > 1:
		return false
	case r.Freq == "MONTHLY":
		// «-1» es el último DÍA del mes: solo vale si vino de BYMONTHDAY.
		r.Posicion = strings.ToUpper(m[por[0]])
		quiero := "BYDAY"
		if r.Posicion == "-1" {
			quiero = "BYMONTHDAY"
		}
		return por[0] == quiero && posicionValida.MatchString(r.Posicion)
	case r.Freq == "WEEKLY" && por[0] == "BYDAY":
		var ok bool
		r.Dias, ok = leerDias(m["BYDAY"], r.Intervalo, m["WKST"])
		return ok
	}
	return false
}

// leerDias es el BYDAY de una semanal que el formulario sabe editar: días sueltos, sin
// ordinales, ordenados de lunes a domingo.
func leerDias(byday string, intervalo int, wkst string) ([]string, bool) {
	dias := strings.Split(strings.ToUpper(byday), ",")
	for _, d := range dias {
		if !slices.Contains(DiasSemana, d) {
			return nil, false
		}
	}
	// Con INTERVAL > 1 la semana de cada salto depende de WKST, que el formulario no
	// guarda: rehacerla sin él movería las repeticiones.
	if w := strings.ToUpper(wkst); intervalo > 1 && w != "" && w != "MO" {
		return nil, false
	}
	return normalizarDias(dias), true
}

// RRule es `buildRRule` sin el «RRULE:» delante, que el servicio no quiere.
func (r Recurrencia) RRule() string {
	partes := []string{"FREQ=" + r.Freq}
	if r.Intervalo > 1 {
		partes = append(partes, "INTERVAL="+strconv.Itoa(r.Intervalo))
	}
	if dias := normalizarDias(r.Dias); r.Freq == "WEEKLY" && len(dias) > 0 {
		partes = append(partes, "BYDAY="+strings.Join(dias, ","))
	}
	if r.Freq == "MONTHLY" && posicionValida.MatchString(r.Posicion) {
		if r.Posicion == "-1" {
			partes = append(partes, "BYMONTHDAY=-1")
		} else {
			partes = append(partes, "BYDAY="+r.Posicion)
		}
	}
	switch {
	case r.Cuenta > 0:
		partes = append(partes, "COUNT="+strconv.Itoa(r.Cuenta))
	case r.Hasta != "":
		partes = append(partes, "UNTIL="+strings.ReplaceAll(r.Hasta, "-", "")+"T235959Z")
	}
	return strings.Join(partes, ";")
}

// inicioOcurrencia es `occurrenceStart`: la i-ésima desde el maestro, sin acumular.
func inicioOcurrencia(base time.Time, i int, freq string, intervalo int) time.Time {
	switch freq {
	case "DAILY":
		return base.AddDate(0, 0, i*intervalo)
	case "WEEKLY":
		return base.AddDate(0, 0, 7*i*intervalo)
	case "YEARLY":
		return base.AddDate(i*intervalo, 0, 0)
	}
	return base.AddDate(0, i*intervalo, 0)
}

// contarAntes es `countBefore`: cuántas ocurrencias del maestro empiezan antes del
// corte, acotado por su COUNT.
func contarAntes(inicio time.Time, r Recurrencia, corte time.Time) int {
	intervalo := max(r.Intervalo, 1)
	tope := 1000
	if r.Cuenta > 0 {
		tope = r.Cuenta
	}
	if r.Freq == "WEEKLY" && len(r.Dias) > 0 {
		return contarAntesPorDias(inicio, r.Dias, intervalo, tope, corte)
	}
	if r.Freq == "MONTHLY" && r.Posicion != "" {
		return contarAntesPorPosicion(inicio, r.Posicion, intervalo, tope, corte)
	}
	n := 0
	for i := 0; i < tope; i++ {
		if !inicioOcurrencia(inicio, i, r.Freq, intervalo).Before(corte) {
			break
		}
		n++
	}
	return n
}

// contarAntesPorDias es `countBeforeByDay`: una semanal con BYDAY como la expande el
// servicio, cada `intervalo` semanas (de lunes a domingo) desde la del inicio, los días
// elegidos en orden y sin contar los anteriores al inicio.
func contarAntesPorDias(inicio time.Time, dias []string, intervalo, tope int, corte time.Time) int {
	var desfases []int
	for i, d := range DiasSemana {
		if slices.Contains(dias, d) {
			desfases = append(desfases, i)
		}
	}
	if len(desfases) == 0 {
		return 0
	}
	lunes := inicio.AddDate(0, 0, -((int(inicio.Weekday()) + 6) % 7))
	n := 0
	for semana := 0; n < tope; semana += intervalo {
		for _, d := range desfases {
			t := lunes.AddDate(0, 0, semana*7+d)
			if t.Before(inicio) {
				continue
			}
			if !t.Before(corte) || n >= tope {
				return n
			}
			n++
		}
	}
	return n
}

// contarAntesPorPosicion es `countBeforeByPosition`: una mensual por posición como la
// expande el servicio, cada `intervalo` meses desde el del inicio, a su hora y sin contar
// lo anterior a él.
func contarAntesPorPosicion(inicio time.Time, posicion string, intervalo, tope int, corte time.Time) int {
	n := 0
	for mes := 0; n < tope; mes += intervalo {
		m := time.Date(inicio.Year(), inicio.Month()+time.Month(mes), 1, inicio.Hour(), inicio.Minute(), inicio.Second(), 0, inicio.Location())
		t := m.AddDate(0, 0, diaPorPosicion(m.Year(), m.Month(), posicion)-1)
		if t.Before(inicio) {
			continue
		}
		if !t.Before(corte) {
			return n
		}
		n++
	}
	return n
}

// zonaDeEvento es la zona en la que el servicio expande las repeticiones de un evento
// (`event.Location`): la de su TZID con hora; UTC sin zona, con una desconocida o en un
// día completo, que es flotante.
func zonaDeEvento(tzid string, todoElDia bool) *time.Location {
	if !todoElDia && tzid != "" {
		if loc, err := time.LoadLocation(tzid); err == nil {
			return loc
		}
	}
	return time.UTC
}

// inicioEnSuZona es el DTSTART del maestro en la zona del evento, que es donde el
// servicio decide en qué día de la semana cae cada repetición: un lunes a las 00:30 en
// Madrid es domingo en UTC, y contar los BYDAY en UTC descuadraba la cuenta al partir.
func inicioEnSuZona(ev api.Event) time.Time {
	return ev.DTStart.In(zonaDeEvento(ev.TZID, ev.AllDay))
}

// errMaestroSinInicio es un maestro leído sin DTSTART: sin él no se sabe dónde empieza
// la serie, y guardar a ciegas la anclaría en otra parte.
var errMaestroSinInicio = errors.New("calendario: el maestro de la serie llega sin inicio")

// maestroDe es el maestro de la serie de `o` tal y como está guardado. La ocurrencia no
// lo trae: el servicio (y el almacén de Sytue Office) expanden la serie copiando el
// maestro con el inicio y el fin de CADA ocurrencia (`domain.ExpandEvents`), así que el
// DTSTART de `o.Event` es el de la ocurrencia. Tomarlo por el del maestro anclaba la serie
// en la ocurrencia al guardar «todos» y no descontaba las de antes del COUNT al partir.
func maestroDe(ctx context.Context, c *api.Calendars, o Ocurrencia) (api.Event, error) {
	m, err := c.GetEvent(ctx, o.Event.ID)
	if err != nil {
		return api.Event{}, err
	}
	if m.DTStart.IsZero() {
		return api.Event{}, errMaestroSinInicio
	}
	return m, nil
}

// diasEntre son los días de calendario de la fecha de `a` a la de `b`, cada una en su
// zona, sin las horas ni los cambios de hora.
func diasEntre(a, b time.Time) int {
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	db := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(db.Sub(da) / (24 * time.Hour))
}

// desplazarMaestro es el inicio y el fin del maestro de «todos»: el DTSTART del maestro
// con lo que la persona movió la ocurrencia `o` en `editado` —los mismos días de
// calendario y la misma diferencia de hora de pared, en la zona de `editado`—, nunca la
// fecha de la ocurrencia. Sin cambios, el maestro se queda donde estaba; de las 10:00 a
// las 11:00 deja la serie entera a las 11:00 desde su primera, también al otro lado de un
// cambio de hora, y cambiar solo la zona conserva la hora de pared. El fin conserva la
// duración que tiene en `editado`.
func desplazarMaestro(maestro api.Event, o Ocurrencia, editado api.EventInput) (inicio, fin time.Time) {
	inicio = desplazamiento(maestro, o, editado)(maestro.DTStart)
	return inicio, inicio.Add(editado.End.Sub(editado.Start))
}

// desplazamiento es lo que la persona movió la ocurrencia `o` de la serie `maestro` en
// `editado`, para aplicarlo a cualquier instante de la serie: el DTSTART del maestro
// (desplazarMaestro) y cada EXDATE (desplazarFechas), los mismos días de calendario y la
// misma diferencia de hora de pared, de la zona del maestro a la de `editado`.
func desplazamiento(maestro api.Event, o Ocurrencia, editado api.EventInput) func(time.Time) time.Time {
	antes, despues := zonaDeEvento(maestro.TZID, maestro.AllDay), zonaDeEvento(editado.TZID, editado.AllDay)
	oc, ed := o.Start.In(antes), editado.Start.In(despues)
	dias := diasEntre(oc, ed)
	return func(t time.Time) time.Time {
		m := t.In(antes)
		return time.Date(m.Year(), m.Month(), m.Day()+dias,
			m.Hour()+ed.Hour()-oc.Hour(), m.Minute()+ed.Minute()-oc.Minute(),
			m.Second()+ed.Second()-oc.Second(), m.Nanosecond()+ed.Nanosecond()-oc.Nanosecond(), despues)
	}
}

// desplazarFechas son las EXDATE `fechas` movidas con la serie cuando se guarda con otra
// hora o en otro día («todos», o la serie nueva de «este y los siguientes»): cada una
// nombra una ocurrencia, y en la hora de antes ya no casaba con ninguna, así que la
// ocurrencia quitada volvía a salir a la hora nueva. Las excepciones (RECURRENCE-ID) de
// «todos» las mueve el almacén con el maestro (`ical.CarryOver`).
func desplazarFechas(fechas []time.Time, maestro api.Event, o Ocurrencia, editado api.EventInput) []time.Time {
	if len(fechas) == 0 {
		return fechas
	}
	mover := desplazamiento(maestro, o, editado)
	out := make([]time.Time, 0, len(fechas))
	for _, f := range fechas {
		out = append(out, mover(f).UTC())
	}
	return out
}

// arrastrarRegla es `carryRule`: la regla de la serie nueva de «este y los siguientes»,
// con el mismo patrón y el fin ajustado (lo que le quede de COUNT, o el mismo UNTIL).
func arrastrarRegla(maestra Recurrencia, inicioMaestro, corte time.Time) Recurrencia {
	r := Recurrencia{Freq: maestra.Freq, Intervalo: maestra.Intervalo, Dias: slices.Clone(maestra.Dias), Posicion: maestra.Posicion}
	switch {
	case maestra.Cuenta > 0:
		r.Cuenta = max(1, maestra.Cuenta-contarAntes(inicioMaestro, maestra, corte))
	case maestra.Hasta != "":
		r.Hasta = maestra.Hasta
	}
	return r
}

// idOcurrencia es `recurrenceIso`: el RECURRENCE-ID de la ocurrencia. En un día
// completo, la medianoche UTC de su fecha, para que el servicio saque el día sin sesgo.
func idOcurrencia(o Ocurrencia) time.Time {
	if o.Event.AllDay {
		u := o.Start.UTC()
		return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
	}
	return o.Start
}

// copiaContenido es `contentCopy`: los campos de CONTENIDO para un evento suelto, sin
// su serie.
func copiaContenido(in api.EventInput) api.EventInput {
	return api.EventInput{
		Summary: in.Summary, Description: in.Description, Location: in.Location,
		Start: in.Start, End: in.End, TZID: in.TZID, AllDay: in.AllDay,
		Color: in.Color, ConferenceURL: in.ConferenceURL, Attendees: in.Attendees, Send: in.Send,
	}
}

// EditarSerie es `applyRecurringEdit`: aplica lo editado de UNA ocurrencia `o` con el
// alcance elegido. `regla` es la del formulario; nil es que el formulario no la
// entiende y la regla es la que ya trae `editado` (la personalizada, intacta, o ninguna
// si se quitó la repetición).
func EditarSerie(ctx context.Context, c *api.Calendars, o Ocurrencia, alcance string, editado api.EventInput, regla *Recurrencia) error {
	switch alcance {
	case AlcanceTodos:
		// Un cambio de hora en «todos» DESPLAZA la serie: lo que se movió la ocurrencia
		// se aplica al inicio del MAESTRO, que se lee (la ocurrencia trae el suyo), y la
		// serie no se ancla en esta ocurrencia.
		maestro, err := maestroDe(ctx, c, o)
		if err != nil {
			return err
		}
		in := editado
		in.Start, in.End = desplazarMaestro(maestro, o, editado)
		if regla != nil {
			in.RRule = regla.RRule()
		}
		// Las EXDATE se mueven con la serie: si no, la ocurrencia quitada vuelve a salir.
		in.RDate, in.ExDate = maestro.RDate, desplazarFechas(maestro.ExDate, maestro, o, editado)
		_, err = c.UpdateEvent(ctx, maestro.ID, in)
		return err
	case AlcanceSiguientes:
		in := copiaContenido(editado)
		if regla != nil {
			// Lo que le queda del COUNT a la serie nueva son las que no se quedan en la
			// vieja, contadas desde el inicio del maestro, que se lee. Sin COUNT no hace
			// falta: el UNTIL vale igual.
			var inicioMaestro time.Time
			if regla.Cuenta > 0 {
				maestro, err := maestroDe(ctx, c, o)
				if err != nil {
					return err
				}
				inicioMaestro = inicioEnSuZona(maestro)
			}
			in.RRule = arrastrarRegla(*regla, inicioMaestro, o.Start).RRule()
		} else {
			// Una personalizada se arrastra tal cual: su UNTIL vale para la serie nueva.
			// Con COUNT no se sabe cuántas quedan, y por eso alcancesDe no ofrece este
			// alcance.
			in.RRule = editado.RRule
		}
		// Las EXDATE y el UID de la ocurrencia son los del maestro. Las que quedan en la
		// serie nueva se mueven con ella, como en «todos», si se cambió la hora o el día.
		var quedan []time.Time
		for _, ex := range o.Event.ExDate {
			if !ex.Before(o.Start) {
				quedan = append(quedan, ex)
			}
		}
		in.ExDate = desplazarFechas(quedan, o.Event, o, editado)
		return c.DividirSerie(ctx, o.CalendarioID, o.Event.UID, idOcurrencia(o), api.RecorteHasta, in)
	}
	// DividirSerie crea y luego recorta; en Sytue Office lleva además al evento nuevo lo
	// que contestaron los invitados mientras el formulario estaba abierto.
	return c.DividirSerie(ctx, o.CalendarioID, o.Event.UID, idOcurrencia(o), api.RecorteExcluir, copiaContenido(editado))
}

// BorrarSerie es `applyRecurringDelete`.
func BorrarSerie(ctx context.Context, c *api.Calendars, o Ocurrencia, alcance string) error {
	switch alcance {
	case AlcanceTodos:
		return c.DeleteEvent(ctx, o.Event.ID)
	case AlcanceSiguientes:
		return c.AmendRecurrence(ctx, o.CalendarioID, o.Event.UID, idOcurrencia(o), api.RecorteHasta)
	}
	return c.AmendRecurrence(ctx, o.CalendarioID, o.Event.UID, idOcurrencia(o), api.RecorteExcluir)
}

// esSerie dice si la ocurrencia es de una serie, sepa o no editar su regla: también
// una «el segundo lunes» pide alcance, porque tratarla como puntual la convertiría en
// un evento suelto al guardar o al moverla.
func esSerie(o Ocurrencia) bool {
	return strings.TrimSpace(o.Event.RRule) != ""
}

// reglaCruda dice si la regla de la serie es una que la interfaz no sabe editar.
func reglaCruda(o Ocurrencia) bool {
	_, ok := LeerRRule(o.Event.RRule)
	return esSerie(o) && !ok
}

// alcancesDe son los alcances que se ofrecen para `o`. Partir una regla personalizada
// con COUNT en «este y los siguientes» exige contar sus ocurrencias según sus BY*, que
// la interfaz no calcula: antes que dejar la serie nueva con más o menos repeticiones,
// no se ofrece al editar. Borrar sí: solo corta el maestro y eso lo hace el servicio.
func alcancesDe(o Ocurrencia, borrar bool) []string {
	todos := []string{AlcanceEste, AlcanceSiguientes, AlcanceTodos}
	if borrar || !reglaCruda(o) {
		return todos
	}
	for kv := range strings.SplitSeq(strings.TrimPrefix(strings.TrimSpace(o.Event.RRule), "RRULE:"), ";") {
		if k, _, _ := strings.Cut(kv, "="); strings.EqualFold(strings.TrimSpace(k), "COUNT") {
			return []string{AlcanceEste, AlcanceTodos}
		}
	}
	return todos
}
