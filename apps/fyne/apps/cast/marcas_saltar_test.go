// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestUnaMarcaSuenaYSube: pulsar un minuto de la descripción con el vídeo en pausa y la
// página bajada lo pone a sonar desde ahí y sube hasta él. Una diapositiva solo lo mueve.
func TestUnaMarcaSuenaYSube(t *testing.T) {
	s := servicioCompleto()
	s.mios[0].Description = "Lo bueno empieza en el 0:01 y dura poco."
	a, w := appDePrueba(t, s, true)
	vaciar := colaDeInterfaz(t, a)
	a.AbrirMedia = nil
	w.Resize(fyne.NewSize(900, 420))
	a.AbrirVideo("v01")
	vaciar("el reproductor", func() bool { return a.visor != nil && a.visor.Mando != nil && a.ver.comentarios != nil })

	r := a.reproductor
	if !r.Pausado() {
		t.Fatal("empieza sonando")
	}
	a.irACapitulo(500)
	if !r.Pausado() {
		t.Error("ir a una diapositiva pone el vídeo a sonar")
	}

	marca, _ := primero(w.Content(), func(e *ui.Enlace) bool { return e.Texto == "0:01" })
	if marca == nil {
		t.Fatal("la marca no se puede pulsar")
	}
	a.scroll.ScrollToOffset(fyne.NewPos(0, 200))
	if a.scroll.Offset.Y == 0 {
		t.Fatal("la página cabe entera: no hay nada que subir")
	}
	test.Tap(marca)
	if r.Pausado() || r.Posicion() < time.Second {
		t.Errorf("tras pulsarla está en %v, en pausa %v", r.Posicion(), r.Pausado())
	}
	if y := a.scroll.Offset.Y; y != 0 {
		t.Errorf("la página se queda bajada %v: el vídeo no se ve", y)
	}
	r.Pausar()
}
