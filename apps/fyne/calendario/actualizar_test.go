// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// servicioVivo es Sytue Calendar cambiando desde otro sitio: lo que se le ponga a
// `eventos` y `compartidos` es lo que contesta desde entonces.
type servicioVivo struct {
	mu          sync.Mutex
	eventos     []string // «título fecha», en «mio»
	compartidos []string
	roto        bool
	peticiones  int
}

func (s *servicioVivo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.peticiones++
	roto, eventos, compartidos := s.roto, slices.Clone(s.eventos), slices.Clone(s.compartidos)
	s.mu.Unlock()
	if roto {
		http.Error(w, `{}`, http.StatusServiceUnavailable)
		return
	}
	switch r.URL.Path {
	case "/api/v1/calendars":
		_, _ = io.WriteString(w, `{"calendars":[{"id":"mio","display_name":"Personal","is_default":true}]}`)
	case "/api/v1/calendars/shared-with-me":
		var cs []string
		for _, c := range compartidos {
			cs = append(cs, fmt.Sprintf(`{"id":%q,"display_name":%q,"permission":"writer"}`, c, c))
		}
		_, _ = fmt.Fprintf(w, `{"calendars":[%s]}`, strings.Join(cs, ","))
	case "/api/v1/calendars/mio/instances":
		var es []string
		for i, e := range eventos {
			titulo, dia, _ := strings.Cut(e, " ")
			es = append(es, fmt.Sprintf(`{"event":{"id":"e%d","summary":%q},"start":"%sT08:00:00Z","end":"%sT09:00:00Z"}`, i, titulo, dia, dia))
		}
		_, _ = fmt.Fprintf(w, `{"instances":[%s]}`, strings.Join(es, ","))
	case "/api/v1/invitations":
		_, _ = io.WriteString(w, `{"invitations":[]}`)
	default:
		_, _ = io.WriteString(w, `{"instances":[]}`)
	}
}

func (s *servicioVivo) poner(f func(*servicioVivo)) { s.mu.Lock(); f(s); s.mu.Unlock() }

func (s *servicioVivo) cuantas() int { s.mu.Lock(); defer s.mu.Unlock(); return s.peticiones }

// appViva monta la App en una ventana de `ancho` contra `s`, ya cargada, con las cargas en
// línea. Las esperas de Actualizar quedan en `*esperas`, para soltarlas a mano.
func appViva(t *testing.T, s *servicioVivo, ancho float32) (a *App, w fyne.Window, esperas *[]func()) {
	t.Helper()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	p := &Pantalla{T: traductor(t), Cursor: time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC), Zona: time.UTC, Ventana: ancho}
	p.Ahora = func() time.Time { return p.Cursor }
	a = NuevaApp(p, api.NewCalendars(srv.URL, nil, nil))
	a.lanzar = func(f func(context.Context)) bool { f(a.vida); return true }
	a.enUI = func(f func()) { f() }
	esperas = &[]func(){}
	a.esperar = func(_ time.Duration, f func()) { *esperas = append(*esperas, f) }
	w = test.NewWindow(a.Objeto())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ancho, 844))
	a.Arrancar()
	return a, w, esperas
}

func titulosDe(a *App) string {
	ts := make([]string, 0, len(a.P.Eventos))
	for _, o := range a.P.Eventos {
		ts = append(ts, o.Event.Summary)
	}
	return strings.Join(ts, ",")
}

// repintado dice si se ha pintado desde la última vez que se preguntó: pintar pone
// `diaPintado`.
func repintado(a *App) bool {
	si := !a.diaPintado.IsZero()
	a.diaPintado = time.Time{}
	return si
}

// TestLoDeOtroAparatoSaleSolo: un evento creado en otro sitio, y un calendario recién
// compartido, salen al actualizar sin pasar por «cargando» ni atenuar la rejilla, y lo que
// la persona apagó sigue apagado. Si no ha cambiado nada, ni se repinta. VISTO EN ROJO con
// `a.Recargar()` en vez de la lectura por detrás (pasa por EstadoCargando) y sin la
// comparación de `conservar` (repinta sin cambios).
func TestLoDeOtroAparatoSaleSolo(t *testing.T) {
	for _, ancho := range []float32{390, 1280} {
		s := &servicioVivo{eventos: []string{"Comité 2026-09-10"}, compartidos: []string{"viejo"}}
		a, _, _ := appViva(t, s, ancho)
		a.P.AlConmutarCalendario("viejo")
		repintado(a)

		var estados []Estado
		s.poner(func(s *servicioVivo) {
			s.eventos = append(s.eventos, "Dentista 2026-09-11")
			s.compartidos = append(s.compartidos, "nuevo")
		})
		a.lanzar = func(f func(context.Context)) bool {
			estados = append(estados, a.P.Estado)
			f(a.vida)
			return true
		}
		a.Actualizar()
		if got := titulosDe(a); got != "Comité,Dentista" {
			t.Fatalf("a %v se ven %q", ancho, got)
		}
		if len(estados) == 0 || slices.Contains(estados, ui.EstadoCargando) || a.P.Recargando || a.cargandoEv {
			t.Errorf("a %v, leyendo por detrás la pantalla pasó por %v", ancho, estados)
		}
		if !a.P.Visibles["nuevo"] || a.P.Visibles["viejo"] || len(a.P.Compartidos) != 2 {
			t.Errorf("a %v, visibles %v con %d compartidos", ancho, a.P.Visibles, len(a.P.Compartidos))
		}
		if !repintado(a) {
			t.Errorf("a %v no se repintó con un evento nuevo", ancho)
		}
		a.Actualizar()
		if repintado(a) {
			t.Errorf("a %v se repintó sin que cambiara nada", ancho)
		}
		s.poner(func(s *servicioVivo) { s.eventos = s.eventos[1:] })
		a.Actualizar()
		if got := titulosDe(a); got != "Dentista" {
			t.Errorf("a %v, borrado en otro sitio, se ven %q", ancho, got)
		}
	}
}

// TestActualizarNoLeQuitaElAsaAlDedo: con la hoja a medio llevar a otra vista, un cambio
// espera a que se suelte; la hoja sigue siendo la misma y el cambio de vista llega a su
// sitio. Igual con un evento que se está guardando. VISTO EN ROJO sin `enGesto` en
// `ocupada` (la hoja se rehace en mitad del gesto y el asa se queda sin dedo) y sin
// `moviendo` (vuelve la hora de antes).
func TestActualizarNoLeQuitaElAsaAlDedo(t *testing.T) {
	s := &servicioVivo{eventos: []string{"Comité 2026-09-10"}}
	a, w, esperas := appViva(t, s, 390)
	m := arrastrarAsa(t, w, -60, 60*time.Millisecond, false)
	s.poner(func(s *servicioVivo) { s.eventos = append(s.eventos, "Dentista 2026-09-11") })
	antes := s.cuantas()
	a.Actualizar()
	a.Actualizar()
	if mesDe(t, w.Content()) != m || titulosDe(a) != "Comité" || s.cuantas() != antes {
		t.Fatalf("con el dedo en el asa se puso al día (%q, %d peticiones)", titulosDe(a), s.cuantas()-antes)
	}
	if len(*esperas) != 1 {
		t.Fatalf("dos señales dejan %d esperas y es una", len(*esperas))
	}
	m.asa.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -90)})
	m.asa.DragEnd()
	if a.P.Vista == VistaMes {
		t.Fatal("soltar el asa no cambió de vista")
	}
	(*esperas)[0]()
	if got := titulosDe(a); got != "Comité,Dentista" {
		t.Errorf("al soltar se ven %q", got)
	}

	a.moviendo = 1
	antes = s.cuantas()
	a.Actualizar()
	if s.cuantas() != antes || len(*esperas) != 2 {
		t.Errorf("con un evento guardándose hizo %d peticiones", s.cuantas()-antes)
	}
}

// TestLoLeidoDeAntesNoPisa: si mientras se leía por detrás la persona cambia de mes, esa
// respuesta es de otro rango: se tira y se vuelve a leer. VISTO EN ROJO sin comparar
// `secEv`.
func TestLoLeidoDeAntesNoPisa(t *testing.T) {
	s := &servicioVivo{eventos: []string{"Comité 2026-09-10"}}
	a, _, esperas := appViva(t, s, 1280)
	a.enUI = func(f func()) {
		a.enUI = func(f func()) { f() }
		a.P.AlNavegar(1) // lo leído ya ha llegado, y se cambia de mes antes de ponerlo
		f()
	}
	a.Actualizar()
	desde, hasta := a.P.rango()
	if a.clave != claveRango(desde, hasta) || len(*esperas) != 1 {
		t.Errorf("quedó el rango %s con %d esperas", a.clave, len(*esperas))
	}
}

// TestUnFalloPorDetrasNoSeVe: sin servicio, lo que había se queda y no sale un error; y si
// lo que había era un error, la primera lectura que sale bien lo quita. VISTO EN ROJO con
// `a.fallar` en Actualizar.
func TestUnFalloPorDetrasNoSeVe(t *testing.T) {
	s := &servicioVivo{eventos: []string{"Comité 2026-09-10"}}
	a, _, _ := appViva(t, s, 1280)
	s.poner(func(s *servicioVivo) { s.roto = true })
	a.Actualizar()
	if a.P.Estado != ui.EstadoExito || titulosDe(a) != "Comité" {
		t.Errorf("un fallo por detrás dejó el estado %d con %q", a.P.Estado, titulosDe(a))
	}
	a.Recargar()
	if a.P.Estado != ui.EstadoError {
		t.Fatalf("la recarga de siempre sin servicio deja el estado %d", a.P.Estado)
	}
	s.poner(func(s *servicioVivo) { s.roto = false })
	a.Actualizar()
	if a.P.Estado != ui.EstadoExito || titulosDe(a) != "Comité" {
		t.Errorf("al volver el servicio: estado %d con %q", a.P.Estado, titulosDe(a))
	}
}

// TestPonerseAlDiaNoMueveLoQueSeLee: la agenda del teléfono, desplazada, se queda donde
// estaba cuando llega un evento. VISTO EN ROJO con `a.pintar()` en vez de
// `repintarEnSuSitio` (vuelve a 0).
func TestPonerseAlDiaNoMueveLoQueSeLee(t *testing.T) {
	s := &servicioVivo{}
	for d := 21; d <= 30; d++ {
		s.eventos = append(s.eventos, fmt.Sprintf("A 2026-09-%02d", d), fmt.Sprintf("B 2026-09-%02d", d), fmt.Sprintf("C 2026-09-%02d", d))
	}
	a, _, _ := appViva(t, s, 390)
	a.P.AlCambiarVista(VistaAgenda)
	a.P.agendaDesplaz.ScrollToOffset(fyne.NewPos(0, 300))
	if y := a.P.agendaDesplaz.Offset.Y; y != 300 {
		t.Fatalf("la agenda no llega a desplazarse: %v", y)
	}
	s.poner(func(s *servicioVivo) { s.eventos = append(s.eventos, "Dentista 2026-09-30") })
	vieja := a.P.agendaDesplaz
	a.Actualizar()
	if a.P.agendaDesplaz == vieja {
		t.Fatal("la agenda no se rehízo con el evento nuevo")
	}
	if y := a.P.agendaDesplaz.Offset.Y; y != 300 {
		t.Errorf("al ponerse al día, la agenda saltó de 300 a %v", y)
	}
}

// TestActualizarSiHaceMiraLaEdad: volver a la app con lo de hace un momento no pide nada, y
// fuera de la vista tampoco se pide por viejo que sea. VISTO EN ROJO sin mirar `Oculta`.
func TestActualizarSiHaceMiraLaEdad(t *testing.T) {
	s := &servicioVivo{}
	a, _, _ := appViva(t, s, 1280)
	antes := s.cuantas()
	a.ActualizarSiHace(DatosAlVolver)
	if s.cuantas() != antes {
		t.Error("recién cargada, volver a la app pidió otra vez")
	}
	a.leido = time.Now().Add(-2 * DatosAlVolver)
	a.Oculta = func() bool { return true }
	a.ActualizarSiHace(DatosAlVolver)
	if s.cuantas() != antes {
		t.Error("en segundo plano pidió datos")
	}
	a.Oculta = func() bool { return false }
	a.ActualizarSiHace(DatosAlVolver)
	if s.cuantas() == antes {
		t.Error("con datos de hace dos minutos, volver a la app no pidió nada")
	}
}
