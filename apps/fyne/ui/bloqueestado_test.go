// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !edicionlocal

package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCaducaEnEsElDeLaWeb: los mismos casos que `expiryAt` (packages/shell/src/estado.test.ts).
func TestCaducaEnEsElDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../sesion/testdata/estado.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Caducar []struct {
			Plazo, Ahora string
			Hasta        *string
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Caducar) == 0 {
		t.Fatal(err, len(v.Caducar))
	}
	leer := func(s string) time.Time {
		d, err := time.ParseInLocation("2006-01-02T15:04", s, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, c := range v.Caducar {
		plazo := Caducidad(-1)
		for i, k := range clavesCaducidad {
			if k == c.Plazo {
				plazo = Caducidad(i)
			}
		}
		var quiero time.Time
		if c.Hasta != nil {
			quiero = leer(*c.Hasta)
		}
		if got := CaducaEn(plazo, leer(c.Ahora)); !got.Equal(quiero) {
			t.Errorf("%s desde %s caduca %v; quiero %v", c.Plazo, c.Ahora, got, quiero)
		}
	}
}

// TestElBloqueDeEstado: arranca con el margen de los demás textos del menú (`px-3`), corta
// en 100 letras, no pisa lo que se está escribiendo y conserva lo escrito con un fallo.
// VISTO EN ROJO (2026-12-20) el margen, con `tema.Espacio(2)`.
func TestElBloqueDeEstado(t *testing.T) {
	var texto string
	var plazo Caducidad
	b := NuevoBloqueEstado(traductorEs(t), "", func(s string, c Caducidad) { texto, plazo = s, c })
	r := test.WidgetRenderer(b)
	r.Layout(fyne.NewSize(280, r.MinSize().Height))
	if x := b.columna.Position().X; x != tema.Espacio(3) {
		t.Errorf("la columna del estado arranca en %v; quiero %v (px-3)", x, tema.Espacio(3))
	}
	if b.quitar.Visible() {
		t.Error("sin mensaje se ofrece quitarlo")
	}
	b.Caja().PonerTexto(strings.Repeat("ñ", 150))
	if n := len([]rune(b.Caja().Texto())); n != 100 {
		t.Errorf("caben %d letras", n)
	}
	b.Caja().PonerTexto(" De feria ")
	b.Poner("De viaje") // llega un latido con lo que se puso en otra app
	if b.Caja().Texto() != " De feria " || !b.quitar.Visible() {
		t.Errorf("el latido pisa lo escrito: %q", b.Caja().Texto())
	}
	b.Plazo().Elegida = int(CaducaHoy)
	b.Caja().TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if texto != "De feria" || plazo != CaducaHoy {
		t.Errorf("Intro guarda %q con %v", texto, plazo)
	}
	alto := b.MinSize().Height
	b.PonerFallo("No se ha podido")
	if b.Caja().Texto() != " De feria " || b.MinSize().Height <= alto {
		t.Error("el fallo no se dice o se lleva lo escrito")
	}
	b.quitar.Tapped(nil)
	if texto != "" || plazo != NoCaduca {
		t.Errorf("«Quitar» guarda %q con %v", texto, plazo)
	}
}

// hubDeEstados es el /presence del Hub: guarda lo último que se le manda.
type hubDeEstados struct {
	mu   sync.Mutex
	puso api.Presencia
	cae  bool
}

func (h *hubDeEstados) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.cae {
		w.WriteHeader(http.StatusBadRequest) // un 503 se reintenta
		return
	}
	if r.Method == http.MethodPut {
		var p struct{ State, Status string }
		cuerpo, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(cuerpo, &p)
		h.puso = api.Presencia{Estado: api.EstadoPresencia(p.State), Mensaje: p.Status}
		_, _ = w.Write([]byte(`{"heartbeat_seconds":22}`))
		return
	}
	_, _ = w.Write([]byte(`{"presence":[]}`))
}

func (h *hubDeEstados) ultimo() (string, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return string(h.puso.Estado), h.puso.Mensaje
}

// TestElMenuDeCuentaPoneElEstado: la fila despliega el formulario; guardar lo publica, lo
// enseña con su hora y pliega; cambiar de presencia no lo quita —lo borraba en cada
// cambio—; y si el Hub no contesta, lo escrito sigue en su sitio y se dice.
//
// VISTO EN ROJO (2026-12-22) publicando la presencia sin el mensaje, como antes.
func TestElMenuDeCuentaPoneElEstado(t *testing.T) {
	hub := &hubDeEstados{}
	srv := httptest.NewServer(hub)
	t.Cleanup(srv.Close)
	s := suiteConSesionEn(t, "sytue.invalid")
	s.Hub = api.NewHub(srv.URL, s.Sesion, nil)
	c := nuevaCuentaBarra(traductorEs(t), s)
	s.AlCambiar(c.cambio)
	w := test.NewWindow(container.NewVBox(c.boton))
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(900, 1200))
	c.abrir()

	esperar := func(que string, listo func() bool) {
		t.Helper()
		for range 200 {
			ya := false
			fyne.DoAndWait(func() { ya = listo() })
			if ya {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("no llega: %s", que)
	}
	puesto := func(estado, mensaje string) func() bool {
		return func() bool {
			e, m := hub.ultimo()
			return e == estado && m == mensaje && s.Estado().Mensaje == mensaje
		}
	}
	dentro := func(o fyne.CanvasObject) bool {
		for _, e := range c.menu.Elementos {
			if e == o {
				return true
			}
		}
		return false
	}
	if c.filaEstado.Texto != "Estado personalizado" || dentro(c.bloqueEstado) {
		t.Fatalf("de entrada dice %q y desplegado %v", c.filaEstado.Texto, dentro(c.bloqueEstado))
	}
	alto := c.menu.Size().Height
	c.filaEstado.Tapped(nil)
	if !dentro(c.bloqueEstado) || c.menu.Size().Height <= alto {
		t.Fatal("la fila no despliega el formulario")
	}

	hub.mu.Lock()
	hub.cae = true
	hub.mu.Unlock()
	c.bloqueEstado.Caja().PonerTexto("De feria")
	c.bloqueEstado.Plazo().Elegida = int(Caduca1h)
	c.bloqueEstado.guardar()
	esperar("el fallo", func() bool { return c.bloqueEstado.fallo.Visible() })
	if !dentro(c.bloqueEstado) || c.bloqueEstado.Caja().Texto() != "De feria" || s.Estado().Mensaje != "" {
		t.Fatal("con el fallo se pierde lo escrito")
	}

	hub.mu.Lock()
	hub.cae = false
	hub.mu.Unlock()
	c.bloqueEstado.guardar()
	esperar("el mensaje", puesto("online", "De feria"))
	esperar("el plegado", func() bool { return !dentro(c.bloqueEstado) })
	if c.filaEstado.Texto != "De feria" || s.Estado().MensajeCaduca.IsZero() {
		t.Errorf("la fila dice %q, hasta %v", c.filaEstado.Texto, s.Estado().MensajeCaduca)
	}
	c.elegirPresencia(api.NoMolestar)
	esperar("la presencia con su mensaje", puesto("busy", "De feria"))
	c.bloqueEstado.quitar.Tapped(nil)
	esperar("el vacío", puesto("busy", ""))
}

// TestCapturasDelEstado retrata, con SYTUE_CAPTURAS, el menú de cuenta con el formulario
// del mensaje abierto. Mirado el 2026-12-22.
func TestCapturasDelEstado(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir("") })
	for _, modo := range []string{"claro", "oscuro"} {
		for _, tam := range []fyne.Size{fyne.NewSize(390, 844), fyne.NewSize(1280, 900)} {
			s := suiteConSesionEn(t, "sytue.invalid")
			tema.Elegir(modo) // detrás: abrir la sesión pone el tema de sus ajustes
			v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			c := nuevaCuentaBarra(traductorEs(t), s)
			w := test.NewTempWindow(t, container.NewStack(canvas.NewRectangle(tema.Color("bg", v)),
				container.NewVBox(container.NewHBox(layout.NewSpacer(), c.boton))))
			w.SetPadded(false)
			w.Resize(tam)
			c.abrir()
			esperarReloj(300 * time.Millisecond)
			nombre := func(que string) string { return fmt.Sprintf("estado-%s-%s-%g.png", que, modo, tam.Width) }
			guardarEn(t, dir, nombre("plegado"), w.Canvas().Capture())
			c.filaEstado.Tapped(nil)
			c.bloqueEstado.Caja().PonerTexto("En la feria de Valencia hasta el jueves, contesto por la tarde")
			c.bloqueEstado.PonerFallo(traductorEs(t).T("account.presenceFailed", nil))
			c.menu.Reemplazar(c.contenido()...)
			esperarReloj(200 * time.Millisecond)
			guardarEn(t, dir, nombre("abierto"), w.Canvas().Capture())
			c.menu.Cerrar()
		}
	}
}
