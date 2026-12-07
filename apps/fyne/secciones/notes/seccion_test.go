// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"net/url"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// appDeNotes es la app de pruebas con el esquema del `FyneApp.toml` de Notepads, que es
// de donde la sesión saca qué producto es (y `cifrado`, el consumidor del almacenamiento).
// Sin identificador de paquete: con él, `sesion.Abrir` buscaría la copia ya abierta. Se
// queda con el receptor de enlaces que le pone la sesión (fyne.URLHandler) para darle
// uno como lo da el sistema al lanzar la app con él.
type appDeNotes struct {
	fyne.App
	enlace func(*url.URL)
}

func (*appDeNotes) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue Notepads", Custom: map[string]string{"esquema": "sytue-notes"}}
}

func (a *appDeNotes) SetOnOpenURL(f func(*url.URL)) { a.enlace = f }

// sesionDeNotes abre la sesión de verdad sobre un HOME vacío, con el llavero de mentira.
func sesionDeNotes(t *testing.T) (*appDeNotes, *sesion.Suite) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	// La app de TestMain, con el tema de la suite, vuelve al terminar: las demás pruebas
	// del paquete pintan con él.
	t.Cleanup(func() { test.NewApp().Settings().SetTheme(tema.Sytue{}) })
	a := &appDeNotes{App: test.NewApp()}
	return a, sesion.Abrir(a, "sytue.eu")
}

// montarNotes monta la sección como lo hace conjunto.Solo antes de la barra.
func montarNotes(t *testing.T, a *appDeNotes, s *sesion.Suite) (*conjunto.Montada, fyne.Window, *i18n.Translator) {
	t.Helper()
	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Notepads")
	t.Cleanup(w.Close)
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Notepads"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	return m, w, tr
}

// TestNotesSeMontaSinCargarNada: Montar construye la sección con la sesión de verdad y
// la ventana del driver de pruebas, sin escena: no falla, deja su contenido, lo que hay
// que hacer con escena, antes de cerrar y al cerrar, y lo que pone en la barra, y no ha
// arrancado nada (el almacenamiento privado no se abre hasta Arrancar). Sin cuaderno
// montado la ventana se puede cerrar, y la barra abre su hoja de «?» sin atajos de app.
func TestNotesSeMontaSinCargarNada(t *testing.T) {
	a, s := sesionDeNotes(t)
	m, w, tr := montarNotes(t, a, s)
	defer m.Cerrar()
	if m.Objeto == nil || m.Barra == nil || m.Arrancar == nil || m.AntesDeCerrar == nil || m.Cerrar == nil {
		t.Fatalf("la sección montada no trae contenido, barra, arranque o cierre: %+v", m)
	}
	if !m.AntesDeCerrar() {
		t.Fatal("sin cuaderno montado, la ventana no se deja cerrar")
	}
	b, parar := ui.BarraSuiteDePrueba(tr, Seccion.Marca)
	defer parar()
	m.Barra(b)
	if b.VerAtajos(w.Canvas()) == nil {
		t.Fatal("con la barra de Notepads y sin cuaderno, «?» no abre la hoja de la suite")
	}
}

// TestElNoEncontradoDelArranqueEsperaALaBarra: el enlace con el que se lanza la app llega
// al apuntarse el receptor, dentro de Montar, y suelta la barra que pone la página «no
// encontrada» se monta después. Un enlace de Notepads a algo que no existe no se pierde:
// sale al arrancar, una vez. VISTO EN ROJO llamando solo a s.NoEncontrado() en el
// receptor, como el `main` de antes, que montaba la barra primero.
func TestElNoEncontradoDelArranqueEsperaALaBarra(t *testing.T) {
	a, s := sesionDeNotes(t)
	if a.enlace == nil {
		t.Fatal("la sesión no se ha apuntado a los enlaces de la app")
	}
	u, err := url.Parse("sytue-notes:/no-existe")
	if err != nil {
		t.Fatal(err)
	}
	a.enlace(u)
	m, _, _ := montarNotes(t, a, s)
	defer m.Cerrar()
	paginas := 0
	s.AlNoEncontrar(func() { paginas++ }) // lo que hace la barra al montarse
	if paginas != 0 {
		t.Fatal("la página «no encontrada» salió antes de que hubiera barra")
	}
	m.Arrancar()
	fyne.DoAndWait(func() {})
	if paginas != 1 {
		t.Fatalf("al arrancar, %d páginas «no encontrada»; quiero una", paginas)
	}
}

// TestNotesEsSuProducto: la clave es la de su esquema y su marca, y su catálogo carga en
// los idiomas de la suite.
func TestNotesEsSuProducto(t *testing.T) {
	if Seccion.Producto != "notes" || Seccion.Marca.Clave() != Seccion.Producto {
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
