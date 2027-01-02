// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestElClicDerechoDeLaTarjetaAbreSuMenu: como `onContextMenu` en las teselas de
// `FileGrid`, el clic derecho (o mantener pulsado) abre el menú del «⋯» de esa tarjeta
// sin abrirla, aunque la esquina aún no se vea. Sin menú, nada.
//
// VISTO EN ROJO (2026-11-08): sin `TappedSecondary`, la tarjeta no atiende el clic
// derecho.
func TestElClicDerechoDeLaTarjetaAbreSuMenu(t *testing.T) {
	tj := NuevaTarjetaDrive("playa.jpg", "jpg", false)
	var abierta, menus int
	var colgado fyne.CanvasObject
	tj.AlAbrir = func() { abierta++ }
	tj.AlMenu = func(d fyne.CanvasObject) { menus++; colgado = d }
	w := test.NewWindow(tj)
	defer w.Close()
	tam := MedidaTarjetaDrive(200)
	w.Resize(tam)
	tj.Resize(tam)

	var obj fyne.CanvasObject = tj
	sec, ok := obj.(fyne.SecondaryTappable)
	if !ok {
		t.Fatal("la tarjeta no responde al clic derecho")
	}
	test.TapSecondary(sec)
	if menus != 1 || abierta != 0 {
		t.Fatalf("el clic derecho abre %d menús y %d tarjetas; quiero 1 y 0", menus, abierta)
	}
	if o, _ := cajaMasTarjeta(tj.Size()); colgado == nil || colgado.Position() != o {
		t.Errorf("el menú no cuelga del «⋯»: %v", colgado)
	}

	sin := NuevaTarjetaDrive("viejo.jpg", "jpg", false)
	sin.AlAbrir = func() { abierta++ }
	w2 := test.NewWindow(sin)
	defer w2.Close()
	w2.Resize(tam)
	if sec, ok := any(sin).(fyne.SecondaryTappable); ok {
		test.TapSecondary(sec)
	}
	if abierta != 0 {
		t.Error("sin menú, el clic derecho abre la tarjeta")
	}
}

// TestElClicDerechoDeLaFilaPlanaAbreSuMenu: el clic derecho dispara el «⋯» de la fila y no
// otro botón. Una fila sin «⋯» (las de «Compartido conmigo») no hace nada.
//
// VISTO EN ROJO (2026-11-08): sin `TappedSecondary` ni `BotonFila.Menu`, el clic
// derecho no abre nada.
func TestElClicDerechoDeLaFilaPlanaAbreSuMenu(t *testing.T) {
	for _, conMenu := range []bool{true, false} {
		var menu, otro int
		f := NuevaFilaPlana("plano.pdf")
		f.Botones = []BotonFila{{Cuerpo: glifoDescargar, Tinta: "text-muted", AlPulsar: func(fyne.CanvasObject) { otro++ }}}
		quiero := 0
		if conMenu {
			f.Botones = append(f.Botones, BotonFila{Cuerpo: glifoMas, Tinta: "text-muted", Menu: true, AlPulsar: func(fyne.CanvasObject) { menu++ }})
			quiero = 1
		}
		w := test.NewWindow(f)
		w.Resize(fyne.NewSize(800, f.MinSize().Height))
		test.TapSecondary(f)
		w.Close()
		if menu != quiero || otro != 0 {
			t.Errorf("con menú %v: el clic derecho abre %d menús y pulsa otro botón %d veces", conMenu, menu, otro)
		}
	}
}
