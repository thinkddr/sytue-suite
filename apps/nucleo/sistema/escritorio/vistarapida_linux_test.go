// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"os"
	"testing"

	"github.com/godbus/dbus/v5"
)

// TestLaVistaPreviaValeEnLosDosSushi: hasta GNOME 49 `ShowFile` lleva tres argumentos, y
// desde el 50, cuatro. El nombre del fichero va como dirección, con sus espacios escapados.
func TestLaVistaPreviaValeEnLosDosSushi(t *testing.T) {
	sushi := busPropio(t)
	app, err := dbus.Connect(os.Getenv("DBUS_SESSION_BUS_ADDRESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if sushiInstalado(app) {
		t.Fatal("sin Sushi en el bus se ofrece la vista previa")
	}
	if _, err := sushi.RequestName(sushiNombre, 0); err != nil {
		t.Fatal(err)
	}
	visto := make(chan string, 2)
	for version, f := range map[string]any{
		"hasta 49": func(uri, _ string, _ bool) *dbus.Error { visto <- uri; return nil },
		"desde 50": func(uri, _ string, _ bool, _ string) *dbus.Error { visto <- uri; return nil },
	} {
		if err := sushi.ExportMethodTable(map[string]any{"ShowFile": f}, sushiRuta, sushiNombre+"2"); err != nil {
			t.Fatal(err)
		}
		if err := abrirSushi(app, "/tmp/Foto del año #1.jpg"); err != nil {
			t.Errorf("%s: %v", version, err)
		}
		if got, _ := espera(visto); got != "file:///tmp/Foto%20del%20a%C3%B1o%20%231.jpg" {
			t.Errorf("%s: se pide enseñar %q", version, got)
		}
	}
}
