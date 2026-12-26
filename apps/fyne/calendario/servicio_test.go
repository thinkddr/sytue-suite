// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// servicioMemoria es Calendar con dos calendarios propios y memoria: apunta lo que se
// escribe y contesta como el de verdad a un UID repetido (409).
type servicioMemoria struct {
	mu        sync.Mutex
	instancia string            // el JSON de /instances de «mio»
	eventos   map[string]string // GET /events/{id}
	uids      map[string]bool
	falla     string // un UID que no se puede guardar (500)
	pedidas   []string
	hechas    []string
	cuerpos   []map[string]any
}

func (s *servicioMemoria) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ruta := r.Method + " " + r.URL.Path
	if r.Method == http.MethodGet {
		s.pedidas = append(s.pedidas, ruta+"?"+r.URL.RawQuery)
		id := strings.TrimPrefix(r.URL.Path, "/api/v1/events/")
		switch {
		case ruta == "GET /api/v1/calendars":
			_, _ = io.WriteString(w, `{"calendars":[{"id":"mio","display_name":"Personal","color":"#1e50a8","is_default":true},{"id":"eq","display_name":"Equipo","color":"#0f766e"}]}`)
		case ruta == "GET /api/v1/calendars/mio/instances":
			_, _ = io.WriteString(w, `{"instances":[`+s.instancia+`]}`)
		case s.eventos[id] != "":
			_, _ = io.WriteString(w, s.eventos[id])
		default:
			_, _ = io.WriteString(w, `{}`)
		}
		return
	}
	var c map[string]any
	datos, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(datos, &c)
	uid, _ := c["uid"].(string)
	if uid != "" && uid == s.falla {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if uid != "" && s.uids[uid] {
		w.WriteHeader(http.StatusConflict)
		return
	}
	if uid != "" {
		if s.uids == nil {
			s.uids = map[string]bool{}
		}
		s.uids[uid] = true
	}
	s.hechas, s.cuerpos = append(s.hechas, ruta), append(s.cuerpos, c)
	_, _ = fmt.Fprintf(w, `{"id":"nuevo%d"}`, len(s.hechas))
}

func (s *servicioMemoria) escrito() ([]string, []map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.hechas), slices.Clone(s.cuerpos)
}

// almacenMemoria es el almacén por persona, en memoria.
type almacenMemoria map[string]string

func (a almacenMemoria) Leer(k string) string { return a[k] }
func (a almacenMemoria) Poner(k, v string)    { a[k] = v }

// eventoJSON es una instancia de «mio».
func eventoJSON(id, titulo, ini, fin, extra string) string {
	return fmt.Sprintf(`{"event":{"id":%q,"uid":"u-%s","summary":%q,"dtstart":%q,"dtend":%q%s},"start":%q,"end":%q}`, id, id, titulo, ini, fin, extra, ini, fin)
}

// appConAlmacen es la App en su ventana con el almacén de quien entra. Al acabar, y ya sin
// ventana que repinte, repone los ajustes de fecha, que son del proceso: con la semana en
// domingo caía TestInicioSemana (semilla 1797975830886652265).
func appConAlmacen(t *testing.T, s http.Handler, m almacenMemoria) (*App, fyne.Window) {
	t.Helper()
	t.Cleanup(func() { ajustarFechas(AjustesPorDefecto()) })
	a, w := appConVentana(t, s)
	a.Almacen = m
	a.Arrancar()
	return a, w
}

// hiloAparte hace el trabajo de red en otras rutinas y lo de la interfaz en esta, como la
// app de verdad: importar avisa desde varias a la vez. La función que devuelve atiende la
// interfaz hasta que se cumpla la condición.
func hiloAparte(t *testing.T, a *App) (hasta func(func() bool)) {
	t.Helper()
	cola := make(chan func(), 256)
	a.lanzar = func(f func(context.Context)) bool { go f(a.vida); return true }
	a.enUI = func(f func()) { cola <- f }
	return func(vale func() bool) {
		t.Helper()
		tope := time.After(10 * time.Second)
		for !vale() {
			select {
			case f := <-cola:
				f()
			case <-tope:
				t.Fatal("no ha llegado")
			}
		}
	}
}

// boton es el botón de ese rótulo (o nombre accesible) en lo que haya encima, o en la
// ventana.
func boton(t *testing.T, w fyne.Window, rotulo string) *ui.Boton {
	t.Helper()
	var out *ui.Boton
	mira := func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.Boton); ok && out == nil && (b.Texto == rotulo || b.Rotulo == rotulo) {
			out = b
		}
	}
	enCapas(w.Canvas(), mira)
	if out == nil {
		recorrer(w.Content(), mira)
	}
	if out == nil {
		t.Fatalf("no está el botón %q", rotulo)
	}
	return out
}

// entradaEncima es el campo enfocado.
func entradaEncima(t *testing.T, w fyne.Window) *ui.Entrada {
	t.Helper()
	e, ok := w.Canvas().Focused().(*ui.Entrada)
	if !ok {
		t.Fatalf("el foco está en %T y no en un campo", w.Canvas().Focused())
	}
	return e
}

func utc(texto string) time.Time {
	t, err := time.Parse(time.RFC3339, texto)
	if err != nil {
		panic(err)
	}
	return t
}
