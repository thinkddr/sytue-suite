// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/software"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// escala es a la que se comprueban los píxeles: DOS, por lo mismo que en `ui` —a ×1 el
// pintor tiene que elegir una fila para un medio píxel y se mediría el redondeo, no el
// widget.
const escala float32 = 2

// pinta captura los objetos sobre un lienzo blanco, sin relleno y a `escala`.
func pinta(t *testing.T, w, h float32, objs ...fyne.CanvasObject) image.Image {
	t.Helper()
	fondo := fcanvas.NewRectangle(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	fondo.Resize(fyne.NewSize(w, h))
	c := software.NewCanvas()
	c.SetPadded(false)
	c.SetContent(container.NewWithoutLayout(append([]fyne.CanvasObject{fondo}, objs...)...))
	c.SetScale(escala)
	c.Resize(fyne.NewSize(w, h))
	return c.Capture()
}

func px(img image.Image, x, y float32) color.NRGBA {
	r, g, b, a := img.At(int(x*escala), int(y*escala)).RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

// cerca compara con un canal de margen: el alfa se cuantiza a un byte y el redondeo
// puede discrepar en uno, pero no en catorce.
func cerca(a, b color.NRGBA) bool {
	d := func(x, y uint8) bool { return int(x)-int(y) > 1 || int(y)-int(x) > 1 }
	return !d(a.R, b.R) && !d(a.G, b.G) && !d(a.B, b.B)
}

// rejillaDePrueba devuelve una rejilla ya dimensionada, lista para capturar.
func rejillaDePrueba(w, h float32) *Rejilla {
	r := NuevaRejilla(NuevoLibro())
	r.Resize(fyne.NewSize(w, h))
	return r
}

// guarda deja el PNG donde diga `SYTUE_CAPTURA`. Es como se saca la imagen que se mira
// al lado de la captura de la web, y el mismo gesto que `pantalla/demo_test.go`.
func guarda(t *testing.T, img image.Image) {
	t.Helper()
	destino := os.Getenv("SYTUE_CAPTURA")
	if destino == "" {
		return
	}
	f, err := os.Create(destino)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("captura escrita en %s", destino)
}

// TestLaCuadriculaCaeDondeLaWebLaPinta es el guardián de geometría: la línea que
// separa dos columnas tiene que estar en el ÚLTIMO píxel de la celda —`border-r` con
// `box-sizing: border-box`— y no en el primero de la siguiente.
//
// Los números no salen de este código: 40 + 2×96 − 1 es `HEAD_W + 2·CELL_W − 1` con
// las constantes de SheetCanvas.tsx, y el color es `--editor-grid-line` aplanado.
func TestLaCuadriculaCaeDondeLaWebLaPinta(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	img := pinta(t, 400, 200, r)
	guarda(t, img)

	// El borde derecho de B1: dentro de la celda, en su último píxel.
	const borde = AnchoCabecera + 2*AnchoCelda - tema.Borde
	const mediaFila = AltoCelda + AltoCelda/2
	if got := px(img, borde, mediaFila); !cerca(got, LineaRejilla) {
		t.Errorf("la línea de la cuadrícula pinta %v en x=%v y `--editor-grid-line` sobre papel es %v",
			got, borde, LineaRejilla)
	}
	if got := px(img, borde-1, mediaFila); !cerca(got, Papel) {
		t.Errorf("el píxel de dentro de la celda pinta %v y el papel es %v: la línea ocupa más de lo que dice", got, Papel)
	}
	if got := px(img, borde+1, mediaFila); !cerca(got, Papel) {
		t.Errorf("el píxel de la celda siguiente pinta %v y el papel es %v: la línea se ha corrido a la celda de al lado", got, Papel)
	}

	// Y el borde de abajo de la fila 1, que es la misma cuenta en el otro eje. Se mira
	// bajo B1 y no bajo A1: A1 es la celda ancla y su marco de selección tapa los dos
	// últimos píxeles de la celda, que es justo donde va este borde.
	const bordeH = 2*AltoCelda - tema.Borde
	if got := px(img, AnchoCabecera+AnchoCelda+AnchoCelda/2, bordeH); !cerca(got, LineaRejilla) {
		t.Errorf("la línea horizontal pinta %v en y=%v y debería ser %v", got, bordeH, LineaRejilla)
	}
}

// TestLasCabecerasSonPegajosasYLlevanSuFondo comprueba las dos bandas y la esquina:
// `bg-bg-subtle` con el `border-border` de la web, y que siguen en su sitio con la
// rejilla desplazada (que es lo que significa `sticky`).
//
// El `border-b` de la banda de columnas y el `border-r` de la de filas van escritos a
// mano: son el `rgba` de `border` sobre el `bg-subtle` de la propia cabecera, no sobre
// `surface` (colors.css; fondo + α·(tinta − fondo), por canal):
//
//	claro:  rgba(15, 29, 32, .14) sobre #eceeef    → 205,1 / 208,7 / 210,0
//	oscuro: rgba(229, 235, 236, .14) sobre #2a2f31 →  68,2 /  73,3 /  75,2
//
// Chromium, con colors.css, pinta (204, 208, 210) y (68, 73, 75): el alfa le cabe en un
// byte (36/255) y por eso el margen de uno.
//
// VISTO EN ROJO (2026-12-13) con el borde de `tema.Color("border")`, aplanado sobre
// `surface`: la banda pintaba (221, 223, 224) en claro y (57, 62, 64) en oscuro. Y con
// solo el `border-r` de las cabeceras aplanado sobre `surface`, el de la banda de filas,
// los mismos (221, 223, 224) y (57, 62, 64).
func TestLasCabecerasSonPegajosasYLlevanSuFondo(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, modo := range []struct {
		nombre string
		v      tema.Variante
		borde  color.NRGBA
	}{
		{"claro", tema.Claro, color.NRGBA{R: 205, G: 209, B: 210, A: 255}},
		{"oscuro", tema.Oscuro, color.NRGBA{R: 68, G: 73, B: 75, A: 255}},
	} {
		tema.Elegir(modo.nombre)
		fondo := tema.Color("bg-subtle", modo.v)
		// Sobre `surface` el aplanado de siempre acierta: solo hay prueba si no lo es.
		if fondo == tema.Color("surface", modo.v) {
			t.Fatalf("%s: `bg-subtle` y `surface` son el mismo color: la prueba no mira nada", modo.nombre)
		}
		r := rejillaDePrueba(400, 200)
		for _, paso := range []struct {
			nombre     string
			desX, desY float32
		}{
			{"sin desplazar", 0, 0},
			{"desplazada", 150, 90},
		} {
			r.desX, r.desY = paso.desX, paso.desY
			img := pinta(t, 400, 200, r)
			if got := px(img, 10, 10); !cerca(got, fondo) {
				t.Errorf("%s, %s: la esquina pinta %v y `bg-subtle` es %v", modo.nombre, paso.nombre, got, fondo)
			}
			if got := px(img, 200, 10); !cerca(got, fondo) {
				t.Errorf("%s, %s: la banda de columnas pinta %v y `bg-subtle` es %v", modo.nombre, paso.nombre, got, fondo)
			}
			if got := px(img, 10, 120); !cerca(got, fondo) {
				t.Errorf("%s, %s: la banda de filas pinta %v y `bg-subtle` es %v", modo.nombre, paso.nombre, got, fondo)
			}
			// Y el `border-b` de la banda, en su último píxel.
			if got := px(img, 200, AltoCelda-tema.Borde); !cerca(got, modo.borde) {
				t.Errorf("%s, %s: el borde de la banda pinta %v y en la web %v",
					modo.nombre, paso.nombre, got, modo.borde)
			}
			// Y el `border-r` de la banda de filas, en su último píxel: la línea que la separa
			// de las celdas, que sale de la misma cuenta.
			if got := px(img, AnchoCabecera-tema.Borde, 120); !cerca(got, modo.borde) {
				t.Errorf("%s, %s: el borde de la banda de filas pinta %v y en la web %v",
					modo.nombre, paso.nombre, got, modo.borde)
			}
		}
	}
}

// TestLaCeldaAnclaLlevaElMarcoDeDosPixeles es la sombra `inset 0 0 0 2px` de la web:
// dos píxeles POR DENTRO de la celda, en el acento de marca, y el fondo intacto.
//
// Que el fondo siga siendo el papel es la mitad importante: si el marco fuera una
// `ui.Caja` —rellena— taparía el formato condicional de la celda.
//
// Los 2 px van escritos aquí a mano, y no como `GrosorSeleccion`. Es a propósito y es
// lo que este test tenía mal la primera vez: con la constante, bajarla a 1 movía
// TAMBIÉN los puntos donde se mira, el test seguía verde y el marco medía la mitad.
// Un guardián que saca su vector de lo que vigila no vigila nada. El 2 sale de
// `SEL_STYLE` en SheetCanvas.tsx, y que siga ahí lo comprueba
// `TestLasClasesDeLaRejillaSiguenSiendoLasMismas`.
func TestLaCeldaAnclaLlevaElMarcoDeDosPixeles(t *testing.T) {
	const grosorWeb float32 = 2 // `inset 0 0 0 2px`

	r := rejillaDePrueba(400, 200)
	r.Seleccionar(1, 1, false) // B2
	img := pinta(t, 400, 200, r)

	x := AnchoCabecera + AnchoCelda // borde izquierdo de B2
	y := 2 * AltoCelda              // borde superior de B2
	// superficies.css usa --editor-select = primary-500; colors.css lo fija en #1a9aa3.
	acento := color.NRGBA{R: 26, G: 154, B: 163, A: 255}
	// Los DOS píxeles de cada listón, uno a uno: el de fuera y el de dentro.
	for _, p := range []struct {
		nombre string
		x, y   float32
	}{
		{"el listón de arriba, píxel de fuera", x + AnchoCelda/2, y + 0.5},
		{"el listón de arriba, píxel de dentro", x + AnchoCelda/2, y + grosorWeb - 0.5},
		{"el de abajo, píxel de fuera", x + AnchoCelda/2, y + AltoCelda - 0.5},
		{"el de abajo, píxel de dentro", x + AnchoCelda/2, y + AltoCelda - grosorWeb + 0.5},
		{"el de la izquierda, píxel de fuera", x + 0.5, y + AltoCelda/2},
		{"el de la izquierda, píxel de dentro", x + grosorWeb - 0.5, y + AltoCelda/2},
		{"el de la derecha, píxel de fuera", x + AnchoCelda - 0.5, y + AltoCelda/2},
		{"el de la derecha, píxel de dentro", x + AnchoCelda - grosorWeb + 0.5, y + AltoCelda/2},
	} {
		if got := px(img, p.x, p.y); !cerca(got, acento) {
			t.Errorf("%s pinta %v y el acento es %v: el marco no llega a los %v px de la web",
				p.nombre, got, acento, grosorWeb)
		}
	}
	if got := px(img, x+AnchoCelda/2, y+AltoCelda/2); !cerca(got, Papel) {
		t.Errorf("el fondo de la celda ancla pinta %v y tiene que seguir siendo el papel (%v)", got, Papel)
	}
	// Y son DOS, no tres: el tercero ya es papel.
	if got := px(img, x+grosorWeb+0.5, y+AltoCelda/2); !cerca(got, Papel) {
		t.Errorf("a %v px del borde se sigue pintando %v: el marco mide más de %v",
			grosorWeb, got, grosorWeb)
	}
}

// TestElRangoSeTineConElDocePorCiento es el `color-mix(in srgb, ACCENT 12%, papel)` de
// la web, y de paso comprueba que la celda ancla NO se tiñe: lleva el marco y conserva
// su fondo.
func TestElRangoSeTineConElDocePorCiento(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	r.Seleccionar(0, 0, false)
	r.Seleccionar(2, 2, true) // A1:C3
	img := pinta(t, 400, 200, r)

	// SheetCanvas: color-mix(in srgb, #1a9aa3 12%, #fff).
	quiero := color.NRGBA{R: 228, G: 243, B: 244, A: 255}
	// El centro de B2, que está en el rango y no es el ancla.
	x := AnchoCabecera + AnchoCelda + AnchoCelda/2
	y := 2*AltoCelda + AltoCelda/2
	if got := px(img, x, y); !cerca(got, quiero) {
		t.Errorf("el rango pinta %v y el 12 %% del acento sobre papel es %v", got, quiero)
	}
	// El ancla (A1) conserva el papel.
	if got := px(img, AnchoCabecera+AnchoCelda/2, AltoCelda+AltoCelda/2); !cerca(got, Papel) {
		t.Errorf("la celda ancla pinta %v y tenía que conservar el papel (%v)", got, Papel)
	}
	// La cabecera seleccionada mezcla el acento sobre SU fondo, incluso al congelar filas.
	// superficie-hoja.css mezcla editor-select con la fuerza de la selección (16 % en
	// claro, que no es el 12 % propio del rango) sobre bg-subtle #eceeef, sin depender
	// del fondo del lienzo: color-mix(#1a9aa3 16%, #eceeef).
	quieroCab := color.NRGBA{R: 202, G: 225, B: 227, A: 255}
	if got := px(img, AnchoCabecera+AnchoCelda+6, AltoCelda/2); !cerca(got, quieroCab) {
		t.Errorf("la cabecera dentro del rango pinta %v y se esperaba %v", got, quieroCab)
	}
	// La arista va en los dos píxeles de encima del `border-b` (21 y 22): el último es la
	// línea. TestLaAristaDeLaCabeceraVaDentroDeSuBorde mira los dos lados y los dos temas.
	if got := px(img, AnchoCabecera+AnchoCelda+6, AltoCelda-2); !cerca(got, color.NRGBA{R: 26, G: 154, B: 163, A: 255}) {
		t.Errorf("la arista de la cabecera seleccionada no lleva el acento: %v", got)
	}
}

// TestElTecladoMueveComoEnLaWeb: flechas mueven, Mayús extiende, Inicio y Fin saltan a
// los extremos de la fila y Escape deshace la extensión.
func TestElTecladoMueveComoEnLaWeb(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	pulsa := func(k fyne.KeyName) { r.TypedKey(&fyne.KeyEvent{Name: k}) }

	pulsa(fyne.KeyDown)
	pulsa(fyne.KeyRight)
	if got := r.Seleccion(); got != (Celda{C: 1, F: 1}) {
		t.Errorf("tras abajo y derecha la celda ancla es %v y debería ser B2", got)
	}

	r.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	pulsa(fyne.KeyRight)
	pulsa(fyne.KeyDown)
	c1, f1, c2, f2 := r.Rango()
	if c1 != 1 || f1 != 1 || c2 != 2 || f2 != 2 {
		t.Errorf("con Mayús el rango es %d,%d..%d,%d y debería ser B2:C3", c1, f1, c2, f2)
	}
	if got := r.Seleccion(); got != (Celda{C: 1, F: 1}) {
		t.Errorf("extender el rango ha movido la celda ancla a %v", got)
	}
	r.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})

	pulsa(fyne.KeyEscape)
	if c1, f1, c2, f2 = r.Rango(); c2 != c1 || f2 != f1 {
		t.Errorf("Escape tenía que dejar solo la celda ancla y el rango es %d,%d..%d,%d", c1, f1, c2, f2)
	}

	// Fin es `lastUsedCell(fila)`: la última celda con algo de la fila, no la columna Z;
	// y en una fila vacía no se mueve.
	pulsa(fyne.KeyEnd)
	if got := r.Seleccion(); got != (Celda{C: 1, F: 1}) {
		t.Errorf("Fin en una fila vacía ha movido la celda a %v", got)
	}
	r.L.Escribir(4, 1, "x")
	pulsa(fyne.KeyEnd)
	if got := r.Seleccion().C; got != 4 {
		t.Errorf("Fin lleva a la columna %d y la última con algo es la E", got)
	}
	pulsa(fyne.KeyHome)
	if got := r.Seleccion().C; got != 0 {
		t.Errorf("Inicio lleva a la columna %d y debería ser la A", got)
	}
	// Y no se sale de la rejilla.
	pulsa(fyne.KeyLeft)
	pulsa(fyne.KeyUp)
	if got := r.Seleccion(); got != (Celda{C: 0, F: 0}) {
		t.Errorf("la selección se ha salido de la rejilla: %v", got)
	}
}

// TestEscribirUnaCeldaYQueLaFormulaLaEvalueElNucleo es la prueba de que el motor es el
// compartido y de que la celda guarda el texto CRUDO: la celda con `=` enseña el
// resultado y la barra de fórmulas, la fórmula.
func TestEscribirUnaCeldaYQueLaFormulaLaEvalueElNucleo(t *testing.T) {
	c := NuevoLienzo(NuevoLibro())
	c.Rejilla.Resize(fyne.NewSize(400, 200))

	c.Rejilla.Seleccionar(0, 0, false)
	c.Rejilla.Editar("")
	c.Rejilla.ed.PonerTexto("2")
	c.Rejilla.Confirmar(0, 1)
	c.Rejilla.Editar("")
	c.Rejilla.ed.PonerTexto("3")
	c.Rejilla.Confirmar(0, 1)
	c.Rejilla.Editar("=SUM(A1:A2)")
	c.Rejilla.Confirmar(0, 0)

	if got := c.Libro.Texto(0, 2); got != "5" {
		t.Errorf("A3 enseña %q y `=SUM(A1:A2)` con 2 y 3 son 5", got)
	}
	if got := c.Libro.Crudo(0, 2); got != "=SUM(A1:A2)" {
		t.Errorf("A3 guarda %q y el texto crudo tiene que ser la fórmula", got)
	}
	c.Rejilla.Seleccionar(0, 2, false)
	if got := c.Barra.ed.Texto(); got != "=SUM(A1:A2)" {
		t.Errorf("la barra de fórmulas enseña %q y debería enseñar la fórmula", got)
	}
	if got := c.Barra.Rotulo(); got != "A3" {
		t.Errorf("el rótulo de la celda activa dice %q y debería decir A3", got)
	}

	// Escape en la celda no guarda.
	c.Rejilla.Editar("")
	c.Rejilla.ed.PonerTexto("99")
	c.Rejilla.Cancelar()
	if got := c.Libro.Crudo(0, 2); got != "=SUM(A1:A2)" {
		t.Errorf("Escape ha guardado: A3 vale %q", got)
	}
}

// TestEnSoloLecturaNoSeEscribe es el estado de permiso denegado —un lector, o un
// documento que el lienzo no sabe reescribir—: se mira y se copia, no se escribe.
func TestEnSoloLecturaNoSeEscribe(t *testing.T) {
	c := NuevoLienzo(NuevoLibro())
	c.Rejilla.Resize(fyne.NewSize(400, 200))
	c.Libro.Escribir(0, 0, "dato")
	c.SoloLectura(true)

	c.Rejilla.Editar("x")
	if c.Rejilla.Editando() {
		t.Error("en solo lectura se ha abierto la celda para escribir")
	}
	c.Rejilla.Escribir("otro")
	c.Rejilla.BorrarRango()
	if got := c.Libro.Crudo(0, 0); got != "dato" {
		t.Errorf("A1 vale %q en solo lectura: se ha escrito igualmente", got)
	}
}

// TestElDesplazamientoNoSeSaleDeLaHoja: la rueda no puede dejar la rejilla en blanco
// ni por arriba ni por abajo.
func TestElDesplazamientoNoSeSaleDeLaHoja(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	r.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DX: 100, DY: 100}})
	if r.desX != 0 || r.desY != 0 {
		t.Errorf("desplazar hacia arriba desde el origen ha dejado la vista en %v,%v", r.desX, r.desY)
	}
	// La rueda hace crecer la extensión por delante de la vista, y la vista llega a
	// donde se ha pedido sin pasar de lo que mide la rejilla.
	r.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DX: -99999, DY: -99999}})
	maxX := float32(r.Cols)*AnchoCelda + AnchoCabecera - 400
	maxY := float32(r.Fils)*AltoCelda + AltoCelda - 200
	if r.desX != 99999 || r.desY != 99999 || r.desX > maxX || r.desY > maxY {
		t.Errorf("el tope es %v,%v y la vista se ha quedado en %v,%v", maxX, maxY, r.desX, r.desY)
	}
	// Y nunca de los límites de Excel, por mucho que se gire la rueda.
	for range 400 {
		r.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DX: -1e7, DY: -1e7}})
	}
	if r.Cols != MaxColumnas || r.Fils != MaxFilas {
		t.Errorf("la extensión ha llegado a %d×%d y el límite es %d×%d", r.Cols, r.Fils, MaxColumnas, MaxFilas)
	}
	if maxY := float32(MaxFilas)*AltoCelda + AltoCelda - 200; r.desY != maxY {
		t.Errorf("al fondo de la hoja la vista está en %v y no en %v", r.desY, maxY)
	}
}

// TestPasadaLaFila100AparecenMasFilas (CALC-06): la rejilla ya no se queda en A1:Z100.
// Al bajar con la rueda la extensión crece como en la web, se pintan las filas de
// más abajo y se puede seleccionar y escribir en ellas.
func TestPasadaLaFila100AparecenMasFilas(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	if r.Cols != MinColumnas || r.Fils != MinFilas {
		t.Fatalf("una hoja vacía nace con %d×%d y no con la mínima de la web", r.Cols, r.Fils)
	}
	for range 10 {
		r.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -float32(MinFilas) * AltoCelda}})
	}
	if r.Fils <= MinFilas || r.desY <= float32(MinFilas)*AltoCelda {
		t.Fatalf("tras bajar mil filas la rejilla mide %d filas y la vista está en %v", r.Fils, r.desY)
	}
	if f := r.filaEn(AltoCelda + 1); f < MinFilas {
		t.Errorf("arriba de la vista se ve la fila %d, que no pasa de la 100", f+1)
	}
	r.Seleccionar(0, 4999, false)
	r.Escribir("lejos")
	if r.Seleccion() != (Celda{C: 0, F: 4999}) || r.L.Texto(0, 4999) != "lejos" {
		t.Errorf("A5000 no se selecciona o no se escribe: %v %q", r.Seleccion(), r.L.Texto(0, 4999))
	}
	r.Seleccionar(27, 2, false)
	if r.Seleccion() != (Celda{C: 27, F: 2}) || r.Cols < 28 {
		t.Errorf("AB3 no se selecciona: %v con %d columnas", r.Seleccion(), r.Cols)
	}
	// Lo usado empuja la extensión: con A5000 escrita, hay holgura de 100 filas debajo.
	r.Seleccionar(0, 0, false)
	r.desY = 0
	r.crecer(0, 0)
	if r.Fils != 5000+MinFilas {
		t.Errorf("con A5000 usada la rejilla mide %d filas y no %d", r.Fils, 5000+MinFilas)
	}
}

// TestPegarNoSeCortaEnLaExtension (CALC-06): la extensión es lo que se recorre, no un
// límite. Pegar 300 filas en una hoja vacía (que mide 26×100) las pega enteras, como la
// web, que solo recorta en los límites de Excel; y la selección cubre todo lo pegado.
func TestPegarNoSeCortaEnLaExtension(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	var b strings.Builder
	for f := range 300 {
		b.WriteString("fila" + strconv.Itoa(f+1))
		if f == 0 {
			b.WriteString(strings.Repeat("\tx", 39))
		}
		b.WriteString("\n")
	}
	r.Pegar(b.String(), false)
	if got := r.L.Texto(0, 299); got != "fila300" {
		t.Errorf("A300 tiene %q: el pegado se ha cortado en la extensión de %d filas", got, MinFilas)
	}
	if got := r.L.Texto(39, 0); got != "x" {
		t.Errorf("AN1 tiene %q: el pegado se ha cortado en la columna Z", got)
	}
	if _, _, c2, f2 := r.Rango(); c2 != 39 || f2 != 299 {
		t.Errorf("tras pegar queda seleccionado hasta (%d, %d) y no hasta AN300", c2, f2)
	}
}

// TestCtrlFlechaSaltaAlBordeDelBloque (CALC-06): Ctrl+↓ con el criterio de Excel, el
// mismo de `saltoADatos` en la web: al final del bloque, al siguiente bloque, y al borde
// de la hoja si no queda nada; con Mayús, extiende el rango.
func TestCtrlFlechaSaltaAlBordeDelBloque(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	for _, f := range []int{0, 1, 2, 3, 9, 10, 4999} {
		r.L.Escribir(0, f, "x")
	}
	r.L.Escribir(3, 0, "y")
	ctrl := fyne.KeyModifierShortcutDefault
	pulsa := func(k fyne.KeyName, m fyne.KeyModifier) {
		r.TypedShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: m})
	}
	r.Seleccionar(0, 0, false)
	for _, quiero := range []int{3, 9, 10, 4999, MaxFilas - 1} {
		pulsa(fyne.KeyDown, ctrl)
		if got := r.Seleccion().F; got != quiero {
			t.Fatalf("Ctrl+↓ ha ido a la fila %d y la web va a la %d", got+1, quiero+1)
		}
	}
	pulsa(fyne.KeyUp, ctrl)
	if got := r.Seleccion().F; got != 4999 {
		t.Errorf("Ctrl+↑ desde el fondo va a la fila %d y no a la 5000", got+1)
	}
	r.Seleccionar(0, 0, false)
	pulsa(fyne.KeyRight, ctrl)
	if got := r.Seleccion().C; got != 3 {
		t.Errorf("Ctrl+→ desde A1 va a la columna %d y no a la D", got)
	}
	pulsa(fyne.KeyRight, ctrl)
	if got := r.Seleccion().C; got != MaxColumnas-1 {
		t.Errorf("Ctrl+→ sin más datos va a la columna %d y no a XFD", got)
	}
	pulsa(fyne.KeyLeft, ctrl)
	r.Seleccionar(0, 0, false)
	pulsa(fyne.KeyDown, ctrl|fyne.KeyModifierShift)
	if c1, f1, c2, f2 := r.Rango(); c1 != 0 || f1 != 0 || c2 != 0 || f2 != 3 {
		t.Errorf("Ctrl+Mayús+↓ selecciona %d,%d..%d,%d y no A1:A4", c1, f1, c2, f2)
	}
}

// TestSaltoADatosEsElDeLaWeb: los casos de `saltoADatos` de sheets/rejilla.ts.
func TestSaltoADatosEsElDeLaWeb(t *testing.T) {
	llenas := []int{2, 3, 4, 8}
	casos := []struct{ desde, paso, quiero int }{
		{0, 1, 2},
		{2, 1, 4},
		{4, 1, 8},
		{8, 1, 99},
		{99, 1, 99},
		{8, -1, 4},
		{4, -1, 2},
		{2, -1, 0},
		{0, -1, 0},
		{5, 1, 8},
		{5, -1, 4},
	}
	for _, c := range casos {
		if got := saltoADatos(llenas, c.desde, c.paso, 100); got != c.quiero {
			t.Errorf("saltoADatos(%v, %d, %d) = %d, quiero %d", llenas, c.desde, c.paso, got, c.quiero)
		}
	}
	if got := saltoADatos(nil, 5, 1, 100); got != 99 {
		t.Errorf("sin datos, Ctrl+↓ va al borde: %d", got)
	}
}

// TestLaRejillaSeAnunciaConSuCeldaActiva: sin esto, moverse con las flechas no dice
// nada a un lector de pantalla. Es el `aria-activedescendant` de la web.
func TestLaRejillaSeAnunciaConSuCeldaActiva(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	if got := r.AccessibilityLabel(); got != "A1" {
		t.Errorf("la rejilla se anuncia como %q y la celda activa es A1", got)
	}
	r.L.Escribir(1, 2, "42")
	r.Seleccionar(1, 2, false)
	if got := r.AccessibilityLabel(); got != "B3: 42" {
		t.Errorf("la rejilla se anuncia como %q y debería decir «B3: 42»", got)
	}
}

// TestElTextoQueNoCabeSeRecortaEnLaCaja: la celda de la web lleva `overflow-hidden`, no
// puntos suspensivos —una hoja de cálculo que enseña «12345…» miente sobre el dato—, y
// el navegador corta a mitad de glifo. Aquí el texto va ENTERO dentro de una caja del
// tamaño de la de relleno de la celda, que lo recorta.
func TestElTextoQueNoCabeSeRecortaEnLaCaja(t *testing.T) {
	r := rejillaDePrueba(400, 200)
	largo := "1234567890123456789012345678901234567890"
	r.L.Escribir(0, 0, largo)
	r.Refresh()

	cp := r.r.celdas[0]
	if cp.texto.Text != largo {
		t.Fatalf("el texto se ha cortado a %q: tiene que ir entero y recortarlo la caja", cp.texto.Text)
	}
	if got, quiero := cp.caja.Size(), fyne.NewSize(AnchoCelda-tema.Borde, AltoCelda-tema.Borde); got != quiero {
		t.Errorf("la caja que recorta mide %v y la de relleno de la celda %v", got, quiero)
	}
	if got := cp.caja.Position(); got != fyne.NewPos(AnchoCabecera, AltoCelda) {
		t.Errorf("la caja que recorta está en %v", got)
	}
	var s fyne.Scrollable = cp.caja // sin esto Fyne no recorta
	_ = s
}

// TestDosLineasCentradasEnsenanMediaCadaUna: con `wrap` y `valign: middle`, un texto de
// dos líneas se centra en la celda (48 px de líneas en 23 de caja) y la web enseña la
// mitad de abajo de la primera y la de arriba de la segunda.
func TestDosLineasCentradasEnsenanMediaCadaUna(t *testing.T) {
	c := lienzoDePrueba()
	c.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{"A1":"Presupuesto anual"},` +
		`"styles":{"A1":{"wrap":true,"valign":"middle"}}}]}`)
	pinta(t, 560, 300, c)
	cp := c.Rejilla.r.celdas[0]
	if n := len(partirLineas(cp.texto, "Presupuesto anual", AnchoCelda-tema.Borde-2*MargenCelda)); n != 2 {
		t.Fatalf("el texto de prueba se parte en %d líneas y tiene que ser en dos", n)
	}
	if !cp.texto.Visible() || !cp.otra.Visible() {
		t.Fatalf("se ven %v y %v: tienen que verse las dos líneas del medio", cp.texto.Visible(), cp.otra.Visible())
	}
	alto := AltoCelda - tema.Borde
	// La caja de línea de la primera empieza (23 − 48) / 2 = −12,5 por encima de la caja.
	if y := cp.texto.Position().Y; y >= 0 {
		t.Errorf("la primera línea no asoma por arriba de la caja: empieza en %v", y)
	}
	if y := cp.otra.Position().Y; y <= 0 || y >= alto {
		t.Errorf("la segunda línea empieza en %v, fuera de la caja de %v", y, alto)
	}
}

// TestElLienzoEnteroSePinta monta barra y rejilla con datos y los pinta.
//
// No es una captura de adorno: `tema.Color` entra en pánico con un nombre de token
// desconocido AL PINTAR, no al compilar, así que un widget puede pasar todos los tests
// de medida y reventar la primera vez que alguien lo enseña. Esto lo pinta entero.
//
// Con `SYTUE_CAPTURA=/ruta/hoja.png` deja además el PNG, que es lo que se mira al lado
// de la captura de la web.
func TestElLienzoEnteroSePinta(t *testing.T) {
	const w, h float32 = 800, 300
	c := NuevoLienzo(NuevoLibro())
	for f, fila := range [][2]string{
		{"Enero", "1200"},
		{"Febrero", "980"},
		{"Marzo", "1435"},
		{"Abril", "1120"},
		{"Total", "=SUM(B1:B4)"},
	} {
		c.Libro.Escribir(0, f, fila[0])
		c.Libro.Escribir(1, f, fila[1])
	}
	c.Rejilla.Seleccionar(1, 0, false)
	c.Rejilla.Seleccionar(1, 3, true) // B1:B4 marcado
	c.Resize(fyne.NewSize(w, h))

	img := pinta(t, w, h, c)
	guarda(t, img)

	// La barra vive en el cromo (`bg-surface`) y la rejilla sobre el papel: si estas
	// dos bandas se confunden, es que el lienzo no se ha apilado.
	if got, quiero := px(img, w-4, AltoBarra/2), tema.Color("surface", tema.Claro); !cerca(got, quiero) {
		t.Errorf("la barra de fórmulas pinta %v y `bg-surface` es %v", got, quiero)
	}
	if got := px(img, AnchoCabecera+AnchoCelda*2+10, AltoBarra+AltoCelda*3); !cerca(got, Papel) {
		t.Errorf("la rejilla pinta %v donde debería estar el papel (%v)", got, Papel)
	}
	if got := c.Libro.Texto(1, 4); got != "4735" {
		t.Errorf("el total dice %q y 1200+980+1435+1120 son 4735", got)
	}
}

// BenchmarkRejilla es la medida que faltaba: una hoja se desplaza en DOS ejes y eso no
// lo había medido nadie.
//
// Las cuatro variantes contestan la única pregunta que importa de una virtualización:
// ¿cuesta lo mismo con 2.600 celdas que con 130.000, y en el origen que desplazada?
// Si el coste creciera con el tamaño de la hoja, esto no estaría virtualizando nada.
func BenchmarkRejilla(b *testing.B) {
	for _, caso := range []struct {
		nombre     string
		cols, fils int
		desX, desY float32
	}{
		{"26x100_origen", 26, 100, 0, 0},
		{"26x100_desplazada", 26, 100, 1200, 1200},
		{"26x5000_origen", 26, 5000, 0, 0},
		{"26x5000_desplazada", 26, 5000, 1200, 60000},
	} {
		b.Run(caso.nombre, func(b *testing.B) {
			r := NuevaRejilla(NuevoLibro())
			// La extensión sale de lo usado: la última fila escrita la estira a caso.fils.
			for f := range min(caso.fils, 200) {
				r.L.Escribir(f%caso.cols, f, "12345")
			}
			r.L.Escribir(0, caso.fils-1-MinFilas, "fin")
			tam := fyne.NewSize(1200, 800)
			r.Resize(tam)
			r.desX, r.desY = caso.desX, caso.desY
			rr := r.CreateRenderer()
			rr.Layout(tam) // fuera de la medida: la primera vez crea los charcos
			b.ResetTimer()
			for b.Loop() {
				rr.Layout(tam)
			}
		})
	}

	// Y el fotograma COMPLETO de un desplazamiento: recolocar más avisar a cada
	// primitiva. Es lo que cuesta de verdad mover la rueda, y así el número de arriba
	// no se lee como si lo fuera.
	b.Run("fotograma_de_desplazamiento", func(b *testing.B) {
		r := NuevaRejilla(NuevoLibro())
		r.Fils = 5000
		for f := range 200 {
			r.L.Escribir(f%r.Cols, f, "12345")
		}
		tam := fyne.NewSize(1200, 800)
		r.Resize(tam)
		rr := r.CreateRenderer()
		rr.Layout(tam)
		b.ResetTimer()
		for i := 0; b.Loop(); i++ {
			r.desY = float32(i % 1000)
			rr.Refresh()
		}
	})
}

// TestElAroDeLaBarraEsUnRebordeYNoUnBloque es el fallo que solo se ve mirando el PNG.
//
// `ui.Aro` es un rectángulo RELLENO del color del anillo y da por hecho que el control
// tiene encima una caja opaca que solo le deja asomar el reborde. El campo de la
// fórmula es `bg-transparent` en la web, así que sin pintarle su fondo el aro salía
// como un bloque azul que se tragaba la fórmula entera.
//
// Visto en rojo quitando el rectángulo `campo` del renderer: el centro del campo
// pintaba el azul del aro en vez de la superficie.
func TestElAroDeLaBarraEsUnRebordeYNoUnBloque(t *testing.T) {
	const w, h float32 = 800, 60
	c := NuevoLienzo(NuevoLibro())
	c.Libro.Escribir(0, 0, "=SUM(B1:B4)")
	c.Rejilla.Seleccionar(0, 0, false)
	c.Resize(fyne.NewSize(w, h))
	c.Barra.enfocado = true
	c.Barra.Refresh()
	img := pinta(t, w, h, c)
	guarda(t, img)

	// El campo empieza tras el rótulo y la «fx» y acaba antes de ✕, ✓ y el ▾ que despliega
	// la barra; se mira bien adentro, donde no hay letra que valga.
	dentroX := w - MargenBarra - 3*editor.LadoBotonCinta - 3*HuecoBarra - 12
	medio := (AltoBarra - tema.Borde) / 2
	if got, quiero := px(img, dentroX, medio), tema.Color("surface", tema.Claro); !cerca(got, quiero) {
		t.Errorf("el centro del campo enfocado pinta %v y la superficie es %v:"+
			" el aro se ha vuelto a pintar como un bloque", got, quiero)
	}
	// Y el reborde SÍ está, justo por fuera de la caja del campo.
	arriba := medio - AltoEntradaFx/2 - 1
	if got, quiero := px(img, dentroX, arriba), tema.Color("focus-ring", tema.Claro); !cerca(got, quiero) {
		t.Errorf("por fuera del campo enfocado se pinta %v y el aro es %v: no hay reborde", got, quiero)
	}
}

// TestLaPreviaDelAutorrellenoEsDiscontinuaComoEnChromium: `outline: 1px dashed` con
// `outline-offset: -2px` en una celda de 91×24, medido en el Chromium del frontal a ×1 y
// a ×2: 18 trazos de 3 px arriba (huecos de 2,06) y 5 a cada lado (huecos de 1,75), con
// un trazo en cada esquina.
func TestLaPreviaDelAutorrellenoEsDiscontinuaComoEnChromium(t *testing.T) {
	ts := discontinuo(fyne.NewPos(0, 0), fyne.NewSize(89, 22), 1)
	var arriba, izquierda []tramo
	for _, x := range ts {
		switch {
		case x.y == 0 && x.h == 1:
			arriba = append(arriba, x)
		case x.x == 0 && x.w == 1:
			izquierda = append(izquierda, x)
		}
	}
	if len(arriba) != 18 || len(izquierda) != 5 {
		t.Fatalf("salen %d trazos arriba y %d a la izquierda; Chromium pinta 18 y 5", len(arriba), len(izquierda))
	}
	if d := arriba[1].x - (3 + 35.0/17); d > 0.01 || d < -0.01 {
		t.Errorf("el segundo trazo empieza en %v y en Chromium en %v", arriba[1].x, 3+35.0/17)
	}
	if fin := arriba[17].x + arriba[17].w; fin < 88.99 || fin > 89.01 {
		t.Errorf("el último trazo acaba en %v y tiene que tocar la esquina (89)", fin)
	}
	if d := izquierda[1].y - (3 + 1.75); d > 0.01 || d < -0.01 {
		t.Errorf("el segundo trazo del lado empieza en %v y en Chromium en 4,75", izquierda[1].y)
	}
}

// TestElDesplegableSeEnciendeBajoElPuntero: el «▾» de la validación de lista lleva
// `hover:bg-selected hover:text-text`; la rejilla sigue el puntero y lo repinta al
// entrar y al salir, y el resto de la celda no cambia.
func TestElDesplegableSeEnciendeBajoElPuntero(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	r.Seleccionar(0, 0, false)
	c.Mandar(CmdValAnadir, `{"range":"A1","values":["Sí","No"]}`)
	pos, tam, ok := r.botonValores()
	if !ok {
		t.Fatal("la celda con una lista no tiene su «▾»")
	}
	// Un punto del fondo del botón, lejos de la flecha y de su `border-l`.
	muestra := func() color.NRGBA { return px(pinta(t, 560, 300, c), pos.X+tam.Width-3, c.Barra.AltoEn(560)+pos.Y+3) }
	fuera := muestra()
	r.MouseMoved(&desktop.MouseEvent{Position: pos.AddXY(tam.Width/2, tam.Height/2)})
	encima := muestra()
	if r.boton != -1 || cerca(fuera, encima) {
		t.Errorf("con el puntero encima el «▾» sigue %v (botón %d)", encima, r.boton)
	}
	r.MouseOut()
	if r.boton != 0 || !cerca(muestra(), fuera) {
		t.Error("al salir el puntero el «▾» no vuelve a su color")
	}
}

// TestLosMarcosDeLaFormulaQuedanBajoLoInmovilizado: en la web la fila inmovilizada
// (`z-20`) tapa el marco de una referencia (`z-10`) que se ha desplazado por debajo; aquí
// el marco se recorta donde empieza lo que se desplaza.
func TestLosMarcosDeLaFormulaQuedanBajoLoInmovilizado(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	c.Libro.Fijar(0, 1)
	r.refsFx = []formula.Referencia{{Rect: formula.Rect{C1: 0, R1: 1, C2: 0, R2: 2}}} // A2:A3
	pinta(t, 560, 300, c)
	r.Desplazar(0, AltoCelda) // A2 pasa por debajo de la fila 1
	pinta(t, 560, 300, c)
	_, finY := r.vista().finFijas()
	m := r.r.marcosFx[0]
	if !m.fondo.Visible() || m.fondo.Position().Y < finY {
		t.Errorf("el fondo del marco empieza en %v y lo inmovilizado acaba en %v", m.fondo.Position().Y, finY)
	}
	for i, b := range m.bordes {
		if b.Visible() && b.Position().Y < finY {
			t.Errorf("el listón %d del marco asoma sobre la fila inmovilizada (y = %v)", i, b.Position().Y)
		}
	}
}
