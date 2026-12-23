// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// conCorrector pone un diccionario del idioma inventado y mira lo escrito en el acto.
func conCorrector(t *testing.T, idioma string) Revision {
	t.Helper()
	c := t.TempDir()
	for _, v := range []string{"XDG_DATA_HOME", "XDG_DATA_DIRS", "XDG_CONFIG_HOME"} {
		t.Setenv(v, c)
	}
	if err := os.Mkdir(filepath.Join(c, "hunspell"), 0o700); err != nil {
		t.Fatal(err)
	}
	for ext, s := range map[string]string{
		".aff": "SET UTF-8\nTRY aeiours\n",
		".dic": "9\nla\ncasa\nes\nroja\nverde\ny\ngrande\ntiene\npuertas\n",
	} {
		if err := os.WriteFile(filepath.Join(c, "hunspell", idioma+ext), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	antes, vuelta := enSegundoPlano, deVuelta
	enSegundoPlano, deVuelta = func(f func()) { f() }, func(f func()) { f() }
	t.Cleanup(func() { enSegundoPlano, deVuelta = antes, vuelta })
	return Revision{Idiomas: []string{idioma}, Anadir: "Añadir", Nada: "Sin sugerencias"}
}

func areaRevisada(t *testing.T, r Revision, texto string) (*AreaTexto, fyne.Window) {
	t.Helper()
	a := NuevaAreaTexto("")
	a.Filas = 4
	w := test.NewTempWindow(t, a)
	w.Resize(fyne.NewSize(220, 120))
	a.PonerTexto(texto)
	a.RevisarOrtografia(r)
	return a, w
}

// subrayadas son las palabras que llevan la raya puesta.
func subrayadas(e *editor) []string {
	var son []string
	rayas := e.ortografia.ondas()
	alto, _ := e.ortografia.letra()
	for _, x := range e.ortografia.trozos {
		if slices.ContainsFunc(rayas, func(o fyne.CanvasObject) bool {
			return o.Position().X == x.x0 && o.Position().Y > x.y && o.Position().Y < x.y+alto
		}) {
			son = append(son, x.falta.Palabra)
		}
	}
	return son
}

func quiere(t *testing.T, e *editor, palabras ...string) {
	t.Helper()
	if s := subrayadas(e); !slices.Equal(s, palabras) {
		t.Fatalf("con %q subraya %q, se esperaba %q", e.Text, s, palabras)
	}
}

func TestLasFaltasSeSubrayanBajoSusLetras(t *testing.T) {
	r := conCorrector(t, "qaa")
	a, w := areaRevisada(t, r, "la csa es rroja\ny tine puertas verdes y grande y roja y vrde")
	e := a.editor
	quiere(t, e, "csa", "rroja", "tine", "verdes", "vrde")
	letra := func(runa int) fyne.Position {
		e.PonerCursor(runa)
		return e.CursorPosition()
	}
	for _, x := range e.ortografia.trozos {
		de, a := letra(x.falta.Desde), letra(x.falta.Hasta)
		if d := x.x0 - de.X; d < 0 || d > 1 {
			t.Errorf("%s empieza en %v y su letra en %v", x.falta.Palabra, x.x0, de.X)
		}
		if d := x.x1 - a.X; d < 0 || d > 1 {
			t.Errorf("%s acaba en %v y su letra en %v", x.falta.Palabra, x.x1, a.X)
		}
		if d := x.y - de.Y; d < 0 || d > 1 {
			t.Errorf("%s está en %v y su renglón en %v", x.falta.Palabra, x.y, de.Y)
		}
	}
	// La raya se ve, y del color de los errores.
	img := w.Canvas().Capture()
	if f := os.Getenv("ORTO_PNG"); f != "" {
		h, err := os.Create(f)
		if err != nil {
			t.Fatal(err)
		}
		_ = png.Encode(h, img)
		_ = h.Close()
	}
	alto, _ := e.ortografia.letra()
	rojos := func(desde, hasta float32) int {
		n := 0
		sitio := fyne.CurrentApp().Driver().AbsolutePositionForObject(e)
		b := img.Bounds()
		for y := b.Min.Y; y < int(sitio.Y+alto); y++ {
			for x := int(sitio.X + desde); x < int(sitio.X+hasta); x++ {
				if r, g, _, _ := img.At(x, y).RGBA(); r > g+0x3000 {
					n++
				}
			}
		}
		return n
	}
	primera := e.ortografia.trozos[0]
	if rojos(primera.x0, primera.x1) == 0 {
		t.Error("no se ve la raya de la primera")
	}
	if n := rojos(0, primera.x0-1); n > 0 {
		t.Errorf("hay %d píxeles rojos bajo «la» e «y»", n)
	}
}

func TestLaPalabraQueSeEscribeNoSeSubrayaTodavia(t *testing.T) {
	r := conCorrector(t, "qaa")
	a, w := areaRevisada(t, r, "")
	w.Canvas().Focus(a.editor)
	teclea := func(s string) {
		for _, x := range s {
			a.editor.TypedRune(x)
		}
	}
	teclea("la csa")
	quiere(t, a.editor)
	teclea(" ")
	quiere(t, a.editor, "csa")
	teclea("rroja")
	quiere(t, a.editor, "csa")
	a.editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft}) // ya no se escribe: se pasea
	quiere(t, a.editor, "csa", "rroja")
	a.editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	teclea("casa ")
	quiere(t, a.editor, "csa", "rroja")
	teclea("vrde")
	quiere(t, a.editor, "csa", "rroja")
	w.Canvas().Unfocus()
	quiere(t, a.editor, "vrdela", "csa", "rroja")

	// Lo que se pone sin estar en el campo no se está escribiendo.
	a, _ = areaRevisada(t, r, "la casa es roja")
	a.editor.PonerCursor(15)
	a.PonerTexto("la casa es vrde")
	a.editor.PonerCursor(15)
	quiere(t, a.editor, "vrde")
}

// TestLasFaltasSiguenASuPalabra: mientras se revisa en segundo plano, lo escrito delante las corre.
func TestLasFaltasSiguenASuPalabra(t *testing.T) {
	r := conCorrector(t, "qaa")
	a, _ := areaRevisada(t, r, "es grande la csa y rroja y vrde")
	var pendientes []func()
	enSegundoPlano = func(f func()) { pendientes = append(pendientes, f) }
	a.PonerTexto("es grande la csa y muy rroja y vrde")
	a.editor.PonerCursor(0)
	quiere(t, a.editor, "csa", "rroja", "vrde")
	a.PonerTexto("es grande la csa y muy rroja y vrdes")
	a.editor.PonerCursor(0)
	quiere(t, a.editor, "csa", "rroja") // la que se toca puede haber quedado bien
	a.PonerTexto("es grande la csa y muy rroja y verde")
	a.editor.PonerCursor(0)
	quiere(t, a.editor, "csa", "rroja")
	if len(pendientes) != 1 {
		t.Fatalf("%d revisiones a la vez", len(pendientes))
	}
	pendientes[0]() // la del texto de en medio no vale: se pide otra
	quiere(t, a.editor, "csa", "rroja")
	if len(pendientes) != 2 {
		t.Fatalf("%d revisiones, faltaba la del último texto", len(pendientes))
	}
	pendientes[1]()
	quiere(t, a.editor, "csa", "muy", "rroja")
	a.PonerTexto("es grande la csa y muy brroja y verde") // también al tocarla por delante
	a.editor.PonerCursor(0)
	quiere(t, a.editor, "csa", "muy")
}

func TestElMenuDeUnaFalta(t *testing.T) {
	r := conCorrector(t, "qab")
	a, w := areaRevisada(t, r, "la csa es csa y zzzzzz tiene grande")
	w.Resize(fyne.NewSize(900, 500)) // si no, el menú es la hoja del teléfono
	e := a.editor
	cambios := 0
	a.AlCambiar(func(string) { cambios++ })
	salidas := 0
	a.AlEnfocar = func(dentro bool) {
		if !dentro {
			salidas++
		}
	}
	abre := func(i int) []string {
		t.Helper()
		if !a.Enfocado() { // como al llegar con el tabulador: lo tiene el campo, no su editor
			w.Canvas().Focus(a)
		}
		e.ortografia.ondas()
		x := e.ortografia.trozos[i]
		e.TappedSecondary(&fyne.PointEvent{Position: fyne.NewPos((x.x0+x.x1)/2, x.y+2)})
		return rotulosDelMenu(t, w)
	}
	if s := abre(1); !slices.Equal(s[:2], []string{"casa", "Añadir"}) || len(s) != 7 {
		t.Fatalf("menú %q", s)
	}
	pulsaEnElMenu(t, w, "casa")
	if a.Texto() != "la csa es casa y zzzzzz tiene grande" || cambios != 1 {
		t.Fatalf("%q, %d avisos", a.Texto(), cambios)
	}
	if e.CursorTextOffset() != 14 || e.SelectedText() != "" {
		t.Errorf("el cursor queda en %d, seleccionado %q", e.CursorTextOffset(), e.SelectedText())
	}
	quiere(t, e, "csa", "zzzzzz")
	e.Undo() // lo puesto
	e.Undo() // lo que había
	if a.Texto() != "la csa es csa y zzzzzz tiene grande" {
		t.Errorf("deshacer deja %q", a.Texto())
	}
	if s := abre(2); s[0] != "Sin sugerencias" {
		t.Errorf("menú %q", s)
	}
	if x := menuDeFalta(t, w).Elementos[0].(*ElementoMenu); !x.Inerte {
		t.Error("«Sin sugerencias» se puede pulsar")
	}
	pulsaEnElMenu(t, w, "Añadir")
	e.PonerCursor(0)
	quiere(t, e, "csa", "csa")

	// Fuera de una falta, el menú de siempre.
	e.TappedSecondary(&fyne.PointEvent{Position: fyne.NewPos(2, 2)})
	m, ok := w.Canvas().Focused().(*widget.PopUpMenu)
	if !ok {
		t.Fatalf("sobre «la» sale %T", w.Canvas().Focused())
	}
	m.Hide()

	// Con el teclado, el de la palabra del cursor.
	e.PonerCursor(5)
	e.KeyDown(&fyne.KeyEvent{Name: desktop.KeyMenu})
	if s := rotulosDelMenu(t, w); s[0] != "casa" {
		t.Errorf("la tecla de menú saca %q", s)
	}
	// Cuelga de la palabra, y Escape lo cierra y deja donde se estaba.
	x, d := e.ortografia.trozos[0], fyne.CurrentApp().Driver()
	cae := d.AbsolutePositionForObject(menuDeFalta(t, w)).Subtract(d.AbsolutePositionForObject(e))
	if alto, _ := e.ortografia.letra(); cae.X != x.x0 || cae.Y < x.y+alto || cae.Y > x.y+alto+10 {
		t.Errorf("el menú sale en %v y la palabra está en %v, %v", cae, x.x0, x.y)
	}
	w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if f := w.Canvas().Focused(); f != fyne.Focusable(e) || e.CursorTextOffset() != 5 {
		t.Errorf("tras Escape el foco está en %T y el cursor en %d", f, e.CursorTextOffset())
	}
	e.KeyDown(&fyne.KeyEvent{Name: desktop.KeyMenu})
	pulsaEnElMenu(t, w, "casa")
	if a.Texto() != "la casa es csa y zzzzzz tiene grande" {
		t.Errorf("cambia %q", a.Texto())
	}
	if salidas != 0 {
		t.Errorf("elegir una sugerencia ha sido salir del campo %d veces", salidas)
	}
}

// TestElMenuQueLlegaTarde: las sugerencias tardan, y entretanto se puede haber corregido a mano.
func TestElMenuQueLlegaTarde(t *testing.T) {
	r := conCorrector(t, "qac")
	a, w := areaRevisada(t, r, "la csa es Csa y tiene grande")
	w.Resize(fyne.NewSize(900, 500))
	e := a.editor
	e.ortografia.ondas()
	x := e.ortografia.trozos[0]
	en := &fyne.PointEvent{Position: fyne.NewPos((x.x0+x.x1)/2, x.y+2)}
	directo, pendientes := enSegundoPlano, []func(){}
	enSegundoPlano = func(f func()) { pendientes = append(pendientes, f) }
	e.TappedSecondary(en)
	enSegundoPlano = directo
	a.PonerTexto("la casa es Csa y tiene grande")
	pendientes[0]()
	if f, ok := w.Canvas().Focused().(*ElementoMenu); ok {
		t.Errorf("sale el menú de una palabra que ya no está, con %q", f.Texto)
	}

	// Aprender una palabra vale también para la misma con mayúscula.
	a.PonerTexto("la csa es Csa y tiene grande")
	e.PonerCursor(0)
	quiere(t, e, "csa", "Csa")
	e.ortografia.ondas()
	e.TappedSecondary(en)
	pulsaEnElMenu(t, w, "Añadir")
	quiere(t, e)

	// Una debajo de otra: la del renglón que se pulsa.
	a.PonerTexto("la rroja es grande\nla vrde es verde y roja")
	e.PonerCursor(0)
	e.ortografia.ondas()
	x = e.ortografia.trozos[1]
	e.TappedSecondary(&fyne.PointEvent{Position: fyne.NewPos(x.x0+4, x.y+2)})
	if m := menuDeFalta(t, w); m.Rotulo != "vrde" {
		t.Errorf("sale el menú de %q", m.Rotulo)
	}
}

func TestDondeNoSeRevisa(t *testing.T) {
	r := conCorrector(t, "qaa")
	a, _ := areaRevisada(t, Revision{Idiomas: []string{"fr"}}, "la csa")
	if a.editor.ortografia != nil {
		t.Error("revisa sin diccionario")
	}
	a, _ = areaRevisada(t, r, "la csa")
	a.Inerte(true)
	if e := a.editor; e.ortografia.menu(fyne.NewPos(e.ortografia.trozos[0].x0+1, 2)) {
		t.Error("deja cambiar un campo apagado")
	}
	a.RevisarOrtografia(Revision{})
	if a.editor.ortografia != nil {
		t.Error("no se puede dejar de revisar")
	}
}

// TestElSubrayadoSigueAlTextoQueSeCorre: el campo de una línea corre lo escrito, y el de varias sube.
func TestElSubrayadoSigueAlTextoQueSeCorre(t *testing.T) {
	r := conCorrector(t, "qaa")
	p := NuevoEditorPlanoDesplazable(tema.TextoSM, nil)
	w := test.NewTempWindow(t, p.Objeto())
	w.Resize(fyne.NewSize(100, 30))
	p.Colocar(fyne.NewPos(0, 0), fyne.NewSize(100, 20))
	p.PonerTexto("csa y roja y verde y grande y tiene vrde y roja")
	p.RevisarOrtografia(r)
	p.PonerCursor(0)
	p.Refresh()
	quiere(t, &p.editor, "csa")
	w.Canvas().Focus(p)
	p.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	quiere(t, &p.editor, "vrde")
	antes := p.ortografia.lineas[1].Position() // la primera es de donde cuelga el menú
	test.Scroll(w.Canvas(), fyne.NewPos(40, 10), 10, 0)
	if x := p.ortografia.ondas()[1].Position().X; x != antes.X+10 {
		t.Errorf("la rueda corre el texto 10 y la raya va de %v a %v", antes.X, x)
	}

	a, _ := areaRevisada(t, r, "csa\ny\ny\ny\ny\ny\ny\ny\ny\nvrde")
	a.editor.PonerCursor(0)
	a.editor.Refresh()
	quiere(t, a.editor, "csa")
	a.editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
	quiere(t, a.editor, "vrde")
}

// rotulosDelMenu son las opciones del menú de una falta.
func rotulosDelMenu(t *testing.T, w fyne.Window) []string {
	t.Helper()
	var son []string
	for _, o := range menuDeFalta(t, w).Elementos {
		if e, ok := o.(*ElementoMenu); ok {
			son = append(son, e.Texto)
		}
	}
	return son
}

func pulsaEnElMenu(t *testing.T, w fyne.Window, rotulo string) {
	t.Helper()
	for _, o := range menuDeFalta(t, w).Elementos {
		if e, ok := o.(*ElementoMenu); ok && e.Texto == rotulo && !e.Inerte {
			test.Tap(e)
			return
		}
	}
	t.Fatalf("no se puede pulsar %q", rotulo)
}

func menuDeFalta(t *testing.T, w fyne.Window) *Menu {
	t.Helper()
	e, ok := w.Canvas().Focused().(*ElementoMenu)
	if !ok {
		t.Fatalf("no hay menú: %T", w.Canvas().Focused())
	}
	return e.menu
}
