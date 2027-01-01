// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// TestElEncuadreVaYVuelve: un punto del marco se lleva a la foto y vuelve al mismo sitio, con
// toda la geometría puesta, y en un recorte cae donde toca.
func TestElEncuadreVaYVuelve(t *testing.T) {
	t.Parallel()
	origen := image.Pt(400, 300)
	recorte := domain.Paso{Tipo: domain.PasoRecorte, Params: map[string]float64{"x": 0.5, "y": 0, "ancho": 0.5, "alto": 0.5}}
	e := EncuadreDe(origen, domain.Receta{Version: 1, Pasos: []domain.Paso{recorte}})
	if u, v := e.AFoto(0.5, 0.5); math.Abs(u-0.75) > 1e-9 || math.Abs(v-0.25) > 1e-9 {
		t.Errorf("el centro del recorte es (%v, %v) de la foto", u, v)
	}
	if w, h := e.Medidas(); w != 200 || h != 150 || e.Largo() != 400 {
		t.Errorf("el marco mide %v×%v", w, h)
	}
	e = EncuadreDe(origen, domain.Receta{Version: 1, Pasos: []domain.Paso{
		recorte,
		{Tipo: domain.PasoGiro, Params: map[string]float64{"grados": 90}},
		{Tipo: domain.PasoEspejo, Eje: "h"},
		{Tipo: domain.PasoEnderezar, Params: map[string]float64{"grados": 7}},
		{Tipo: domain.PasoPerspectiva, Params: map[string]float64{"vertical": 0.6, "horizontal": -0.3}},
	}})
	for _, p := range [][2]float64{{0, 0}, {0.2, 0.9}, {1, 0.4}, {0.5, 0.5}} {
		if x, y := e.AMarco(e.AFoto(p[0], p[1])); math.Abs(x-p[0]) > 1e-9 || math.Abs(y-p[1]) > 1e-9 {
			t.Errorf("%v vuelve en (%v, %v)", p, x, y)
		}
	}
}

// TestLoQueOcupaUnPincelEnElMarco: un radio va en partes del lado largo de la foto, y el marco puede
// estar recortado, girado o a otro tamaño.
//
// VISTO EN ROJO (2026-12-29) sin contar con el tamaño.
func TestLoQueOcupaUnPincelEnElMarco(t *testing.T) {
	t.Parallel()
	recorte := domain.Paso{Tipo: domain.PasoRecorte, Params: map[string]float64{"x": 0.5, "y": 0, "ancho": 0.5, "alto": 0.5}}
	giro := domain.Paso{Tipo: domain.PasoGiro, Params: map[string]float64{"grados": 90}}
	doble := domain.Paso{Tipo: domain.PasoTamanyo, Params: map[string]float64{"ancho": 2, "alto": 2, "modo": 1}}
	for nombre, c := range map[string]struct {
		pasos       []domain.Paso
		ancho, alto float64
	}{
		"entera":                  {nil, 1, 4.0 / 3},
		"recortada":               {[]domain.Paso{recorte}, 2, 8.0 / 3},
		"recortada y girada":      {[]domain.Paso{recorte, giro}, 8.0 / 3, 2},
		"a otro tamaño":           {[]domain.Paso{doble}, 1, 4.0 / 3},
		"recortada y a otro":      {[]domain.Paso{recorte, doble}, 2, 8.0 / 3},
		"a otro tamaño y después": {[]domain.Paso{doble, recorte}, 2, 8.0 / 3},
	} {
		ancho, alto := EncuadreDe(image.Pt(400, 300), domain.Receta{Version: 1, Pasos: c.pasos}).LargoEnElMarco()
		if math.Abs(ancho-c.ancho) > 1e-9 || math.Abs(alto-c.alto) > 1e-9 {
			t.Errorf("%s: (%v, %v), quiero (%v, %v)", nombre, ancho, alto, c.ancho, c.alto)
		}
	}
}

// TestLoQueMideUnTextoEsLoQueSePinta: la caja con la que se arrastra lo encierra, y sin
// que sobre más de lo que va de una letra a otra.
func TestLoQueMideUnTextoEsLoQueSePinta(t *testing.T) {
	t.Parallel()
	p := domain.Paso{Tipo: domain.PasoTexto, Texto: "Hola,\nmundo entero", Params: map[string]float64{
		"x": 0.5, "y": 0.5, "tamanyo": 0.12, "fuente": 1, "angulo": 0, "r": 0, "g": 0, "b": 0,
	}}
	fondo := image.NewNRGBA(image.Rect(0, 0, 600, 400))
	for i := range fondo.Pix {
		fondo.Pix[i] = 255
	}
	m := NRGBA(Capas(fondo, domain.Receta{Version: 1, Pasos: []domain.Paso{p}}, fondo.Rect.Size()))
	var tinta image.Rectangle
	for y := range 400 {
		for x := range 600 {
			if m.NRGBAAt(x, y).R < 128 {
				tinta = tinta.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	ancho, alto := MedidaDelTexto(p, 400)
	caja := image.Rect(int(300-ancho/2), int(200-alto/2), int(300+ancho/2)+1, int(200+alto/2)+1)
	if tinta.Empty() || !tinta.In(caja) || float64(tinta.Dx()) < ancho*0.9 {
		t.Errorf("el texto ocupa %v y su caja es %v", tinta, caja)
	}
}

// TestLaMascaraALaVista: roja donde coge y transparente donde no.
func TestLaMascaraALaVista(t *testing.T) {
	t.Parallel()
	fuente := image.NewNRGBA(image.Rect(0, 0, 100, 50))
	k := &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0, Puntos: []float64{0, 0, 0.5, 0, 0.5, 1, 0, 1}}}}
	m := MascaraALaVista(Cobertura(fuente, nil, domain.Receta{Version: 1}, k, fuente.Rect.Size(), nil))
	if si, no := m.NRGBAAt(20, 25), m.NRGBAAt(80, 25); si.A < 140 || si.R < 200 || no.A != 0 {
		t.Errorf("dentro hay %v y fuera %v", si, no)
	}
}
