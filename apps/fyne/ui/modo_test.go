// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// saliendo cuenta los cierres de la app.
type saliendo struct {
	fyne.App
	veces int
}

func (a *saliendo) Quit() { a.veces++ }

func dialogoDeModo(t *testing.T, modo string, reabre error) (*saliendo, fyne.Window, *Dialogo, *int) {
	t.Helper()
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, ".config"))
	abiertas := 0
	antes := volverAAbrir
	volverAAbrir = func() error {
		if reabre == nil {
			abiertas++
		}
		return reabre
	}
	t.Cleanup(func() { volverAAbrir = antes; ventana.AntesDeSalir(func(f func()) { f() }) })
	a := &saliendo{App: fyne.CurrentApp()} // la de TestMain, con el tema de la suite
	w := a.NewWindow("")
	w.SetContent(container.NewStack())
	w.Resize(fyne.NewSize(800, 600))
	return a, w, CambiarDeModo(a, w.Canvas(), "es", modo), &abiertas
}

// botonEncima busca en lo que haya encima de la ventana el botón con ese rótulo.
func botonEncima(w fyne.Window, rotulo string) *Boton {
	for _, o := range w.Canvas().Overlays().List() {
		for _, b := range test.LaidOutObjects(o) {
			if b, ok := b.(*Boton); ok && b.Texto == rotulo {
				return b
			}
		}
	}
	return nil
}

func pulsarBoton(t *testing.T, w fyne.Window, rotulo string) {
	t.Helper()
	b := botonEncima(w, rotulo)
	if b == nil {
		t.Fatalf("no hay botón «%s»", rotulo)
	}
	test.Tap(b)
}

// TestCambiarDeModoEnLosDosSentidos: preguntar no cambia nada; confirmar apunta el modo,
// deja encargado volver a abrir la app y la cierra.
func TestCambiarDeModoEnLosDosSentidos(t *testing.T) {
	for modo, clave := range map[string]string{ajustes.ModoCuenta: "conectar", ajustes.ModoEquipo: "usar"} {
		a, w, _, abiertas := dialogoDeModo(t, modo, nil)
		if got := ajustes.Leer().Modo; got != "" {
			t.Errorf("%s: sin confirmar ya es %q", modo, got)
		}
		pulsarBoton(t, w, TextoModo("es", clave))
		if got := ajustes.Leer().Modo; got != modo {
			t.Errorf("confirmado, el modo es %q; quiero %q", got, modo)
		}
		if a.veces != 1 || *abiertas != 1 {
			t.Errorf("%s: se cierra %d veces y se vuelve a abrir %d", modo, a.veces, *abiertas)
		}
	}
}

// TestCancelarNoCambiaDeModo: cancelar deja la app como estaba.
func TestCancelarNoCambiaDeModo(t *testing.T) {
	a, w, _, abiertas := dialogoDeModo(t, ajustes.ModoCuenta, nil)
	pulsarBoton(t, w, TextoModo("es", "cancelar"))
	if ajustes.Leer().Modo != "" || a.veces != 0 || *abiertas != 0 {
		t.Error("cancelar cambia el modo o cierra la app")
	}
}

// TestConAlgoSinGuardarNoCambiaDeModo: lo que la app hace antes de cerrarse decide; mientras
// no deje seguir, ni se cierra ni cambia de modo.
func TestConAlgoSinGuardarNoCambiaDeModo(t *testing.T) {
	a, w, _, _ := dialogoDeModo(t, ajustes.ModoCuenta, nil)
	var seguir func()
	ventana.AntesDeSalir(func(f func()) { seguir = f })
	pulsarBoton(t, w, TextoModo("es", "conectar"))
	if ajustes.Leer().Modo != "" || a.veces != 0 {
		t.Fatal("cambia de modo con algo sin guardar")
	}
	seguir()
	if ajustes.Leer().Modo != ajustes.ModoCuenta || a.veces != 1 {
		t.Error("guardado ya, no cambia de modo")
	}
}

// TestDondeNoSeReabreSolaLoDice: en el teléfono la app no puede volver a abrirse; el modo
// queda apuntado y se le pide a la persona.
func TestDondeNoSeReabreSolaLoDice(t *testing.T) {
	a, w, _, _ := dialogoDeModo(t, ajustes.ModoCuenta, escritorio.ErrNoDisponible)
	pulsarBoton(t, w, TextoModo("es", "conectar"))
	if ajustes.Leer().Modo != ajustes.ModoCuenta || a.veces != 0 {
		t.Error("no apunta el modo, o cierra la app")
	}
	encima := w.Canvas().Overlays().Top()
	if encima == nil {
		t.Fatal("no dice que hay que volver a abrirla")
	}
	for _, o := range test.LaidOutObjects(encima) {
		if p, ok := o.(*Parrafo); ok && p.Texto == TextoModo("es", "reabrir") {
			return
		}
	}
	t.Error("el aviso no pide volver a abrir la app")
}

// TestLosTextosDelModoEstanEnTodosLosIdiomas: las mismas claves en los veintiséis.
func TestLosTextosDelModoEstanEnTodosLosIdiomas(t *testing.T) {
	for _, f := range propiosModo.Faltan() {
		t.Error(f)
	}
	if TextoModo(i18n.Default, "usar") != textosModo["usar"][1] {
		t.Error("el idioma por defecto no es el inglés")
	}
}
