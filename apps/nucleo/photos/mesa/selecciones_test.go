// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mesa

import (
	"image"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
)

// conCuadro es una foto gris con un cuadrado naranja de 100 a 220 y de 60 a 140, en 320×200.
func conCuadro() []byte {
	pix := gris(320, 200)
	for y := 60; y < 140; y++ {
		for x := 100; x < 220; x++ {
			copy(pix[4*(y*320+x):], []byte{230, 120, 20, 255})
		}
	}
	return pix
}

// cajaDe es lo que ocupa una zona, en píxeles de esa foto.
func cajaDe(z domain.Trazo) (c [4]float64) {
	c = [4]float64{1e9, 1e9, -1e9, -1e9}
	for i := 0; i < len(z.Puntos); i += 2 {
		x, y := z.Puntos[i]*320, z.Puntos[i+1]*200
		c = [4]float64{min(c[0], x), min(c[1], y), max(c[2], x), max(c[3], y)}
	}
	return c
}

func es(t *testing.T, que string, z domain.Trazo, hay bool, err error, quiero [4]float64) {
	t.Helper()
	if err != nil || !hay {
		t.Fatalf("%s: %v %v", que, hay, err)
	}
	for i, v := range cajaDe(z) {
		if v < quiero[i]-4 || v > quiero[i]+4 {
			t.Errorf("%s: ocupa %v y tocaba %v", que, cajaDe(z), quiero)
			return
		}
	}
}

func TestLaMesaRodeaLoQueSeSenyala(t *testing.T) {
	m, r := Nueva(), domain.RecetaVacia()
	if err := m.Poner("a", conCuadro(), 320, 200, image.Pt(320, 200)); err != nil {
		t.Fatal(err)
	}
	cuadro := [4]float64{100, 60, 220, 140}
	z, hay, err := m.Sujeto(t.Context(), "a", r)
	es(t, "sujeto", z, hay, err, cuadro)
	z, hay, err = m.Objeto(t.Context(), "a", r, zona.Punto{0.75, 0.8}, zona.Punto{0.25, 0.2})
	es(t, "objeto, con la caja del revés", z, hay, err, cuadro)
	z, hay, err = m.Pasada(t.Context(), "a", r, []zona.Punto{{0.6, 0.5}}, 0.14)
	es(t, "pasada", z, hay, err, [4]float64{147, 60, 220, 140})

	naranja := &domain.Mascara{Tipo: domain.MascaraMuestra, Params: map[string]float64{"r": 0.9, "g": 0.47, "b": 0.08, "modelo": 0, "tolerancia": 0.1, "suavidad": 0}}
	con := func(pasos ...domain.Paso) domain.Receta {
		r := domain.Receta{Version: 1, Pasos: append(pasos, domain.Paso{Tipo: domain.PasoInvertir, Mascara: naranja})}
		if err := r.Valida(); err != nil {
			t.Fatal(err)
		}
		return r
	}
	z, hay, err = m.Contorno(t.Context(), "a", con())
	es(t, "contorno", z, hay, err, cuadro)
	// VISTO EN ROJO (2026-12-28): mirando la foto sin sus capas, ahí sigue habiendo naranja.
	if _, hay, err = m.Contorno(t.Context(), "a", con(domain.Paso{Tipo: domain.PasoSaturacion, Params: map[string]float64{"valor": -1}})); hay || err != nil {
		t.Errorf("debajo hay una capa que lo deja en gris: %v %v", hay, err)
	}
}

// VISTO EN ROJO (2026-12-28): sin mirar la receta, el imán sigue siendo el de la foto de antes.
func TestElImanEsElDeLaFotoDeAhora(t *testing.T) {
	m, r := Nueva(), domain.RecetaVacia()
	if err := m.Poner("a", conCuadro(), 320, 200, image.Pt(320, 200)); err != nil {
		t.Fatal(err)
	}
	porElBorde := func(r domain.Receta) bool {
		camino, err := m.Iman(t.Context(), "a", r, zona.Punto{0.3, 0.27}, zona.Punto{0.7, 0.27})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range camino {
			if y := p[1] * 200; y > 58 && y < 62 {
				return true
			}
		}
		return false
	}
	if !porElBorde(r) {
		t.Error("no sigue el borde de arriba del cuadrado")
	}
	r.Pasos = []domain.Paso{{Tipo: domain.PasoRelleno, Params: map[string]float64{"r": 0, "g": 0, "b": 0}}}
	if porElBorde(r) {
		t.Error("en una foto lisa no hay borde que seguir")
	}
	if _, err := m.Iman(t.Context(), "otra", r, zona.Punto{}, zona.Punto{}); err == nil {
		t.Error("esa foto no está")
	}
}

func TestLoQueSeRecortaParaUnPincel(t *testing.T) {
	m, r := Nueva(), domain.RecetaVacia()
	if err := m.Poner("a", conCuadro(), 320, 200, image.Pt(320, 200)); err != nil {
		t.Fatal(err)
	}
	coge := func(x0, y0, x1, y1 float64) domain.Receta {
		zona := domain.Trazo{Dureza: 1, Puntos: []float64{x0, y0, x1, y0, x1, y1, x0, y1}}
		return domain.Receta{Version: 1, Pasos: []domain.Paso{{Tipo: domain.PasoInvertir, Mascara: &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{zona}}}}}
	}
	naranja := coge(0.3125, 0.3, 0.6875, 0.7)
	img, err := m.Recorte(t.Context(), "a", r, naranja, 0)
	if err != nil || img == nil {
		t.Fatal(img, err)
	}
	if s := img.Rect.Size(); s.X < 118 || s.X > 122 || s.Y < 78 || s.Y > 82 {
		t.Errorf("mide %v", s)
	}
	if c := img.NRGBAAt(60, 40); c.R != 230 || c.G != 120 || c.B != 20 || c.A != 255 {
		t.Errorf("en medio, %v", c)
	}
	// Lo que se recorta es lo que se ve con la otra receta, y no la foto.
	r.Pasos = []domain.Paso{{Tipo: domain.PasoInvertir, Params: map[string]float64{"opacidad": 1}}}
	if img, err = m.Recorte(t.Context(), "a", r, naranja, 160); err != nil || img.NRGBAAt(30, 20).R != 25 || img.Rect.Dx() > 62 {
		t.Errorf("con una capa encima: %v, %v", img.Rect, err)
	}
	fuera := coge(-0.4, 0, -0.2, 0.2)
	if img, err = m.Recorte(t.Context(), "a", r, fuera, 0); err != nil || img != nil {
		t.Errorf("fuera de la foto no hay nada: %v, %v", img, err)
	}
}
