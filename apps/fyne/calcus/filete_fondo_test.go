// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Los bordes de Calcus que la web pinta sobre algo que no es `surface`. `tema.Color` da
// los bordes aplanados sobre `surface`, y eso solo acierta encima de `surface`: la
// cabecera y el cuadro de nombres son `bg-subtle`, los paneles de la cinta
// `menu-surface` y el diálogo de la tabla dinámica `panel-surface`.
//
// Los números van escritos a mano con la cuenta del navegador —fondo + α·(tinta − fondo),
// por canal, en sRGB— con los valores de colors.css, y no salen de los ayudantes que usa
// el código: si salieran, la prueba se comprobaría a sí misma. Cada uno se contrastó
// además en Chromium con colors.css cargado; va a ±1 porque el navegador guarda el alfa
// en un byte (0,14 es 35,7/255) y redondea en cada capa.
//
// Los tokens que entran en las cuentas:
//
//	claro:  border rgba(15, 29, 32, .14), border-strong rgba(15, 29, 32, .52),
//	        bg-subtle #eceeef, menu-surface y panel-surface #ffffff
//	oscuro: border rgba(229, 235, 236, .14), border-strong rgba(229, 235, 236, .42),
//	        bg-subtle #2a2f31, menu-surface y panel-surface #24292b, surface #1d2224

// conModo pone la variante durante la prueba.
func conModo(t *testing.T, modo string) {
	t.Helper()
	tema.Elegir(modo)
	t.Cleanup(func() { tema.Elegir("") })
}

// TestElFiloYLaMarcaDeLaCabeceraSeComponenSobreSuFondo: el `border-r-border-strong` del
// filo de lo inmovilizado y la raya doble de `.sytue-grid-head-tras-ocultas` van en la
// cabecera, sobre su `bg-subtle`:
//
//	claro:  rgba(15, 29, 32, .52) sobre #eceeef    → 121,1 / 129,3 / 131,4
//	oscuro: rgba(229, 235, 236, .42) sobre #2a2f31 → 120,5 / 126,0 / 127,5
//
// Chromium: en claro el filo (120, 128, 130) y la marca (121, 129, 131); en oscuro,
// (120, 126, 127) los dos.
//
// VISTO EN ROJO (2026-12-13) con `tema.Color("border-strong")`: el filo y la marca
// pintaban (130, 137, 139) en claro y (113, 118, 120) en oscuro.
func TestElFiloYLaMarcaDeLaCabeceraSeComponenSobreSuFondo(t *testing.T) {
	for _, modo := range []struct {
		nombre string
		web    color.NRGBA
	}{
		{"claro", color.NRGBA{R: 121, G: 129, B: 131, A: 255}},
		{"oscuro", color.NRGBA{R: 121, G: 126, B: 128, A: 255}},
	} {
		conModo(t, modo.nombre)
		// Con la columna A y la fila 1 inmovilizadas. La selección, lejos, en E8: dentro de
		// ella la cabecera lleva otro fondo.
		r := rejillaDePrueba(500, 260)
		r.L.Fijar(1, 1)
		r.Seleccionar(4, 7, false)
		img := pinta(t, 500, 260, r)
		if got := px(img, AnchoCabecera+AnchoCelda-0.5, AltoCelda/2); !cerca(got, modo.web) {
			t.Errorf("%s: el filo de la cabecera de A pinta %v y en la web %v", modo.nombre, got, modo.web)
		}
		if got := px(img, AnchoCabecera/2, 2*AltoCelda-0.5); !cerca(got, modo.web) {
			t.Errorf("%s: el filo de la cabecera de la fila 1 pinta %v y en la web %v", modo.nombre, got, modo.web)
		}

		// La columna B oculta: la cabecera de C lleva la raya doble en su borde de entrada,
		// una línea a 2 px antes (sobre la cabecera de A) y otra en su primer píxel.
		r = rejillaDePrueba(500, 260)
		r.L.Ocultar(`{"axis":"col","op":"hide"}`, 1, 0, 1, 0)
		r.Seleccionar(4, 7, false)
		img = pinta(t, 500, 260, r)
		x := AnchoCabecera + AnchoCelda // donde empieza la C, con la B oculta
		for _, d := range []float32{-2, 0} {
			if got := px(img, x+d+0.5, AltoCelda/2); !cerca(got, modo.web) {
				t.Errorf("%s: la marca de ocultas en x%+v pinta %v y en la web %v", modo.nombre, d, got, modo.web)
			}
		}
	}
}

// TestLasLineasDeLaCabeceraSeleccionadaVanSobreSuMezcla: dentro de la selección la
// cabecera es `.sytue-grid-head-hl`, `color-mix(in srgb, editor-select 16 %, bg-subtle)`
// con `editor-select` = `primary-500` #1a9aa3, y sus líneas —el `border-r` de una columna,
// el `border-b` de una fila— van sobre esa mezcla, no sobre `bg-subtle`:
//
//	claro:  mezcla .16·(26, 154, 163) + .84·(236, 238, 239) = 202,4 / 224,6 / 226,8;
//	        rgba(15, 29, 32, .14) encima            → 176,2 / 197,2 / 199,6
//	oscuro: mezcla .16·(26, 154, 163) + .84·(42, 47, 49)    =  39,4 /  64,1 /  67,2;
//	        rgba(229, 235, 236, .14) encima         →  66,0 /  88,0 /  90,9
//
// Chromium: (175, 197, 200) y (65, 88, 90). La mezcla de Fyne sale con el alfa de
// `selected` en un byte (41/255) y su G va un punto por debajo, así que en claro la
// línea pinta (176, 196, 199): dentro del margen, pero sin holgura en G y en B.
//
// VISTO EN ROJO (2026-12-13) con las líneas compuestas sobre `bg-subtle` y no sobre la
// mezcla: (205, 208, 210) en claro y (68, 74, 75) en oscuro; con las de antes, aplanadas
// sobre `surface`, (221, 223, 224) y (57, 62, 64).
func TestLasLineasDeLaCabeceraSeleccionadaVanSobreSuMezcla(t *testing.T) {
	for _, modo := range []struct {
		nombre string
		web    color.NRGBA
	}{
		{"claro", color.NRGBA{R: 176, G: 197, B: 200, A: 255}},
		{"oscuro", color.NRGBA{R: 66, G: 88, B: 91, A: 255}},
	} {
		conModo(t, modo.nombre)
		// B2:C3: la columna B y la fila 2 van dentro, con otra seleccionada después.
		r := rejillaDePrueba(500, 260)
		r.Seleccionar(1, 1, false)
		r.Seleccionar(2, 2, true)
		img := pinta(t, 500, 260, r)
		// El `border-r` de B, arriba: lejos de la arista azul, que va abajo.
		if got := px(img, AnchoCabecera+2*AnchoCelda-0.5, AltoCelda/4); !cerca(got, modo.web) {
			t.Errorf("%s: el `border-r` de la cabecera de B pinta %v y en la web %v", modo.nombre, got, modo.web)
		}
		// El `border-b` de la fila 2, a la izquierda: lejos de la arista, que va a la derecha.
		if got := px(img, AnchoCabecera/4, 3*AltoCelda-0.5); !cerca(got, modo.web) {
			t.Errorf("%s: el `border-b` de la cabecera de la fila 2 pinta %v y en la web %v", modo.nombre, got, modo.web)
		}
	}
}

// TestLaAristaDeLaCabeceraVaDentroDeSuBorde: la arista azul de `.sytue-grid-head-hl` es una
// sombra `inset` de 2 px —`0 -2px 0` en la de columna, `-2px 0 0` en la de fila— y se pinta
// DENTRO del borde: la línea del lado de la rejilla sigue en el último píxel, sobre la
// mezcla (ver la prueba de arriba), y la arista en los dos de antes. Chromium, columna A
// con la selección en A1, de y = 19 a 23 dentro de la cabecera, y lo mismo en x en la fila 1:
//
//	claro:  mezcla (202, 225, 227) ×2, arista (26, 154, 163) ×2, línea (175, 197, 200)
//	oscuro: mezcla ( 39,  64,  67) ×2, arista (26, 154, 163) ×2, línea ( 65,  88,  90)
//
// La arista es `--editor-select`, `primary-500` #1a9aa3 tal cual, en los dos temas.
//
// VISTO EN ROJO (2026-12-13) con la arista pintada SOBRE la línea, en los dos últimos
// píxeles: el 21 salía en la mezcla, (202, 224, 227) y (39, 64, 67), y el 23 en el azul;
// con la arista de 1 px, el 21 en la mezcla; sin la de la fila, el 37 y el 38 en la mezcla;
// y sin esconderla al pintar la cabecera, se quedaba azul al irse la selección.
func TestLaAristaDeLaCabeceraVaDentroDeSuBorde(t *testing.T) {
	azul := color.NRGBA{R: 26, G: 154, B: 163, A: 255}
	for _, modo := range []struct {
		nombre               string
		mezcla, linea, fondo color.NRGBA
	}{
		{
			"claro",
			color.NRGBA{R: 202, G: 225, B: 227, A: 255},
			color.NRGBA{R: 176, G: 197, B: 200, A: 255},
			color.NRGBA{R: 236, G: 238, B: 239, A: 255},
		}, // bg-subtle #eceeef
		{
			"oscuro",
			color.NRGBA{R: 39, G: 64, B: 67, A: 255},
			color.NRGBA{R: 66, G: 88, B: 91, A: 255},
			color.NRGBA{R: 42, G: 47, B: 49, A: 255},
		}, // bg-subtle #2a2f31
	} {
		conModo(t, modo.nombre)
		// B2:C3, como arriba: la columna B y la fila 2 van dentro.
		r := rejillaDePrueba(500, 260)
		r.Seleccionar(1, 1, false)
		r.Seleccionar(2, 2, true)
		img := pinta(t, 500, 260, r)
		xCol := AnchoCabecera + AnchoCelda + AnchoCelda/2 // en medio de la cabecera de B
		yFila := 2*AltoCelda + AltoCelda/2                // en medio de la de la fila 2
		for i, quiero := range []color.NRGBA{modo.mezcla, azul, azul, modo.linea} {
			d := float32(i) - 3 // 20, 21, 22 y 23 dentro de la cabecera
			if got := px(img, xCol, AltoCelda-1+d+0.5); !cerca(got, quiero) {
				t.Errorf("%s: la cabecera de B en y=%v pinta %v y en la web %v", modo.nombre, AltoCelda-1+d, got, quiero)
			}
			if got := px(img, AnchoCabecera-1+d+0.5, yFila); !cerca(got, quiero) {
				t.Errorf("%s: la cabecera de la fila 2 en x=%v pinta %v y en la web %v", modo.nombre, AnchoCabecera-1+d, got, quiero)
			}
		}
		// La sombra no pisa tampoco la línea del OTRO lado: en la columna, el `border-r` sigue
		// entero junto a la arista (x = 95, y = 21 y 22), y en la fila, el `border-b` (y = 23,
		// x = 37 y 38). Chromium, con B2:C3: la línea, (175, 197, 200) y (65, 88, 90).
		//
		// VISTO EN ROJO (2026-12-13) con la arista a lo ancho de toda la cabecera: en esas
		// esquinas pintaba el azul (26, 154, 163).
		for _, y := range []float32{AltoCelda - 3, AltoCelda - 2} {
			if got := px(img, AnchoCabecera+2*AnchoCelda-0.5, y+0.5); !cerca(got, modo.linea) {
				t.Errorf("%s: el `border-r` de la cabecera de B en y=%v pinta %v y en la web %v", modo.nombre, y, got, modo.linea)
			}
		}
		for _, x := range []float32{AnchoCabecera - 3, AnchoCabecera - 2} {
			if got := px(img, x+0.5, 3*AltoCelda-0.5); !cerca(got, modo.linea) {
				t.Errorf("%s: el `border-b` de la cabecera de la fila 2 en x=%v pinta %v y en la web %v", modo.nombre, x, got, modo.linea)
			}
		}
		// Y al irse la selección, la arista se va con ella: las cabeceras se reutilizan.
		r.Seleccionar(4, 7, false)
		img = pinta(t, 500, 260, r)
		if got := px(img, xCol, AltoCelda-2.5); !cerca(got, modo.fondo) {
			t.Errorf("%s: fuera de la selección la cabecera de B pinta %v en y=21 y es `bg-subtle` (%v)", modo.nombre, got, modo.fondo)
		}
		if got := px(img, AnchoCabecera-2.5, yFila); !cerca(got, modo.fondo) {
			t.Errorf("%s: fuera de la selección la cabecera de la fila 2 pinta %v en x=37 y es `bg-subtle` (%v)", modo.nombre, got, modo.fondo)
		}
	}
}

// TestLaLineaDelEsquemaSeComponeSobreSuCanal: el tramo `bg-border-strong` de un grupo va
// dentro de la celda del canalón, que es `bg-bg-subtle`. En claro, rgba(15, 29, 32, .52)
// sobre #eceeef → 121,1 / 129,3 / 131,4 (Chromium: 121, 129, 131).
//
// VISTO EN ROJO (2026-12-13) con `tema.Color("border-strong")`: pintaba (130, 137, 139).
func TestLaLineaDelEsquemaSeComponeSobreSuCanal(t *testing.T) {
	conModo(t, "claro")
	lz := NuevoLienzo(NuevoLibro())
	if !lz.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{"A1":"x"},` +
		`"rowGroups":[{"start":1,"end":4,"level":1}]}]}`) {
		t.Fatal("no se entiende el libro")
	}
	r := lz.Rejilla
	r.Resize(fyne.NewSize(400, 240))
	img := pinta(t, 400, 240, r)
	_, cy := r.canal()
	// La fila 3 (índice 2) está en el detalle del grupo y no lleva botón: es línea. El
	// tramo es vertical, de 1 px, centrado en el carril de 14.
	x := (PasoEsquema-tema.Borde)/2 + 0.25
	y := AltoCelda + cy + 2*AltoCelda + AltoCelda/2
	web := color.NRGBA{R: 121, G: 129, B: 131, A: 255}
	if got := px(img, x, y); !cerca(got, web) {
		t.Errorf("la línea del grupo pinta %v y en la web %v", got, web)
	}
}

// TestElBordeDelDesplegableSeComponeSobreSuFondo: el «▾» de la validación de lista es
// `border-border bg-bg-subtle … border-l`, y con el puntero encima `hover:bg-selected`.
//
//	reposo, claro:   rgba(15, 29, 32, .14) sobre #eceeef    → 205,1 / 208,7 / 210,0
//	reposo, oscuro:  rgba(229, 235, 236, .14) sobre #2a2f31 →  68,2 /  73,3 /  75,2
//	encima, claro:   `selected` —primary-600 #0f7680 al 16 %— sobre la celda blanca, y
//	                 el borde encima. Son dos capas translúcidas: el navegador guarda cada
//	                 alfa en un byte (41/255 y 36/255) y cada capa en enteros:
//	                 255 − 41/255·(255 − c) = 216,4 / 233,0 / 234,6 → (216, 233, 235), y
//	                 216 − 36/255·201 = 187,6; 233 − 36/255·204 = 204,2;
//	                 235 − 36/255·203 = 206,3 → (188, 204, 206). Con los alfas sin
//	                 cuantizar, .16 y .14, sale (189, 204, 207): dentro del margen.
//
// Chromium: (204, 208, 210), (68, 73, 75) y (187, 204, 206).
//
// VISTO EN ROJO (2026-12-13) con `tema.Color("border")`: (221, 223, 224) en claro, (57,
// 62, 64) en oscuro, y la misma (221, 223, 224) encima, opaca sobre el `selected`.
func TestElBordeDelDesplegableSeComponeSobreSuFondo(t *testing.T) {
	for _, caso := range []struct {
		modo   string
		encima bool
		web    color.NRGBA
	}{
		{"claro", false, color.NRGBA{R: 205, G: 209, B: 210, A: 255}},
		{"oscuro", false, color.NRGBA{R: 68, G: 73, B: 75, A: 255}},
		{"claro", true, color.NRGBA{R: 188, G: 204, B: 206, A: 255}},
	} {
		conModo(t, caso.modo)
		c := lienzoDePrueba()
		r := c.Rejilla
		r.Seleccionar(0, 0, false)
		c.Mandar(CmdValAnadir, `{"range":"A1","values":["Sí","No"]}`)
		pos, tam, ok := r.botonValores()
		if !ok {
			t.Fatal("la celda con una lista no tiene su «▾»")
		}
		if caso.encima {
			r.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: pos.AddXY(tam.Width/2, tam.Height/2)}})
		}
		// El primer píxel del botón, a media altura: lejos de la flecha y del marco de la
		// celda ancla, que va por dentro de la celda en sus cuatro filos.
		got := px(pinta(t, 560, 300, c), pos.X+0.25, r.Position().Y+pos.Y+tam.Height/2)
		if !cerca(got, caso.web) {
			t.Errorf("%s (encima %v): el `border-l` del «▾» pinta %v y en la web %v", caso.modo, caso.encima, got, caso.web)
		}
	}
}

// TestElCuadroDeNombresSeComponeSobreSuFondo: `border-border bg-bg-subtle … border` en
// CuadroNombres.tsx, el borde sobre el fondo del propio cuadro.
//
//	claro:  rgba(15, 29, 32, .14) sobre #eceeef    → 205,1 / 208,7 / 210,0
//	oscuro: rgba(229, 235, 236, .14) sobre #2a2f31 →  68,2 /  73,3 /  75,2
//
// VISTO EN ROJO (2026-12-13) con `tema.Color("border")`: (221, 223, 224) y (57, 62, 64).
func TestElCuadroDeNombresSeComponeSobreSuFondo(t *testing.T) {
	for _, modo := range []struct {
		nombre string
		web    color.NRGBA
	}{
		{"claro", color.NRGBA{R: 205, G: 209, B: 210, A: 255}},
		{"oscuro", color.NRGBA{R: 68, G: 73, B: 75, A: 255}},
	} {
		conModo(t, modo.nombre)
		c := lienzoDePrueba()
		img := pinta(t, 560, 300, c)
		r := test.WidgetRenderer(c.Barra).(*barraRenderer)
		caja := r.refCaja.Position()
		// El filo de arriba, en el centro del cuadro: lejos del rótulo, que va en medio.
		if got := px(img, caja.X+AnchoRef/2, caja.Y+0.25); !cerca(got, modo.web) {
			t.Errorf("%s: el borde del cuadro de nombres pinta %v y en la web %v", modo.nombre, got, modo.web)
		}
	}
}

// TestLosFiletesDeLosPanelesSeComponenSobreElPanel: dentro de un panel de la cinta
// —`POPOVER_SHELL`, de `menu-surface`— las líneas `border-t`/`border-b` entre bloques, el
// borde de las muestras de estilo de tabla y el de los recuadros sin fondo van sobre el
// panel. En claro el panel es blanco, como `surface`; el que distingue es el oscuro:
//
//	línea y borde:   rgba(229, 235, 236, .14) sobre #24292b → 63,0 / 68,2 / 70,0
//	recuadro, dentro: el propio panel, #24292b = (36, 41, 43)
//	muestra de regla sin color: `background: var(--sytue-border)` sobre el panel, la
//	                 de arriba, y su `border-border` encima: 63 + .14·166 = 86,2;
//	                 68 + .14·167 = 91,4; 70 + .14·166 = 93,2
//
// Chromium: (62, 68, 69) la línea, y la muestra (62, 68, 69) con borde (85, 91, 92).
//
// VISTO EN ROJO (2026-12-13) con lo que había: las líneas y los bordes (57, 62, 64), el
// recuadro relleno de `surface` (29, 34, 36), la muestra (57, 62, 64) con borde (81, 86,
// 88), y la línea del resultado de Buscar objetivo, una caja de `border` con su borde
// compuesto encima, también (81, 86, 88).
func TestLosFiletesDeLosPanelesSeComponenSobreElPanel(t *testing.T) {
	conModo(t, "oscuro")
	linea := color.NRGBA{R: 63, G: 68, B: 70, A: 255}
	panel := color.NRGBA{R: 36, G: 41, B: 43, A: 255}

	// Un panel abierto desde su botón de la cinta, capturado con la ventana.
	abrir := func(t *testing.T, lz *Lienzo, cuerpo fyne.CanvasObject, rotulo string) (fyne.Window, fyne.CanvasObject) {
		t.Helper()
		w := test.NewTempWindow(t, container.NewBorder(cuerpo, nil, nil, nil, lz))
		w.Resize(fyne.NewSize(1400, 800))
		b := botonDeCinta(cuerpo, rotulo)
		if b == nil {
			t.Fatalf("la cinta no tiene %s", rotulo)
		}
		b.Tapped(nil)
		top := w.Canvas().Overlays().Top()
		if top == nil {
			t.Fatalf("%s no abre su panel", rotulo)
		}
		return w, top
	}

	// La protección de la hoja: la línea bajo «ocultar fórmula» y el recuadro de permisos.
	lz := lienzoDePrueba()
	ctx := &editor.Contexto{Tipo: editor.Hoja, Lienzo: lz}
	w, top := abrir(t, lz, lz.cuerpoDatos(ctx), "data.protectSheet")
	img := w.Canvas().Capture()
	mirarFiletes(t, "proteger hoja", img, top, linea, 1)
	mirarRecuadros(t, "proteger hoja", img, top, linea, panel, 1)

	// La tabla con su fila de totales: la línea sobre las funciones y las muestras de
	// estilo, que son botones sin fondo con su `border-border`.
	lz = lienzoDePrueba()
	lz.Cargar(libroConTabla)
	lz.Rejilla.Seleccionar(0, 0, false)
	ctx = &editor.Contexto{Tipo: editor.Hoja, Lienzo: lz}
	w, top = abrir(t, lz, lz.cuerpoDatos(ctx), "data.table.format")
	img = w.Canvas().Capture()
	mirarFiletes(t, "tabla", img, top, linea, 1)
	n := 0
	for _, o := range todos(top) {
		m, ok := o.(*muestraTabla)
		if !ok || m.Elegida {
			continue
		}
		n++
		p := absoluta(m)
		if got := pixel(img, p.X+m.Size().Width/2, p.Y+0.5); !cerca(got, linea) {
			t.Errorf("tabla: el borde de una muestra de estilo pinta %v y en la web %v", got, linea)
		}
	}
	if n == 0 {
		t.Error("tabla: el panel no tiene muestras de estilo sin elegir")
	}

	// Los minigráficos que ya hay, con su línea debajo.
	w, top = abrir(t, lz, lz.cuerpoDatos(ctx), "data.sparkline.insert")
	mirarFiletes(t, "minigráficos", w.Canvas().Capture(), top, linea, 1)

	// El formato condicional: la línea sobre el formulario y la muestra de una regla de
	// iconos, que no tiene color propio.
	lz = lienzoDePrueba()
	lz.Mandar(CmdCondAnadir, `{"range":"A1:A3","kind":"iconSet","icons":"arrows"}`)
	ctx = &editor.Contexto{Tipo: editor.Hoja, Lienzo: lz}
	w, top = abrir(t, lz, lz.cuerpoInicio(ctx), "cf.title")
	img = w.Canvas().Capture()
	mirarFiletes(t, "formato condicional", img, top, linea, 1)
	borde := color.NRGBA{R: 86, G: 91, B: 93, A: 255}
	n = 0
	for _, o := range todos(top) {
		cont, ok := o.(*fyne.Container)
		if !ok {
			continue
		}
		if _, ok := cont.Layout.(ladoFijo); !ok || len(cont.Objects) != 1 {
			continue
		}
		muestra, ok := cont.Objects[0].(*fyne.Container)
		if !ok {
			continue
		}
		if _, ok := muestra.Layout.(*ui.EnCaja); !ok {
			continue
		}
		n++
		p, tam := absoluta(muestra), muestra.Size()
		if got := pixel(img, p.X+tam.Width/2, p.Y+tam.Height/2); !cerca(got, linea) {
			t.Errorf("formato condicional: la muestra de la regla pinta %v y en la web %v", got, linea)
		}
		if got := pixel(img, p.X+tam.Width/2, p.Y+0.5); !cerca(got, borde) {
			t.Errorf("formato condicional: el borde de la muestra pinta %v y en la web %v", got, borde)
		}
	}
	if n != 1 {
		t.Errorf("formato condicional: hay %d muestras de regla y la lista tiene una", n)
	}

	// El bloque del resultado de Buscar objetivo, sobre el panel.
	bloque := resultadoPanel(fcanvas.NewRectangle(color.Transparent), tema.Oscuro)
	fondo := fcanvas.NewRectangle(panel)
	fondo.Resize(fyne.NewSize(200, 40))
	bloque.Resize(fyne.NewSize(200, 40))
	img = pinta(t, 200, 40, fondo, bloque)
	// `mt-2 border-t`: la línea, en la primera fila tras el margen.
	if got := px(img, 100, tema.Espacio(2)+0.25); !cerca(got, linea) {
		t.Errorf("resultado de Buscar objetivo: la línea pinta %v y en la web %v", got, linea)
	}
}

// TestLasZonasDeLaTablaDinamicaSeVenSobreElDialogo: cada zona de PivotModal.tsx es
// `border-border rounded-md border p-2`, SIN fondo, dentro del diálogo, que es
// `panel-surface`. En oscuro el diálogo es #24292b = (36, 41, 43), y por dentro se ve
// él; el borde, rgba(229, 235, 236, .14) sobre él → 63,0 / 68,2 / 70,0 (Chromium: 62,
// 68, 69).
//
// VISTO EN ROJO (2026-12-13) con la caja de `surface`: por dentro (29, 34, 36) y el borde
// (57, 62, 64).
func TestLasZonasDeLaTablaDinamicaSeVenSobreElDialogo(t *testing.T) {
	conModo(t, "oscuro")
	panel := color.NRGBA{R: 36, G: 41, B: 43, A: 255}
	fondo := fcanvas.NewRectangle(panel)
	fondo.Resize(fyne.NewSize(200, 80))
	zona := cajaZona(fcanvas.NewRectangle(color.Transparent), tema.Oscuro)
	zona.Resize(fyne.NewSize(200, 80))
	img := pinta(t, 200, 80, fondo, zona)
	if got := px(img, 100, 40); !cerca(got, panel) {
		t.Errorf("dentro de la zona se ve %v y el diálogo es %v", got, panel)
	}
	web := color.NRGBA{R: 63, G: 68, B: 70, A: 255}
	if got := px(img, 100, 0.25); !cerca(got, web) {
		t.Errorf("el borde de la zona pinta %v y en la web %v", got, web)
	}
}

// absoluta es dónde cae el objeto en su lienzo.
func absoluta(o fyne.CanvasObject) fyne.Position {
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
}

// pixel lee la captura de una ventana de prueba, que va a escala 1.
func pixel(img image.Image, x, y float32) color.NRGBA {
	r, g, b, a := img.At(int(x), int(y)).RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

// mirarFiletes comprueba las líneas entre bloques de un panel: las de `bordeArriba`,
// `bordeArribaDe` y `bordeAbajoDe`, que son el hijo de 1 px de alto. `quiero` es cuántas
// tiene que haber, para que un panel que pierde la suya no pase sin mirar nada.
func mirarFiletes(t *testing.T, panel string, img image.Image, top fyne.CanvasObject, web color.NRGBA, quiero int) {
	t.Helper()
	n := 0
	for _, o := range todos(top) {
		cont, ok := o.(*fyne.Container)
		if !ok {
			continue
		}
		switch cont.Layout.(type) {
		case bordeArriba, bordeArribaDe, bordeAbajoDe:
		default:
			continue
		}
		for _, h := range cont.Objects {
			if h.Size().Height != tema.Borde || !h.Visible() {
				continue
			}
			n++
			p := absoluta(h)
			if got := pixel(img, p.X+h.Size().Width/2, p.Y+0.5); !cerca(got, web) {
				t.Errorf("%s: la línea entre bloques pinta %v y en la web %v", panel, got, web)
			}
		}
	}
	if n != quiero {
		t.Errorf("%s: hay %d líneas entre bloques y tendría que haber %d", panel, n, quiero)
	}
}

// mirarRecuadros comprueba el borde y el interior de cada `recuadro` del panel.
func mirarRecuadros(t *testing.T, panel string, img image.Image, top fyne.CanvasObject, borde, dentro color.NRGBA, quiero int) {
	t.Helper()
	n := 0
	for _, o := range todos(top) {
		cont, ok := o.(*fyne.Container)
		if !ok {
			continue
		}
		if e, ok := cont.Layout.(*ui.EnCaja); !ok || e.Margen != margenRecuadro() {
			continue
		}
		n++
		p, tam := absoluta(cont), cont.Size()
		if got := pixel(img, p.X+tam.Width/2, p.Y+0.5); !cerca(got, borde) {
			t.Errorf("%s: el borde del recuadro pinta %v y en la web %v", panel, got, borde)
		}
		// Por dentro, en el relleno `p-1.5` de la izquierda: sin nada encima.
		if got := pixel(img, p.X+tema.Borde+tema.Espacio(1.5)/2, p.Y+tam.Height/2); !cerca(got, dentro) {
			t.Errorf("%s: dentro del recuadro se ve %v y el panel es %v", panel, got, dentro)
		}
	}
	if n != quiero {
		t.Errorf("%s: hay %d recuadros y tendría que haber %d", panel, n, quiero)
	}
}
