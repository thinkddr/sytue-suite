// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// La goma parte el trazo por donde pasa y, si no queda nada, se lleva el dibujo. Un toque
// también borra, y donde no hay nada dibujado a mano lo dice.
func TestLaGomaQuitaLoDibujado(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, anotado(
		t, paginasDeTexto(1, "x"),
		[]motor.Anotacion{
			{Tipo: motor.AnotTinta, Trazos: [][][2]float64{{{100, 400}, {300, 400}}}, Grosor: 2},
			{Tipo: motor.AnotTinta, Trazos: [][][2]float64{{{100, 300}, {110, 300}}}, Grosor: 2},
			{Tipo: motor.AnotRectangulo, Rect: [4]float64{100, 100, 200, 200}},
		}, nil,
	))
	elegir(p, Goma)
	en := func(x, y float64) fyne.Position {
		h := p.hojas[0]
		s := enHoja(p, x, y)
		return fyne.NewPos(float32(s[0]*h.zoom), float32(s[1]*h.zoom))
	}
	pasar := func(x0, y0, x1, y1 float64) {
		h := p.hojas[0]
		a, b := en(x0, y0), en(x1, y1)
		h.Arrastrar(b, fyne.NewDelta(b.X-a.X, b.Y-a.Y))
		h.Soltar()
	}
	cajas := func() (out []Rect) {
		for _, a := range p.Contenido.Anotaciones {
			out = append(out, a.Rect)
		}
		return out
	}
	leido := func(antes *Contenido) {
		t.Helper()
		hasta(t, func() bool { return !p.Trabajando && p.Contenido != antes })
	}
	// De arriba abajo por el medio, y luego la mitad de la izquierda: queda lo que hay al
	// otro lado de la primera pasada.
	antes := p.Contenido
	pasar(200, 450, 200, 350)
	leido(antes)
	antes = p.Contenido
	pasar(90, 400, 190, 400)
	leido(antes)
	if got := cajas(); len(got) != 3 || got[0][0] < 200 || got[0][0] > 210 || got[0][2] < 300 {
		t.Fatalf("queda %v", got)
	}
	// Un toque sobre el corto, que con la goma más ancha también lo alcanza de lejos.
	antes = p.Contenido
	p.barra.ponerTrazo(cambioDeTrazo{Grosor: new(12)})
	p.hojas[0].r.simple.Tapped(&fyne.PointEvent{Position: en(105, 318)})
	leido(antes)
	if got := cajas(); len(got) != 2 {
		t.Fatalf("tras el toque queda %v", got)
	}
	// Sobre el rectángulo no hace nada, y lo dice.
	pasar(90, 150, 110, 150)
	hasta(t, func() bool { return !p.Trabajando })
	if got := cajas(); len(got) != 2 || !strings.Contains(p.Error, "la goma solo quita") {
		t.Errorf("sobre una forma queda %v y dice %q", got, p.Error)
	}
}

func TestPocosPuntos(t *testing.T) {
	t.Parallel()
	largo := make([][2]float64, 9001)
	for i := range largo {
		largo[i][0] = float64(i)
	}
	if out := pocosPuntos(largo, 0.5); len(out) > maxPuntosDeGoma || len(out) < maxPuntosDeGoma/3 || out[0][0] != 0 || out[len(out)-1][0] != 9000 {
		t.Errorf("quedan %d, de %v a %v", len(out), out[0], out[len(out)-1])
	}
	if out := pocosPuntos([][2]float64{{0, 0}, {0.1, 0}, {5, 0}, {5.1, 0}}, 1); len(out) != 3 || out[1][0] != 5 {
		t.Errorf("quedan %v", out)
	}
	if out := pocosPuntos([][2]float64{{1, 1}}, 1); len(out) != 1 {
		t.Errorf("un toque queda en %v", out)
	}
}
