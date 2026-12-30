// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLasCorreccionesDeUnaImagen: se ponen una a una y se quitan todas de golpe
// (`correcciones-imagen.test.tsx`).
func TestLasCorreccionesDeUnaImagen(t *testing.T) {
	var puestas []string
	p := PanelObjeto{T: func(k string) string { return k }}
	objs := p.Correcciones("", func(s string) { puestas = append(puestas, s) })
	w := test.NewTempWindow(t, container.NewVBox(objs...))
	w.Resize(fyne.NewSize(500, 300))
	campo := func(i int) *ui.Entrada {
		for _, o := range objs[i].(*fyne.Container).Objects {
			if e, ok := o.(*ui.Entrada); ok {
				return e
			}
		}
		t.Fatal("no hay campo")
		return nil
	}
	escribir := func(i int, s string) {
		campo(i).PonerTexto(s)
		campo(i).AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
	}
	quitar := objs[3].(*BotonPanel)
	if !quitar.Inerte {
		t.Error("sin correcciones no hay nada que quitar")
	}
	escribir(0, "20")
	escribir(1, "-130")
	color := objs[2].(*fyne.Container).Objects[1].(*SelectorCinta)
	color.AlElegir("gray")
	escribir(1, "0")
	if quiere := []string{"20 0", "20 -100", "20 -100 gray", "20 0 gray"}; !slices.Equal(puestas, quiere) {
		t.Fatalf("salen %q y quería %q", puestas, quiere)
	}
	if quitar.Inerte {
		t.Error("no se pueden quitar")
	}
	test.Tap(quitar)
	if u := puestas[len(puestas)-1]; u != "" || campo(0).Texto() != "0" || color.Valor != "" || !quitar.Inerte {
		t.Errorf("al quitarlas queda %q, brillo %s y color %q", u, campo(0).Texto(), color.Valor)
	}
}
