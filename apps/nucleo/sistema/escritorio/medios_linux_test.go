// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// hasta espera a que se cumpla algo que hace otra rutina.
func hasta(t *testing.T, que string, f func() bool) {
	t.Helper()
	for fin := time.Now().Add(3 * time.Second); !f(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(fin) {
			t.Fatal("no llega a pasar: " + que)
		}
	}
}

// TestLasTeclasDeReproduccionLleganAlVideo: el panel ve el vídeo con su título, «Pausa»
// llega al mando, buscar en otra pista no hace nada y al cerrar el reproductor desaparece.
func TestLasTeclasDeReproduccionLleganAlVideo(t *testing.T) {
	panel := busPropio(t)
	const id = "eu.sytue.pruebasmedios"
	pedido := make(chan string, 8)
	s, err := AbrirMedios(id, "Sytue Cast", MandosDeMedio{
		Alternar: func() { pedido <- "alternar" },
		Buscar:   func(d time.Duration) { pedido <- d.String() },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Cerrar()
	s.Poner(Medio{Titulo: "Charla", Duracion: time.Minute, Posicion: 10 * time.Second, Pausado: true})
	hasta(t, "el reproductor sale en el bus", func() bool { return tieneDueno(panel, mprisNombre+"."+id) })

	o := panel.Object(mprisNombre+"."+id, mprisRuta)
	datos, _ := propiedad(o, mprisPlayer, "Metadata").Value().(map[string]dbus.Variant)
	if datos["xesam:title"].Value() != "Charla" || datos["mpris:length"].Value() != int64(60_000_000) {
		t.Fatalf("los datos son %v", datos)
	}
	if v := propiedad(o, mprisPlayer, "Position").Value(); v != int64(10_000_000) {
		t.Errorf("la posición es %v", v)
	}
	if v := propiedad(o, mprisNombre, "DesktopEntry").Value(); v != id {
		t.Errorf("el .desktop es %v", v)
	}
	pista, _ := datos["mpris:trackid"].Value().(dbus.ObjectPath)
	for _, c := range []struct {
		metodo string
		args   []any
		quiere string
	}{
		{"PlayPause", nil, "alternar"},
		{"SetPosition", []any{dbus.ObjectPath("/otra"), int64(1)}, ""},
		{"SetPosition", []any{pista, int64(30_000_000)}, "30s"},
		{"Seek", []any{int64(-60_000_000)}, "0s"},
	} {
		if err := llamar(o, mprisPlayer+"."+c.metodo, c.args...).Err; err != nil {
			t.Fatal(err)
		}
		if got, _ := espera(pedido); got != c.quiere {
			t.Errorf("%s%v ha pedido %q", c.metodo, c.args, got)
		}
	}
	s.Cerrar()
	hasta(t, "el reproductor se quita", func() bool { return !tieneDueno(panel, mprisNombre+"."+id) })
}
