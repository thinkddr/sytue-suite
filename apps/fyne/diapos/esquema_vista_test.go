// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

const dosDiapos = `{"slides":[` +
	`{"id":"a","boxes":[{"id":"t","x":5,"y":5,"w":90,"h":15,"html":"<h1>Ventas</h1>"},{"id":"c","x":5,"y":25,"w":90,"h":60,"html":"<ul><li><b>Norte</b></li><li>Sur</li></ul>"}]},` +
	`{"id":"b","boxes":[{"id":"t","x":5,"y":5,"w":90,"h":15,"html":"<h1>Costes</h1>"},{"id":"q","x":5,"y":25,"w":90,"h":60,"html":"<blockquote>Una cita</blockquote>"}]}]}`

// esquemaMontado abre la presentación con la vista de esquema puesta. `en` es el campo de una
// caja, ya con el cursor donde se diga.
func esquemaMontado(t *testing.T, contenido string) (e *Editor, w fyne.Window, en func(diapo, caja string, pos int) *campoEsquema) {
	t.Helper()
	e, _, w = montar(t, contenido)
	e.AlternarEsquema()
	return e, w, func(diapo, caja string, pos int) *campoEsquema {
		t.Helper()
		c := e.carril.esquema.campos[diapo+":"+caja]
		if c == nil {
			t.Fatalf("no hay campo de %s:%s", diapo, caja)
		}
		w.Canvas().Focus(c.area)
		c.area.PonerCursor(pos)
		return c
	}
}

func teclea(t *testing.T, w fyne.Window, k fyne.KeyName) {
	t.Helper()
	f := w.Canvas().Focused()
	if f == nil {
		t.Fatal("nadie tiene el foco")
	}
	f.TypedKey(&fyne.KeyEvent{Name: k})
}

// conMayus pulsa con la tecla Mayús puesta, en el campo que tenga el foco.
func conMayus(t *testing.T, w fyne.Window, k fyne.KeyName) {
	t.Helper()
	f, ok := w.Canvas().Focused().(desktop.Keyable)
	if !ok {
		t.Fatal("el foco no está en un campo")
	}
	m := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	f.KeyDown(m)
	teclea(t, w, k)
	f.KeyUp(m)
}

func titulos(e *Editor) (out []string) {
	for _, d := range e.m.Diapos {
		out = append(out, TituloCast(d))
	}
	return out
}

func campoEnfocado(e *Editor, w fyne.Window) string {
	for k, c := range e.carril.esquema.campos {
		if w.Canvas().Focused() == fyne.Focusable(c.area) {
			return k
		}
	}
	return ""
}

func TestElEsquemaEnsenaElTextoDeLasDiapositivas(t *testing.T) {
	e, w, en := esquemaMontado(t, dosDiapos)
	if g := en("a", "c", 0).area.Texto(); g != "\tNorte\n\tSur" {
		t.Errorf("el texto es %q", g)
	}
	if e.carril.esquema.campos["b:q"] != nil {
		t.Error("una cita se deja escribir en el esquema")
	}
	guarda(t, "esquema.png", w.Canvas().Capture())
	if e.carril.Size().Width != AnchoEsquema {
		t.Errorf("el carril mide %v", e.carril.Size().Width)
	}
	e.AlternarEsquema()
	if e.carril.Size().Width != AnchoCarrilDiapos || len(e.carril.pila.Objects) != 2 {
		t.Error("no vuelven las miniaturas")
	}
}

func TestEscribirEnElEsquemaCambiaLaDiapositivaYSeDeshace(t *testing.T) {
	e, w, en := esquemaMontado(t, dosDiapos)
	c := en("a", "c", 3)
	test.Type(c.area, "xx")
	if g := e.m.Diapos[0].Cajas[1].HTML; g != "<ul><li><b>Noxxrte</b></li><li>Sur</li></ul>" {
		t.Error("al escribir queda", g)
	}
	if c != e.carril.esquema.campos["a:c"] || w.Canvas().Focused() != fyne.Focusable(c.area) {
		t.Fatal("al escribir se pierde el campo")
	}
	c.area.TypedShortcut(&fyne.ShortcutUndo{})
	if g := e.m.Diapos[0].Cajas[1].HTML; !strings.Contains(g, "<b>Norte</b>") || c.area.Texto() != "\tNorte\n\tSur" {
		t.Errorf("al deshacer queda %s y en el campo %q", g, c.area.Texto())
	}
	c.area.TypedShortcut(&fyne.ShortcutRedo{})
	if c.area.Texto() != "\tNoxxrte\n\tSur" {
		t.Errorf("al rehacer, %q", c.area.Texto())
	}
}

func TestLasTeclasDelEsquema(t *testing.T) {
	ctrlIntro := &desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierShortcutDefault}
	casos := []struct {
		nombre      string
		diapo, caja string
		pos         int
		hace        func(t *testing.T, w fyne.Window)
		titulos     []string
		foco        string // «» = en la diapositiva nueva
		texto       string // el del campo enfocado
	}{
		{
			"Intro en el título lo parte", "a", "t", 3, func(t *testing.T, w fyne.Window) { teclea(t, w, fyne.KeyReturn) },
			[]string{"Ven", "tas", "Costes"},
			"", "tas",
		},
		{
			"Intro delante de todo pone una en blanco antes", "a", "t", 0, func(t *testing.T, w fyne.Window) { teclea(t, w, fyne.KeyReturn) },
			[]string{"", "Ventas", "Costes"},
			"a:t", "Ventas",
		},
		{
			"Intro en el texto sigue en el mismo nivel", "a", "c", 6, func(t *testing.T, w fyne.Window) { teclea(t, w, fyne.KeyReturn) },
			[]string{"Ventas", "Costes"},
			"a:c", "\tNorte\n\t\n\tSur",
		},
		{
			"Mayús+Intro es un salto en el renglón", "a", "t", 3, func(t *testing.T, w fyne.Window) { conMayus(t, w, fyne.KeyReturn) },
			[]string{"Ven tas", "Costes"},
			"a:t", "Ven↵tas",
		},
		{
			"Tabulador baja de nivel", "a", "c", 9, func(t *testing.T, w fyne.Window) { teclea(t, w, fyne.KeyTab) },
			[]string{"Ventas", "Costes"},
			"a:c", "\tNorte\n\t\tSur",
		},
		{
			"Tabulador no baja dos niveles de golpe", "a", "c", 9, func(t *testing.T, w fyne.Window) { teclea(t, w, fyne.KeyTab); teclea(t, w, fyne.KeyTab) },
			[]string{"Ventas", "Costes"},
			"a:c", "\tNorte\n\t\tSur",
		},
		{
			"Mayús+Tabulador sube, y del primer nivel hace una diapositiva", "a", "c", 9,
			func(t *testing.T, w fyne.Window) { conMayus(t, w, fyne.KeyTab); conMayus(t, w, fyne.KeyTab) },
			[]string{"Ventas", "Sur", "Costes"},
			"", "Sur",
		},
		{
			"Tabulador en un título con algo más que texto suelto no hace nada", "b", "t", 0, func(t *testing.T, w fyne.Window) { teclea(t, w, fyne.KeyTab) },
			[]string{"Ventas", "Costes"},
			"b:t", "Costes",
		},
		{
			"Ctrl+Intro va del título al texto", "a", "t", 2,
			func(_ *testing.T, w fyne.Window) { w.Canvas().Focused().(fyne.Shortcutable).TypedShortcut(ctrlIntro) },
			[]string{"Ventas", "Costes"},
			"a:c", "\tNorte\n\tSur",
		},
		{
			"y del texto a una diapositiva nueva", "a", "c", 2,
			func(_ *testing.T, w fyne.Window) { w.Canvas().Focused().(fyne.Shortcutable).TypedShortcut(ctrlIntro) },
			[]string{"Ventas", "", "Costes"},
			"", "",
		},
		{
			"las flechas pasan de un campo a otro", "a", "c", 11, func(t *testing.T, w fyne.Window) { teclea(t, w, fyne.KeyDown) },
			[]string{"Ventas", "Costes"},
			"b:t", "Costes",
		},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			e, w, en := esquemaMontado(t, dosDiapos)
			en(caso.diapo, caso.caja, caso.pos)
			caso.hace(t, w)
			if g := titulos(e); !slices.Equal(g, caso.titulos) {
				t.Errorf("quedan %q, quiero %q", g, caso.titulos)
			}
			foco := campoEnfocado(e, w)
			if caso.foco == "" && (foco == "" || foco[:2] == "a:" || foco[:2] == "b:") || caso.foco != "" && foco != caso.foco {
				t.Fatalf("el foco está en %q", foco)
			}
			c := e.carril.esquema.campos[foco]
			if g := c.area.Texto(); g != caso.texto {
				t.Errorf("el campo dice %q, quiero %q", g, caso.texto)
			}
			if e.activa != c.i {
				t.Errorf("se enseña la %d y se escribe en la %d", e.activa, c.i)
			}
		})
	}
}

// Partir, juntar y quitar son pasos de deshacer como los demás.
func TestPartirYJuntarEnElEsquema(t *testing.T) {
	e, w, en := esquemaMontado(t, dosDiapos)
	en("a", "t", 3)
	teclea(t, w, fyne.KeyReturn)
	teclea(t, w, fyne.KeyTab) // la recién partida vuelve, como texto de la de delante
	if g := titulos(e); !slices.Equal(g, []string{"Ven", "Costes"}) || campoEnfocado(e, w) != "a:c" {
		t.Fatalf("quedan %q, con el foco en %q", g, campoEnfocado(e, w))
	}
	if g := e.carril.esquema.campos["a:c"].area.Texto(); g != "\tNorte\n\tSur\ntas" {
		t.Errorf("el texto queda %q", g)
	}
	for range 2 {
		w.Canvas().Focused().(fyne.Shortcutable).TypedShortcut(&fyne.ShortcutUndo{})
	}
	if g := titulos(e); !slices.Equal(g, []string{"Ventas", "Costes"}) {
		t.Errorf("al deshacer quedan %q", g)
	}
	en("a", "t", 0)
	teclea(t, w, fyne.KeyReturn) // una en blanco delante
	nueva := e.m.Diapos[0]
	en(nueva.ID, nueva.Cajas[0].ID, 0)
	teclea(t, w, fyne.KeyBackspace)
	if g := titulos(e); !slices.Equal(g, []string{"Ventas", "Costes"}) || campoEnfocado(e, w) != "a:t" {
		t.Errorf("quedan %q, con el foco en %q", g, campoEnfocado(e, w))
	}
}

// Esc y luego tabulador: se sale del campo sin ratón (WCAG 2.1.2).
func TestDelEsquemaSeSaleConEscYTabulador(t *testing.T) {
	e, w, en := esquemaMontado(t, dosDiapos)
	c := en("a", "c", 2)
	teclea(t, w, fyne.KeyEscape)
	if w.Canvas().Focused() != fyne.Focusable(c.area) {
		t.Skip("Esc ya suelta el foco")
	}
	teclea(t, w, fyne.KeyTab)
	if w.Canvas().Focused() == fyne.Focusable(c.area) || c.area.Texto() != "\tNorte\n\tSur" {
		t.Error("el tabulador sigue en el campo")
	}
	if n := len(e.m.Diapos); n != 2 {
		t.Error("ha cambiado la presentación:", n)
	}
}

func TestElEsquemaSeLeeSinPermisoDeEscritura(t *testing.T) {
	e, ctx, w := montar(t, dosDiapos)
	ctx.SoloLectura = true
	e.AlternarEsquema()
	if e.carril.esquema.conNota {
		t.Error("explica las teclas a quien no puede escribir")
	}
	c := e.carril.esquema.campos["a:t"]
	w.Canvas().Focus(c.area)
	c.area.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	c.area.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	if g := titulos(e); !slices.Equal(g, []string{"Ventas", "Costes"}) {
		t.Errorf("quedan %q", g)
	}
	test.Tap(e.carril.esquema.filas[1].numero)
	if e.activa != 1 {
		t.Error("el número no lleva a la diapositiva")
	}
}

func TestElNumeroDelEsquemaMueveLaDiapositiva(t *testing.T) {
	e, w, _ := esquemaMontado(t, dosDiapos)
	n := e.carril.esquema.filas[0].numero
	if !strings.HasSuffix(n.Nombre, ". Ventas") {
		t.Errorf("se anuncia %q", n.Nombre)
	}
	w.Canvas().Focus(n)
	n.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyDown, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift})
	if g := titulos(e); !slices.Equal(g, []string{"Costes", "Ventas"}) {
		t.Errorf("quedan %q", g)
	}
	if w.Canvas().Focused() != fyne.Focusable(e.carril.esquema.filas[1].numero) {
		t.Error("el foco no sigue a la diapositiva")
	}
}

func TestElEsquemaEnUnTelefono(t *testing.T) {
	e, w, _ := esquemaMontado(t, dosDiapos)
	w.Resize(fyne.NewSize(390, 844))
	e.Refrescar()
	guarda(t, "esquema-telefono.png", w.Canvas().Capture())
	if e.carril.Size().Width != e.raiz.Size().Width || e.carril.Position().Y == 0 {
		t.Errorf("el esquema está en %v y mide %v", e.carril.Position(), e.carril.Size())
	}
	if h := e.carril.Size().Height; h < e.raiz.Size().Height*0.39 || h > e.raiz.Size().Height*0.41 {
		t.Errorf("mide %v de %v", h, e.raiz.Size().Height)
	}
	if e.carril.pie[1].Visible() || !e.carril.pie[0].Visible() {
		t.Error("en el teléfono solo va el botón de diapositiva nueva")
	}
}
