// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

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

// appDelHub es la app de pruebas con el esquema del `FyneApp.toml` del Hub, que es de
// donde la sesión saca qué producto es (y `cifrado`, el consumidor del almacenamiento).
// Sin identificador de paquete: con él, `sesion.Abrir` buscaría la copia ya abierta y el
// menú de la bandeja ofrecería arrancar al iniciar sesión.
type appDelHub struct{ fyne.App }

func (appDelHub) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue Hub", Custom: map[string]string{"esquema": "sytue-one"}}
}

// montarHub monta `sec` con la sesión de verdad y la ventana del driver de pruebas, sin
// escena que valga: lo que Solo hace antes de `CuandoHayaEscena`, y lo que el conjunto
// hace al arrancar con su principal.
func montarHub(t *testing.T, sec conjunto.Seccion) *conjunto.Montada {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDelHub{test.NewApp()}
	t.Cleanup(a.Quit)
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := sec.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Hub")
	t.Cleanup(w.Close)
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: sec.Producto, Marca: sec.Marca, Nombre: "Sytue Hub"}
	m, err := sec.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	return m
}

// TestElHubSeMontaSinCargarNada: Montar construye el Hub sin escena y no falla; deja su
// contenido, el título de Inicio y lo que hay que hacer con escena, y no ha arrancado
// nada (la portada, el almacenamiento privado y el calendario esperan a Arrancar). Sin
// la bandeja ni el arranque al iniciar sesión, el bucle es el de siempre.
func TestElHubSeMontaSinCargarNada(t *testing.T) {
	m := montarHub(t, Seccion)
	if m.Objeto == nil || m.Arrancar == nil || m.Barra == nil || m.Cerrar == nil || m.AlActivar == nil || m.AlDesactivar == nil {
		t.Fatalf("la sección montada no trae contenido, arranque, barra o ciclo de vida: %+v", m)
	}
	if m.Titulo == "" {
		t.Error("sin título: la ventana se quedaría con el nombre del binario y no con el de Inicio")
	}
	if m.Bucle != nil {
		t.Error("sin bandeja y sin arrancar al iniciar sesión, el bucle tiene que ser ShowAndRun")
	}
	// Desmontar sin haber arrancado escena ni lectores debe cerrar limpio y ser idempotente.
	m.Cerrar()
	m.Cerrar()
}

// TestSytueOneSeMontaIgual: el Hub de Sytue One (con lo que el binario lleva dentro) se
// monta como el suelto; lo que cambia es la rejilla de Inicio, que se prueba en
// `apps/hub` (TestEnElConjuntoLaRejillaEsLoDeDentro).
func TestSytueOneSeMontaIgual(t *testing.T) {
	m := montarHub(t, Nueva([]string{"docs", "sheets", "drive"}))
	if m.Objeto == nil || m.Arrancar == nil {
		t.Fatalf("la principal de Sytue One no trae contenido o arranque: %+v", m)
	}
}

// TestElHubEsSuProducto: la clave es la de su esquema (`sytue-one`) y su marca, la
// principal de Sytue One lo es también, y su catálogo carga en los idiomas de la suite.
func TestElHubEsSuProducto(t *testing.T) {
	for _, sec := range []conjunto.Seccion{Seccion, Nueva([]string{"docs"})} {
		if sec.Producto != "one" || sec.Marca.Clave() != sec.Producto {
			t.Fatalf("Producto %q, marca %q", sec.Producto, sec.Marca.Clave())
		}
		if sec.Widget == nil || sec.Montar == nil {
			t.Fatal("sin widget o sin con qué montarse")
		}
	}
	for _, l := range []i18n.Locale{"es", "en", "de"} {
		if _, err := Seccion.Traductor(l); err != nil {
			t.Errorf("%s: %v", l, err)
		}
	}
}
