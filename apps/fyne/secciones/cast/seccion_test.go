// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

type appDeCast struct{ fyne.App }

func (appDeCast) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue Cast", Custom: map[string]string{"esquema": "sytue-cast"}}
}

func TestCastSeMontaSinCargarNada(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeCast{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Cast")
	defer w.Close()
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Cast"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	if m.Objeto == nil || m.Arrancar == nil || m.Cerrar == nil || m.Barra == nil {
		t.Fatalf("la sección montada no trae contenido, barra, arranque o cierre: %+v", m)
	}
	if m.AntesDeCerrar == nil || !m.AntesDeCerrar() {
		t.Error("sin nada grabado, cerrar no tiene que esperar a nada")
	}
	m.Cerrar()
}

func TestCastEsSuProducto(t *testing.T) {
	if Seccion.Producto != "cast" || Seccion.Marca.Clave() != Seccion.Producto {
		t.Fatalf("Producto %q, marca %q", Seccion.Producto, Seccion.Marca.Clave())
	}
	if Seccion.Widget == nil || Seccion.Montar == nil {
		t.Fatal("sin widget o sin con qué montarse")
	}
	for _, l := range []i18n.Locale{"es", "en", "de"} {
		if _, err := Seccion.Traductor(l); err != nil {
			t.Errorf("%s: %v", l, err)
		}
	}
}

// D5: sin sesión, arrancar Cast monta su portada pública (LocalSinSesion=true) en lugar
// de la página «Iniciar sesión».
func TestCastPortadaPublicaSinSesion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeCast{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Cast")
	defer w.Close()
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Cast"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	defer m.Cerrar()
	m.Arrancar()
	slot, ok := m.Objeto.(*fyne.Container)
	if !ok || len(slot.Objects) != 1 {
		t.Fatalf("sin sesión al arrancar Cast la ranura tiene %T (%d)", m.Objeto, len(slot.Objects))
	}
	if _, esContenedor := slot.Objects[0].(*fyne.Container); !esContenedor {
		t.Fatalf("sin sesión Cast no montó la portada pública: %T", slot.Objects[0])
	}
}
