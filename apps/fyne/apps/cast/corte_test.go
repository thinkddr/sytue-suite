// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"bytes"
	"context"
	"errors"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// fuenteConCortes es el WebM de la prueba por una red que se cae: con `sinRed`, leer falla.
type fuenteConCortes struct {
	*bytes.Reader
	sinRed *atomic.Bool
}

func (f fuenteConCortes) Read(p []byte) (int, error) {
	if f.sinRed.Load() {
		return 0, errors.New("se ha cortado")
	}
	return f.Reader.Read(p[:min(len(p), 2048)]) // a sorbos: que no quepa entero en un búfer
}
func (fuenteConCortes) Close() error { return nil }

// verConCortes abre «v01» y devuelve la espera pedida para el siguiente intento.
func verConCortes(t *testing.T, sinRed *atomic.Bool) (a *App, vaciar func(string, func() bool), espera *func()) {
	t.Helper()
	a, _ = appDePrueba(t, servicioCompleto(), true)
	vaciar = colaDeInterfaz(t, a)
	datos, err := os.ReadFile(fixtureWebM)
	if err != nil {
		t.Fatal(err)
	}
	a.AbrirMedia = func(context.Context, string) (Fuente, error) {
		return fuenteConCortes{bytes.NewReader(datos), sinRed}, nil
	}
	espera = new(func())
	a.tras = func(d time.Duration, f func()) {
		if d == esperaCorte {
			*espera = f
		}
	}
	a.AbrirVideo("v01")
	vaciar("el reproductor", func() bool { return a.reproductor != nil && a.reproductor.Duracion() > 0 })
	return a, vaciar, espera
}

func leido(a *App) string {
	c, ok := a.visor.aviso.(*fyne.Container)
	if !ok {
		return ""
	}
	for _, o := range c.Objects {
		if p, ok := o.(*ui.Parrafo); ok {
			return p.Texto
		}
	}
	return ""
}

// TestUnCorteNoEsElFinal: si la red se cae a mitad, el vídeo no salta al siguiente ni olvida
// por dónde iba: enseña la rueda, lo vuelve a pedir y sigue sonando desde ahí.
func TestUnCorteNoEsElFinal(t *testing.T) {
	var sinRed atomic.Bool
	a, vaciar, espera := verConCortes(t, &sinRed)
	r := a.reproductor
	a.ver.repetir = true // al acabar de verdad volvería a empezar
	r.Buscar(time.Second)
	r.Reproducir()
	vaciar("que suene", func() bool { return a.ver.sonando && a.ver.va >= time.Second })
	sinRed.Store(true)
	r.Buscar(time.Second) // y desde aquí no llega nada
	vaciar("el corte", func() bool { return a.ver.corte != nil && *espera != nil })

	if got := leido(a); got != a.v.Traduce("player.loading") {
		t.Errorf("cortado se lee %q", got)
	}
	if m := a.visor.Mando; m.Pausado() || m.Posicion() < time.Second || m.Posicion() >= r.Duracion() {
		t.Errorf("los mandos dicen pausa %v en %v de %v", m.Pausado(), m.Posicion(), m.Duracion())
	}
	if a.ver.acabado {
		t.Error("un corte cuenta como haberlo visto entero")
	}
	// Un intento sin red pide otro; con red, sigue.
	otra := *espera
	*espera = nil
	otra()
	vaciar("el segundo intento", func() bool { return *espera != nil })
	sinRed.Store(false)
	(*espera)()
	vaciar("que siga", func() bool { return a.ver.corte == nil && !r.Pausado() })
	if leido(a) != "" || a.visor.Mando != Mando(r) {
		t.Errorf("de vuelta se lee %q", leido(a))
	}
	if p := r.Posicion(); p < time.Second/2 {
		t.Errorf("sigue desde %v y se cortó pasado el segundo 1", p)
	}
	r.Pausar()
}

// TestUnCorteLargoSeDice: tras los intentos se dice que no se puede reproducir, y darle a
// reproducir lo vuelve a intentar, no empieza desde el principio.
func TestUnCorteLargoSeDice(t *testing.T) {
	var sinRed atomic.Bool
	a, vaciar, espera := verConCortes(t, &sinRed)
	r := a.reproductor
	r.Buscar(time.Second)
	r.Reproducir()
	vaciar("que suene", func() bool { return a.ver.sonando && a.ver.va >= time.Second })
	sinRed.Store(true)
	r.Buscar(time.Second)
	vaciar("el corte", func() bool { return a.ver.corte != nil && *espera != nil })
	for !a.ver.corte.rendido {
		f := *espera
		*espera = nil
		f()
		vaciar("otro intento", func() bool { return *espera != nil || a.ver.corte.rendido })
	}
	if a.ver.corte.intentos != intentosCorte || leido(a) != a.v.Traduce("player.error") {
		t.Errorf("tras %d intentos se lee %q", a.ver.corte.intentos, leido(a))
	}
	sinRed.Store(false)
	a.tecla(&fyne.KeyEvent{Name: fyne.KeySpace})
	vaciar("que siga", func() bool { return a.ver.corte == nil && !r.Pausado() })
	if p := r.Posicion(); p < time.Second/2 {
		t.Errorf("reproducir tras el corte empieza en %v", p)
	}
	r.Pausar()
}

// TestLaRuedaMientrasNoLlegaNada: sonando y quieto un segundo, la rueda; al moverse o en
// pausa, no.
func TestLaRuedaMientrasNoLlegaNada(t *testing.T) {
	a, _ := appDePrueba(t, servicioCompleto(), true)
	a.AbrirVideo("v01")
	a.visor.Aviso("", false)
	m := &mandoFijo{pos: time.Second}
	a.mirarCarga(m)
	a.mirarCarga(m)
	if leido(a) != "" {
		t.Error("medio segundo quieto ya enseña la rueda")
	}
	a.mirarCarga(m)
	if leido(a) != a.v.Traduce("player.loading") {
		t.Errorf("un segundo quieto y se lee %q", leido(a))
	}
	m.pos += time.Second
	a.mirarCarga(m)
	if leido(a) != "" {
		t.Error("la rueda sigue con el vídeo en marcha")
	}
	m.pausado = true
	for range 4 {
		a.mirarCarga(m)
	}
	if leido(a) != "" {
		t.Error("en pausa se enseña la rueda")
	}
}

type mandoFijo struct {
	Mando
	pos     time.Duration
	pausado bool
}

func (m *mandoFijo) Posicion() time.Duration { return m.pos }
func (m *mandoFijo) Pausado() bool           { return m.pausado }
