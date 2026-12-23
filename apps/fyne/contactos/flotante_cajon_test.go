// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestElMasNoSeQuedaApagadoAlCerrarElCajon: con el cajón abierto en el teléfono, la
// capa del «+» se construía con un trozo de velo propio y el botón inerte. Al ensanchar
// la ventana el armazón cierra el cajón (y avisa por AlCajon), pero nadie volvía a
// construir la capa: en escritorio el «+» seguía gris y sin responder (auditoría del
// 2026-12-20, contactos-ficha). El velo y el toque bajo el cajón ya los lleva el propio
// `ui.BotonFlotante`, que mira el armazón en cada pintado.
// VISTO EN ROJO (2026-12-20) con el velo propio de capaFlotante.
func TestElMasNoSeQuedaApagadoAlCerrarElCajon(t *testing.T) {
	a := appDePrueba(t, &servicioFalso{contactos: []api.Contact{persona("ana", "Ana")}})
	a.Cargar()
	a.raiz.Resize(fyne.NewSize(390, 800))
	armazonDe(t, a).BarraMovil.(*ui.BarraMovil).AlMenu()
	if !a.Pantalla.CajonAbierto {
		t.Fatal("la hamburguesa no abre el cajón")
	}
	a.raiz.Resize(fyne.NewSize(1280, 800))
	if a.Pantalla.CajonAbierto {
		t.Fatal("en ancho el cajón sigue abierto")
	}
	capa := a.Pantalla.montada.(*fyne.Container).Objects[1].(*fyne.Container)
	for _, o := range capa.Objects {
		switch x := o.(type) {
		case *ui.BotonFlotante:
			if x.Inerte {
				t.Error("a 1280, con el cajón cerrado, el «+» sigue inerte")
			}
		case *canvas.Rectangle:
			if x.Visible() {
				t.Error("a 1280, con el cajón cerrado, el «+» sigue bajo un velo")
			}
		}
	}
}
