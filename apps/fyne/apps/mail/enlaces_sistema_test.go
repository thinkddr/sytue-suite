// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// «Usar Sytue Mail para los enlaces de correo» solo sale donde se puede; abrir los Ajustes no
// cambia nada, y la casilla enseña lo que dice el sistema: si la persona no llega a elegirlo
// en Configuración, sigue sin marcar.
//
// VISTO EN ROJO (24-12-2026) sin mirar EnlacesDeCorreo en filasDe, y marcando la casilla al
// pulsarla.
func TestLosEnlacesDeCorreoSePidenEnAjustes(t *testing.T) {
	t.Cleanup(func() {
		enlacesDeCorreo, pedirEnlacesDeCorreo = escritorio.EnlacesDeCorreo, escritorio.PedirEnlacesDeCorreo
	})
	son, lee, falla := false, escritorio.ErrNoDisponible, error(nil)
	pedidos, loPone := 0, false
	enlacesDeCorreo = func(string) (bool, error) { return son, lee }
	pedirEnlacesDeCorreo = func(string, string) error {
		pedidos++
		son = son || loPone
		return falla
	}
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.verAjustes()
	if b.P.Ajustes.enlaces != nil {
		t.Fatal("se ofrece donde no se puede")
	}
	lee = nil
	b.verAjustes()
	if c := b.P.Ajustes.enlaces; c == nil || c.Marcada || c.Disabled() || pedidos != 0 {
		t.Fatalf("al abrir los Ajustes: casilla %+v, %d peticiones", c, pedidos)
	}
	test.Tap(b.P.Ajustes.enlaces) // Windows: se abre Configuración y aún no se ha elegido
	if c := b.P.Ajustes.enlaces; pedidos != 1 || c.Marcada || c.Disabled() {
		t.Errorf("sin elegirlo: %d peticiones, marcada %v", pedidos, c.Marcada)
	}
	falla = errors.New("no se deja")
	test.Tap(b.P.Ajustes.enlaces)
	if b.P.Ajustes.enlaces.Marcada || len(b.P.Avisos.Avisos()) != 1 {
		t.Errorf("si falla, marcada %v y %d avisos", b.P.Ajustes.enlaces.Marcada, len(b.P.Avisos.Avisos()))
	}
	falla, loPone = nil, true
	test.Tap(b.P.Ajustes.enlaces)
	if c := b.P.Ajustes.enlaces; !c.Marcada || !c.Disabled() {
		t.Errorf("puesta, la casilla queda marcada %v, apagada %v", c.Marcada, c.Disabled())
	}
}
