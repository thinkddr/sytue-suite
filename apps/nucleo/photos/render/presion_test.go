// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"image"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Las pinceladas de un lápiz que mide lo que se aprieta. No van en `pixeles.json`: el navegador
// se las pide a este mismo motor.

func conTrazoDe(tipo string, params map[string]float64, t domain.Trazo) domain.Receta {
	return domain.Receta{Version: 1, Pasos: []domain.Paso{{Tipo: tipo, Params: params, Mascara: &domain.Mascara{
		Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{t},
	}}}}
}

var conPincel = []struct {
	tipo   string
	params map[string]float64
}{
	{domain.PasoExposicion, map[string]float64{"valor": -4}},
	{domain.PasoClonar, map[string]float64{"dx": 0.1, "dy": -0.3}},
	{domain.PasoCorregir, map[string]float64{"dx": 0.1, "dy": -0.3}},
	{domain.PasoLicuar, map[string]float64{"modo": 0, "fuerza": 1}},
	{domain.PasoLicuar, map[string]float64{"modo": 1, "fuerza": 1}},
	{domain.PasoDedo, map[string]float64{"fuerza": 0.8}},
}

// Apretando igual por todas partes es la misma pincelada, con el radio que toque: ni un píxel
// cambia de lo que da una sin presión.
func TestLaPresionConstanteEsOtroRadio(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(200, 120)
	puntos := []float64{0.2, 0.5, 0.45, 0.4, 0.8, 0.6}
	for _, c := range conPincel {
		r := conTrazoDe(c.tipo, c.params, domain.Trazo{Radio: 0.1, Dureza: 0.4, Puntos: puntos}.ConPresion([]float64{1, 1, 1}))
		if err := r.Valida(); err != nil {
			t.Fatal(err)
		}
		entera := NRGBA(AplicarReceta(t.Context(), foto, conTrazoDe(c.tipo, c.params, domain.Trazo{Radio: 0.1, Dureza: 0.4, Puntos: puntos})))
		apretada := NRGBA(AplicarReceta(t.Context(), foto, r))
		if !bytes.Equal(entera.Pix, apretada.Pix) {
			t.Errorf("%s: apretar del todo no da lo mismo que no medirlo", c.tipo)
		}
	}
	mitad := conTrazoDe(domain.PasoExposicion, conPincel[0].params, domain.Trazo{Radio: 0.1, Dureza: 0.4, Puntos: puntos}.ConPresion([]float64{0.2, 0.2, 0.2}))
	chica := conTrazoDe(domain.PasoExposicion, conPincel[0].params, domain.Trazo{Radio: 0.02, Dureza: 0.4, Puntos: puntos})
	if a, b := NRGBA(AplicarReceta(t.Context(), foto, mitad)), NRGBA(AplicarReceta(t.Context(), foto, chica)); !bytes.Equal(a.Pix, b.Pix) {
		t.Error("a la quinta parte de presión, el pincel no tiene la quinta parte de radio")
	}
}

// De izquierda a derecha apretando cada vez más, todo lo que lleva pincel hace más donde más se
// aprieta.
func TestLoQueSeAprietaSeNota(t *testing.T) {
	t.Parallel()
	foto := image.NewNRGBA(image.Rect(0, 0, 200, 120))
	for i := range foto.Pix { // con grano por todas partes: en lo liso, arrastrar no cambia nada
		foto.Pix[i] = uint8(i * i % 251)
		if i%4 == 3 {
			foto.Pix[i] = 255
		}
	}
	for _, c := range conPincel {
		r := conTrazoDe(c.tipo, c.params, domain.Trazo{Radio: 0.12, Dureza: 0.5, Puntos: []float64{0.15, 0.5, 0.85, 0.5}}.ConPresion([]float64{0.1, 1}))
		sale := NRGBA(AplicarReceta(t.Context(), foto, r))
		alto := func(desde, hasta int) (filas int) {
			for y := range 120 {
				if !bytes.Equal(foto.Pix[foto.PixOffset(desde, y):foto.PixOffset(hasta, y)], sale.Pix[sale.PixOffset(desde, y):sale.PixOffset(hasta, y)]) {
					filas++
				}
			}
			return filas
		}
		if poco, mucho := alto(40, 60), alto(135, 155); poco == 0 || mucho < 2*poco {
			t.Errorf("%s: cambia %d filas donde se aprieta poco y %d donde mucho", c.tipo, poco, mucho)
		}
	}
}

// En una capa de pintura, sin elegir punta, la presión manda en lo mismo.
func TestLaPresionTambienPinta(t *testing.T) {
	t.Parallel()
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{{Tipo: domain.PasoPintura, Trazos: []domain.Trazo{
		domain.Trazo{Radio: 0.1, Dureza: 1, Puntos: []float64{0.2, 0.5, 0.8, 0.5}, Params: map[string]float64{"r": 1, "g": 1, "b": 1}}.ConPresion([]float64{0.2, 1}),
	}}}}
	if err := r.Valida(); err != nil {
		t.Fatal(err)
	}
	foto := image.NewNRGBA(image.Rect(0, 0, 200, 120))
	for i := 3; i < len(foto.Pix); i += 4 {
		foto.Pix[i] = 255
	}
	sale := NRGBA(AplicarReceta(t.Context(), foto, r))
	grueso := func(x int) (n int) {
		for y := range 120 {
			if sale.Pix[sale.PixOffset(x, y)] > 127 {
				n++
			}
		}
		return n
	}
	if poco, mucho := grueso(50), grueso(150); poco < 6 || mucho < 2*poco {
		t.Errorf("%d píxeles de grueso donde se aprieta poco y %d donde mucho", poco, mucho)
	}
}

// La previa pinta una copia reducida: el grueso tiene que ser el mismo, a su escala.
func TestLaPresionEnUnaCopiaReducida(t *testing.T) {
	t.Parallel()
	r := conTrazoDe(domain.PasoRelleno, map[string]float64{"r": 1, "g": 1, "b": 1},
		domain.Trazo{Radio: 0.1, Dureza: 1, Puntos: []float64{0.2, 0.5, 0.8, 0.5}}.ConPresion([]float64{0.2, 1}))
	negra := func(w, h int) *image.NRGBA {
		m := image.NewNRGBA(image.Rect(0, 0, w, h))
		for i := 3; i < len(m.Pix); i += 4 {
			m.Pix[i] = 255
		}
		return m
	}
	grueso := func(m *image.NRGBA, x int) (n int) {
		for y := range m.Rect.Dy() {
			if m.Pix[m.PixOffset(x, y)] > 127 {
				n++
			}
		}
		return n
	}
	grande := NRGBA(Capas(negra(800, 480), r, image.Pt(800, 480)))
	chica := NRGBA(Capas(negra(200, 120), r, image.Pt(800, 480)))
	for _, x := range []int{50, 100, 150} {
		if a, b := grueso(grande, 4*x), 4*grueso(chica, x); a == 0 || a-b > 8 || b-a > 8 {
			t.Errorf("en %d, %d píxeles de grueso en la grande y %d en la copia", x, a, b)
		}
	}
}
