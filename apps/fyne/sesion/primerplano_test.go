// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// TestLaVidaDeLaAppLlegaATodos: Fyne tiene UN receptor por app para volver y para irse
// al fondo. La barra de la suite y Cast se apuntan los dos: tienen que enterarse los
// dos, cada uno de lo suyo, en el orden en que llegaron.
//
// VISTO EN ROJO con `engancharVida` apuntando directamente al último que se apunta
// (lo que hacía la barra con `SetOnEnteredForeground`): el primero no se entera.
func TestLaVidaDeLaAppLlegaATodos(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	s := Abrir(a, "sytue.eu")
	var orden []string
	s.AlVolver(func() { orden = append(orden, "barra") })
	s.AlVolver(func() { orden = append(orden, "cast") })
	s.AlFondo(func() { orden = append(orden, "pausa") })
	s.AlVolver(nil) // no rompe nada

	lc, ok := a.Lifecycle().(interface {
		OnEnteredForeground() func()
		OnExitedForeground() func()
	})
	if !ok {
		t.Fatal("el ciclo de vida de Fyne ya no enseña sus receptores")
	}
	lc.OnExitedForeground()()
	lc.OnEnteredForeground()()
	if got := len(orden); got != 3 || orden[0] != "pausa" || orden[1] != "barra" || orden[2] != "cast" {
		t.Errorf("al irse y volver se avisó a %v; se esperaba [pausa barra cast]", orden)
	}
}

// TestVigilarAjustesPausaEnFondoYVuelveAlRegresar fija que en iOS (pausaEnFondo) el
// vigilante de ajustes deja de sondear el App Group mientras la app está en segundo
// plano (evitando cerrojos 0xdead10cc y tormentas de SetTheme) y se pone al día nada
// más volver al primer plano.
func TestVigilarAjustesPausaEnFondoYVuelveAlRegresar(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	s := Abrir(a, "sytue.eu")
	s.mu.Lock()
	s.pausaEnFondo = true
	desde := s.visto
	s.mu.Unlock()

	ctx, parar := context.WithCancel(context.Background())
	defer parar()

	s.repartir(false) // la app pasa al fondo
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		s.vigilarAjustes(ctx, 5*time.Millisecond, desde)
	}()

	if err := ajustes.Cambiar(func(aj *ajustes.Ajustes) { aj.Tema = "oscuro" }); err != nil {
		t.Fatal(err)
	}
	time.Sleep(35 * time.Millisecond)
	if got := s.Estado().Tema; got == "oscuro" {
		t.Fatalf("el vigilante aplicó un cambio estando en segundo plano: Tema = %q", got)
	}

	s.repartir(true) // vuelve al primer plano: despierta y aplica enseguida
	plazo := time.Now().Add(2 * time.Second)
	for s.Estado().Tema != "oscuro" && time.Now().Before(plazo) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := s.Estado().Tema; got != "oscuro" {
		t.Fatalf("al volver al primer plano Tema = %q, quiero oscuro", got)
	}

	parar()
	select {
	case <-hecho:
	case <-time.After(plazoCuelgue):
		t.Fatal("vigilarAjustes no paró al cancelar ctx")
	}
}
