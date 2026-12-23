// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLaCajaHuecaPintaElBordeDeLaWebAUnoYADos: una caja ConTrazo sin relleno es el
// `border border-border rounded-md` sin fondo de la web. Su filete cae en UN píxel de CSS
// —uno de dispositivo a ×1, dos a ×2—, del color del borde compuesto sobre lo que haya
// detrás, y por dentro se ve lo de detrás.
//
// Lo esperado, a mano, con el `--sytue-border` de colors.css sobre el `bg` de la página
// (source-over en sRGB a 8 bits, el alfa guardado en un byte: 0,14 × 255 = 35,7 → 36,
// a = 36/255 = 0,1412):
//
//	claro   rgba(15,29,32,.14) sobre #f5f7f8 (245,247,248):
//	        245 + (15−245)·0,1412 = 212,53 · 247 + (29−247)·0,1412 = 216,22 ·
//	        248 + (32−248)·0,1412 = 217,51 → (213,216,218); Chromium (212,216,218)
//	oscuro  rgba(229,235,236,.14) sobre #161b1d (22,27,29):
//	        22 + (229−22)·0,1412 = 51,22 · 27 + (235−27)·0,1412 = 56,37 ·
//	        29 + (236−29)·0,1412 = 58,22 → (51,56,58); Chromium (50,56,57)
//
// Medido en Chromium 158 con una caja de 200×60 en (20,20), a ×1 y a ×2: el canto es una
// fila y una columna a ×1 y dos a ×2, y lo de dentro, el `bg` sin tocar. El pintor de
// Fyne y Chromium redondean distinto en un nivel, de ahí el margen de uno.
//
// Y si el relleno pasa a opaco (un hover que pinta la fila), la caja vuelve a ser de dos
// rectángulos: el borde sobre `surface`, a mano, es (221,223,224) en claro —
// 255 + (15−255)·0,1412 = 221,12 · 255 + (29−255)·0,1412 = 223,09 · 255 + (32−255)·0,1412
// = 223,52— y (57,62,64) en oscuro sobre #1d2224 (29,34,36) —29 + 200·0,1412 = 57,24 ·
// 34 + 201·0,1412 = 62,38 · 36 + 200·0,1412 = 64,24—. Al volver a transparente, hueca otra
// vez.
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay` y el código de antes en una copia):
// con el trazo de `canvas.Rectangle` a medio píxel del canto, a ×1 el filete sale a media
// fuerza y repartido en dos píxeles —(229,232,233) en claro y (36,41,43) en oscuro—, uno
// dentro de la caja arriba y a la izquierda y otro fuera abajo y a la derecha: 32 fallos,
// todos a ×1 (a ×2 el trazo de entonces ya caía entero). También con cinco mutantes del
// anillo: sin las franjas de los lados (24 fallos), sin el contorno de dentro, con Pintar
// sin volver a hueca, con las franjas sin seguir a MoverCaja y con el anillo a media
// fuerza (48 cada uno).
func TestLaCajaHuecaPintaElBordeDeLaWebAUnoYADos(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                string
		fondo, canto, opaco color.NRGBA
		relleno             string
	}{
		{"claro", color.NRGBA{245, 247, 248, 255}, color.NRGBA{213, 216, 218, 255}, color.NRGBA{221, 223, 224, 255}, "surface"},
		{"oscuro", color.NRGBA{22, 27, 29, 255}, color.NRGBA{51, 56, 58, 255}, color.NRGBA{57, 62, 64, 255}, "surface"},
	} {
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		if got := tema.Color("bg", v); got != caso.fondo {
			t.Fatalf("%s: el `bg` es %v y la cuenta se hizo con %v", caso.tema, got, caso.fondo)
		}
		for _, esc := range []float32{1, 2} {
			caja := NuevaCaja(color.NRGBA{}, tema.Color("border", v), tema.RadioMD).ConTrazo()
			MoverCaja(caja, fyne.NewPos(20, 20), fyne.NewSize(200, 60))
			pintar := func() (func(x, y float32) color.NRGBA, int) {
				fondo := fcanvas.NewRectangle(caso.fondo)
				fondo.Resize(fyne.NewSize(240, 100))
				img := pintaA(t, esc, 240, 100, append([]fyne.CanvasObject{fondo}, caja.Objetos()...)...)
				return func(x, y float32) color.NRGBA { return px(img, int(x*esc), int(y*esc)) }, int(esc)
			}
			mirar := func(que string, canto, dentro color.NRGBA) {
				t.Helper()
				p, e := pintar()
				for i := range e {
					d := float32(i) / esc
					for _, punto := range []struct {
						donde string
						x, y  float32
					}{{"arriba", 120, 20 + d}, {"abajo", 120, 79 + d}, {"izquierda", 20 + d, 50}, {"derecha", 219 + d, 50}} {
						if got := p(punto.x, punto.y); !cercaDe(got, canto, 1) {
							t.Errorf("%s ×%g %s: el canto de %s (píxel %d) pinta %v y va %v", caso.tema, esc, que, punto.donde, i, got, canto)
						}
					}
				}
				for _, punto := range [][2]float32{{120, 21}, {120, 78}, {21, 50}, {218, 50}, {120, 50}} {
					if got := p(punto[0], punto[1]); !cercaDe(got, dentro, 1) {
						t.Errorf("%s ×%g %s: por dentro, en %v, pinta %v y va %v", caso.tema, esc, que, punto, got, dentro)
					}
				}
				for _, punto := range [][2]float32{{120, 19}, {120, 80}, {19, 50}, {220, 50}} {
					if got := p(punto[0], punto[1]); !cercaDe(got, caso.fondo, 1) {
						t.Errorf("%s ×%g %s: fuera de la caja, en %v, pinta %v y va el fondo %v", caso.tema, esc, que, punto, got, caso.fondo)
					}
				}
			}
			mirar("hueca", caso.canto, caso.fondo)
			superficie := tema.Color(caso.relleno, v)
			caja.Pintar(superficie, tema.Color("border", v))
			mirar("con relleno opaco", caso.opaco, superficie)
			caja.Pintar(color.NRGBA{}, tema.Color("border", v))
			mirar("hueca otra vez", caso.canto, caso.fondo)
		}
	}
}

// TestLaCajaHuecaFraccionariaNoSePisaNiSeEscalona: la caja hueca de una medida con
// decimales —la de un texto de 20,5 de alto con su `p-*`, lo normal en un layout— tiene
// el mismo canto nítido que la de medidas enteras, sin un píxel más oscuro donde se
// juntan dos franjas del anillo ni una esquina que se sale una columna del lado.
//
// Medido en Chromium 158 con `border border-border rounded-md` sin fondo, en (20,5;
// 120,5) de 200×60,5 y en (20,25; 220,75) de 200,25×60,25, a ×1 y a ×2: el canto es una
// fila y una columna a ×1 y dos a ×2, y ningún píxel de la caja pasa del color del canto
// —(212,216,218) en claro, (50,56,57) en oscuro—: lo más oscuro en claro es el canto y lo
// más claro en oscuro, también. El canto, a mano, es el de
// TestLaCajaHuecaPintaElBordeDeLaWebAUnoYADos: (213,216,218) y (51,56,58).
//
// A ×1,5 —una pantalla al 150 %— el canto es píxel y medio y no hay columna que mirar,
// pero tampoco ahí puede haber un píxel más oscuro que el canto ni nada fuera de la
// caja. Y una caja de 4,5 de ancho, sin sitio para dos lados, es de una franja.
//
// Dónde cae la caja es la cuenta de Fyne y no la de Chromium: el origen redondeado y el
// tamaño redondeado hacia arriba, ⌈60,5⌉ = 61 filas a ×1 donde Chromium ajusta el canto
// de abajo a la fila 180 y da 60. Es como coloca el pintor cualquier rectángulo, y como
// se pintaba la caja opaca de dos rectángulos que esta sustituye.
//
// VISTO EN ROJO (2026-12-13, con `go test -overlay` y el anillo de antes en una copia,
// con los cortes donde acabara el radio y cada franja a su propia proporción): falla en
// las cuatro medidas a ×1, en la de cuartos a ×2 y en dos a ×1,5, en claro y en oscuro.
// En (20; 20,5) de 200×60,5 a ×1 el arranque de cada esquina de abajo, (20,75) y
// (219,75), salía (186,191,193) en claro —el borde pintado dos veces— y (75,80,82) en
// oscuro, y el canto de abajo caía en la fila 80 con los lados bajando hasta la 81; con
// 200,25 de ancho, el lado derecho iba en la columna 219 y las esquinas, en la 220.
// También con siete mutantes del arreglo: cortes al píxel y no al tramo (sale a ×1,5),
// cada franja a su proporción, los lados sin ajustar al tramo, el de la derecha en
// `ancho − borde`, sin la franja sola de una caja estrecha, el radio sin pasar a
// píxeles (sale en la esquina a ×2) y el grosor sin pasar a píxeles.
func TestLaCajaHuecaFraccionariaNoSePisaNiSeEscalona(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema         string
		fondo, canto color.NRGBA
	}{
		{"claro", color.NRGBA{245, 247, 248, 255}, color.NRGBA{213, 216, 218, 255}},
		{"oscuro", color.NRGBA{22, 27, 29, 255}, color.NRGBA{51, 56, 58, 255}},
	} {
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		if got := tema.Color("bg", v); got != caso.fondo {
			t.Fatalf("%s: el `bg` es %v y la cuenta se hizo con %v", caso.tema, got, caso.fondo)
		}
		// Entre el fondo y el canto, canal a canal, con uno de margen.
		entre := func(c color.NRGBA) bool {
			dentro := func(v, a, b uint8) bool { return int(v) >= int(min(a, b))-1 && int(v) <= int(max(a, b))+1 }
			return dentro(c.R, caso.fondo.R, caso.canto.R) && dentro(c.G, caso.fondo.G, caso.canto.G) && dentro(c.B, caso.fondo.B, caso.canto.B)
		}
		for _, geo := range []struct{ x, y, w, h float32 }{
			{20.5, 20.5, 200, 60.5},
			{20.25, 20.75, 200.25, 60.25},
			{20, 20.5, 200, 60.5},
			{20, 20, 200.25, 60},
			{20, 20.5, 4.5, 30},
		} {
			for _, esc := range []float32{1, 1.5, 2} {
				que := fmt.Sprintf("%s ×%g, %g×%g en (%g; %g)", caso.tema, esc, geo.w, geo.h, geo.x, geo.y)
				caja := NuevaCaja(color.NRGBA{}, tema.Color("border", v), tema.RadioMD).ConTrazo()
				MoverCaja(caja, fyne.NewPos(geo.x, geo.y), fyne.NewSize(geo.w, geo.h))
				fondo := fcanvas.NewRectangle(caso.fondo)
				fondo.Resize(fyne.NewSize(240, 100))
				img := pintaA(t, esc, 240, 100, append([]fyne.CanvasObject{fondo}, caja.Objetos()...)...)
				redondo := func(v float32) int { return int(math.Round(float64(v * esc))) }
				techo := func(v float32) int { return int(math.Ceil(float64(v * esc))) }
				x0, y0 := redondo(geo.x), redondo(geo.y)
				x1, y1 := x0+techo(geo.w)-1, y0+techo(geo.h)-1
				e := int(esc)
				b := img.Bounds()
				malos := 0
				for y := range b.Dy() {
					for x := range b.Dx() {
						got := px(img, x, y)
						fuera := x < x0 || x > x1 || y < y0 || y > y1
						if (fuera && !cercaDe(got, caso.fondo, 1)) || (!fuera && !entre(got)) {
							malos++
							if malos <= 4 {
								t.Errorf("%s: el píxel (%d,%d) pinta %v; la caja va de (%d,%d) a (%d,%d) y todo lo suyo, entre el fondo %v y el canto %v", que, x, y, got, x0, y0, x1, y1, caso.fondo, caso.canto)
							}
						}
					}
				}
				if float32(e) != esc {
					continue // a ×1,5 el canto es píxel y medio: basta con que nada se pise
				}
				// Los tramos rectos, de esquina a esquina: el canto, `e` píxeles pegados al
				// borde de la caja, y a continuación lo de detrás.
				r := techo(tema.RadioMD)
				mirar := func(donde string, x, y int, canto bool) {
					t.Helper()
					quiero := caso.fondo
					if canto {
						quiero = caso.canto
					}
					if got := px(img, x, y); !cercaDe(got, quiero, 1) && malos < 40 {
						malos++
						t.Errorf("%s: %s, el píxel (%d,%d) pinta %v y va %v", que, donde, x, y, got, quiero)
					}
				}
				for y := y0 + r; y <= y1-r; y++ {
					for i := range e {
						mirar("lado izquierdo", x0+i, y, true)
						mirar("lado derecho", x1-i, y, true)
					}
					mirar("dentro del lado izquierdo", x0+e, y, false)
					mirar("dentro del lado derecho", x1-e, y, false)
				}
				for x := x0 + r; x <= x1-r; x++ {
					for i := range e {
						mirar("arriba", x, y0+i, true)
						mirar("abajo", x, y1-i, true)
					}
					mirar("bajo el canto de arriba", x, y0+e, false)
					mirar("sobre el canto de abajo", x, y1-e, false)
				}
				// A ×2, la esquina con el radio entero: dos píxeles en diagonal desde cada
				// vértice todavía es lo de detrás, como en Chromium (245 en claro).
				if e == 2 && geo.w >= 2*tema.RadioMD {
					for _, v := range [][2]int{{x0 + 2, y0 + 2}, {x1 - 2, y0 + 2}, {x0 + 2, y1 - 2}, {x1 - 2, y1 - 2}} {
						mirar("en la esquina", v[0], v[1], false)
					}
				}
			}
		}
	}
}
