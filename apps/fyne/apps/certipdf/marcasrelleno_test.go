// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// enPapel es un punto del PDF en la primera hoja.
func enPapel(p *Pantalla, x, y float64) fyne.Position {
	s, z := enHoja(p, x, y), p.hojas[0].zoom
	return fyne.NewPos(float32(s[0]*z), float32(s[1]*z))
}

// Un clic pone la marca centrada y negra, y arrastrar le da el tamaño, que se queda para la
// siguiente.
func TestMarcasDeRellenar(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	pulsar := func(x, y float64) {
		t.Helper()
		antes := p.Contenido
		p.hojas[0].r.simple.Tapped(&fyne.PointEvent{Position: enPapel(p, x, y)})
		hasta(t, func() bool { return !p.Trabajando && p.Contenido != antes })
	}
	arrastrar := func(x0, y0, x1, y1 float64) {
		t.Helper()
		antes := p.Contenido
		a, b := enPapel(p, x0, y0), enPapel(p, x1, y1)
		p.hojas[0].Arrastrar(b, fyne.NewDelta(b.X-a.X, b.Y-a.Y))
		p.hojas[0].Soltar()
		hasta(t, func() bool { return !p.Trabajando && p.Contenido != antes })
	}
	es := func(que, tipo string, x, y, ancho, alto float64) {
		t.Helper()
		a := p.Contenido.Anotaciones[len(p.Contenido.Anotaciones)-1]
		cerca := func(a, b float64) bool { return math.Abs(a-b) <= 2.1 } // la caja lleva el grosor
		if r := a.Rect; a.Tipo != tipo || !cerca((r[0]+r[2])/2, x) || !cerca((r[1]+r[3])/2, y) || !cerca(r[2]-r[0], ancho+2) || !cerca(r[3]-r[1], alto+2) {
			t.Errorf("%s: %s en %v; quería %s de %vx%v en %v, %v", que, a.Tipo, r, tipo, ancho, alto, x, y)
		}
		if a.Color == nil || !mismoColor(*a.Color, ColorARGB("#111827")) {
			t.Errorf("%s: de color %v", que, a.Color)
		}
	}
	for i, x := range []struct {
		h           Herramienta
		tipo        string
		ancho, alto float64
	}{
		{PonerVisto, "Ink", 12, 12},
		{PonerAspa, "Ink", 12, 12},
		{PonerPunto, "Circle", 6, 6},
		{PonerAro, "Circle", 14, 14},
		{PonerRaya, "Line", 24, 0},
	} {
		y := 700 - 60*float64(i)
		elegir(p, x.h)
		pulsar(100, y)
		es("de un clic", x.tipo, 100, y, x.ancho, x.alto)
		alto := 20.0
		if x.h == PonerRaya {
			alto = 0
		}
		arrastrar(200, y, 240, y-alto)
		es("arrastrada", x.tipo, 220, y-alto/2, 40, alto)
		pulsar(320, y)
		es("como la última", x.tipo, 320, y, 40, alto)
	}
	if n := len(p.Contenido.Anotaciones); n != 15 {
		t.Errorf("hay %d comentarios", n)
	}
}

// El círculo rodea lo que hay debajo: el relleno elegido para las figuras lo taparía.
func TestElCirculoNoSeRellena(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	p.barra.cambiarTrazo(Elipse, cambioDeTrazo{Relleno: new("#ff0000")})
	for h, verde := range map[Herramienta]uint32{PonerAro: 255, Elipse: 0} {
		elegir(p, h)
		if se := slices.Contains(seRellenan, h); se != (h == Elipse) {
			t.Errorf("la cinta le ofrece relleno a %v: %v", h, se)
		}
		x := map[Herramienta]float64{PonerAro: 100, Elipse: 300}[h]
		antes := p.Contenido
		a, b := enPapel(p, x, 400), enPapel(p, x+60, 340)
		p.hojas[0].Arrastrar(b, fyne.NewDelta(b.X-a.X, b.Y-a.Y))
		p.hojas[0].Soltar()
		hasta(t, func() bool { return !p.Trabajando && p.Contenido != antes })
		abierto(t, p)
		img := p.hojas[0].imagen
		k := float64(img.Bounds().Dx()) / p.Contenido.Paginas[0].Ancho
		if _, g, _, _ := img.At(int((x+30)*k), int((p.Contenido.Paginas[0].Alto-370)*k)).RGBA(); g>>8 != verde {
			t.Errorf("dentro de %v hay %d de verde; quería %d", h, g>>8, verde)
		}
	}
}

// Con la marca en la mano, sobre un comentario se coge, y con él elegido un clic fuera lo
// suelta sin poner otra. Escape lo suelta antes que la herramienta.
func TestLaMarcaPuestaSeCoge(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	elegir(p, PonerVisto)
	pulsar := func(x, y float64) { p.hojas[0].r.simple.Tapped(&fyne.PointEvent{Position: enPapel(p, x, y)}) }
	leido := func(antes *Contenido) {
		t.Helper()
		hasta(t, func() bool { return !p.Trabajando && p.Contenido != antes })
	}
	antes := p.Contenido
	pulsar(100, 400)
	leido(antes)
	pulsar(100, 400)
	h := p.hojas[0]
	if p.Trabajando || !slices.Equal(p.comentarios, []int{0}) || h.marco == nil || !slices.Contains(test.WidgetRenderer(h).Objects(), fyne.CanvasObject(h.marco)) {
		t.Fatalf("pulsarla no la elige: %d", p.comentarios)
	}
	pulsar(300, 300)
	if p.Trabajando || len(p.comentarios) != 0 {
		t.Fatal("un clic fuera no solo la suelta")
	}
	pulsar(100, 400)
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(p.comentarios) != 0 || p.barra.Herramienta != PonerVisto {
		t.Errorf("Escape deja %v con la herramienta %v", p.comentarios, p.barra.Herramienta)
	}
	antes = p.Contenido
	a, b := enPapel(p, 100, 400), enPapel(p, 150, 380)
	h.Arrastrar(b, fyne.NewDelta(b.X-a.X, b.Y-a.Y))
	h.Soltar()
	leido(antes)
	if as := p.Contenido.Anotaciones; len(as) != 1 || math.Abs((as[0].Rect[0]+as[0].Rect[2])/2-150) > 1 {
		t.Errorf("arrastrarla deja %+v", as)
	}
}

// Las marcas llevan su color, que nace negro, y no tocan el de lo demás.
func TestElColorDeLasMarcas(t *testing.T) {
	b := NuevaBarra(identidad)
	b.Herramienta = PonerAspa
	if c := b.trazo().color; c != "#111827" {
		t.Errorf("nace de %s", c)
	}
	sinPista(b.muestrasDeColor()[2]).(*ui.MuestraColor).Tapped(nil)
	azul := ColoresAnotacion[2].Hex
	if c, otra, resto := b.trazo().color, b.trazos.de(PonerAro).color, b.trazos.de(Rectangulo).color; c != azul || otra != azul || resto != ColoresAnotacion[0].Hex {
		t.Errorf("elegir uno deja %s, %s en otra marca y %s en lo demás", c, otra, resto)
	}
}

// La previa es lo que se va a poner.
func TestLaPreviaDeLasMarcas(t *testing.T) {
	t.Parallel()
	g := Gesto{Desde: [2]float64{10, 10}, Hasta: [2]float64{50, 50}}
	for h, quiero := range map[Herramienta][4]bool{ // el centro, la esquina de abajo, el medio de abajo y el de la derecha
		PonerVisto: {false, false, false, true},
		PonerAspa:  {true, true, false, false},
		PonerPunto: {true, false, true, true},
		PonerAro:   {false, false, true, false},
	} {
		img := pintarPrevia(g, h, colorCensura, 4, 460, 460) // a 10 por punto, desde 7
		var got [4]bool
		for i, q := range [][2]int{{30, 30}, {11, 49}, {30, 50}, {37, 30}} {
			_, _, _, a := img.At((q[0]-7)*10, (q[1]-7)*10).RGBA()
			got[i] = a > 0
		}
		if got != quiero {
			t.Errorf("la de %v es %v; quería %v", h, got, quiero)
		}
	}
}
