// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// appDeDrive es la app de pruebas con el esquema del `FyneApp.toml` de Drive, que es de
// donde la sesión saca qué producto es (y `cifrado`, el consumidor del almacenamiento).
// Sin identificador de paquete: con él, `sesion.Abrir` buscaría la copia ya abierta.
type appDeDrive struct{ fyne.App }

func (appDeDrive) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue Drive", Custom: map[string]string{"esquema": "sytue-drive"}}
}

// TestDriveSeMontaSinCargarNadaYSinArchivos: Montar construye la sección con la sesión
// de verdad y la ventana del driver de pruebas, sin escena: no falla, deja su contenido
// (vacío: nada se pinta hasta Arrancar), lo que hay que hacer con escena y al cerrar, y
// el bucle de la app suelta (el residente de Windows). Aquí, como en Sytue One, no hay
// extensión File Provider: la sección se monta y arranca sin ella. Sin sesión, al
// arrancar enseña «Iniciar sesión» y no abre nada más.
func TestDriveSeMontaSinCargarNadaYSinArchivos(t *testing.T) {
	if sistema.ArchivosDisponible() {
		t.Skip("este paquete lleva la extensión File Provider")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeDrive{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Drive")
	defer w.Close()
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Drive"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	defer m.Cerrar()
	if m.Objeto == nil || m.Arrancar == nil || m.Cerrar == nil || m.Bucle == nil {
		t.Fatalf("la sección montada no trae contenido, arranque, cierre o bucle: %+v", m)
	}
	if m.Barra != nil || m.AntesDeCerrar != nil {
		t.Fatalf("Drive no pone nada en la barra ni retiene el cierre: %+v", m)
	}
	slot, ok := m.Objeto.(*fyne.Container)
	if !ok {
		t.Fatalf("el contenido de Drive es %T; quiero su ranura", m.Objeto)
	}
	if len(slot.Objects) != 0 {
		t.Fatalf("antes de la escena la ranura ya tiene %d objetos", len(slot.Objects))
	}
	m.Arrancar()
	if len(slot.Objects) != 1 {
		t.Fatalf("sin sesión, al arrancar la ranura tiene %d objetos; quiero «Iniciar sesión»", len(slot.Objects))
	}
}

// TestDriveEsSuProducto: la clave es la de su esquema y su marca, y su catálogo carga en
// los idiomas de la suite.
func TestDriveEsSuProducto(t *testing.T) {
	if Seccion.Producto != "drive" || Seccion.Marca.Clave() != Seccion.Producto {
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
