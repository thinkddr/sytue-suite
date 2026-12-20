// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestEnElTelefonoElCanalVaEnLaBarraDeLaSuite: montado como en cmd/rooms, a 390 la barra
// de la app ES la de la suite (arriba del todo y de su alto) con «#equipo», y el
// historial empieza justo debajo: una sola barra y no dos.
func TestEnElTelefonoElCanalVaEnLaBarraDeLaSuite(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	sa, _, w := salaEn(t, servicioConDos(), 1280)
	barra, restaurar := ui.BarraSuiteDePrueba(traductor(t), iconos.Rooms)
	defer restaurar()
	w.SetContent(barra.Montar(sa.P.Objeto()))
	w.Resize(fyne.NewSize(390, 844))
	sa.Arrancar(context.Background())
	fyne.DoAndWait(func() {})
	movil := sa.P.movil
	donde := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if y, alto := donde(movil).Y, movil.Size().Height; y != ui.AltoBarraSuite() || alto != ui.AltoBarraMovil {
		t.Errorf("la barra de la app está en y=%v con %v de alto; quiero bajo la suite (%v) con %v", y, alto, ui.AltoBarraSuite(), ui.AltoBarraMovil)
	}
	if movil.Titulo != "equipo" || movil.AlTitulo == nil {
		t.Errorf("la barra dice %q (AlTitulo=%v); quiero \"equipo\" clicable como en ChatApp.tsx", movil.Titulo, movil.AlTitulo != nil)
	}
	if len(movil.Acciones) != 3 {
		t.Errorf("la barra lleva %d acciones; quiero 3 (resumir, buscar, llamar)", len(movil.Acciones))
	}
	if y := donde(sa.P.Canal.Historial).Y; y != ui.AltoBarraSuite()+ui.AltoBarraMovil {
		t.Errorf("el historial empieza en y=%v; quiero justo bajo la barra móvil (%v)", y, ui.AltoBarraSuite()+ui.AltoBarraMovil)
	}
}
