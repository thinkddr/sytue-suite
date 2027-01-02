// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"runtime"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

const (
	teclaCtrl  = fyne.KeyModifierControl
	teclaAlt   = fyne.KeyModifierAlt
	teclaMayus = fyne.KeyModifierShift
	teclaCmd   = fyne.KeyModifierSuper
)

// TestLasTeclasDeMoverseDeCadaSistema: las de Linux y Windows van con Ctrl y las del Mac con ⌥ y
// ⌘; AltGr (Ctrl+Alt en Windows) no es ninguna.
func TestLasTeclasDeMoverseDeCadaSistema(t *testing.T) {
	for _, c := range []struct {
		goos     string
		k        fyne.KeyName
		m        fyne.KeyModifier
		quiero   movimiento
		adelante bool
	}{
		{"linux", fyne.KeyRight, teclaCtrl, porPalabra, true},
		{"windows", fyne.KeyLeft, teclaCtrl | teclaMayus, porPalabra, false},
		{"linux", fyne.KeyEnd, teclaCtrl, alExtremoDelTexto, true},
		{"windows", fyne.KeyHome, teclaCtrl | teclaMayus, alExtremoDelTexto, false},
		{"linux", fyne.KeyBackspace, teclaCtrl, borrarPalabra, false},
		{"windows", fyne.KeyDelete, teclaCtrl, borrarPalabra, true},
		{"linux", fyne.KeyRight, teclaAlt, sinMovimiento, true},
		{"windows", fyne.KeyRight, teclaCtrl | teclaAlt, sinMovimiento, true},
		{"darwin", fyne.KeyRight, teclaAlt, porPalabra, true},
		{"darwin", fyne.KeyBackspace, teclaAlt, borrarPalabra, false},
		{"darwin", fyne.KeyLeft, teclaCmd | teclaMayus, alExtremoDelRenglon, false},
		{"darwin", fyne.KeyDown, teclaCmd, alExtremoDelTexto, true},
		{"darwin", fyne.KeyBackspace, teclaCmd, borrarRenglon, false},
		{"darwin", fyne.KeyRight, teclaCtrl, sinMovimiento, true},
		{"darwin", fyne.KeyB, teclaCmd, sinMovimiento, false},
	} {
		if m, ad := movimientoDe(c.goos, c.k, c.m); m != c.quiero || ad != c.adelante {
			t.Errorf("%s, %s con %d: %d hacia delante %v; quiero %d, %v", c.goos, c.k, c.m, m, ad, c.quiero, c.adelante)
		}
	}
}

// TestDePalabraEnPalabra son las paradas, hacia delante y hacia atrás.
func TestDePalabraEnPalabra(t *testing.T) {
	const html = `<p>Hola, l'aigua  del <img src="/api/notes/adjuntos/a.png"/>mar</p>`
	ed := NuevoEditorNota(trInterno(t), Leer(html), "")
	paradas := func(desde Pos, adelante bool, goos string) []int {
		var out []int
		for ed.cur = desde; len(out) < 20; {
			p := ed.otraPalabra(adelante, goos)
			if p == ed.cur {
				break
			}
			ed.cur = p
			out = append(out, p.O)
		}
		return out
	}
	fin := largo(ed.doc.Bloques[0])
	if got := paradas(Pos{}, true, "linux"); !slices.Equal(got, []int{4, 5, 13, 18, 20, 23}) {
		t.Errorf("hacia delante para en %v", got)
	}
	if got := paradas(Pos{}, true, "windows"); !slices.Equal(got, []int{4, 6, 15, 19, 20, 23}) {
		t.Errorf("en Windows para en %v", got)
	}
	if got := paradas(Pos{0, fin}, false, "linux"); !slices.Equal(got, []int{20, 19, 15, 6, 4, 0}) {
		t.Errorf("hacia atrás para en %v", got)
	}
}

// TestMoverseYBorrarConModificador: con el modificador del sistema se va por palabras y a los
// extremos del texto, con Mayús seleccionando, y se borran palabras de un paso de deshacer.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): ninguna de esas teclas hacía nada, y lo
// escrito tras Ctrl+Fin caía en mitad de la nota.
func TestMoverseYBorrarConModificador(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("las del Mac las prueba TestLasTeclasDeMoverseDeCadaSistema")
	}
	ed := NuevoEditorNota(trInterno(t), Leer("<p>uno dos</p><p>tres cuatro</p>"), "")
	pulsar := func(k fyne.KeyName, m fyne.KeyModifier) {
		ed.zona.TypedShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: m})
	}
	queda := func(que string, ancla, cur Pos) {
		t.Helper()
		if ed.ancla != ancla || ed.cur != cur {
			t.Errorf("%s: %v–%v; quiero %v–%v", que, ed.ancla, ed.cur, ancla, cur)
		}
	}
	pulsar(fyne.KeyHome, teclaCtrl)
	queda("al principio", Pos{0, 0}, Pos{0, 0})
	pulsar(fyne.KeyEnd, teclaCtrl)
	queda("al final", Pos{1, 11}, Pos{1, 11})
	pulsar(fyne.KeyLeft, teclaCtrl)
	queda("una palabra atrás", Pos{1, 5}, Pos{1, 5})
	pulsar(fyne.KeyLeft, teclaCtrl|teclaMayus)
	queda("seleccionándola", Pos{1, 5}, Pos{1, 0})
	pulsar(fyne.KeyLeft, teclaCtrl|teclaMayus)
	queda("al bloque de antes", Pos{1, 5}, Pos{0, 7})
	pulsar(fyne.KeyHome, teclaCtrl|teclaMayus)
	queda("seleccionar hasta el principio", Pos{1, 5}, Pos{0, 0})
	if ed.shift {
		t.Error("Mayús se queda pulsada")
	}

	ed.ancla, ed.cur = Pos{1, 11}, Pos{1, 11}
	pulsar(fyne.KeyBackspace, teclaCtrl)
	if got := ed.HTML(); got != "<p>uno dos</p><p>tres </p>" {
		t.Errorf("borrar la palabra de antes deja %s", got)
	}
	ed.deshacerUno()
	if got := ed.HTML(); got != "<p>uno dos</p><p>tres cuatro</p>" {
		t.Errorf("deshacerlo deja %s", got)
	}
	ed.ancla, ed.cur = Pos{1, 0}, Pos{1, 0}
	pulsar(fyne.KeyBackspace, teclaCtrl) // al principio del bloque, como la tecla sola
	if got := ed.HTML(); got != "<p>uno dostres cuatro</p>" {
		t.Errorf("al principio del bloque deja %s", got)
	}
}

// TestFinOlvidaLaColumna: ↓ tras Fin baja por el final del renglón, no por la columna en la que
// se venía bajando.
//
// VISTO EN ROJO (2026-12-27): ↓, Fin, ↓ dejaba el cursor en la segunda letra.
func TestFinOlvidaLaColumna(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer("<p>abcdef</p><p>abcdef</p><p>abcdef</p>"), "")
	ed.zona.Resize(fyne.NewSize(300, 300))
	ed.ancla, ed.cur = Pos{0, 1}, Pos{0, 1}
	for _, k := range []fyne.KeyName{fyne.KeyDown, fyne.KeyEnd, fyne.KeyDown} {
		ed.tecla(k)
	}
	if ed.cur != (Pos{2, 6}) {
		t.Errorf("el cursor queda en %v", ed.cur)
	}
}

// TestAvPagBajaLoQueSeVe: en una nota larga, AvPág baja una pantalla menos un renglón y RePág
// vuelve.
//
// VISTO EN ROJO (2026-12-27): no hacían nada.
func TestAvPagBajaLoQueSeVe(t *testing.T) {
	html := ""
	for range 60 {
		html += "<p>abcdef</p>"
	}
	ed := NuevoEditorNota(trInterno(t), Leer(html), "")
	s := container.NewVScroll(ed)
	ed.Pagina = func() fyne.Scrollable { return s }
	w := test.NewWindow(s)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(500, 400))
	ed.ancla, ed.cur = Pos{0, 3}, Pos{0, 3}
	ed.tecla(fyne.KeyPageDown)
	una := ed.cur
	if una.B < 5 || una.B > 25 || una.O != 3 {
		t.Fatalf("AvPág deja el cursor en %v", una)
	}
	if s.Offset.Y <= 0 {
		t.Error("la página no lo sigue")
	}
	ed.tecla(fyne.KeyPageDown)
	ed.tecla(fyne.KeyPageUp)
	if ed.cur != una {
		t.Errorf("RePág vuelve a %v y no a %v", ed.cur, una)
	}
	for range 10 {
		ed.tecla(fyne.KeyPageDown)
	}
	if ed.cur.B != 59 {
		t.Errorf("al final de la nota queda en %v", ed.cur)
	}
}

// TestFinSeQuedaEnSuRenglon: en un párrafo de varios renglones, Fin y pulsar detrás de la última
// letra dejan el cursor en ese renglón, y Fin otra vez no lo mueve. También si lo que se parte es
// una palabra larga.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): saltaba al principio del renglón de abajo,
// y a otro más con cada Fin; lo escrito aparecía ahí.
func TestFinSeQuedaEnSuRenglon(t *testing.T) {
	for _, texto := range []string{strings.Repeat("palabra ", 30) + "fin", strings.Repeat("palabra", 30)} {
		ed := NuevoEditorNota(trInterno(t), Leer("<p>"+texto+"</p>"), "")
		w := test.NewWindow(ed)
		t.Cleanup(w.Close)
		w.Resize(fyne.NewSize(400, 400))
		m := ed.zona.maquetado()
		if len(m.Lineas) < 3 {
			t.Fatalf("hay %d renglones", len(m.Lineas))
		}
		ed.moverA(Pos{0, 3})
		for range 2 {
			ed.tecla(fyne.KeyEnd)
			x, y, _ := ed.zona.cajaCursor()
			if i := ed.lineaDe(m, ed.cur); i != 0 || x < m.Lineas[0].X1-12 || y > m.Lineas[0].Alto {
				t.Errorf("Fin deja el cursor en el renglón %d, en %v, %v (%v)", i, x, y, ed.cur)
			}
		}
		fin := ed.cur
		ed.tecla(fyne.KeyRight)
		ed.tecla(fyne.KeyLeft)
		if ed.cur != fin {
			t.Errorf("→ y ← dejan el cursor en %v y no en %v", ed.cur, fin)
		}
		ed.moverA(Pos{0, 3})
		ed.tecla(fyne.KeyEnd)
		ed.tecla(fyne.KeyDown)
		if i := ed.lineaDe(m, ed.cur); i != 1 {
			t.Errorf("↓ tras Fin va al renglón %d", i)
		}
		if p, _ := ed.zona.posEn(fyne.NewPos(399, PYZonaEd+m.Lineas[0].Alto/2)); p.O > fin.O {
			t.Errorf("pulsar al final del primer renglón da %v, y Fin %v", p, fin)
		}
	}
}
