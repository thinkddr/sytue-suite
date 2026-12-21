// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestEnElTelefonoLaCabeceraVaEnLaBarraDeLaSuite: montado como en cmd/docus, a 390 el
// armazón no duplica una barra móvil (`SinBarraMovil`) y la propia cabecera compacta de
// 52 px del editor va justo debajo de la barra de la suite, con la cinta y el carril
// ocultos y el dock móvil abajo; en ancho (1280) vuelve todo el cromo de escritorio.
func TestEnElTelefonoLaCabeceraVaEnLaBarraDeLaSuite(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	volver, reintentar := 0, 0
	ctx := &Contexto{
		Tipo: Documento, Zoom: 100, Estado: Listo, Guardado: Limpio, Titulo: "Acta",
		AlRenombrar: func(string) {},
		GuardarYa:   func() { reintentar++ },
		Compartir:   func(fyne.CanvasObject) {},
	}
	m := NuevoMarco(ctx, Genericas(), func() { volver++ })
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	barra, restaurar := ui.BarraSuiteDePrueba(tr, iconos.Docs)
	defer restaurar()
	w := test.NewTempWindow(t, barra.Montar(m.Montado()))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 844))
	fyne.DoAndWait(func() {})
	fyne.DoAndWait(func() {})

	donde := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if !m.arm.SinBarraMovil {
		t.Fatal("el armazón del editor no debe duplicar la barra móvil sobre Cabecera")
	}
	if !m.cabecera.Visible() {
		t.Fatal("a 390 la cabecera compacta del editor debe permanecer visible")
	}
	if y, alto := donde(m.cabecera).Y, m.cabecera.Size().Height; y != ui.AltoBarraSuite() || alto != AltoCabeceraMovil {
		t.Errorf("la cabecera está en y=%v con %v de alto; quiero bajo la suite (%v) con %v",
			y, alto, ui.AltoBarraSuite(), AltoCabeceraMovil)
	}
	if m.cinta.Visible() || m.carril.Visible() || m.estado.Visible() || !m.dock.Visible() {
		t.Errorf("a 390: cinta=%v carril=%v estado=%v dock=%v",
			m.cinta.Visible(), m.carril.Visible(), m.estado.Visible(), m.dock.Visible())
	}
	if m.cabecera.titulo.Texto() != "Acta" {
		t.Fatalf("el título dice %q, quiero Acta", m.cabecera.titulo.Texto())
	}
	test.Tap(m.cabecera.volver)
	if volver != 1 {
		t.Errorf("volver llamado %d veces, quiero 1", volver)
	}
	if m.cabecera.chip.Visible() {
		t.Error("en estado Limpio el chip de guardado debe quedar oculto en la cabecera móvil")
	}
	// Si falla el guardado, aparece el punto de error y reintenta al pulsarlo.
	ctx.Guardado = FalloAlGuardar
	ctx.Refrescar()
	if !m.cabecera.chip.Visible() || !m.cabecera.chip.SoloPunto {
		t.Error("con el guardado fallido la cabecera móvil debe enseñar el punto de error")
	}
	test.Tap(m.cabecera.chip)
	if reintentar != 1 {
		t.Errorf("reintentar llamado %d veces, quiero 1", reintentar)
	}

	w.Resize(fyne.NewSize(1280, 800))
	fyne.DoAndWait(func() {})
	if !m.cabecera.Visible() || m.cabecera.Size().Height != AltoCabecera || !m.cinta.Visible() || !m.carril.Visible() || !m.estado.Visible() || m.dock.Visible() {
		t.Error("en ancho el editor no recupera la cabecera de 48, la cinta, el carril y el estado")
	}
}
