// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

// TestLaFilaOcultaSeEnciendeBajoElPuntero: la fila de un valor fuera del filtro lleva
// `hover:bg-bg-subtle` (SlicerPanel.tsx), y dentro de `.sytue-papel` es el `bg-subtle` del
// papel en los dos temas: neutral-100 #f0f2f3, opaco, (240, 242, 243). Con sus esquinas
// `rounded-sm` y su tinta de siempre, `text-subtle`. La elegida no cambia: su
// `bg-selected` no lleva `hover:`. Y no se enciende ninguna en el `p-1` de la lista, a un
// lado del botón, ni al salir el puntero de la tarjeta.
//
// Chromium (el SheetSlicer real dentro de `.sytue-editor`, con el puntero de Playwright),
// igual en claro y en oscuro: la fila oculta pasa de (255, 255, 255) a (240, 242, 243) al
// instante —el botón no tiene `transition`—, su tinta sigue en rgb(84, 101, 105) y su
// esquina en (255, 255, 255); la elegida sigue en (232, 245, 246) con el puntero encima; y
// con el puntero en el relleno de la lista, a 2 px del botón, no hay `:hover`.
//
// Pulsar usa la misma cuenta que el puntero (`filaEn`): sobre la fila la alterna, y en el
// relleno de la lista o en el pie no hace nada, como en la web.
//
// VISTO EN ROJO (2026-12-13) con la segmentación de antes, que no seguía el puntero: la
// fila oculta seguía en (255, 255, 255) con el puntero encima, y pulsar en el relleno de
// la izquierda alternaba la fila, porque la pulsación miraba solo la altura. Y con estos
// mutantes: el `bg-subtle` del tema, (236, 238, 239) en claro y (42, 47, 49) en oscuro; la
// fila elegida también encendida, (240, 242, 243) en vez de (232, 245, 246); sin mirar los
// lados del botón, encendida con el puntero en el relleno; sin apagarla al salir,
// encendida; sin esquinas, (240, 242, 243) en la esquina; con la tinta del texto cambiada
// a `text`, (26, 53, 65); y con la pulsación de antes y el puntero nuevo, otra vez el
// relleno. En la revisión, con el fondo un píxel más alto por arriba y por abajo: la última
// fila de la de encima y la primera de la de debajo salían (240, 242, 243).
func TestLaFilaOcultaSeEnciendeBajoElPuntero(t *testing.T) {
	for _, modo := range []string{"claro", "oscuro"} {
		conModo(t, modo)
		c := lienzoDePrueba()
		conOculto := strings.Replace(libroConGrafico, `"autofilter":{"row":0,"c1":0,"c2":2}`,
			`"autofilter":{"row":0,"c1":0,"c2":2,"excl":{"0":["Sur"]}}`, 1)
		// Una fila sin región, para que «(Vacías)» quede debajo de «Sur».
		conOculto = strings.Replace(conOculto, `"cells":{`, `"cells":{"C9":"1",`, 1)
		if conOculto == libroConGrafico || !c.Cargar(conOculto) {
			t.Fatal("no se abrió el libro con un valor fuera del filtro")
		}
		tarjeta := nuevaTarjetaSegmentacion(c, "s1")
		r := test.WidgetRenderer(tarjeta).(*tarjetaSegRenderer)
		tam := tarjeta.MinSize()
		tarjeta.Resize(tam)
		const m = 10 // la tarjeta, a 10 del borde de la captura, sobre gris
		tarjeta.Move(fyne.NewPos(m, m))
		mirar := func() image.Image {
			gris := fcanvas.NewRectangle(grisDeFondo)
			gris.Resize(fyne.NewSize(tam.Width+2*m, tam.Height+2*m))
			img := pinta(t, tam.Width+2*m, tam.Height+2*m, gris, tarjeta)
			guarda(t, img)
			return img
		}

		activa, _, entradas := tarjeta.estado()
		sur, elegida := -1, -1
		for i, e := range entradas {
			switch {
			case e.Valor == "Sur" && e.Oculto:
				sur = i
			case !e.Oculto && elegida < 0:
				elegida = i
			}
		}
		if !activa || sur < 0 || elegida < 0 {
			t.Fatalf("%s: la segmentación de prueba no tiene una fila oculta y una elegida: %v", modo, entradas)
		}
		if sur == 0 || sur+1 >= len(entradas) || entradas[sur-1].Oculto || entradas[sur+1].Oculto {
			t.Fatalf("%s: la fila oculta no tiene una elegida encima y otra debajo: %v", modo, entradas)
		}
		// Cada botón: tras el borde, la cabecera y el `p-1` de la lista, de lado a lado
		// menos ese `p-1`.
		xFila := 1 + rellenoListaSeg
		anchoFila := tam.Width - 2*xFila
		yFila := func(i int) float32 { return 1 + altoCabeceraTarjeta + rellenoListaSeg + float32(i)*altoFilaSeg() }
		medio := func(i int) float32 { return yFila(i) + altoFilaSeg()/2 }
		puntero := func(x, y float32) *desktop.MouseEvent {
			return &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, y)}}
		}
		type caso struct {
			que    string
			x, y   float32
			quiero color.NRGBA
		}
		comprobar := func(cuando string, img image.Image, casos ...caso) {
			t.Helper()
			for _, p := range casos {
				if got := px(img, m+p.x, m+p.y); !cerca(got, p.quiero) {
					t.Errorf("%s, %s: %s pinta %v y en la web %v", modo, cuando, p.que, got, p.quiero)
				}
			}
		}

		comprobar("en reposo", mirar(),
			caso{"la fila oculta", xFila + 3, medio(sur), blanco},
			caso{"la fila elegida", xFila + 3, medio(elegida), elegidaPapel},
		)

		tarjeta.MouseIn(puntero(xFila+anchoFila/2, medio(sur)))
		comprobar("con el puntero en la fila oculta", mirar(),
			caso{"la fila oculta, junto al texto", xFila + 3, medio(sur), pasoPapel},
			caso{"la fila oculta, a la derecha", xFila + anchoFila - 3, medio(sur), pasoPapel},
			caso{"la esquina de la fila oculta", xFila, yFila(sur), blanco},
			caso{"la fila elegida", xFila + 3, medio(elegida), elegidaPapel},
			// El fondo es el botón y nada más: su primera y su última fila de píxeles, y las
			// de los botones de al lado, elegidos, intactas. Chromium: (240, 242, 243) arriba
			// y abajo de la fila, y (232, 245, 246) justo encima y justo debajo.
			caso{"la primera fila de píxeles de la oculta", xFila + anchoFila/2, yFila(sur) + 0.25, pasoPapel},
			caso{"la última fila de píxeles de la oculta", xFila + anchoFila/2, yFila(sur+1) - 0.25, pasoPapel},
			caso{"la fila de encima, elegida", xFila + anchoFila/2, yFila(sur) - 0.25, elegidaPapel},
			caso{"la fila de debajo, elegida", xFila + anchoFila/2, yFila(sur+1) + 0.25, elegidaPapel},
		)
		for _, tx := range r.textos {
			if tx.Text == "Sur" {
				if got := color.NRGBAModel.Convert(tx.Color).(color.NRGBA); got != sutilPapel {
					t.Errorf("%s: la fila oculta bajo el puntero va en %v y en la web %v", modo, got, sutilPapel)
				}
			}
		}

		tarjeta.MouseMoved(puntero(xFila+anchoFila/2, medio(elegida)))
		comprobar("con el puntero en la fila elegida", mirar(),
			caso{"la fila elegida", xFila + 3, medio(elegida), elegidaPapel},
			caso{"la fila oculta", xFila + 3, medio(sur), blanco},
		)

		tarjeta.MouseMoved(puntero(xFila-2, medio(sur)))
		comprobar("con el puntero en el relleno de la lista", mirar(),
			caso{"la fila oculta", xFila + 3, medio(sur), blanco},
		)

		tarjeta.MouseMoved(puntero(xFila+anchoFila/2, medio(sur)))
		tarjeta.MouseOut()
		comprobar("con el puntero fuera", mirar(),
			caso{"la fila oculta", xFila + 3, medio(sur), blanco},
		)

		// Pulsar: en el relleno de al lado y en el pie, nada; sobre la fila, la alterna.
		oculta := func() bool {
			_, _, es := tarjeta.estado()
			return es[sur].Oculto
		}
		tarjeta.Tapped(&fyne.PointEvent{Position: fyne.NewPos(xFila-2, medio(sur))})
		tarjeta.Tapped(&fyne.PointEvent{Position: fyne.NewPos(tam.Width/2, tam.Height-3)})
		if !oculta() {
			t.Errorf("%s: pulsar en el relleno de la lista o en el pie ha alternado «Sur»", modo)
		}
		tarjeta.Tapped(&fyne.PointEvent{Position: fyne.NewPos(xFila+anchoFila/2, medio(sur))})
		if oculta() {
			t.Errorf("%s: pulsar sobre la fila de «Sur» no la ha elegido", modo)
		}
	}
}

// TestElPieDeLaSegmentacionNoEsUnaFila: con más valores de los que caben en el `max-h-56`
// de la lista, las filas de más quedan recortadas bajo el pie (`overflow-auto`). En la web,
// pulsar el pie o pasar por él no toca ninguna; aquí, la cuenta de la fila tiene que parar
// donde acaba la lista.
//
// VISTO EN ROJO (2026-12-13) con la pulsación de antes, que miraba solo la altura desde la
// primera fila, y con `filaEn` sin el tope de abajo: pulsar el pie alternaba la fila 12,
// que está debajo, y pasar por él la encendía.
func TestElPieDeLaSegmentacionNoEsUnaFila(t *testing.T) {
	var celdas []string
	for i := 1; i <= 15; i++ {
		celdas = append(celdas, fmt.Sprintf(`"A%d":"V%02d"`, i+1, i))
	}
	libro := `{"active":0,"sheets":[{"name":"Hoja1","cells":{"A1":"Zona",` + strings.Join(celdas, ",") +
		`},"autofilter":{"row":0,"c1":0,"c2":0,"excl":{"0":["V12"]}},"slicers":[{"id":"s1","col":0,"x":20,"y":20}]}]}`
	c := lienzoDePrueba()
	if !c.Cargar(libro) {
		t.Fatal("no se abrió el libro de quince valores")
	}
	tarjeta := nuevaTarjetaSegmentacion(c, "s1")
	r := test.WidgetRenderer(tarjeta).(*tarjetaSegRenderer)
	tam := tarjeta.MinSize()
	tarjeta.Resize(tam)
	_, _, entradas := tarjeta.estado()
	if len(entradas) < 15 || entradas[11].Valor != "V12" || !entradas[11].Oculto {
		t.Fatalf("la segmentación de prueba no tiene la fila 12 oculta: %v", entradas)
	}
	pie := r.lineaPie.Position().Y + 5
	if y := 1 + altoCabeceraTarjeta + rellenoListaSeg + 11*altoFilaSeg(); pie < y || pie >= y+altoFilaSeg() {
		t.Fatalf("el pie (%v) no cae sobre la fila 12 (%v): la prueba no mira lo que cree", pie, y)
	}
	enElPie := fyne.NewPos(tam.Width/2, pie)
	tarjeta.MouseIn(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: enElPie}})
	if i := tarjeta.filaEncima(tarjeta.filasLista); i >= 0 {
		t.Errorf("con el puntero en el pie se enciende la fila %d", i+1)
	}
	tarjeta.Tapped(&fyne.PointEvent{Position: enElPie})
	if _, _, es := tarjeta.estado(); !es[11].Oculto {
		t.Error("pulsar el pie ha alternado la fila 12, que está debajo")
	}
}

// TestLaFilaBajoElPunteroSigueLaLista: la fila que se enciende, y la que se alterna al
// pulsar, es la del botón que hay bajo el puntero, contando el `p-1` de la lista y lo que
// se ha desplazado (`max-h-56 overflow-auto p-1`). Chromium, con quince valores y de V03 a
// V12 fuera del filtro, en claro y en oscuro, con el puntero a `dy` del borde de arriba de
// la lista:
//
//	sin desplazar:  dy 1 y 3, ninguna (es el `p-1`); dy 4 y 23, la primera; dy 24 y 43, la
//	                segunda; dy 44, la tercera.
//	desplazada 50:  dy 1 y 6, la tercera, V03; dy 25 y 26, la cuarta, V04. Con el puntero
//	                en dy 1, la tercera pinta (240, 242, 243) en dy 10 y 13, y en dy 14 ya
//	                es la cuarta, oculta y sin fondo: (255, 255, 255).
//
// VISTO EN ROJO (2026-12-13, en la revisión) con `filaEn` sin restar el `p-1` —en dy 2 se
// encendía la primera, y pulsar ahí la alternaba— y sin sumar el desplazamiento —con la
// lista desplazada no se encendía ninguna en dy 1, ni pulsar en dy 25 alternaba V04—: las
// otras pruebas miran el medio de las filas y la lista sin desplazar.
func TestLaFilaBajoElPunteroSigueLaLista(t *testing.T) {
	var celdas, fuera []string
	for i := 1; i <= 15; i++ {
		celdas = append(celdas, fmt.Sprintf(`"A%d":"V%02d"`, i+1, i))
		if i >= 3 && i <= 12 {
			fuera = append(fuera, fmt.Sprintf(`"V%02d"`, i))
		}
	}
	libro := `{"active":0,"sheets":[{"name":"Hoja1","cells":{"A1":"Zona",` + strings.Join(celdas, ",") +
		`},"autofilter":{"row":0,"c1":0,"c2":0,"excl":{"0":[` + strings.Join(fuera, ",") +
		`]}},"slicers":[{"id":"s1","col":0,"x":20,"y":20}]}]}`
	for _, modo := range []string{"claro", "oscuro"} {
		conModo(t, modo)
		c := lienzoDePrueba()
		if !c.Cargar(libro) {
			t.Fatal("no se abrió el libro de quince valores")
		}
		tarjeta := nuevaTarjetaSegmentacion(c, "s1")
		test.WidgetRenderer(tarjeta)
		tam := tarjeta.MinSize()
		tarjeta.Resize(tam)
		const m = 10
		tarjeta.Move(fyne.NewPos(m, m))
		_, _, entradas := tarjeta.estado()
		if len(entradas) < 15 || entradas[0].Valor != "V01" || entradas[0].Oculto ||
			entradas[2].Valor != "V03" || !entradas[2].Oculto || entradas[3].Valor != "V04" || !entradas[3].Oculto {
			t.Fatalf("%s: la segmentación de prueba no es la medida: %v", modo, entradas)
		}
		lista := 1 + altoCabeceraTarjeta // el borde de arriba de la lista
		x := tam.Width / 2
		en := func(dy float32) *desktop.MouseEvent {
			return &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, lista+dy)}}
		}
		tarjeta.MouseIn(en(30))
		mirarFilas := func(cuando string, casos ...[2]float32) {
			t.Helper()
			for _, k := range casos {
				tarjeta.MouseMoved(en(k[0]))
				if got := tarjeta.filaEncima(tarjeta.filasLista); got != int(k[1]) {
					t.Errorf("%s, %s: con el puntero en dy %v se enciende la fila %d y en la web la %d", modo, cuando, k[0], got, int(k[1]))
				}
			}
		}
		mirarFilas("sin desplazar", [2]float32{1, -1}, [2]float32{3, -1}, [2]float32{4, 0}, [2]float32{23, 0},
			[2]float32{24, 1}, [2]float32{43, 1}, [2]float32{44, 2})
		tarjeta.Tapped(&fyne.PointEvent{Position: fyne.NewPos(x, lista+2)})
		if _, _, es := tarjeta.estado(); es[0].Oculto {
			t.Errorf("%s: pulsar en el `p-1` de arriba ha alternado V01", modo)
		}

		tarjeta.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -50}})
		if tarjeta.desY != 50 {
			t.Fatalf("%s: la lista se ha desplazado %v y la prueba la quiere a 50", modo, tarjeta.desY)
		}
		mirarFilas("desplazada 50", [2]float32{1, 2}, [2]float32{6, 2}, [2]float32{25, 3}, [2]float32{26, 3})
		tarjeta.MouseMoved(en(1))
		gris := fcanvas.NewRectangle(grisDeFondo)
		gris.Resize(fyne.NewSize(tam.Width+2*m, tam.Height+2*m))
		img := pinta(t, tam.Width+2*m, tam.Height+2*m, gris, tarjeta)
		guarda(t, img)
		for _, k := range []struct {
			dy     float32
			quiero color.NRGBA
		}{{10, pasoPapel}, {13.5, pasoPapel}, {14.5, blanco}} {
			if got := px(img, m+x, m+lista+k.dy); !cerca(got, k.quiero) {
				t.Errorf("%s: desplazada, con el puntero sobre V03, dy %v pinta %v y en la web %v", modo, k.dy, got, k.quiero)
			}
		}
		tarjeta.Tapped(&fyne.PointEvent{Position: fyne.NewPos(x, lista+25)})
		if _, _, es := tarjeta.estado(); es[3].Oculto {
			t.Errorf("%s: desplazada, pulsar en dy 25 no ha elegido V04", modo)
		}
	}
}
