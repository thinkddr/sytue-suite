// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package sistema

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/internal/busprueba"
)

// portalDeTexto hace del portal con el tamaño de texto de GNOME, en centésimas.
type portalDeTexto struct{ centesimas atomic.Int64 }

func (p *portalDeTexto) ReadOne(espacio, clave string) (dbus.Variant, *dbus.Error) {
	if espacio != "org.gnome.desktop.interface" || clave != "text-scaling-factor" {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.portal.Error.NotFound", nil)
	}
	return dbus.MakeVariant(float64(p.centesimas.Load()) / 100), nil
}

// TestElTamanoDeTextoCambiaEnVivo: se lee del portal, un cambio avisa una vez, los que no
// son nuestros no avisan, y al parar ya no se oye nada.
func TestElTamanoDeTextoCambiaEnVivo(t *testing.T) {
	bus := busprueba.Nuevo(t)
	p := &portalDeTexto{}
	p.centesimas.Store(125)
	if err := bus.Export(p, "/org/freedesktop/portal/desktop", portalAjustes); err != nil {
		t.Fatal(err)
	}
	if _, err := bus.RequestName(portalNombre, 0); err != nil {
		t.Fatal(err)
	}
	if v, ok := escalaDelPortal(bus); !ok || v != 1.25 {
		t.Fatalf("la escala es %v (%v)", v, ok)
	}
	avisos := make(chan struct{}, 8)
	parar, err := AlCambiarAjustes(func() { avisos <- struct{}{} })
	if err != nil {
		t.Fatal(err)
	}
	cambia := func(clave string) {
		if err := bus.Emit("/org/freedesktop/portal/desktop", portalAjustes+".SettingChanged", "org.gnome.desktop.interface", clave, dbus.MakeVariant(1.5)); err != nil {
			t.Fatal(err)
		}
	}
	cambia("gtk-theme")
	cambia("text-scaling-factor")
	time.Sleep(200 * time.Millisecond)
	if n := len(avisos); n != 1 {
		t.Fatalf("se ha avisado %d veces", n)
	}
	parar()
	cambia("text-scaling-factor")
	time.Sleep(200 * time.Millisecond)
	if n := len(avisos); n != 1 {
		t.Error("después de parar sigue avisando")
	}
}
