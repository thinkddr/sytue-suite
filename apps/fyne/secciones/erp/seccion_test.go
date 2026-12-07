// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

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

// appDeERP es la app de pruebas con el esquema del `FyneApp.toml` del ERP, que es de
// donde la sesión saca qué producto es (y `cifrado`, el consumidor del almacenamiento).
// Sin identificador de paquete: con él, `sesion.Abrir` buscaría la copia ya abierta.
type appDeERP struct{ fyne.App }

func (appDeERP) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue ERP", Custom: map[string]string{"esquema": "sytue-erp"}}
}

// TestERPSeMontaSinCargarNada: Montar construye la sección con la sesión de verdad y la
// ventana del driver de pruebas, sin escena que valga: no falla, deja su contenido, lo
// que hay que hacer con escena, al cambiar de sección y al cerrar, y no ha arrancado
// nada. La ventana queda en 1280×744, la del `main` de antes (conjunto.Solo la abre a
// 1280×800). La barra solo apunta de dónde sacar la paleta, y activarse sin pantalla
// montada no hace nada.
func TestERPSeMontaSinCargarNada(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeERP{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("")
	defer w.Close()
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue ERP"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	if m.Objeto == nil || m.Barra == nil || m.Arrancar == nil || m.Cerrar == nil || m.AlActivar == nil || m.AlDesactivar == nil {
		t.Fatalf("la sección montada no trae contenido, barra, arranque, cambio de sección o cierre: %+v", m)
	}
	if got := w.Canvas().Size(); got != fyne.NewSize(1280, 744) {
		t.Errorf("la ventana del ERP mide %v; el `main` la abría a 1280×744", got)
	}
	barra := ui.NuevaBarraSuite(tr, nil, Seccion.Marca)
	t.Cleanup(barra.Parar)
	m.Barra(barra)
	m.AlActivar()
	m.AlDesactivar()
	m.Cerrar()
}

// TestERPEsSuProducto: la clave es la de su esquema y su marca, y su catálogo carga en
// los idiomas de la suite (el de la web, embebido).
func TestERPEsSuProducto(t *testing.T) {
	if Seccion.Producto != "erp" || Seccion.Marca.Clave() != Seccion.Producto {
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
