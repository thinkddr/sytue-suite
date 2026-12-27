// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

// ventanaConAtajos es una ventana de pruebas que sí guarda los atajos: el lienzo de `test` los tira.
type ventanaConAtajos struct {
	fyne.Window
	c *lienzoConAtajos
}

func (v ventanaConAtajos) Canvas() fyne.Canvas { return v.c }

type lienzoConAtajos struct {
	fyne.Canvas
	atajos map[string]func(fyne.Shortcut)
}

func (l *lienzoConAtajos) AddShortcut(s fyne.Shortcut, f func(fyne.Shortcut)) {
	l.atajos[s.ShortcutName()] = f
}

// pulsar entrega la combinación como el driver de escritorio (`triggersShortcut`): Ctrl/⌘+Z y
// Ctrl/⌘+Y no son un atajo cualquiera, son los suyos de deshacer y rehacer.
func (l *lienzoConAtajos) pulsar(k fyne.KeyName, m fyne.KeyModifier) bool {
	var s fyne.Shortcut = &desktop.CustomShortcut{KeyName: k, Modifier: m}
	if m == fyne.KeyModifierShortcutDefault {
		switch k {
		case fyne.KeyZ:
			s = &fyne.ShortcutUndo{}
		case fyne.KeyY:
			s = &fyne.ShortcutRedo{}
		default:
		}
	}
	f := l.atajos[s.ShortcutName()]
	if f == nil {
		return false
	}
	f(s)
	return true
}

// TestLosAtajosDeLaVentanaLlegan: todos los de la hoja de «?» que van con Ctrl, ⌘ o Alt.
//
// VISTO EN ROJO en una ventana de verdad (2026-12-27): Ctrl+Z y Ctrl+Y no hacían nada sobre el
// cuaderno, en ningún escritorio. Estaban puestos con un nombre que el driver no usa para ellos, y
// el lienzo de las pruebas no guarda atajos: nada lo decía.
func TestLosAtajosDeLaVentanaLlegan(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	c := &lienzoConAtajos{Canvas: w.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	p := NuevaPantalla(trInterno(t), "es", nil, nil, ventanaConAtajos{w, c})
	var hecho atomic.Value // el historial corre en segundo plano
	p.hist.Registrar(Accion{
		Etiqueta: "x",
		Deshacer: func() error { hecho.Store("deshacer"); return nil },
		Rehacer:  func() error { hecho.Store("rehacer"); return nil },
	}, "")
	const orden, mayus, alt = fyne.KeyModifierShortcutDefault, fyne.KeyModifierShift, fyne.KeyModifierAlt
	for _, x := range []struct {
		k fyne.KeyName
		m fyne.KeyModifier
		d string
	}{
		{fyne.KeyZ, orden, "deshacer"},
		{fyne.KeyY, orden, "rehacer"},
		{fyne.KeyZ, orden, "deshacer"},
		{fyne.KeyZ, orden | mayus, "rehacer"},
	} {
		hecho.Store("")
		if !c.pulsar(x.k, x.m) {
			t.Errorf("%s con %v no llega", x.k, x.m)
			continue
		}
		esperar(t, func() bool { return hecho.Load() == x.d })
	}
	for _, x := range []struct {
		k fyne.KeyName
		m fyne.KeyModifier
	}{
		{fyne.KeyP, orden},
		{fyne.KeyO, orden},
		{fyne.KeyF, orden | mayus},
		{fyne.KeyD, orden},
		{fyne.KeyLeft, orden | mayus},
		{fyne.KeyRight, orden | mayus},
		{fyne.KeyLeft, alt | mayus},
		{fyne.KeyRight, alt | mayus},
		{fyne.KeyUp, alt},
		{fyne.KeyDown, alt},
		{fyne.KeyLeft, alt},
		{fyne.KeyRight, alt},
	} {
		if c.atajos[(&desktop.CustomShortcut{KeyName: x.k, Modifier: x.m}).ShortcutName()] == nil {
			t.Errorf("%s con %v no llega", x.k, x.m)
		}
	}
}
