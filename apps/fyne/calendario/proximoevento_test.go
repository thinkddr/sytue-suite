// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestSiguienteEventoHoyFiltraYOrdenaComoLaWeb verifica que se descartan eventos
// rechazados, de todo el día, pasados y de otros días, y se elige el más cercano de hoy.
func TestSiguienteEventoHoyFiltraYOrdenaComoLaWeb(t *testing.T) {
	ahora := time.Date(2026, 9, 22, 10, 0, 0, 0, time.UTC)
	pasado := ocurrencia("pasado", "Pasado", ahora.Add(-2*time.Hour), ahora.Add(-time.Hour), false)
	todoDia := ocurrencia("dia", "Festivo", time.Date(2026, 9, 22, 0, 0, 0, 0, time.UTC), time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC), true)
	rechazado := ocurrencia("rec", "Rechazado", ahora.Add(10*time.Minute), ahora.Add(40*time.Minute), false)
	rechazado.Rechazada = true
	manana := ocurrencia("man", "Mañana", ahora.Add(24*time.Hour), ahora.Add(25*time.Hour), false)
	tarde := ocurrencia("tarde", "Revisión", ahora.Add(3*time.Hour), ahora.Add(4*time.Hour), false)
	proximo := ocurrencia("prox", "Daily", ahora.Add(20*time.Minute), ahora.Add(50*time.Minute), false)

	got := siguienteEventoHoy([]Ocurrencia{pasado, todoDia, rechazado, manana, tarde, proximo}, ahora, time.UTC)
	if got == nil || got.ocurrencia.Event.ID != "prox" {
		t.Fatalf("siguienteEventoHoy = %+v; esperaba prox", got)
	}
	if got.enCurso || got.enMin != 20 {
		t.Errorf("enCurso=%v enMin=%d; esperaba false y 20", got.enCurso, got.enMin)
	}

	// Un evento que ya empezó y todavía no terminó sale en curso antes que el posterior.
	enCurso := ocurrencia("ya", "Standup", ahora.Add(-15*time.Minute), ahora.Add(15*time.Minute), false)
	got = siguienteEventoHoy([]Ocurrencia{proximo, enCurso}, ahora, time.UTC)
	if got == nil || got.ocurrencia.Event.ID != "ya" || !got.enCurso {
		t.Fatalf("con evento en curso devolvió %+v; esperaba ya con enCurso=true", got)
	}
}

// TestProximoEventoHoyEnElLateralYAbrirOUnirse comprueba que la tarjeta aparece bajo
// el MiniMes en el menú, pinta el estado en curso/en minutos, dispara abrir y unirse,
// y conserva la caché del menú cuando nada cambia.
func TestProximoEventoHoyEnElLateralYAbrirOUnirse(t *testing.T) {
	ahora := time.Date(2026, 9, 22, 10, 0, 0, 0, time.UTC)
	ev := ocurrencia("meet", "Demo cliente", ahora.Add(-5*time.Minute), ahora.Add(25*time.Minute), false)
	ev.Event.Location = "Sala Sur"
	ev.Event.ConferenceURL = "https://rooms.sytue.eu/r/demo"

	var abiertoID, enlace string
	p := &Pantalla{
		T:             traductor(t),
		Cursor:        ahora,
		Zona:          time.UTC,
		Ahora:         func() time.Time { return ahora },
		Eventos:       []Ocurrencia{ev},
		cajonAbierto:  true,
		AlAbrirEvento: func(o Ocurrencia, _ fyne.CanvasObject) { abiertoID = o.Event.ID },
		AlAbrirEnlace: func(u string) { enlace = u },
	}
	menu := p.menuConservado()
	var tarjeta *ProximoEventoHoy
	var miniVisto, tarjetaTrasMini bool
	recorrer(menu, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *MiniMes:
			miniVisto = true
		case *ProximoEventoHoy:
			tarjeta = x
			tarjetaTrasMini = miniVisto
		}
	})
	if tarjeta == nil {
		t.Fatal("falta ProximoEventoHoy en el menú lateral")
	}
	if !tarjetaTrasMini {
		t.Error("ProximoEventoHoy debe aparecer debajo de MiniMes")
	}
	if !tarjeta.EnCurso {
		t.Error("el evento empezado debería marcar EnCurso")
	}
	r := test.WidgetRenderer(tarjeta).(*proximoEventoRenderer)
	if got, quiero := r.pildora.FillColor, tema.Color("danger", tema.Claro); got != quiero {
		t.Errorf("píldora en curso = %v; esperaba danger (%v)", got, quiero)
	}
	if tarjeta.botonUnirse == nil {
		t.Fatal("falta el botón «Unirse» con ConferenceURL y AlAbrirEnlace")
	}
	test.Tap(tarjeta.botonEvento)
	if abiertoID != "meet" || p.cajonAbierto {
		t.Errorf("abrir evento: id=%q cajonAbierto=%v", abiertoID, p.cajonAbierto)
	}
	test.Tap(tarjeta.botonUnirse)
	if enlace != "https://rooms.sytue.eu/r/demo" {
		t.Errorf("unirse abrió %q", enlace)
	}

	// Sin cambios el menú se conserva; al cambiar el reloj a otro minuto se rehace.
	if mismo := p.menuConservado(); mismo != menu {
		t.Error("menuConservado ha rehecho el menú sin cambios en ProximoEventoHoy")
	}
	p.Ahora = func() time.Time { return ahora.Add(time.Hour) }
	if nuevo := p.menuConservado(); nuevo == menu {
		t.Error("al terminar el evento de hoy el menú debería rehacerse sin la tarjeta")
	}
}

// TestPildoraNavegacionCabecera verifica la píldora unida `[Hoy|‹|›]` y su objetivo táctil.
func TestPildoraNavegacionCabecera(t *testing.T) {
	var hoyPulsado bool
	var deltas []int
	p := &Pantalla{
		T:         traductor(t),
		Cursor:    time.Date(2026, 9, 22, 12, 0, 0, 0, time.UTC),
		Zona:      time.UTC,
		AlIrHoy:   func() { hoyPulsado = true },
		AlNavegar: func(d int) { deltas = append(deltas, d) },
	}
	cab := p.cabecera()
	if len(cab.Izquierda) != 1 {
		t.Fatalf("cab.Izquierda tiene %d elementos; esperaba 1 (la píldora unida)", len(cab.Izquierda))
	}
	pildora, ok := cab.Izquierda[0].(*pildoraNavegacion)
	if !ok {
		t.Fatalf("cab.Izquierda[0] es %T; esperaba *pildoraNavegacion", cab.Izquierda[0])
	}
	if got := pildora.MinSize().Height; got != AltoBotonCabecera {
		t.Errorf("alto en escritorio = %v; esperaba %v", got, AltoBotonCabecera)
	}
	test.Tap(pildora.hoy)
	test.Tap(pildora.antes)
	test.Tap(pildora.despues)
	if !hoyPulsado || len(deltas) != 2 || deltas[0] != -1 || deltas[1] != 1 {
		t.Errorf("acciones de la píldora: hoy=%v deltas=%v", hoyPulsado, deltas)
	}

	defer ui.TactilDePrueba(true)()
	if got := pildora.MinSize().Height; got != ui.SueloTactilBarra {
		t.Errorf("alto táctil = %v; esperaba %v", got, ui.SueloTactilBarra)
	}
}
