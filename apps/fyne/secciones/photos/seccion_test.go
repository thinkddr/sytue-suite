// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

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

// appDePhotos es la app de pruebas con el esquema del `FyneApp.toml` de Photos, que es
// de donde la sesión saca qué producto es (y `cifrado`, el consumidor del
// almacenamiento). Sin identificador de paquete —el `eu.sytue.photos` que pone
// `cmd/photos`—: la sección no depende de él, y con él `sesion.Abrir` buscaría la copia
// ya abierta.
type appDePhotos struct{ fyne.App }

func (appDePhotos) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue Photos", Custom: map[string]string{"esquema": "sytue-photos"}}
}

// TestPhotosSeMontaSinCargarNada: Montar construye la sección con la sesión de verdad y
// la ventana del driver de pruebas, sin escena: no falla, deja su contenido y lo que hay
// que hacer con escena y al cerrar, y no ha arrancado nada (ni el almacenamiento privado
// ni la fototeca, que no se piden hasta Arrancar: lanzada por iOS solo para el widget,
// no se toca la galería del sistema). Photos no pone nada en la barra ni retiene el
// cierre.
func TestPhotosSeMontaSinCargarNada(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDePhotos{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")

	tr, err := Seccion.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	w := a.NewWindow("Sytue Photos")
	defer w.Close()
	c := &conjunto.Contexto{Suite: s, App: a, Traductor: tr, Ventana: w, Producto: Seccion.Producto, Marca: Seccion.Marca, Nombre: "Sytue Photos"}
	m, err := Seccion.Montar(c)
	if err != nil {
		t.Fatalf("Montar: %v", err)
	}
	defer m.Cerrar()
	if m.Objeto == nil || m.Arrancar == nil || m.Cerrar == nil {
		t.Fatalf("la sección montada no trae contenido, arranque o cierre: %+v", m)
	}
	if m.Barra != nil || m.AntesDeCerrar != nil || m.Bucle != nil {
		t.Fatalf("Photos no pone nada en la barra, no retiene el cierre ni trae su bucle: %+v", m)
	}
}

// TestPhotosEsSuProducto: la clave es la de su esquema y su marca, y su catálogo carga
// en los idiomas de la suite.
func TestPhotosEsSuProducto(t *testing.T) {
	if Seccion.Producto != "photos" || Seccion.Marca.Clave() != Seccion.Producto {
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
