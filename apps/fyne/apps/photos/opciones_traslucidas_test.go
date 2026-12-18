// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLaBarraDeOpcionesOcultaLaFoto: la barra flotante de fondos es una placa OPACA en
// los tres temas (ADR 0092). Fue `bg-surface/90` con desenfoque de fondo en claro y en
// oscuro, y solo el traslúcido la llevaba opaca; ahora ninguna deja ver la foto, se
// pinte lo que se pinte debajo.
func TestLaBarraDeOpcionesOcultaLaFoto(t *testing.T) {
	for _, c := range []struct {
		nombre   string
		variante tema.Variante
	}{{"claro", tema.Claro}, {"oscuro", tema.Oscuro}, {"traslucido", tema.Translucido}} {
		t.Run(c.nombre, func(t *testing.T) {
			tema.Elegir(c.nombre)
			t.Cleanup(func() { tema.Elegir("") })
			v := vistaDePrueba(t, nil)
			v.Variante = c.variante
			barra := fondosFlotantes(v, Editor{Lienzo: NuevoLienzoEditor()})
			tam := barra.MinSize()
			barra.Resize(tam)
			for _, fondo := range []color.NRGBA{{R: 255, A: 255}, {B: 255, A: 255}} {
				debajo := canvas.NewRectangle(fondo)
				debajo.Resize(tam)
				img := pinta(t, tam.Width, tam.Height, debajo, barra)
				// El centro del relleno inferior queda fuera de rótulos y muestras, y
				// también lejos de las esquinas de la placa y de su sombra.
				if got, want := px(img, int(tam.Width/2*escala), int((tam.Height-3)*escala)), tema.Color("menu-surface", c.variante); !cerca(got, want) {
					t.Errorf("las opciones sobre la foto %v pintan %v; el papel opaco es %v", fondo, got, want)
				}
			}
		})
	}
}
