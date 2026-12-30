// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mesa

import (
	"bytes"
	"errors"
	"image"
	"math"
	"slices"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func gris(w, h int) []byte { return slices.Repeat([]byte{100, 100, 100, 255}, w*h) }

const conGrupo = `{"version":1,"pasos":[{"tipo":"grupo","mezcla":"normal","pasos":[
	{"tipo":"invertir"},
	{"tipo":"relleno","params":{"r":1,"g":0,"b":0},"mascara":{"tipo":"lineal","params":{"x0":0.5,"y0":0,"x1":0.51,"y1":0}}}
]}]}`

func TestPintaLaFotoQueSeLeDio(t *testing.T) {
	m := Nueva()
	pix := gris(80, 40)
	if err := m.Poner("fuente", pix, 80, 40, image.Pt(800, 400)); err != nil {
		t.Fatal(err)
	}
	r, err := Receta([]byte(conGrupo))
	if err != nil {
		t.Fatal(err)
	}
	for _, lado := range []int{0, 20, 80, 500} {
		img, err := m.Pintar(t.Context(), "fuente", r, lado)
		if err != nil {
			t.Fatal(err)
		}
		w := 80
		if lado == 20 {
			w = 20
		}
		if img.Rect != image.Rect(0, 0, w, w/2) {
			t.Fatalf("a %d mide %v", lado, img.Rect)
		}
		if a, b := img.NRGBAAt(w/8, w/8), img.NRGBAAt(w-2, w/8); a.R != 255 || a.G != 0 || b.R != 100 {
			t.Errorf("a %d pinta %v y %v", lado, a, b)
		}
	}
	for lado := range 9 {
		if _, err := m.Pintar(t.Context(), "fuente", r, 10+lado); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(m.fotos["fuente"].chicas); n > maxChicas {
		t.Errorf("guarda %d copias reducidas", n)
	}
	if !bytes.Equal(pix, gris(80, 40)) {
		t.Error("pintar ha cambiado la foto de la mesa")
	}
	r.Pasos = r.Pasos[0].Pasos
	img, err := m.Mascara(t.Context(), "fuente", r, 0)
	if err != nil {
		t.Fatal(err)
	}
	if a, b := img.AlphaAt(5, 5), img.AlphaAt(75, 5); a.A != 255 || b.A != 0 {
		t.Errorf("la máscara tapa %d y %d", a.A, b.A)
	}
}

func TestRechazaLoQueNoEsUnaFoto(t *testing.T) {
	m := Nueva()
	uno := image.Pt(1, 1)
	for i, err := range []error{
		m.Poner("a", gris(2, 2), 2, 3, uno),
		m.Poner("a", nil, 0, 0, uno),
		m.Poner("a", nil, MaxLado+1, 0, uno),
		m.Poner("a", gris(2, 2), 2, 2, image.Point{}),
	} {
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("caso %d: %v", i, err)
		}
	}
	for i := range maxFotos {
		if err := m.Poner(string(rune('a'+i)), gris(1, 1), 1, 1, uno); err != nil {
			t.Fatal(err)
		}
	}
	if m.Poner("otra", gris(1, 1), 1, 1, uno) == nil {
		t.Error("caben fotos sin fin")
	}
	if err := m.Poner("a", gris(1, 1), 1, 1, uno); err != nil {
		t.Errorf("cambiar una de las que hay: %v", err)
	}
	m.Quitar("a")
	if _, err := m.Pintar(t.Context(), "a", domain.RecetaVacia(), 0); err == nil {
		t.Error("pinta una foto que ya no está")
	}
	r, err := Receta([]byte(conGrupo))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []domain.Receta{r, domain.RecetaVacia()} {
		if _, err := m.Mascara(t.Context(), "b", r, 0); err == nil {
			t.Error("ahí no hay máscara")
		}
	}
	for _, mala := range []string{`{`, `{"version":1,"pasos":[{"tipo":"grupo","pasos":[{"tipo":"giro","params":{"grados":90}}]}]}`} {
		if _, err := Receta([]byte(mala)); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("%s: %v", mala, err)
		}
	}
}

func TestEspectroYFormulas(t *testing.T) {
	m := Nueva()
	if err := m.Poner("a", gris(80, 40), 80, 40, image.Pt(800, 400)); err != nil {
		t.Fatal(err)
	}
	img, ondas, err := m.Espectro(t.Context(), "a", domain.RecetaVacia(), 64)
	if err != nil || img.Rect.Dx() != 32 || ondas != 64 {
		t.Errorf("%v, %v, %v", img.Rect, ondas, err)
	}
	// La foto de la mesa es la mitad de otra que mide el doble de largo.
	recorte := domain.Receta{Version: 1, Pasos: []domain.Paso{{Tipo: domain.PasoRecorte, Params: map[string]float64{
		"x": 0, "y": 0, "ancho": 0.5, "alto": 1,
	}}}}
	if err := m.Poner("b", gris(80, 80), 80, 80, image.Pt(800, 400)); err != nil {
		t.Fatal(err)
	}
	if _, ondas, err := m.Espectro(t.Context(), "b", recorte, 0); err != nil || ondas != 160 {
		t.Errorf("de la foto recortada: %v, %v", ondas, err)
	}
	if _, _, err := m.Espectro(t.Context(), "otra", domain.RecetaVacia(), 0); err == nil {
		t.Error("de una foto que no está")
	}
	for _, c := range []struct {
		tipo, texto    string
		espacio        float64
		linea, columna int
	}{
		{domain.PasoEcuaciones, "x = 1 - x", 0, 0, 0},
		{domain.PasoEcuaciones, "x = 1 -", 0, 1, 8},
		{domain.PasoEcuaciones, "x = x\ny = g", 0, 2, 5}, // no hay color que mirar
		{domain.PasoProcedural, "r = g", 0, 0, 0},
		{domain.PasoAplicar, "r = sg", domain.EspacioRGB, 0, 0},
		{domain.PasoAplicar, "r = sg", domain.EspacioLab, 1, 5}, // los canales son otros
	} {
		if l, k := RevisarFormula(domain.Paso{Tipo: c.tipo, Texto: c.texto, Params: map[string]float64{"espacio": c.espacio}}); l != c.linea || k != c.columna {
			t.Errorf("%q: está mal en %d, %d", c.texto, l, k)
		}
	}
}

// Las otras fotos de una receta llegan cuando llegan: hasta entonces se pinta sin ellas, y al
// ponerlas, cambiarlas o quitarlas, lo ya pintado no vale.
//
// VISTO EN ROJO (2026-12-28) sin olvidar lo preparado al llegar otra.
func TestLasOtrasFotosDeLaMesa(t *testing.T) {
	m := Nueva()
	uno := image.Pt(40, 40)
	if err := m.Poner("fuente", gris(40, 40), 40, 40, uno); err != nil {
		t.Fatal(err)
	}
	r, err := Receta([]byte(`{"version":1,"pasos":[{"tipo":"invertir"},{"tipo":"imagen","foto":"x","edicion":[{"tipo":"invertir"}],"params":{"x":0.5,"y":0.5,"ancho":0.5}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	lisa := func(v byte) []byte { return slices.Repeat([]byte{v, v, v, 255}, 100) }
	for _, c := range []struct {
		que  string
		hace func() error
		sale byte
	}{
		{"sin ella", func() error { return nil }, 155},
		{"otra con otro nombre", func() error { return m.Poner(DeOtra+"y", lisa(0), 10, 10, uno) }, 155},
		{"al llegar", func() error { return m.Poner(DeOtra+"x", lisa(250), 10, 10, uno) }, 5},
		{"al cambiarla", func() error { return m.Poner(DeOtra+"x", lisa(200), 10, 10, uno) }, 55},
		{"al quitarla", func() error { m.Quitar(DeOtra + "x"); return nil }, 155},
	} {
		if err := c.hace(); err != nil {
			t.Fatal(err)
		}
		for _, lado := range []int{0, 20} {
			img, err := m.Pintar(t.Context(), "fuente", r, lado)
			if err != nil {
				t.Fatal(err)
			}
			n := img.Rect.Dx()
			if dentro, fuera := img.NRGBAAt(n/2, n/2), img.NRGBAAt(1, 1); dentro.R != c.sale || fuera.R != 155 {
				t.Errorf("%s, a %d: %v dentro y %v fuera", c.que, lado, dentro, fuera)
			}
		}
	}
}

// VISTO EN ROJO (2026-12-28): pintando la receta entera en vez de solo el retoque, y sin mirar cuántas
// casillas se piden.
func TestRetocaSinGeometriaYEnsenyaLaMalla(t *testing.T) {
	m := Nueva()
	pix := gris(80, 40)
	for o := 0; o < len(pix); o += 4 {
		pix[o] = uint8(o / 4 % 80) //nolint:gosec // cabe
	}
	if err := m.Poner("fuente", pix, 80, 40, image.Pt(800, 400)); err != nil {
		t.Fatal(err)
	}
	r, err := Receta([]byte(`{"version":1,"pasos":[
		{"tipo":"clonar","params":{"dx":0.5,"dy":0,"escala":2},"mascara":{"tipo":"pincel","trazos":[{"radio":0.1,"dureza":1,"puntos":[0.25,0.5]}]}},
		{"tipo":"licuar","params":{"modo":0,"fuerza":1},"mascara":{"tipo":"pincel","trazos":[{"radio":0.1,"dureza":0,"puntos":[0.6,0.5,0.8,0.5]}]}},
		{"tipo":"giro","params":{"grados":90}},
		{"tipo":"invertir"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	img, err := m.Retocar(t.Context(), "fuente", r)
	if err != nil || img.Rect != image.Rect(0, 0, 80, 40) {
		t.Fatalf("retocada mide %v (%v)", img.Rect, err)
	}
	// Lo clonado, sin girar ni invertir; lo de al lado, como estaba.
	if a, b := img.NRGBAAt(20, 20), img.NRGBAAt(5, 5); a.R != 60 || a.G != 100 || b.R != 5 {
		t.Errorf("retocada queda %v y %v", a, b)
	}
	malla, err := m.Malla("fuente", r, 40)
	if err != nil || malla.NX != 41 || malla.NY != 21 || len(malla.Puntos) != 41*21 || len(malla.Hielo) != 41*21 {
		t.Fatalf("la malla mide %d×%d (%v)", malla.NX, malla.NY, err)
	}
	if n := malla.Puntos[10*41+28]; n[0] < 0.71 { // estaba en 0,7
		t.Errorf("lo empujado no se mueve: %v", n)
	}
	if n := malla.Puntos[10*41+5]; math.Abs(n[0]-0.125) > 1e-6 {
		t.Errorf("lo de lejos se mueve: %v", n)
	}
	for _, casillas := range []int{0, -3, maxCasillas + 1} {
		if _, err := m.Malla("fuente", r, casillas); err == nil {
			t.Errorf("da una malla de %d casillas", casillas)
		}
	}
	if _, err := m.Retocar(t.Context(), "otra", r); err == nil {
		t.Error("retoca una foto que no está")
	}
	if _, err := m.Malla("otra", r, 40); err == nil {
		t.Error("da la malla de una foto que no está")
	}
}

// Lo que pide el editor para enseñar un cambio de tamaño o de lienzo: con lo que mide la foto de
// verdad, y no la copia con la que se trabaja.
//
// VISTO EN ROJO (2026-12-29) midiendo la copia.
func TestEncuadrarYLoVisible(t *testing.T) {
	m := Nueva()
	pix := bytes.Repeat([]byte{200, 100, 50, 255}, 200*100)
	if err := m.Poner("a", pix, 200, 100, image.Pt(200, 100)); err != nil {
		t.Fatal(err)
	}
	foto := image.Pt(4000, 2000)
	chica := domain.Receta{Version: 1, Pasos: []domain.Paso{
		{Tipo: domain.PasoInvertir},
		{Tipo: domain.PasoTamanyo, Params: map[string]float64{"ancho": 0.05, "alto": 0.05, "modo": 1}},
	}}
	img, err := m.Encuadrar(t.Context(), "a", chica, foto, 200)
	if err != nil || img.Rect != image.Rect(0, 0, 200, 100) || img.Pix[0] != 200 {
		t.Errorf("a un veinteavo: %v, %v", img.Bounds(), err)
	}
	if _, err := m.Encuadrar(t.Context(), "a", chica, image.Pt(0, 9), 200); err == nil {
		t.Error("sin saber lo que mide")
	}
	lienzo := domain.Receta{Version: 1, Pasos: []domain.Paso{
		{Tipo: domain.PasoLienzo, Params: map[string]float64{"x": -0.5, "y": -0.5, "ancho": 2, "alto": 2}},
	}}
	if img, err = m.Encuadrar(t.Context(), "a", lienzo, foto, 0); err != nil || img.Rect != image.Rect(0, 0, 400, 200) {
		t.Fatalf("más lienzo: %v, %v", img.Bounds(), err)
	}
	if err := m.Poner("b", img.Pix, 400, 200, foto); err != nil {
		t.Fatal(err)
	}
	if v, err := m.Visible(t.Context(), "b", lienzo, foto); err != nil || v != image.Rect(2000, 1000, 6000, 3000) {
		t.Errorf("lo visible: %v, %v", v, err)
	}
}

// La vista de una proyección lleva lo que hay debajo de la capa, y ya sin perspectiva.
//
// VISTO EN ROJO (2026-12-29): sin pintar lo de debajo, y con la foto sin su geometría al medir.
func TestLoQueSeEditaDeFrente(t *testing.T) {
	m := Nueva()
	pix := bytes.Repeat([]byte{200, 100, 50, 255}, 200*100)
	for x := range 100 { // la mitad de la izquierda, de otro color
		for y := range 100 {
			copy(pix[4*(200*y+x):], []byte{10, 20, 30, 255})
		}
	}
	if err := m.Poner("a", pix, 200, 100, image.Pt(4000, 2000)); err != nil {
		t.Fatal(err)
	}
	debajo := domain.Receta{Version: 1, Pasos: []domain.Paso{{Tipo: domain.PasoInvertir}}}
	vista := domain.Paso{Tipo: domain.PasoProyeccion, Params: map[string]float64{"modo": 0}, Puntos: []float64{0.5, 0.2, 1, 0, 1, 1, 0.5, 0.8}}
	img, mide, err := m.DeFrente(t.Context(), "a", debajo, vista, 0)
	if err != nil {
		t.Fatal(err)
	}
	if mide != image.Pt(2040, 2000) || img.Rect != image.Rect(0, 0, 102, 100) {
		t.Errorf("mide %v, de %v", img.Rect, mide)
	}
	for _, p := range []image.Point{{X: 2, Y: 2}, {X: 99, Y: 97}, {X: 50, Y: 50}} {
		if c := img.NRGBAAt(p.X, p.Y); c.R != 55 || c.G != 155 || c.A != 255 {
			t.Errorf("en %v hay %v", p, c)
		}
	}
	if img, mide, err = m.DeFrente(t.Context(), "a", debajo, vista, 51); err != nil || img.Rect != image.Rect(0, 0, 51, 50) || mide.X != 2040 {
		t.Errorf("reducida: %v, %v, %v", img.Bounds(), mide, err)
	}
	// Con la foto girada, lo que mide es lo que mide el marco girado.
	debajo.Pasos = append(debajo.Pasos, domain.Paso{Tipo: domain.PasoGiro, Params: map[string]float64{"grados": 90}})
	if err := m.Poner("b", pix, 100, 200, image.Pt(4000, 2000)); err != nil {
		t.Fatal(err)
	}
	vista.Puntos = []float64{0, 0, 1, 0, 1, 1, 0, 1}
	if img, mide, err = m.DeFrente(t.Context(), "b", debajo, vista, 0); err != nil || mide != image.Pt(2000, 4000) || img.Rect != image.Rect(0, 0, 100, 200) {
		t.Errorf("girada: %v, %v, %v", img.Bounds(), mide, err)
	}
	vista.Puntos = []float64{0, 0, 1, 1, 1, 0, 0, 1}
	if _, _, err = m.DeFrente(t.Context(), "a", debajo, vista, 0); err == nil {
		t.Error("cruzada no se puede ver")
	}
	if _, _, err = m.DeFrente(t.Context(), "a", debajo, debajo.Pasos[0], 0); err == nil {
		t.Error("eso no es una vista")
	}
}
