// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestLaPantallaAbiertaSeEnteraDeLosCambios: la señal del Hub llega a la pantalla de SU
// producto; un flujo reabierto, a todas (lo de entretanto no lo dijo nadie). En el móvil y
// en segundo plano no se la llama: una vez, al volver. VISTO EN ROJO sin `avisarDatos` en
// AvisoDelHub, sin comparar el producto y sin `datosPendientes` en repartir.
func TestLaPantallaAbiertaSeEnteraDeLosCambios(t *testing.T) {
	aparte(t)
	s := Abrir(test.NewApp(), "sytue.eu")
	n := 0
	s.AlCambiarDatos("calendar", func() { n++ })
	s.AlCambiarDatos("calendar", nil) // no rompe nada
	correo := 0
	s.AlCambiarDatos("mail", func() { correo++ })
	quiero := func(que string, v int) {
		t.Helper()
		if n != v {
			t.Fatalf("%s: se avisó %d veces y son %d", que, n, v)
		}
	}
	s.AvisoDelHub("mail")
	s.AvisoDelHub("")
	quiero("otro producto", 0)
	if correo != 1 {
		t.Fatalf("a la pantalla de Mail se le avisó %d veces de lo suyo", correo)
	}
	s.AvisoDelHub("calendar")
	quiero("la señal", 1)
	s.FlujoReabierto()
	quiero("el flujo reabierto", 2)

	// En escritorio «fondo» es perder el foco: la ventana se sigue viendo.
	s.repartir(false)
	s.AvisoDelHub("calendar")
	quiero("sin foco en escritorio", 3)
	s.repartir(true)
	quiero("al volver sin nada pendiente", 3)

	antes := enMovil
	t.Cleanup(func() { enMovil = antes })
	enMovil = func(fyne.App) bool { return true }
	s.repartir(false)
	s.AvisoDelHub("calendar")
	s.AvisoDelHub("calendar")
	quiero("en segundo plano en el móvil", 3)
	s.repartir(true)
	quiero("al volver", 4)
	s.repartir(false)
	s.repartir(true)
	quiero("otra vuelta, ya dicho", 4)
}
