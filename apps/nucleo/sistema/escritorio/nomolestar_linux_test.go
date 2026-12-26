// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/godbus/dbus/v5"
)

// plasmaCallado hace del servidor de avisos de Plasma con su No molestar.
type plasmaCallado struct{ inhibido atomic.Bool }

func (p *plasmaCallado) Get(_, nombre string) (dbus.Variant, *dbus.Error) {
	if nombre != "Inhibited" {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", nil)
	}
	return dbus.MakeVariant(p.inhibido.Load()), nil
}

// TestElNoMolestarSeSigueEnVivo, en los dos escritorios: en Plasma, por la propiedad; en
// GNOME, por gsettings (uno de mentira en el PATH) cuando dconf avisa de su clave.
func TestElNoMolestarSeSigueEnVivo(t *testing.T) {
	servidor := busPropio(t)
	p := &plasmaCallado{}
	p.inhibido.Store(true)
	if err := servidor.Export(p, avisosRuta, propiedadesI); err != nil {
		t.Fatal(err)
	}
	if _, err := servidor.RequestName(avisosNombre, 0); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	banners := func(v string) {
		if err := os.WriteFile(filepath.Join(dir, "gsettings"), []byte("#!/bin/sh\necho "+v+"\n"), 0o700); err != nil { //nolint:gosec // G306: es un programa
			t.Fatal(err)
		}
	}
	banners("true")
	t.Setenv("PATH", dir)
	app, err := dbus.Connect(os.Getenv("DBUS_SESSION_BUS_ADDRESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	go vigilarSilencio(app)

	hasta(t, "se sabe que Plasma pide silencio", silencio.Load)
	p.inhibido.Store(false)
	if err := servidor.Emit(avisosRuta, propiedadesI+".PropertiesChanged", avisosNombre,
		map[string]dbus.Variant{"Inhibited": dbus.MakeVariant(false)}, []string{}); err != nil {
		t.Fatal(err)
	}
	hasta(t, "Plasma ya no lo pide", func() bool { return !silencio.Load() })

	banners("false")
	if err := servidor.Emit("/ca/desrt/dconf/Writer/user", dconfEscritor+".Notify", claveAvisosGNOME, []string{""}, "ficha"); err != nil {
		t.Fatal(err)
	}
	hasta(t, "GNOME pide silencio", silencio.Load)
}
