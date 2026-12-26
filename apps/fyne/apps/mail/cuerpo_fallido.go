// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// franjaDeFallo dice bajo el extracto que el mensaje no se ha podido leer entero, y deja
// repetirlo: antes se quedaba el extracto como si el correo no dijera nada más. Nil, no falló.
func (t *TarjetaMensaje) franjaDeFallo() *fyne.Container {
	if !t.Expandida || t.L == nil {
		return nil
	}
	c, ya := t.L.cuerpoDe(t.Mensaje.ID)
	if !ya || !c.Fallo {
		t.fallo = nil
		return nil
	}
	clave := fmt.Sprint(c.SinRed, t.L.AlReleer != nil, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	if t.fallo != nil && t.falloClave == clave {
		return t.fallo
	}
	tr := t.L.T
	ayuda := ui.NuevaAyudaEnLinea(tr.T("reader.bodyFailed", nil)).ConTono(ui.AyudaAviso)
	if c.SinRed {
		ayuda.ConTitulo(tr.T("offline.status", nil))
	}
	var boton *ui.Boton
	if t.L.AlReleer != nil {
		boton = ui.NuevoBoton(tr.T("common.retry", nil), func() { t.L.AlReleer(t.Mensaje.ID) }).Con(ui.Secundario, ui.TallaSM)
	}
	t.fallo, t.falloClave = nuevaFranja(ayuda, boton), clave
	return t.fallo
}

func (t *TarjetaMensaje) altoFallo(util float32) float32 {
	f := t.franjaDeFallo()
	if f == nil {
		return 0
	}
	return tema.Espacio(3) + franjaLayout{}.alto(f.Objects, util)
}

// releerCuerpo repite la lectura de un mensaje que falló.
func (b *Buzon) releerCuerpo(id string) {
	delete(b.cuerpos, id)
	b.P.Lector.Refresh()
	b.pedirCuerpo(id)
}
