// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetest "fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

type bancoRetenida struct {
	t  *testing.T
	f  *fuenteRetenida
	ui chan func()
}

func nuevaBancoRetenida(t *testing.T, cfg FuenteRetenidaConfig) *bancoRetenida {
	t.Helper()
	fynetest.NewTempApp(t)
	cfg.Translate = func(k string) string { return k }
	b := &bancoRetenida{t: t, ui: make(chan func(), 4)}
	b.f = &fuenteRetenida{cfg: cfg, raiz: container.NewStack(), dispatch: func(f func()) { b.ui <- f }}
	b.f.pintar()
	return b
}

func (b *bancoRetenida) vacio() *ui.Vacio {
	b.t.Helper()
	v, ok := b.f.raiz.Objects[0].(*ui.Vacio)
	if !ok {
		b.t.Fatalf("la vista enseña %T", b.f.raiz.Objects[0])
	}
	return v
}

// partes son la casilla, el botón de soltar y, si lo hay, el aviso de fallo.
func (b *bancoRetenida) partes() (*ui.Eleccion, *ui.Boton, *ui.Parrafo) {
	b.t.Helper()
	accion, ok := b.vacio().Accion.(*fyne.Container)
	if !ok || len(accion.Objects) < 2 {
		b.t.Fatalf("sin casilla y botón: %#v", b.vacio().Accion)
	}
	casilla := accion.Objects[0].(*ui.Eleccion)
	boton := accion.Objects[1].(*fyne.Container).Objects[0].(*ui.Boton)
	var fallo *ui.Parrafo
	if len(accion.Objects) > 2 {
		fallo = accion.Objects[2].(*ui.Parrafo)
	}
	return casilla, boton, fallo
}

func (b *bancoRetenida) esperar() {
	b.t.Helper()
	select {
	case f := <-b.ui:
		f()
	case <-time.After(5 * time.Second):
		b.t.Fatal("soltar no volvió")
	}
}

// Una fuente que se está construyendo no se puede soltar: lo dice y deja volver a mirar.
//
// VISTO EN ROJO (2026-12-06) tratándola como las demás: «dice "vault.retiredBody
// vault.releaseSignIn"».
func TestFuenteRetenidaConstruyendoseNoOfreceSoltar(t *testing.T) {
	reintentos := 0
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{
		Modo: FuenteConstruyendose, Reintentar: func() { reintentos++ },
		Soltar: func(context.Context) error { t.Fatal("soltó una fuente que se está construyendo"); return nil },
	})
	v := b.vacio()
	if v.Descripcion != "vault.releaseBuilding" {
		t.Fatalf("dice %q", v.Descripcion)
	}
	boton, ok := v.Accion.(*ui.Boton)
	if !ok {
		t.Fatalf("la acción es %T", v.Accion)
	}
	fynetest.Tap(boton)
	if reintentos != 1 {
		t.Fatal("«Reintentar» no vuelve a leer el modo")
	}
}

// Sin Soltar (One, la libreta de Mail) no hay botón de soltar: dice dónde se hace.
//
// VISTO EN ROJO (2026-12-06) sin el caso propio: decía «vault.retiredBody
// vault.releaseSignIn» con la casilla y el botón de soltar como acción.
func TestFuenteRetenidaSinSoltarDiceDonde(t *testing.T) {
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{Modo: "frozen"})
	if v := b.vacio(); v.Descripcion != "vault.releaseElsewhere" {
		t.Fatalf("dice %q", v.Descripcion)
	}
	if _, soltar := b.vacio().Accion.(*fyne.Container); soltar {
		t.Fatal("ofrece soltar aquí")
	}
}

// Y, como dice que se suelta en otra app, deja volver a mirar: quien lo ha hecho allí
// no tiene que cerrar esta del todo para que se entere.
//
// VISTO EN ROJO (2026-12-06): «la acción es <nil>».
func TestFuenteRetenidaSinSoltarDejaVolverAMirar(t *testing.T) {
	reintentos := 0
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{Modo: "frozen", Reintentar: func() { reintentos++ }})
	boton, ok := b.vacio().Accion.(*ui.Boton)
	if !ok {
		t.Fatalf("la acción es %T", b.vacio().Accion)
	}
	fynetest.Tap(boton)
	if reintentos != 1 {
		t.Fatal("«Reintentar» no vuelve a leer el modo")
	}
}

// Soltar pide la casilla antes del botón, manda UNA petición aunque se pulse dos veces
// y, si falla, lo dice y deja intentarlo otra vez.
//
// VISTO EN ROJO (2026-12-06), cada parte con su inversión:
//   - el botón sin esperar a la casilla: «el botón de soltar responde sin la casilla»;
//   - sin lo que frena el segundo clic (el botón inerte mientras tanto y la guarda de
//     soltar; quitar solo la guarda no basta, porque el botón ya está inerte): «2
//     peticiones por dos clics»;
//   - sin apuntar el fallo: «el fallo no se dice o no deja volver a intentarlo».
func TestFuenteRetenidaSoltarPideConfirmarYAvisaDelFallo(t *testing.T) {
	var llamadas atomic.Int32
	respuesta := make(chan error, 2)
	b := nuevaBancoRetenida(t, FuenteRetenidaConfig{Modo: "private", Soltar: func(context.Context) error {
		llamadas.Add(1)
		return <-respuesta
	}})
	if v := b.vacio(); v.Descripcion != "vault.retiredBody vault.releaseSignIn" {
		t.Fatalf("dice %q", v.Descripcion)
	}
	casilla, boton, fallo := b.partes()
	if !boton.Inerte || fallo != nil {
		t.Fatal("el botón de soltar responde sin la casilla")
	}
	b.f.soltar()
	if llamadas.Load() != 0 {
		t.Fatal("soltó sin marcar la casilla")
	}
	fynetest.Tap(casilla)
	if _, boton, _ = b.partes(); boton.Inerte {
		t.Fatal("marcada la casilla, el botón sigue inerte")
	}
	fynetest.Tap(boton)
	// Mientras la petición está en marcha, otro clic no manda otra.
	_, boton, _ = b.partes()
	fynetest.Tap(boton)
	respuesta <- errors.New("sin red")
	b.esperar()
	if n := llamadas.Load(); n != 1 {
		t.Fatalf("%d peticiones por dos clics", n)
	}
	casilla, boton, fallo = b.partes()
	if fallo == nil || fallo.Texto != "vault.releaseFailed" || boton.Inerte || !casilla.Marcada {
		t.Fatal("el fallo no se dice o no deja volver a intentarlo")
	}
	fynetest.Tap(boton)
	respuesta <- nil
	b.esperar()
	if n := llamadas.Load(); n != 2 {
		t.Fatalf("el segundo intento no salió (%d)", n)
	}
}
