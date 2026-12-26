// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestAtrasYEscapePleganLaSuiteDelTelefono comprueba que sin cara plegable ni botón ✕,
// Escape y «atrás» no consumen eventos para cerrar una barra inexistente.
func TestAtrasYEscapePleganLaSuiteDelTelefono(t *testing.T) {
	defer TactilDePrueba(true)()
	b, parar := BarraSuiteDePrueba(traductorEs(t), iconos.Mail)
	t.Cleanup(parar)
	w := test.NewWindow(b.Montar(container.NewWithoutLayout()))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 700))
	c := w.Canvas()

	if b.cerrarSuite.Visible() || !b.tituloApp.Visible() || !b.cuenta.boton.Visible() || b.suiteDesplegada() {
		t.Fatal("en móvil limpio debe verse el título y la cuenta sin cara desplegable ni ✕")
	}
	if Descartar(c) {
		t.Error("sin capas abiertas Escape no debe consumir el evento")
	}
	teclas := c.OnTypedKey()
	if teclas == nil {
		t.Fatal("el lienzo del teléfono no atiende las teclas sueltas («atrás» sin foco)")
	}
	teclas(&fyne.KeyEvent{Name: mobile.KeyBack})
	if !b.cuenta.boton.Visible() {
		t.Error("«atrás» no debe ocultar los controles de la cabecera limpia")
	}
}
