// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	fynetheme "fyne.io/fyne/v2/theme"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestElAtajoVeLaCombinacionAntesQueElEditor: Fyne manda ⌘/Ctrl + Intro al campo
// enfocado como ATAJO y no como tecla, así que sin este gancho el redactor de Mail no
// puede enviar con el teclado. Lo que el gancho no se queda sigue siendo del editor:
// seleccionar todo tiene que seguir seleccionando.
//
// VISTO EN ROJO (2026-09-23): sin la sobrecarga de TypedShortcut, el gancho no se
// llama y el editor se traga la combinación.
func TestElAtajoVeLaCombinacionAntesQueElEditor(t *testing.T) {
	p := NuevoEditorPlano(tema.TextoBase, nil)
	p.PonerTexto("hola")
	enviado := false
	p.Atajo = func(s fyne.Shortcut) bool {
		c, ok := s.(*desktop.CustomShortcut)
		if ok && c.KeyName == fyne.KeyReturn {
			enviado = true
			return true
		}
		return false
	}
	var sc fyne.Shortcutable = p
	sc.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierControl})
	if !enviado {
		t.Fatal("el gancho no ha visto Ctrl + Intro")
	}
	sc.TypedShortcut(&fyne.ShortcutSelectAll{})
	if p.SelectedText() != "hola" {
		t.Errorf("seleccionar todo ya no llega al editor: seleccionado %q", p.SelectedText())
	}
}

// TestElEditorPlanoEscribeConLaTintaPropia: con `Tinta`, el texto sale del color del
// contenido y no del `text` de la interfaz —el blanco sobre una diapositiva oscura—.
// VISTO EN ROJO (2026-09-23, en el frontal): sin la tinta propia en el tema del editor,
// la «M» salía en la tinta de la interfaz y no había ni un píxel rojo.
func TestElEditorPlanoEscribeConLaTintaPropia(t *testing.T) {
	p := NuevoEditorPlano(tema.TextoXL, nil)
	rojo := color.NRGBA{R: 255, A: 255}
	p.Tinta(rojo, rojo)
	p.PonerTexto("MMMM")
	p.Colocar(fyne.NewPos(0, 0), fyne.NewSize(120, 40))
	img := pinta(t, 120, 40, p.Objeto())
	rojos := 0
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if r, g, b, _ := img.At(x, y).RGBA(); r>>8 > 200 && g>>8 < 80 && b>>8 < 80 {
				rojos++
			}
		}
	}
	if rojos < 20 {
		t.Errorf("solo %d píxeles rojos: el texto no sale con la tinta propia", rojos)
	}
}

// TestElCursorVaDeSuTinta: mientras parpadea, y aunque la tinta cambie; sin una propia, el del tema.
func TestElCursorVaDeSuTinta(t *testing.T) {
	p := NuevoEditorPlano(tema.TextoXL, nil)
	p.Tinta(color.White, color.White)
	w := test.NewTempWindow(t, p.Objeto())
	if _, parpadeo := p.cursorQueParpadea(); parpadeo != nil {
		t.Fatal("sin el foco parpadea")
	}
	w.Canvas().Focus(p)
	cursor, parpadeo := p.cursorQueParpadea()
	if parpadeo == nil {
		t.Fatal("no se llega a la animación del cursor")
	}
	es := func(que string, r, g, b, a uint8) {
		t.Helper()
		if got := color.NRGBAModel.Convert(cursor.FillColor); got != (color.NRGBA{R: r, G: g, B: b, A: a}) {
			t.Errorf("%s va de %v", que, got)
		}
	}
	const tenue = 0x16 // el de Fyne, a la mitad del parpadeo
	es("al llegar el foco", 255, 255, 255, 255)
	parpadeo.Tick(0)
	es("al principio", 255, 255, 255, 255)
	p.Tinta(color.White, color.NRGBA{R: 200, A: 255})
	parpadeo.Tick(1)
	es("con otra tinta", 200, 0, 0, tenue)
	p.Tinta(nil, nil)
	parpadeo.Tick(0)
	c := color.NRGBAModel.Convert(fyne.CurrentApp().Settings().Theme().Color(fynetheme.ColorNamePrimary, fyne.CurrentApp().Settings().ThemeVariant())).(color.NRGBA)
	es("sin tinta propia", c.R, c.G, c.B, c.A)
	w.Canvas().Unfocus()
	w.Canvas().Focus(p)
	p.Tinta(color.White, color.White)
	_, otro := p.cursorQueParpadea()
	otro.Tick(0)
	es("al volver", 255, 255, 255, 255)
}

// TestElEditorPlanoSabeSiHayMayus: el gancho `Tecla` puede quedarse Intro y dejar
// Mayús+Intro al editor, que parte la línea. Es lo que el compositor de Rooms
// necesita para enviar con Intro.
//
// VISTO EN ROJO (2026-09-22, en el frontal): sin apuntar la Mayús en KeyDown, «con
// Mayús pulsada, Mayus() dice que no». Deshecho.
func TestElEditorPlanoSabeSiHayMayus(t *testing.T) {
	e := NuevoEditorPlano(tema.TextoBase, nil)
	e.MultiLine = true
	w := test.NewWindow(e.Objeto())
	t.Cleanup(w.Close)
	enviados := 0
	e.Tecla = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyReturn && !e.Mayus() {
			enviados++
			return true
		}
		return false
	}
	e.PonerTexto("hola")
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if enviados != 1 || e.Texto() != "hola" {
		t.Fatalf("Intro sin Mayús: %d envíos y el texto %q", enviados, e.Texto())
	}
	e.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	if !e.Mayus() {
		t.Fatal("con Mayús pulsada, Mayus() dice que no")
	}
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	e.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	if enviados != 1 || e.Texto() != "hola\n" || e.Mayus() {
		t.Fatalf("Mayús+Intro: %d envíos, texto %q y Mayus() = %v", enviados, e.Texto(), e.Mayus())
	}
}

// TestLaCaraSeMideComoSePinta: con `Cara`, el editor pinta con esa letra (el tema de
// su envoltorio) y el cursor se coloca midiendo LA MISMA (el de la aplicación, que es
// el que usa `widget.Entry`). Una «W» en negrita es más ancha que en regular, así que
// si la medida fuera la de Figtree regular el cursor caería dentro de la palabra.
func TestLaCaraSeMideComoSePinta(t *testing.T) {
	p := NuevoEditorPlano(tema.TextoBase, nil)
	p.Cara(tema.Negra, fyne.TextStyle{})
	const w = "WWWWWWWW"
	tam := tema.TextoBase.Tam
	quiero, _ := fyne.CurrentApp().Driver().RenderedTextSize(w, tam, fyne.TextStyle{}, tema.Negra)
	regular, _ := fyne.CurrentApp().Driver().RenderedTextSize(w, tam, fyne.TextStyle{}, tema.Regular)
	if quiero.Width == regular.Width {
		t.Fatal("la negrita y la regular miden igual: la prueba no distingue nada")
	}
	if got := fyne.MeasureText(w, tam, p.TextStyle); got.Width != quiero.Width {
		t.Errorf("el cursor mide %v y la letra pintada %v", got.Width, quiero.Width)
	}
	if got := p.th.Font(p.TextStyle); got != tema.Negra {
		t.Errorf("el envoltorio pinta con %v", got.Name())
	}
	p.Cara(nil, fyne.TextStyle{})
	if got := fyne.MeasureText(w, tam, p.TextStyle); got.Width != regular.Width {
		t.Errorf("sin cara vuelve a Figtree regular: %v y quiero %v", got.Width, regular.Width)
	}
}

// TestElDesplazamientoSeLee: el editor desplazable corre el texto para que el cursor se
// vea, como un `<input>`, y `Desplazamiento` dice cuánto —se lee de un campo que
// `widget.Entry` no publica, así que si Fyne lo renombra esto se pone rojo—. El de
// siempre no se desplaza.
func TestElDesplazamientoSeLee(t *testing.T) {
	p := NuevoEditorPlanoDesplazable(tema.TextoSM, nil)
	w := test.NewTempWindow(t, p.Objeto())
	w.Resize(fyne.NewSize(80, 30))
	p.Colocar(fyne.NewPos(0, 0), fyne.NewSize(80, 20))
	w.Canvas().Focus(p)
	for _, r := range "=SUMA(A1:A20;B1:B20;C1:C20)" {
		p.TypedRune(r)
	}
	if d := p.Desplazamiento(); d <= 0 {
		t.Errorf("con el cursor al final de una fórmula larga el texto no se ha corrido: %v", d)
	}
	quieto := NuevoEditorPlano(tema.TextoSM, nil)
	quieto.PonerTexto("=SUMA(A1:A20;B1:B20;C1:C20)")
	if d := quieto.Desplazamiento(); d != 0 {
		t.Errorf("el editor de siempre dice que se ha desplazado %v", d)
	}
}

// TestLaRuedaAvisaDelDesplazamiento: la rueda sobre el campo corre el texto sin tocar el
// cursor, y AlDesplazar lo avisa para que el tinte de la barra de fórmulas se ponga al
// día en ese momento y no con la siguiente tecla.
func TestLaRuedaAvisaDelDesplazamiento(t *testing.T) {
	p := NuevoEditorPlanoDesplazable(tema.TextoSM, nil)
	avisos := 0
	p.AlDesplazar(func() { avisos++ })
	w := test.NewTempWindow(t, p.Objeto())
	w.Resize(fyne.NewSize(80, 30))
	p.Colocar(fyne.NewPos(0, 0), fyne.NewSize(80, 20))
	w.Canvas().Focus(p)
	for _, r := range "=SUMA(A1:A20;B1:B20;C1:C20)" {
		p.TypedRune(r)
	}
	antes, n := p.Desplazamiento(), avisos
	test.Scroll(w.Canvas(), fyne.NewPos(40, 10), 30, 0)
	if p.Desplazamiento() == antes {
		t.Fatalf("la rueda no ha corrido el texto (%v)", antes)
	}
	if avisos == n {
		t.Error("la rueda corre el texto y AlDesplazar no avisa")
	}
}

// TestElAreaAvanzaUnaLineaDeCSSPorFila: un `<textarea>` avanza su `line-height` por
// renglón (Chromium: 15,75 px en `text-sm`, 19,25 en `text-base`). Fyne solo sumaba el
// interlineado del tema entre párrafos, y las filas de un área subían 2 px (`text-sm`)
// o 4,5 px (`text-base`) sobre la anterior; desde el fork `v2.8.1-sytue.7` las separa.
// El cursor tiene que caer en la misma fila que el texto.
//
// VISTO EN ROJO (2026-09-25) con `.6`: el paso era 13,66 y 14,70.
func TestElAreaAvanzaUnaLineaDeCSSPorFila(t *testing.T) {
	for _, c := range []struct {
		nombre  string
		escalon tema.Escalon
	}{{"text-sm", tema.TextoSM}, {"text-base", tema.TextoBase}} {
		p := NuevoEditorPlanoMultilinea(c.escalon, nil)
		w := test.NewTempWindow(t, p.Objeto())
		w.Resize(fyne.NewSize(300, 200))
		p.SetText("uno\ndos\ntres")
		var filas []float32
		var recorrer func(o fyne.CanvasObject, y float32)
		recorrer = func(o fyne.CanvasObject, y float32) {
			y += o.Position().Y
			switch x := o.(type) {
			case *fcanvas.Text:
				if x.Text != "" {
					filas = append(filas, y)
				}
			case *fyne.Container:
				for _, h := range x.Objects {
					recorrer(h, y)
				}
			case fyne.Widget:
				for _, h := range test.WidgetRenderer(x).Objects() {
					recorrer(h, y)
				}
			}
		}
		recorrer(p.Objeto(), 0)
		if len(filas) != 3 {
			t.Fatalf("%s: %d filas pintadas, y son tres", c.nombre, len(filas))
		}
		for i := 1; i < 3; i++ {
			if paso := filas[i] - filas[i-1]; !casiIgual(paso, c.escalon.Linea) {
				t.Errorf("%s: la fila %d avanza %v y la web %v", c.nombre, i, paso, c.escalon.Linea)
			}
		}
		p.CursorRow = 2
		if y := p.CursorPosition().Y - func() float32 { p.CursorRow = 0; return p.CursorPosition().Y }(); !casiIgual(y, 2*c.escalon.Linea) {
			t.Errorf("%s: el cursor de la tercera fila baja %v y el texto %v", c.nombre, y, 2*c.escalon.Linea)
		}
	}
}

// TestLaSeleccionEnRunas: de dos palabras iguales dice cuál, con el texto repartido y se
// seleccione hacia donde se seleccione; y sin seleccionar nada, dónde está el cursor. Leerla no
// mueve ni el cursor ni lo seleccionado.
func TestLaSeleccionEnRunas(t *testing.T) {
	p := NuevoEditorPlanoMultilinea(tema.TextoSM, nil)
	w := test.NewTempWindow(t, p.Objeto())
	w.Resize(fyne.NewSize(60, 300))
	w.Canvas().Focus(p)
	p.PonerTexto("año sol año sol año sol\nñu sol")
	if p.CursorRow < 3 {
		t.Fatalf("en 60 px el cursor acaba en la fila %d", p.CursorRow)
	}
	if a, b := p.Seleccion(); a != 30 || b != 30 {
		t.Errorf("sin seleccionar: %d y %d", a, b)
	}
	for _, c := range []struct {
		desde int
		tecla fyne.KeyName
	}{{12, fyne.KeyRight}, {15, fyne.KeyLeft}} {
		p.PonerCursor(c.desde)
		p.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
		for range 3 {
			p.TypedKey(&fyne.KeyEvent{Name: c.tecla})
		}
		p.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
		for range 2 {
			if a, b := p.Seleccion(); a != 12 || b != 15 || p.SelectedText() != "sol" {
				t.Errorf("desde %d: %d a %d, %q", c.desde, a, b, p.SelectedText())
			}
		}
		p.FocusLost()
		if a, b := p.Seleccion(); a != 12 || b != 15 {
			t.Errorf("al irse el foco queda de %d a %d", a, b)
		}
		p.FocusGained()
		p.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	}
	p.TypedShortcut(&fyne.ShortcutSelectAll{})
	if a, b := p.Seleccion(); a != 0 || b != 30 {
		t.Errorf("todo: de %d a %d", a, b)
	}
}

// TestElInterlineadoConOtraLetra: con una letra que no es de la suite las filas avanzan lo mismo:
// el hueco entre ellas sale de la caja de la que se pinta. LineaBase, también.
func TestElInterlineadoConOtraLetra(t *testing.T) {
	e := tema.Escalon{Tam: 14, Linea: 18}
	alto, base := fyne.CurrentApp().Driver().RenderedTextSize("Hg", e.Tam, fyne.TextStyle{}, tema.Mono)
	if casiIgual(alto.Height, altoFuente(e)) || alto.Height <= e.Linea {
		t.Fatalf("con %v de alto la prueba no distingue nada", alto.Height)
	}
	p := NuevoEditorPlanoMultilinea(e, nil)
	p.Cara(tema.Mono, fyne.TextStyle{})
	w := test.NewTempWindow(t, p.Objeto())
	w.Resize(fyne.NewSize(300, 200))
	p.PonerTexto("uno\ndos")
	abajo := p.CursorPosition().Y
	p.PonerCursor(0)
	if paso := abajo - p.CursorPosition().Y; !casiIgual(paso, e.Linea) {
		t.Errorf("avanza %v y no %v", paso, e.Linea)
	}
	if got, quiero := p.AltoTexto(), e.Linea+alto.Height; !casiIgual(got, quiero) || p.CursorRow != 0 {
		t.Errorf("dos filas ocupan %v y no %v, con el cursor en la %d", got, quiero, p.CursorRow)
	}
	if !casiIgual(p.LineaBase(), base) {
		t.Errorf("la línea base cae en %v y no en %v", p.LineaBase(), base)
	}
}

func casiIgual(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }

// Lo que se sustituye desde fuera se deshace, y seleccionar suelta lo de antes.
func TestSustituirYSeleccionar(t *testing.T) {
	p := NuevoEditorPlanoMultilinea(tema.TextoSM, nil)
	w := test.NewWindow(p.Objeto())
	defer w.Close()
	w.Resize(fyne.NewSize(80, 200))
	cambios := 0
	p.AlCambiar(func(string) { cambios++ })
	p.PonerTexto("la casa de la montaña\ny el río")
	cambios = 0
	for _, c := range [][3]int{{3, 7, 4}, {0, 21, 21}, {21, 22, 1}, {14, 25, 11}, {5, 5, 0}, {29, 29, 0}} {
		p.Seleccionar(c[0], c[1])
		if a, b := p.Seleccion(); a != c[0] || b != c[1] || len([]rune(p.SelectedText())) != c[2] {
			t.Errorf("de %d a %d: %d a %d, %q", c[0], c[1], a, b, p.SelectedText())
		}
	}
	p.Seleccionar(0, 9)
	p.Sustituir(3, 7, "aldea")
	if p.Texto() != "la aldea de la montaña\ny el río" || cambios != 1 || p.CursorTextOffset() != 8 {
		t.Errorf("queda %q, con %d avisos y el cursor en %d", p.Texto(), cambios, p.CursorTextOffset())
	}
	p.Sustituir(0, 3, "")
	if p.Texto() != "aldea de la montaña\ny el río" || cambios != 2 {
		t.Errorf("al quitar queda %q, con %d avisos", p.Texto(), cambios)
	}
	p.Sustituir(5, 5, "")
	p.Undo()
	if p.Texto() != "la aldea de la montaña\ny el río" {
		t.Errorf("deshecho queda %q", p.Texto())
	}
}
