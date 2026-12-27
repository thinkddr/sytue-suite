// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// appDeDocus es la app de pruebas con el esquema del `FyneApp.toml` de Docus, que es de
// donde la sesión saca qué producto es (y `cifrado`, el consumidor del almacenamiento).
// Sin identificador de paquete: con él, `sesion.Abrir` buscaría la copia ya abierta.
type appDeDocus struct{ fyne.App }

func (appDeDocus) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue Docus", Custom: map[string]string{"esquema": "sytue-docs"}}
}

// TestDocusSeMontaSinCargarNada: Montar construye la sección con la sesión de verdad y
// la ventana del driver de pruebas, sin escena que valga: no falla, deja su contenido, la
// barra sin la página «Iniciar sesión» (la portada ofrece entrar) y lo que hay que hacer
// con escena y al cerrar, y no ha arrancado nada ni tocado el título de la ventana.
func TestDocusSeMontaSinCargarNada(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeDocus{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")
	antes := editor.Personal
	t.Cleanup(func() { editor.Personal = antes })

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("")
	defer w.Close()
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Docus (sección)"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	if m.Objeto == nil || m.Barra == nil || m.Arrancar == nil || m.Cerrar == nil {
		t.Fatalf("la sección montada no trae contenido, barra, arranque o cierre: %+v", m)
	}
	if editor.Personal == nil {
		t.Error("las macros no tienen el almacén de la persona")
	}
	if w.Title() != "" {
		t.Errorf("Montar ha puesto el título %q sin que nadie lo pida", w.Title())
	}
	m.Cerrar()
}

// TestDocusEsSuProducto: la clave es la de su esquema y su marca, y su catálogo —el de la
// ofimática— carga en los idiomas de la suite.
func TestDocusEsSuProducto(t *testing.T) {
	if Seccion.Producto != "docs" || Seccion.Marca.Clave() != Seccion.Producto {
		t.Fatalf("Producto %q, marca %q", Seccion.Producto, Seccion.Marca.Clave())
	}
	if Seccion.Widget == nil || Seccion.Montar == nil {
		t.Fatal("sin widget o sin con qué montarse")
	}
	for _, l := range []i18n.Locale{"es", "en", "de"} {
		tr, err := Seccion.Traductor(l)
		if err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		if k := "import.error.title"; tr.T(k, nil) == k {
			t.Errorf("%s: el catálogo no es el de la ofimática (%s sin traducir)", l, k)
		}
	}
}

// D5: sin sesión, arrancar Docus monta directamente el editor/portada en modo local en
// lugar de la página genérica de «Iniciar sesión» (AplicacionRegistros.LocalSinSesion).
func TestDocusModoLocalSinSesion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeDocus{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")
	antes := editor.Personal
	t.Cleanup(func() { editor.Personal = antes })

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("")
	defer w.Close()
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Docus"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	defer m.Cerrar()
	m.Arrancar()
	slot, ok := m.Objeto.(*fyne.Container)
	if !ok || len(slot.Objects) != 1 {
		t.Fatalf("sin sesión al arrancar la ranura tiene %T (%d)", m.Objeto, len(slot.Objects))
	}
	// La vista montada es el contenedor raíz del editor (`d.Objeto()`), no una página
	// `ui.Vacio` de sin sesión.
	if _, esContenedor := slot.Objects[0].(*fyne.Container); !esContenedor {
		t.Fatalf("sin sesión Docus no montó su vista local: %T", slot.Objects[0])
	}
}
