// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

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

// appDeCertiPDF es la app de pruebas con el esquema del `FyneApp.toml` de CertiPDF, que
// es de donde la sesión saca qué producto es (y `cifrado`, que CertiPDF consume el Drive
// privado como "pdf"). Sin identificador de paquete: con él, `sesion.Abrir` buscaría la
// copia ya abierta.
type appDeCertiPDF struct{ fyne.App }

func (appDeCertiPDF) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue CertiPDF", Custom: map[string]string{"esquema": "sytue-pdf"}}
}

// TestCertiPDFSeMontaSinCargarNada: Montar construye la sección con la sesión de verdad y
// la ventana del driver de pruebas, sin escena que valga: no falla, deja su contenido, la
// barra sin la página «Iniciar sesión» (la portada ofrece entrar) y lo que hay que hacer
// con escena y al cerrar, y no ha arrancado nada: sin Arrancar no hay vista montada sobre
// el Drive privado ni título de documento.
func TestCertiPDFSeMontaSinCargarNada(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeCertiPDF{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("")
	defer w.Close()
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue CertiPDF (sección)"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	if m.Objeto == nil || m.Barra == nil || m.Arrancar == nil || m.AntesDeCerrar == nil || m.Cerrar == nil {
		t.Fatalf("la sección montada no trae contenido, barra, arranque o cierre: %+v", m)
	}
	if !m.AntesDeCerrar() {
		t.Error("sin documento no deja cerrar la ventana")
	}
	if w.Title() != "" {
		t.Errorf("Montar ha puesto el título %q sin que nadie lo pida", w.Title())
	}
	m.Cerrar()
}

// TestCertiPDFEsSuProducto: la clave es la de su esquema y su marca, y su catálogo —el de
// la ofimática— carga en los idiomas de la suite.
func TestCertiPDFEsSuProducto(t *testing.T) {
	if Seccion.Producto != "pdf" || Seccion.Marca.Clave() != Seccion.Producto {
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
		if k := "pdf.error.open"; tr.T(k, nil) == k {
			t.Errorf("%s: el catálogo no es el de la ofimática (%s sin traducir)", l, k)
		}
	}
}
