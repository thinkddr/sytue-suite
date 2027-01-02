// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"reflect"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PONERSE AL DÍA SOLA. Lo que se crea en otro aparato, o lo que cambia otra persona en un
// calendario compartido, sale sin tocar nada. La pareja en la web es
// apps/frontend/apps/calendar/src/lib/refrescoSolo.ts.
//
// Se vuelve a leer con la señal de cambios del Hub, al volver a la app y, por si la señal
// no llega (es «best effort», y una cuenta con sus datos en Matrix no la tiene), cada
// LatidoDatos. Se lee POR DETRÁS: ni esqueleto ni atenuado, un fallo se calla y deja lo que
// había, y solo se repinta si algo ha cambiado. Con un gesto, un guardado u otra carga a
// medias, espera: repintar entonces le quitaría la hoja al dedo que cambia de vista.

const (
	// LatidoDatos es cada cuánto se vuelve a leer sin señal, y DatosAlVolver, lo que tienen
	// que tener los datos para releerlos al volver a la app.
	LatidoDatos   = 5 * time.Minute
	DatosAlVolver = time.Minute
	// reintentoActualizar es lo que se espera a que acabe lo que está a medias.
	reintentoActualizar = time.Second
)

// lecturaCal es lo que ha contestado un calendario.
type lecturaCal struct {
	id   string
	inst []api.Instance
	err  error
}

// leerInstancias pide el rango a cada calendario, todos a la vez, en el orden en que llegan.
func leerInstancias(ctx context.Context, cal *api.Calendars, ids []string, desde, hasta time.Time) []lecturaCal {
	pares := make(chan lecturaCal, len(ids))
	for _, id := range ids {
		go func() {
			inst, err := cal.Instances(ctx, id, desde, hasta)
			pares <- lecturaCal{id, inst, err}
		}()
	}
	out := make([]lecturaCal, 0, len(ids))
	for range ids {
		out = append(out, <-pares)
	}
	return out
}

// foto es todo lo que enseña la pantalla, leído de una vez.
type foto struct {
	clave, claveMini      string // rango de porCal y de mini; claveMini vacía: no hacía falta
	propios, compartidos  []api.Calendar
	porCal, mini          map[string][]api.Instance
	invitaciones          int
	desde, hasta          time.Time
	desdeMini, hastaMini  time.Time
	conPersonas, conMini  bool
	conocidos, visibles   map[string]bool
	compartidosAnteriores []api.Calendar
}

// ActualizarSiHace es Actualizar si lo que se ve se leyó hace más de `d`. Con la app fuera
// de la vista no se pide: al volver ya habrá pasado ese tiempo.
func (a *App) ActualizarSiHace(d time.Duration) {
	if a.Oculta != nil && a.Oculta() {
		return
	}
	if time.Since(a.leido) >= d {
		a.Actualizar()
	}
}

// Actualizar vuelve a leer lo que se ve y lo cambia en su sitio. En el hilo de la interfaz.
func (a *App) Actualizar() {
	if a.vida.Err() != nil || a.Cal == nil {
		return
	}
	if a.actualizando || a.ocupada() {
		a.aplazarActualizar()
		return
	}
	p := a.P
	f := &foto{
		conPersonas: !p.SinPersonas, conMini: !p.miniEnLaVista(),
		conocidos: a.conocidos, visibles: map[string]bool{}, compartidosAnteriores: p.Compartidos,
		invitaciones: p.Invitaciones,
	}
	f.desde, f.hasta = p.rango()
	f.clave = claveRango(f.desde, f.hasta)
	if f.conMini {
		f.desdeMini, f.hastaMini = p.rangoMini()
		f.claveMini = f.desdeMini.Format(time.RFC3339)
	}
	for id := range a.conocidos {
		f.visibles[id] = p.visible(id)
	}
	secCal, secEv := a.secCal, a.secEv
	a.actualizando = true
	if !a.lanzar(func(vida context.Context) {
		ctx, parar := context.WithTimeout(vida, plazo)
		defer parar()
		err := f.leer(ctx, a.Cal)
		a.enUI(func() {
			a.actualizando = false
			switch {
			case err != nil:
				// Se queda lo que había: lo vuelve a intentar la señal siguiente o el latido.
			case secCal != a.secCal || secEv != a.secEv || a.ocupada():
				a.aplazarActualizar() // mientras se leía se movió algo: esto ya no vale
			default:
				a.leido = time.Now()
				if a.poner(f) {
					a.repintarEnSuSitio()
				}
			}
		})
	}) {
		a.actualizando = false
	}
}

// repintarEnSuSitio es pintar sin mover lo que se está leyendo: la lista del día y la
// agenda se rehacen con los datos nuevos, y nacerían arriba del todo.
func (a *App) repintarEnSuSitio() {
	p := a.P
	altura := func(s *container.Scroll) float32 {
		if s == nil {
			return 0
		}
		return s.Offset.Y
	}
	hoja, agenda := altura(p.compactaDesplaz), altura(p.agendaDesplaz)
	a.pintar()
	for s, y := range map[*container.Scroll]float32{p.compactaDesplaz: hoja, p.agendaDesplaz: agenda} {
		if s != nil && s.Offset.Y != y {
			s.ScrollToOffset(fyne.NewPos(0, y))
		}
	}
}

// ocupada dice si hay algo a medias que un repintado, o unos datos de antes, estropearían.
func (a *App) ocupada() bool {
	return a.cargandoCal || a.cargandoEv || a.moviendo > 0 || a.P.pendiente != nil || a.P.enGesto()
}

// aplazarActualizar lo intenta otra vez en un momento. Una sola espera a la vez, lleguen
// las señales que lleguen.
func (a *App) aplazarActualizar() {
	if a.aplazada {
		return
	}
	a.aplazada = true
	a.esperar(reintentoActualizar, func() {
		a.aplazada = false
		a.Actualizar()
	})
}

// esperarEnUI llama a `f` en el hilo de la interfaz pasado `d`, si la pantalla sigue viva.
func (a *App) esperarEnUI(d time.Duration, f func()) {
	a.lanzar(func(vida context.Context) {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-vida.Done():
		case <-t.C:
			a.enUI(f)
		}
	})
}

// leer pide la lista y, de los calendarios que se ven y de los que aún no se conocían (que
// salen encendidos), los eventos de la vista y los del mini-mes.
func (f *foto) leer(ctx context.Context, cal *api.Calendars) error {
	var err error
	if f.propios, err = cal.List(ctx); err != nil {
		return err
	}
	f.compartidos = nil
	if f.conPersonas {
		// Que fallen los compartidos no los quita de la vista: se quedan los de antes.
		if f.compartidos, err = cal.SharedWithMe(ctx); err != nil {
			f.compartidos = f.compartidosAnteriores
		}
		if inv, err := cal.Invitations(ctx, true); err == nil {
			f.invitaciones = len(inv)
		}
	}
	var ids []string
	for _, c := range slices.Concat(f.propios, f.compartidos) {
		if f.visibles[c.ID] || !f.conocidos[c.ID] {
			ids = append(ids, c.ID)
		}
	}
	if f.porCal, err = f.eventos(ctx, cal, ids, f.desde, f.hasta); err != nil || !f.conMini {
		return err
	}
	f.mini, err = f.eventos(ctx, cal, ids, f.desdeMini, f.hastaMini)
	return err
}

// eventos lee un rango. Un calendario al que se acaba de perder el acceso se quita de la
// lista sin más; cualquier otro fallo deja la foto sin valer.
func (f *foto) eventos(ctx context.Context, cal *api.Calendars, ids []string, desde, hasta time.Time) (map[string][]api.Instance, error) {
	out := map[string][]api.Instance{}
	for _, l := range leerInstancias(ctx, cal, ids, desde, hasta) {
		if sinAcceso(l.err) {
			es := func(c api.Calendar) bool { return c.ID == l.id }
			f.propios = slices.DeleteFunc(slices.Clone(f.propios), es)
			f.compartidos = slices.DeleteFunc(slices.Clone(f.compartidos), es)
			continue
		}
		if l.err != nil {
			return nil, l.err
		}
		out[l.id] = l.inst
	}
	return out, nil
}

// poner deja la foto en la pantalla y dice si cambia algo de lo que se ve. Lo que no ha
// cambiado conserva su lista: es lo que deja a las vistas reutilizar lo ya pintado.
func (a *App) poner(f *foto) bool {
	p := a.P
	cambia := a.fallo != "" // había un error en pantalla, y ya hay datos
	a.fallo = ""
	if !mismaLista(p.Calendarios, f.propios) || !mismaLista(p.Compartidos, f.compartidos) {
		cambia = true
		p.Calendarios, p.Compartidos = f.propios, f.compartidos
		a.encender()
		a.engancharPeticiones()
	}
	if p.Invitaciones != f.invitaciones {
		cambia = true
		p.Invitaciones = f.invitaciones
	}
	var antesMini map[string][]api.Instance
	if a.mini != nil && a.mini.clave == f.claveMini {
		antesMini = a.mini.porCal
	}
	antes := a.porCal
	if a.clave != f.clave {
		antes = nil
	}
	if conservar(f.porCal, antes) {
		cambia = true
	}
	a.porCal, a.clave = f.porCal, f.clave
	if f.conMini {
		if conservar(f.mini, antesMini) {
			cambia = true
		}
		a.mini = &miniCargado{clave: f.claveMini, porCal: f.mini}
	}
	return cambia
}

// conservar cambia en `nuevas` las listas que siguen igual por las de antes, y dice si
// alguna no lo está.
func conservar(nuevas, antes map[string][]api.Instance) (cambia bool) {
	for id, inst := range nuevas {
		viejas, estaba := antes[id]
		if !estaba || !mismaLista(viejas, inst) {
			cambia = true
			continue
		}
		nuevas[id] = viejas
	}
	return cambia
}

func mismaLista[T any](a, b []T) bool {
	return len(a) == len(b) && (len(a) == 0 || reflect.DeepEqual(a, b))
}

// claveRango es la clave de la caché de eventos.
func claveRango(desde, hasta time.Time) string {
	return desde.Format(time.RFC3339) + ".." + hasta.Format(time.RFC3339)
}

// enGesto dice si hay un dedo o un ratón a medias: el asa, el deslizar de la hoja o de las
// horas, o un evento que se arrastra.
func (p *Pantalla) enGesto() bool {
	if a := p.asaMes; a != nil && (!a.inicio.IsZero() || a.m.arrastrando || !a.m.gesto.desde.IsZero()) {
		return true
	}
	if g := p.gestoHoras; g != nil && !g.desde.IsZero() {
		return true
	}
	return (p.mes != nil && p.mes.arr != nil) || (p.cuerpoHorario != nil && p.cuerpoHorario.arr != nil)
}
