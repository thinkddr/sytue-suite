// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"path/filepath"
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// appDeOne es la app de pruebas con el esquema del `FyneApp.toml` del Hub (Sytue One),
// sin identificador de paquete: con él, sesion.Abrir buscaría la copia ya abierta.
type appDeOne struct{ fyne.App }

func (appDeOne) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue One", Custom: map[string]string{"esquema": "sytue-one"}}
}

// TestUnaSeccionConsumeElDriveComoSuApp: dentro de Sytue One, PDF y Photos son
// secciones que leen el Drive de la cuenta. Cada una lo consume como su app
// (`matrix-native/pdf`, `matrix-native/photos`), no como el Hub, tanto por la suite de su
// sección (lo que recibe en Contexto.Suite) como nombrándola en NewNativeFactoryDe o en
// PrivateApplicationConfig.NativeApp.
//
// VISTO EN ROJO: con NewNativeFactoryDe pasando la suite del binario tal cual, el
// consumidor de las dos secciones sale "hub" y su panel abre `matrix-native/hub`.
func TestUnaSeccionConsumeElDriveComoSuApp(t *testing.T) {
	if runtime.GOOS == "android" {
		t.Skip("Android no delega el almacenamiento compartido")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	a := appDeOne{test.NewApp()}
	defer a.Quit()
	s := sesion.Abrir(a, "sytue.eu")
	s.ConSecciones(nil, "pdf", "photos")
	base, err := ajustes.Carpeta()
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		nombre  string
		fabrica func() (string, error)
	}{
		{"la suite de la sección pdf", func() (string, error) {
			f, err := NewNativeFactory(s.Seccion("pdf"), "drive")
			return f.NativeConsumer, err
		}},
		{"NewNativeFactoryDe pdf", func() (string, error) {
			f, err := NewNativeFactoryDe(s, "pdf", "drive")
			return f.NativeConsumer, err
		}},
		{"NativeApp pdf", func() (string, error) {
			f, err := NewNativeFactory(PrivateApplicationConfig[*MailApplicationRepository]{Suite: s, NativeApp: "pdf"}.suite(), "drive")
			return f.NativeConsumer, err
		}},
	} {
		consumidor, err := c.fabrica()
		if err != nil || consumidor != "pdf" {
			t.Errorf("%s: consumidor %q, %v; quiero pdf", c.nombre, consumidor, err)
		}
	}

	f, err := NewNativeFactoryDe(s, "photos", "drive")
	if err != nil || f.NativeConsumer != "photos" {
		t.Fatalf("Photos consume como %q, %v", f.NativeConsumer, err)
	}
	panel := &Panel{}
	if err := f.configurePanel(panel); err != nil {
		t.Fatal(err)
	}
	if quiero := filepath.Join(base, "matrix-native", "photos"); panel.Base.StoreDir != quiero {
		t.Fatalf("el panel de Photos abre %q; quiero %q", panel.Base.StoreDir, quiero)
	}

	// El Hub, el principal, sigue siendo quien era.
	if f, err := NewNativeFactory(s, "drive"); err != nil || f.NativeConsumer != "hub" {
		t.Fatalf("el Hub consume como %q, %v", f.NativeConsumer, err)
	}
}
