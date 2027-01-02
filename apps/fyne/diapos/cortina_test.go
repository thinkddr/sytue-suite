// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// En una cortina se ven las dos diapositivas: a la mitad, cada punto es de la que toca. Con
// el visor más ancho que la diapositiva, la tinta de los lados no se mancha.
func TestLasCortinasEnsenanLasDosDiapositivas(t *testing.T) {
	const roja, azul = "#FF0000", "#0000FF"
	colores := map[string]color.NRGBA{roja: {R: 255, A: 255}, azul: {B: 255, A: 255}, "": tinta}
	for efecto, quiero := range map[string]struct{ izq, centro, der, arriba string }{ // al avanzar
		"wipe":    {roja, azul, azul, azul},
		"cover":   {roja, azul, azul, azul},
		"uncover": {roja, azul, azul, azul},
		"split":   {roja, azul, roja, azul},
		"box":     {roja, azul, roja, roja},
	} {
		t.Run(efecto, func(t *testing.T) {
			m, err := Leer([]byte(`{"slides":[{"id":"a","boxes":[],"bg":"` + roja + `","transition":"` + efecto + `"},` +
				`{"id":"b","boxes":[],"bg":"` + azul + `","transition":"` + efecto + `"}]}`))
			if err != nil {
				t.Fatal(err)
			}
			p := NuevaPresentacion(m, 0, traductor(t))
			w := test.NewTempWindow(t, p)
			w.SetPadded(false)
			w.Resize(fyne.NewSize(1160, 540)) // 100 px de tinta a cada lado
			mirar := func(cuando string, puntos map[fyne.Position]string) {
				t.Helper()
				img := w.Canvas().Capture()
				k := float32(img.Bounds().Dx()) / 1160
				for en, c := range puntos {
					if got := color.NRGBAModel.Convert(img.At(int(en.X*k), int(en.Y*k))); got != colores[c] {
						t.Errorf("%s, en %v hay %v; quiero %q", cuando, en, got, c)
					}
				}
			}
			p.anim.Tick(1)
			p.Avanzar(1)
			if p.anim.Duration != DuracionCortina {
				t.Errorf("dura %v", p.anim.Duration)
			}
			p.anim.Tick(0.5)
			izq, centro, der, arriba := fyne.NewPos(160, 270), fyne.NewPos(640, 270), fyne.NewPos(1000, 270), fyne.NewPos(640, 40)
			mirar("a la mitad", map[fyne.Position]string{
				izq: quiero.izq, centro: quiero.centro, der: quiero.der, arriba: quiero.arriba,
				fyne.NewPos(50, 270): "", fyne.NewPos(1110, 60): "",
			})
			p.anim.Tick(1)
			mirar("al acabar", map[fyne.Position]string{izq: azul, centro: azul, der: azul, arriba: azul, fyne.NewPos(50, 270): ""})
			if p.cortina != nil {
				t.Error("la que sale se queda montada")
			}
			p.Avanzar(-1)
			p.anim.Tick(0.5)
			if efecto == "wipe" || efecto == "cover" || efecto == "uncover" { // al volver, desde la izquierda
				mirar("al volver", map[fyne.Position]string{izq: roja, der: azul})
			}
		})
	}
}
