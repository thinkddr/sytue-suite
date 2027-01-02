// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package visores

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
)

func foto(w, h int, de func(x, y int) color.NRGBA) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			m.SetNRGBA(x, y, de(x, y))
		}
	}
	return m
}

func lisaDe(w, h int, c color.NRGBA) *image.NRGBA {
	return foto(w, h, func(int, int) color.NRGBA { return c })
}

// puestos son los puntos que no son del fondo.
func puestos(m, detras *image.NRGBA) (sale []image.Point) {
	for y := range m.Rect.Dy() {
		for x := range m.Rect.Dx() {
			if m.NRGBAAt(x, y) != detras.NRGBAAt(x, y) {
				sale = append(sale, image.Pt(x, y))
			}
		}
	}
	return sale
}

func filas(p []image.Point) []int {
	sale := make([]int, 0, len(p))
	for _, q := range p {
		sale = append(sale, q.Y)
	}
	slices.Sort(sale)
	return slices.Compact(sale)
}

func columnas(p []image.Point) (desde, hasta int) {
	desde = math.MaxInt
	for _, q := range p {
		desde, hasta = min(desde, q.X), max(hasta, q.X)
	}
	return desde, hasta
}

var (
	naranja = color.NRGBA{R: 200, G: 100, B: 50, A: 255}
	gris    = color.NRGBA{R: 128, G: 128, B: 128, A: 255}
)

// VISTO EN ROJO (2026-12-30): del revés, y sin repartir el desfile.
func TestLasOndasPonenCadaTonoEnSuAltura(t *testing.T) {
	media := foto(512, 40, func(x, _ int) color.NRGBA { // naranja a la izquierda y nada a la derecha
		if x < 256 {
			return naranja
		}
		return color.NRGBA{}
	})
	onda := Dibujar(media, nil, Onda, 1)
	if onda.Rect.Dx() != Ancho || onda.Rect.Dy() != Alto {
		t.Fatalf("mide %v", onda.Rect)
	}
	p := puestos(onda, deOnda())
	if f := filas(p); !slices.Equal(f, []int{55, 155, 205}) {
		t.Errorf("los tonos están en las filas %v", f)
	}
	if de, a := columnas(p); de != 0 || a != 255 {
		t.Errorf("van de la columna %d a la %d", de, a)
	}
	for i, y := range []int{55, 155, 205} {
		c := onda.NRGBAAt(10, y)
		canales := [3]uint8{c.R, c.G, c.B}
		if slices.Max(canales[:]) != canales[i] {
			t.Errorf("en la fila %d hay %v", y, c)
		}
	}
	desfile := Dibujar(media, nil, Desfile, 1)
	for i, y := range []int{55, 155, 205} {
		var suyos []image.Point
		for _, q := range puestos(desfile, deDesfile()) {
			if q.Y == y {
				suyos = append(suyos, q)
			}
		}
		de, a := columnas(suyos)
		if quiero := i * Ancho / 3; de != quiero || a != quiero+84 {
			t.Errorf("la banda %d va de %d a %d", i, de, a)
		}
	}
	// 0,2126·200 + 0,7152·100 + 0,0722·50 = 117,65
	if f := filas(puestos(Dibujar(media, nil, Intensidad, 1), deOnda())); !slices.Equal(f, []int{255 - 117}) {
		t.Errorf("la luz está en la fila %v", f)
	}
}

// VISTO EN ROJO (2026-12-30): con el rojo hacia abajo.
func TestElVectorscopioDiceHaciaDondeTiranLosColores(t *testing.T) {
	donde := func(c color.NRGBA) image.Point {
		p := puestos(Dibujar(lisaDe(8, 8, c), nil, Vector, 1), detrasDelVector())
		if len(p) != 1 {
			t.Fatalf("%v sale en %v", c, p)
		}
		return p[0].Sub(image.Pt(Alto/2, Alto/2))
	}
	if p := donde(gris); p != (image.Point{}) {
		t.Errorf("el gris, en %v", p)
	}
	if p := donde(color.NRGBA{R: 255, A: 255}); p.Y != -Alto/2 || p.X > -20 || p.X < -40 {
		t.Errorf("el rojo, en %v", p)
	}
	if p := donde(color.NRGBA{B: 255, A: 255}); p.X != Alto/2-1 || p.Y < 5 || p.Y > 20 {
		t.Errorf("el azul, en %v", p)
	}
	// Una piel clara y una oscura, las dos por la misma línea.
	for _, piel := range []color.NRGBA{{R: 224, G: 172, B: 140, A: 255}, {R: 110, G: 70, B: 48, A: 255}} {
		p := donde(piel)
		if grados := math.Atan2(float64(-p.Y), float64(p.X)) * 180 / math.Pi; math.Abs(grados-123) > 12 {
			t.Errorf("la piel %v va a %.0f grados", piel, grados)
		}
	}
	// La línea está dibujada, y las de los seis colores.
	m := detrasDelVector()
	cr, cb := math.Sincos(123 * math.Pi / 180)
	if c := m.NRGBAAt(Alto/2+int(cb*80), Alto/2-int(cr*80)); c.R < 40 || c.R != c.G {
		t.Errorf("en la línea de la piel hay %v", c)
	}
	if c := m.NRGBAAt(Alto/2+90, Alto/2+8); c.B < 60 || c.R > 30 {
		t.Errorf("en la del azul hay %v", c)
	}
}

// VISTO EN ROJO (2026-12-30): con la frecuencia hasta la mitad, y sin mirar cuál de los colores manda.
func TestLaDensidadPoneCadaOndaEnSuSitio(t *testing.T) {
	// Una onda de negro a blanco cada ocho píxeles: a un cuarto de la más fina, y cero decibelios.
	rayas := foto(512, 300, func(x, _ int) color.NRGBA {
		v := uint8(127.5 + 127.5*math.Sin(2*math.Pi*float64(x)/8) + 0.5)
		return color.NRGBA{R: v, G: v, B: v, A: 255}
	})
	p := puestos(Dibujar(rayas, nil, Densidad, 1), deDecibels())
	alta := slices.MinFunc(p, func(a, b image.Point) int { return a.Y - b.Y })
	if alta.Y > 1 || alta.X != Ancho/4 {
		t.Errorf("la onda está en %v", alta)
	}
	// Con la mitad de fuerza, seis decibelios menos.
	flojas := foto(512, 300, func(x, _ int) color.NRGBA {
		return color.NRGBA{B: uint8(127.5 + 63.75*math.Sin(2*math.Pi*float64(x)/8) + 0.5), A: 255}
	})
	img := Dibujar(flojas, nil, Densidad, 1)
	alta = slices.MinFunc(puestos(img, deDecibels()), func(a, b image.Point) int { return a.Y - b.Y })
	// Y solo está en uno de los tres canales: 4,8 menos. De 100, en 256 filas.
	if quiero := 27; alta.X != Ancho/4 || abs(alta.Y-quiero) > 1 {
		t.Errorf("la floja está en %v, y toca en la fila %d", alta, quiero)
	}
	if c := img.NRGBAAt(alta.X, alta.Y); c.B < 80 || c.R > c.B/2 {
		t.Errorf("manda el azul, y se ve %v", c)
	}
}

func abs(x int) int { return max(x, -x) }

// Lo seleccionado puede venir a otro tamaño, y en la densidad cuenta el rectángulo en el que está.
//
// VISTO EN ROJO (2026-12-30): sin mirar la selección, y leyéndola a su tamaño y no al de la foto.
func TestSoloCuentaLoSeleccionado(t *testing.T) {
	mitades := foto(300, 200, func(x, _ int) color.NRGBA {
		if x < 150 {
			return naranja
		}
		return gris
	})
	coge := image.NewAlpha(image.Rect(0, 0, 60, 40))
	for y := range 40 {
		for x := 30; x < 60; x++ {
			coge.SetAlpha(x, y, color.Alpha{A: 200})
		}
	}
	if f := filas(puestos(Dibujar(mitades, coge, Onda, 1), deOnda())); !slices.Equal(f, []int{127}) {
		t.Errorf("solo hay gris, y se ven las filas %v", f)
	}
	n := Contar(mitades, coge)
	if n.Pixeles != 150*200 || n.Canales[Rojo][128] != n.Pixeles {
		t.Errorf("cuenta %d píxeles", n.Pixeles)
	}
	if donde := loQueCoge(mitades, coge); donde != image.Rect(150, 0, 300, 200) {
		t.Errorf("está en %v", donde)
	}
	// La raya que hay fuera no es una onda de lo seleccionado, y dentro no hay ninguna.
	conRaya := foto(300, 200, func(x, _ int) color.NRGBA {
		if x == 60 {
			return naranja
		}
		return gris
	})
	if p := puestos(Dibujar(conRaya, coge, Densidad, 1), deDecibels()); len(p) > 0 {
		t.Errorf("en lo liso hay %d ondas", len(p))
	}
	nada := image.NewAlpha(image.Rect(0, 0, 60, 40))
	for _, cual := range []string{Onda, Desfile, Intensidad, Vector, Densidad} {
		if !Vale(cual) {
			t.Errorf("%s no vale", cual)
		}
		antes := Dibujar(mitades, nada, cual, 1)
		if len(puestos(Dibujar(mitades, nil, cual, 1), antes)) == 0 {
			t.Errorf("%s no dibuja nada", cual)
		}
		// Lo de detrás no se queda con lo dibujado.
		if p := puestos(Dibujar(mitades, nada, cual, 1), antes); len(p) > 0 {
			t.Errorf("%s: sin nada seleccionado salen %d puntos", cual, len(p))
		}
	}
	if Vale("otro") {
		t.Error("hay un visor que no existe")
	}
}

func TestLaGananciaAviva(t *testing.T) {
	ruido := foto(256, 256, func(x, y int) color.NRGBA {
		v := uint8((x*x*7 + y*y*13 + x*y) % 251)
		return color.NRGBA{R: v, G: v, B: v, A: 255}
	})
	luz := func(ganancia float64) (suma int) {
		for _, v := range Dibujar(ruido, nil, Onda, ganancia).Pix {
			suma += int(v)
		}
		return suma
	}
	if a, b, c := luz(0.5), luz(1), luz(2); a >= b || b >= c {
		t.Errorf("con más ganancia se ve menos: %d, %d y %d", a, b, c)
	}
}

func TestContarYMedir(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 5, 1))
	copy(m.Pix, []uint8{
		10, 0, 255, 255,
		20, 0, 255, 255,
		20, 0, 255, 128,
		50, 0, 255, 255,
		99, 99, 99, 0, // no se ve
	})
	n := Contar(m, nil)
	if n.Pixeles != 4 {
		t.Fatalf("cuenta %d", n.Pixeles)
	}
	if r := n.Medir(Rojo); r != (Medidas{Media: 25, Desviacion: 15, Mediana: 20, Minimo: 10, Maximo: 50}) {
		t.Errorf("del rojo dice %+v", r)
	}
	if a := n.Medir(Azul); a != (Medidas{Media: 255, Mediana: 255, Minimo: 255, Maximo: 255}) {
		t.Errorf("del azul dice %+v", a)
	}
	for tono, quiero := range map[int]float64{0: 0, 9: 0, 10: 25, 20: 75, 49: 75, 50: 100, 255: 100} {
		if h := n.Hasta(Rojo, tono); h != quiero {
			t.Errorf("hasta el %d hay un %g %%", tono, h)
		}
	}
	vacia := Contar(image.NewNRGBA(image.Rect(0, 0, 3, 3)), nil)
	if vacia.Medir(Luz) != (Medidas{}) || vacia.Hasta(Luz, 255) != 0 {
		t.Error("de nada, algo")
	}
}
