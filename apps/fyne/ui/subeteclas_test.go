// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestLasTeclasSubenSoloSiSePiden: un botón o una carpeta se quedan con las letras que no
// usan salvo que la app diga [DejarSubirTeclas]. Lo de siempre sigue igual para las demás.
func TestLasTeclasSubenSoloSiSePiden(t *testing.T) {
	pulsados := 0
	pulsar := func() { pulsados++ }
	boton := NuevoBoton("Uno", pulsar)
	icono := NuevoBotonIcono(iconos.Cerrar, "Dos", pulsar)
	fila := &FilaLateral{Rotulo: "Tres"}
	fila.AlPulsar = pulsar
	fila.ExtendBaseWidget(fila)
	caja := container.NewVBox(boton, icono, fila)
	w := test.NewTempWindow(t, caja)
	letras, teclas := 0, 0
	w.Canvas().SetOnTypedRune(func(rune) { letras++ })
	w.Canvas().SetOnTypedKey(func(*fyne.KeyEvent) { teclas++ })
	probar := func() {
		for _, f := range []fyne.Focusable{boton, icono, fila} {
			w.Canvas().Focus(f)
			f.TypedRune('c')
			f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
		}
	}
	probar()
	if letras != 0 {
		t.Fatalf("sin pedirlo han subido %d letras", letras)
	}
	DejarSubirTeclas(caja)
	probar()
	if letras != 3 || teclas < 2 {
		t.Errorf("suben %d letras y %d teclas, y tocaban 3 y al menos 2", letras, teclas)
	}
	boton.TypedRune(' ')
	if letras != 3 || pulsados != 1 {
		t.Errorf("Espacio tiene que pulsar y no subir: %d letras, %d pulsaciones", letras, pulsados)
	}
}
