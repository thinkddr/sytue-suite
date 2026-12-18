// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contacts

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// appDeContacts es la app de pruebas con el esquema del `FyneApp.toml` de Contacts, que
// es de donde la sesión saca qué producto es (y `cifrado`, el consumidor del
// almacenamiento). Sin identificador de paquete —el `eu.sytue.contacts` que pone
// `cmd/contacts`—: la sección no depende de él, y con él `sesion.Abrir` buscaría la
// copia ya abierta.
type appDeContacts struct{ fyne.App }

func (appDeContacts) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue Contacts", Custom: map[string]string{"esquema": "sytue-contacts"}}
}

// montarContacts abre la sesión de verdad sobre un HOME vacío, con el llavero de
// mentira, y monta la sección como lo hace conjunto.Solo antes de la barra.
func montarContacts(t *testing.T) (*conjunto.Montada, fyne.Window, *i18n.Translator) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeContacts{test.NewApp()}
	t.Cleanup(a.Quit)
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Contacts")
	t.Cleanup(w.Close)
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Contacts"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	t.Cleanup(m.Cerrar)
	return m, w, tr
}

// TestContactsSeMontaSinCargarNada: Montar construye la sección con la sesión de verdad
// y la ventana del driver de pruebas, sin escena: no falla, deja su contenido y lo que
// hay que hacer con escena y al cerrar, y no ha arrancado nada (la libreta no se carga
// ni se abre el navegador para entrar hasta Arrancar). Contacts no pone nada en la barra
// ni retiene el cierre.
func TestContactsSeMontaSinCargarNada(t *testing.T) {
	m, _, _ := montarContacts(t)
	if m.Objeto == nil || m.Arrancar == nil || m.Cerrar == nil {
		t.Fatalf("la sección montada no trae contenido, arranque o cierre: %+v", m)
	}
	if m.Barra != nil || m.AntesDeCerrar != nil || m.Bucle != nil {
		t.Fatalf("Contacts no pone nada en la barra, no retiene el cierre ni trae su bucle: %+v", m)
	}
}

// TestElInterroganteDeLaLibretaCerradaAbreLaHojaDeLaSuite: Contacts se queda la ranura
// de runas al montarse, y la barra, que antes se montaba primero, ahora llega después
// (conjunto.Solo). Sin vista montada «?» sigue abriendo la hoja de la suite, y una sola:
// la ranura de la app y la de la barra no la abren dos veces ni la cierran.
func TestElInterroganteDeLaLibretaCerradaAbreLaHojaDeLaSuite(t *testing.T) {
	m, w, tr := montarContacts(t)
	b, parar := ui.BarraSuiteDePrueba(tr, Seccion.Marca)
	defer parar()
	w.SetContent(b.Montar(m.Objeto))
	w.Resize(fyne.NewSize(1280, 800))
	runa := w.Canvas().OnTypedRune()
	if runa == nil {
		t.Fatal("nadie atiende las letras de la ventana")
	}
	runa('?')
	if n := len(w.Canvas().Overlays().List()); n != 1 {
		t.Fatalf("«?» con la libreta cerrada deja %d capas; quiero la hoja de la suite", n)
	}
}

// TestContactsEsSuProducto: la clave es la de su esquema y su marca, y su catálogo carga
// en los idiomas de la suite.
func TestContactsEsSuProducto(t *testing.T) {
	if Seccion.Producto != "contacts" || Seccion.Marca.Clave() != Seccion.Producto {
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
