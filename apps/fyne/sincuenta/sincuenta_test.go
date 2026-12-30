// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sincuenta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
)

// TestTodasLasAppsAbrenSinCuenta: cada `cmd/<app>` corre su main recién instalado con
// `prueba.ArrancarSinCuenta`. Una app nueva que abriera la sesión sin preguntar pediría una
// cuenta que la suite no necesita (ADR 0116). `demo` no es una app: es la galería de piezas.
func TestTodasLasAppsAbrenSinCuenta(t *testing.T) {
	mains, err := filepath.Glob("../cmd/*/main.go")
	if err != nil || len(mains) < 15 {
		t.Fatalf("hay %d main (%v)", len(mains), err)
	}
	for _, m := range mains {
		app := filepath.Base(filepath.Dir(m))
		if app == "demo" {
			continue
		}
		prueba, _ := os.ReadFile(filepath.Join(filepath.Dir(m), "sincuenta_test.go"))
		if !strings.Contains(string(prueba), `prueba.ArrancarSinCuenta(t, "`+app+`", main)`) {
			t.Errorf("cmd/%s no prueba que recién instalada abre sin cuenta", app)
		}
	}
}

// TestSinCuentaSoloCuandoToca: con cuenta no corre la app de sin cuenta; sin ella, sí, y
// solo entonces el proceso toma la identidad de sin cuenta.
func TestSinCuentaSoloCuandoToca(t *testing.T) {
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, ".config"))
	t.Cleanup(func() { espacio.Incrustar()() })
	a, veces := test.NewTempApp(t), 0
	ejecutar := func(fyne.App) error { veces++; return nil }

	if err := ajustes.PonerModo(ajustes.ModoCuenta); err != nil {
		t.Fatal(err)
	}
	if Correr(a, ejecutar) || veces != 0 || espacio.Incrustada() {
		t.Error("con cuenta corre la app de sin cuenta")
	}
	if err := ajustes.PonerModo(ajustes.ModoEquipo); err != nil {
		t.Fatal(err)
	}
	if !Correr(a, ejecutar) || veces != 1 || !espacio.Incrustada() {
		t.Error("sin cuenta no corre la app de sin cuenta")
	}
	if Correr(a, nil) {
		t.Error("una sección sin app de sin cuenta dice que la ha corrido")
	}
}
