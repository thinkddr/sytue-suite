// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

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

// appDeBases es la app de pruebas con el esquema del `FyneApp.toml` de Bases, que es de
// donde la sesión saca qué producto es (y `cifrado`, el consumidor del almacenamiento).
// Sin identificador de paquete: con él, `sesion.Abrir` buscaría la copia ya abierta.
type appDeBases struct{ fyne.App }

func (appDeBases) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue Bases", Custom: map[string]string{"esquema": "sytue-bases"}}
}

// TestBasesSeMontaSinCargarNada: Montar construye la sección con la sesión de verdad y
// la ventana del driver de pruebas, sin escena que valga: no falla, deja su contenido y
// lo que hay que hacer con escena y al cerrar, y no ha arrancado nada (el
// almacenamiento privado no se abre hasta Arrancar). Es lo que Solo hace antes de
// `CuandoHayaEscena`, y lo que hará el conjunto la primera vez que se visite.
func TestBasesSeMontaSinCargarNada(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeBases{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Bases")
	defer w.Close()
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Bases"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	if m.Objeto == nil || m.Arrancar == nil || m.Cerrar == nil {
		t.Fatalf("la sección montada no trae contenido, arranque o cierre: %+v", m)
	}
	m.Cerrar()
}

// TestBasesEsSuProducto: la clave es la de su esquema y su marca, y su catálogo carga en
// los idiomas de la suite (el de la web, embebido).
func TestBasesEsSuProducto(t *testing.T) {
	if Seccion.Producto != "bases" || Seccion.Marca.Clave() != Seccion.Producto {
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
