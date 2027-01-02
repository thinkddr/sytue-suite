// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// TestLosEfectosDeUnaForma: se elige cuánto resplandor, y su color no cuenta hasta entonces.
func TestLosEfectosDeUnaForma(t *testing.T) {
	var halos []string
	var suaves []float64
	p := PanelObjeto{T: func(k string) string { return k }, Contexto: &Contexto{}}
	objs := p.Efectos("", 0, func(s string) { halos = append(halos, s) }, func(n float64) { suaves = append(suaves, n) })
	cuanto := objs[0].(*fyne.Container).Objects[1].(*SelectorCinta)
	tinta := objs[0].(*fyne.Container).Objects[2].(*MuestraCinta)
	if !tinta.Inerte || cuanto.Valor != "0" {
		t.Errorf("sin resplandor, el radio es %q y su color se puede tocar: %v", cuanto.Valor, !tinta.Inerte)
	}
	cuanto.AlElegir("8")
	tinta.Color = "#DC2626"
	tinta.AlElegir("#DC2626")
	cuanto.AlElegir("0")
	if quiere := []string{"8 " + PaletaContenido[8], "8 #DC2626", ""}; !slices.Equal(halos, quiere) {
		t.Errorf("salen %q y quería %q", halos, quiere)
	}
	objs[1].(*fyne.Container).Objects[1].(*SelectorCinta).AlElegir("12")
	if !slices.Equal(suaves, []float64{12}) {
		t.Errorf("bordes %v", suaves)
	}
	var reflejo string
	s := p.Reflejo("40 4", func(v string) { reflejo = v }).(*fyne.Container).Objects[1].(*SelectorCinta)
	if s.Valor != "40 4" {
		t.Errorf("uno que no está en la lista sale %q", s.Valor)
	}
	s.AlElegir("90 8")
	if reflejo != "90 8" {
		t.Errorf("se elige %q", reflejo)
	}
	var dentro []string
	apuntar := func(v string) { dentro = append(dentro, v) }
	s = p.Interior("7 2 30", apuntar).(*fyne.Container).Objects[1].(*SelectorCinta)
	if s.Valor != "7 2 30" {
		t.Errorf("la de un fichero sale %q", s.Valor)
	}
	s.AlElegir("5 4 45")
	p.Bisel("", apuntar).(*fyne.Container).Objects[1].(*SelectorCinta).AlElegir("angle 6")
	if !slices.Equal(dentro, []string{"5 4 45", "angle 6"}) {
		t.Errorf("se eligen %q", dentro)
	}
}

// TestLosEfectosSePintan: el resplandor asoma por fuera de la caja, con su color, y los bordes suaves
// transparentan el borde y no el centro.
func TestLosEfectosSePintan(t *testing.T) {
	pintar := func(a dibujo.Aspecto) func(x, y int) (r, g, b uint32) {
		a.Opacidad, a.K = 1, 1
		r := canvas.NewRectangle(must(tokens.ParseColor("#16A34A")))
		r.Resize(fyne.NewSize(100, 60))
		r.Move(fyne.NewPos(50, 50))
		papel := canvas.NewRectangle(must(tokens.ParseColor("#FFFFFF")))
		papel.Resize(fyne.NewSize(200, 160))
		objs := append([]fyne.CanvasObject{papel}, dibujo.Aplicar([]fyne.CanvasObject{r}, r.Position(), r.Size(), a)...)
		w := test.NewTempWindow(t, container.NewWithoutLayout(objs...))
		w.SetPadded(false)
		w.Resize(fyne.NewSize(200, 160))
		img := w.Canvas().Capture()
		return func(x, y int) (r, g, b uint32) {
			r, g, b, _ = img.At(x, y).RGBA()
			return r >> 8, g >> 8, b >> 8
		}
	}
	halo := pintar(dibujo.Aspecto{Resplandor: "18 #DC2626"})
	if r, g, _ := halo(100, 45); r < 200 || g > 180 {
		t.Errorf("por fuera hay %d %d y no es rojo", r, g)
	}
	suave := pintar(dibujo.Aspecto{Suave: 12})
	if r, g, b := suave(100, 80); r > 40 || g < 140 || b > 100 {
		t.Errorf("el centro ha cambiado: %d %d %d", r, g, b)
	}
	if r, _, _ := suave(51, 80); r < 150 {
		t.Errorf("el borde sigue macizo: %d de rojo", r)
	}
	// La sombra interior oscurece la esquina de arriba a la izquierda; el bisel recto la aclara y oscurece la
	// de abajo a la derecha. Ninguno se sale ni toca el centro.
	interior := pintar(dibujo.Aspecto{Interior: "5 4 45"})
	bisel := pintar(dibujo.Aspecto{Bisel: "angle 8"})
	_, base, _ := pintar(dibujo.Aspecto{})(100, 80)
	for nombre, c := range map[string][2]uint32{
		"la esquina con sombra": {verde(interior(52, 52)), base - 40}, "el canto de sombra del bisel": {verde(bisel(147, 100)), base - 40},
	} {
		if c[0] > c[1] {
			t.Errorf("%s no se oscurece: %d", nombre, c[0])
		}
	}
	if g := verde(bisel(53, 70)); g < base+20 {
		t.Errorf("el canto de luz del bisel no se aclara: %d", g)
	}
	for nombre, p := range map[string]func(x, y int) (r, g, b uint32){"la sombra interior": interior, "el bisel": bisel} {
		if g := verde(p(100, 80)); g+3 < base || g > base+3 {
			t.Errorf("%s cambia el centro: %d y era %d", nombre, g, base)
		}
		if g := verde(p(47, 80)); g != 255 {
			t.Errorf("%s se sale: %d", nombre, g)
		}
	}
	// La caja acaba en 110: el reflejo empieza cuatro más abajo y se apaga antes de llegar a los 33 suyos.
	reflejo := pintar(dibujo.Aspecto{Reflejo: "55 4"})
	if r, _, _ := reflejo(100, 112); r < 250 {
		t.Errorf("el hueco no está vacío: %d de rojo", r)
	}
	arriba, _, _ := reflejo(100, 116)
	abajo, _, _ := reflejo(100, 140)
	if arriba > 170 || abajo < arriba+50 || abajo > 254 {
		t.Errorf("el reflejo va de %d a %d", arriba, abajo)
	}
	if r, _, _ := reflejo(100, 149); r < 250 {
		t.Errorf("no se apaga: %d de rojo", r)
	}
}

func verde(_, g, _ uint32) uint32 { return g }

func must[T any](v T, _ bool) T { return v }
