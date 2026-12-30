// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// copiaDePrueba cambia el portapapeles por uno propio y devuelve lo copiado.
func copiaDePrueba(t *testing.T) *string {
	t.Helper()
	antes, copiado := copiarElegido, new(string)
	t.Cleanup(func() { copiarElegido = antes })
	copiarElegido = func(_, texto string) error { *copiado = texto; return nil }
	return copiado
}

// escritosEn son las cajas de texto tal cual del diálogo abierto.
func escritosEn(c fyne.Canvas) []*textoLargo {
	var out []*textoLargo
	if c.Overlays().Top() == nil {
		return nil
	}
	for _, o := range test.LaidOutObjects(c.Overlays().Top()) {
		if e, es := o.(*textoLargo); es {
			out = append(out, e)
		}
	}
	return out
}

// TestPartirEscrito: las líneas se parten por el último blanco, que cuelga de la suya; lo que no
// tiene, por donde caiga, y juntas dan otra vez el texto.
func TestPartirEscrito(t *testing.T) {
	for _, caso := range []struct {
		texto string
		caben int
		son   []string
	}{
		{"uno dos tres", 8, []string{"uno dos ", "tres"}},
		{"uno dos  tres", 7, []string{"uno dos  ", "tres"}},
		{"abcdefghij", 4, []string{"abcd", "efgh", "ij"}},
		{"a\n\nb\n", 10, []string{"a", "", "b", ""}},
		{"", 10, []string{""}},
		{"a\tb\tcd", 8, []string{"a\tb\t", "cd"}},
		{"漢字漢字漢", 4, []string{"漢字", "漢字", "漢"}},
	} {
		var son []string
		r := []rune(caso.texto)
		for _, l := range partirEscrito(r, caso.caben) {
			son = append(son, string(r[l.desde:l.hasta]))
		}
		if !slices.Equal(son, caso.son) {
			t.Errorf("%q a %d sale %q", caso.texto, caso.caben, son)
		}
	}
}

// originalLargo es un .eml de miles de líneas con un tabulador, acentos y una línea muy larga.
func originalLargo() string {
	var b strings.Builder
	b.WriteString("Subject: Calendario\r\nX-Prueba:\tuno\r\nReceived: " + strings.Repeat("relevo ", 60) + "\r\n\r\n")
	for i := range 9000 {
		fmt.Fprintf(&b, "línea %d del cuerpo\r\n", i)
	}
	return b.String()
}

// TestElOriginalSeEligeYSeCopia: en «Ver el original» se arrastra, se copia con Ctrl+C, se elige
// todo con Ctrl+A y con Mayús y las flechas; y lo copiado es lo que decía, con sus tabuladores
// y sin los cortes de línea de la pantalla.
//
// VISTO EN ROJO: el texto era una lista, y de ella no se podía copiar nada.
func TestElOriginalSeEligeYSeCopia(t *testing.T) {
	copiado := copiaDePrueba(t)
	s := servicioConTodas()
	s.crudo["m1"] = originalLargo()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	c := w.Canvas()
	b.verOriginal(Mensaje{ID: "m1"})
	es := escritosEn(c)
	if len(es) != 2 {
		t.Fatalf("hay %d cuadros de texto", len(es))
	}
	cab, cuerpo := es[0], es[1]
	d := fyne.CurrentApp().Driver()

	// Arrastrando: de la primera letra de la primera línea a la quinta de la segunda.
	av := cab.hoja.avance
	desde := d.AbsolutePositionForObject(cab.hoja).AddXY(rellenoEscrito, rellenoEscrito+altoLineaTexto/2)
	test.Drag(c, desde.AddXY(4*av, altoLineaTexto), 4*av, altoLineaTexto)
	if c.Focused() != fyne.Focusable(cab) {
		t.Fatalf("al elegir, el foco es de %T", c.Focused())
	}
	cab.TypedShortcut(&fyne.ShortcutCopy{})
	if *copiado != "Subject: Calendario\nX-Pr" {
		t.Errorf("arrastrando se copia %q", *copiado)
	}

	// Todo, con su tabulador y su línea larga entera.
	cab.TypedShortcut(&fyne.ShortcutSelectAll{})
	cab.TypedShortcut(&fyne.ShortcutCopy{})
	if quiero := strings.ReplaceAll(strings.SplitN(originalLargo(), "\r\n\r\n", 2)[0], "\r\n", "\n"); *copiado != strings.TrimSpace(quiero) {
		t.Errorf("todo es %q", *copiado)
	}

	// Elegir en el otro cuadro quita lo de este.
	cuerpo.elector.ElegirTodo()
	if cab.elector.Hay() {
		t.Error("quedan dos selecciones")
	}
	// Sin el foco también se copia; con el diálogo cerrado, ya no.
	c.Unfocus()
	*copiado = ""
	b.copiarLoElegido()
	if !strings.HasPrefix(*copiado, "línea 0 del cuerpo\nlínea 1") {
		t.Errorf("sin el foco se copia %.40q", *copiado)
	}
	c.Focus(cuerpo)
	cuerpo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if c.Overlays().Top() != nil {
		t.Fatal("Escape no cierra")
	}
	*copiado = ""
	b.copiarLoElegido()
	if *copiado != "" {
		t.Errorf("cerrado se copia %.40q", *copiado)
	}
}

// TestElegirConElTeclado: Mayús con las flechas elige desde donde se pulsó, por letras y por
// líneas; sin Mayús se desplaza, y el texto va detrás de lo elegido.
func TestElegirConElTeclado(t *testing.T) {
	test.NewTempApp(t)
	e := nuevoTextoLargo("uno dos\ntr\ncuatro cinco"+strings.Repeat("\nmás", 200), "Texto", 200)
	w := test.NewTempWindow(t, e)
	w.Resize(fyne.NewSize(400, 200))
	w.Canvas().Focus(e)
	if !test.WidgetRenderer(e).(*textoLargoRenderer).aro.Objetos()[0].Visible() {
		t.Error("con el teclado no se ve el anillo")
	}
	elegido := func() string { s, _ := e.elector.Elegido(); return s }
	e.Tapped(&fyne.PointEvent{Position: fyne.NewPos(rellenoEscrito+4*e.hoja.avance, rellenoEscrito+4)})
	paso := func(tecla fyne.KeyName, x int, y float32, quiero string) {
		t.Helper()
		e.extender(tecla, x, y)
		if elegido() != quiero {
			t.Errorf("con %s se elige %q, no %q", tecla, elegido(), quiero)
		}
	}
	paso(fyne.KeyRight, 1, 0, "d")
	paso(fyne.KeyLeft, -1, 0, "")
	paso(fyne.KeyLeft, -1, 0, " ")
	paso(fyne.KeyEnd, 0, 0, "dos")
	paso(fyne.KeyHome, 0, 0, "uno ")
	paso(fyne.KeyRight, 1, 0, "no ")
	paso(fyne.KeyEnd, 0, 0, "dos")
	paso(fyne.KeyDown, 0, altoLineaTexto, "dos\ntr")
	paso(fyne.KeyDown, 0, altoLineaTexto, "dos\ntr\ncuatro ") // la columna es la de «dos», no la de «tr»
	paso(fyne.KeyUp, 0, -altoLineaTexto, "dos\ntr")
	e.elector.Quitar()
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	if e.desplaza.Offset.Y != e.hoja.alto()-e.desplaza.Size().Height || elegido() != "" {
		t.Errorf("Fin deja en %v y elige %q", e.desplaza.Offset.Y, elegido())
	}
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if e.desplaza.Offset.Y != e.hoja.alto()-e.desplaza.Size().Height-altoLineaTexto {
		t.Errorf("arriba deja en %v", e.desplaza.Offset.Y)
	}
	e.extender(fyne.KeyUp, 0, -altoLineaTexto) // desde el cursor, arriba del todo
	if e.desplaza.Offset.Y != 0 {
		t.Errorf("lo elegido queda fuera: %v", e.desplaza.Offset.Y)
	}
}

// TestArrastrarFueraDesplaza: al sacar el puntero por debajo del cuadro, el texto va detrás; y
// aunque se haya desplazado, se elige hasta donde está el puntero.
//
// VISTO EN ROJO: la posición del arrastre cuenta desde donde estaba el texto al empezar, y lo
// elegido se quedaba atrás.
func TestArrastrarFueraDesplaza(t *testing.T) {
	test.NewTempApp(t)
	e := nuevoTextoLargo(strings.Repeat("abc\n", 300), "Texto", 200)
	w := test.NewTempWindow(t, e)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(400, 200))
	raton := e.hoja.capa.(fyne.Draggable)
	en := func(y float32) *fyne.DragEvent {
		return &fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(30, y), AbsolutePosition: fyne.NewPos(30, y)}, Dragged: fyne.NewDelta(0, 1)}
	}
	raton.Dragged(en(30))
	var antes float32
	for range 3 {
		raton.Dragged(en(260))
		if e.desplaza.Offset.Y <= antes {
			t.Fatalf("no se desplaza de %v", antes)
		}
		antes = e.desplaza.Offset.Y
	}
	raton.Dragged(en(100))
	_, cur := e.elector.Puntos()
	if n, bajo := e.hoja.lineaDe(cur.O), e.hoja.lineaA(antes+100-1); n != bajo {
		t.Errorf("se elige hasta la línea %d, y bajo el puntero está la %d", n, bajo)
	}
}

// TestUnOriginalGrandeNoPintaTodo: de miles de líneas solo hay en pantalla las que se ven, y de
// todo elegido, sus franjas.
func TestUnOriginalGrandeNoPintaTodo(t *testing.T) {
	test.NewTempApp(t)
	const linea = "una línea de un original muy grande, con acentos"
	e := nuevoTextoLargo(strings.Repeat(linea+"\n", 4000), "Texto", 400)
	w := test.NewTempWindow(t, e)
	w.Resize(fyne.NewSize(390, 400))
	e.elector.ElegirTodo()
	caben := 22 // 400 entre 19,5, más las dos de los cantos
	for _, y := range []float32{0, 33333, e.hoja.alto()} {
		e.irA(y)
		var letras, franjas int
		for _, o := range test.LaidOutObjects(e.hoja) {
			switch x := o.(type) {
			case *canvas.Text:
				letras++
				if x.Text != "" && !strings.Contains(linea, strings.TrimSpace(x.Text)) {
					t.Errorf("pinta %q", x.Text)
				}
			case *canvas.Rectangle:
				franjas++
			}
		}
		if letras == 0 || letras > caben || franjas == 0 || franjas > caben {
			t.Errorf("a %v hay %d líneas y %d franjas, y caben %d", y, letras, franjas, caben)
		}
	}
}

// TestLasFlechasPasanDeAdjuntoDesdeElTexto: con el foco en el texto de un adjunto, las flechas de
// los lados pasan al siguiente y al anterior, y se puede seguir pasando.
//
// VISTO EN ROJO: había que volver con Tab a los botones del pie.
func TestLasFlechasPasanDeAdjuntoDesdeElTexto(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	c := w.Canvas()
	as := make([]eml.Adjunto, 0, 3)
	for i := range 3 {
		as = append(as, eml.Adjunto{Nombre: fmt.Sprintf("n%d.txt", i), Tipo: "text/plain", Datos: fmt.Appendf(nil, "texto %d", i)})
	}
	b.cuerpos["m1"] = Cuerpo{Texto: "x", TextoPropio: true, Adjuntos: as}
	vistos := adjuntosVistos(b.cuerpos["m1"], false)
	b.verAdjunto(Mensaje{ID: "m1"}, vistos[0])
	dice := func() string { return string(escritosEn(c)[0].hoja.texto) }
	c.Focus(escritosEn(c)[0])
	for _, quiero := range []string{"texto 1", "texto 2"} {
		c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
		if dice() != quiero {
			t.Fatalf("a la derecha sale %q, no %q", dice(), quiero)
		}
	}
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if dice() != "texto 1" {
		t.Errorf("a la izquierda sale %q", dice())
	}
}

// TestElOriginalEnElTelefono: mantener pulsado elige la línea y abre el menú; el arrastre es del
// desplazamiento.
func TestElOriginalEnElTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	copiado := copiaDePrueba(t)
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(390, 844))
	b.verOriginal(Mensaje{ID: "m1"})
	c := w.Canvas()
	cab := escritosEn(c)[0]
	if _, arrastra := cab.hoja.capa.(fyne.Draggable); arrastra {
		t.Fatal("se queda con el arrastre")
	}
	cab.elector.TappedSecondary(&fyne.PointEvent{Position: fyne.NewPos(rellenoEscrito+4, rellenoEscrito+4)})
	els, dicen := rotulosDelMenu(t, c)
	if !slices.Equal(dicen, []string{b.P.T.T("editor.copy", nil), b.P.T.T("editor.selectAll", nil)}) {
		t.Fatalf("el menú dice %q", dicen)
	}
	els[0].Tapped(nil)
	if *copiado != "Subject: Calendario" {
		t.Errorf("copia %q", *copiado)
	}
}

// TestElMenuDelOriginalConTeclado: la tecla de menú abre el mismo.
func TestElMenuDelOriginalConTeclado(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.verOriginal(Mensaje{ID: "m1"})
	e := escritosEn(w.Canvas())[0]
	w.Canvas().Focus(e)
	e.TypedKey(&fyne.KeyEvent{Name: desktop.KeyMenu})
	if _, dicen := rotulosDelMenu(t, w.Canvas()); !slices.Equal(dicen, []string{b.P.T.T("editor.selectAll", nil)}) {
		t.Errorf("el menú dice %q", dicen)
	}
}
