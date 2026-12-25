// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

// ponerSistema hace de sistema con menú Compartir y Vista rápida, y vuelve a quitarlos.
func ponerSistema(t *testing.T, ver func(rutas []string, cual int, alCerrar func()), compartir func(rutas []string)) {
	t.Helper()
	a, b, c, d := puedeCompartir, compartirCon, hayVistaRapida, vistaRapida
	t.Cleanup(func() { puedeCompartir, compartirCon, hayVistaRapida, vistaRapida = a, b, c, d })
	puedeCompartir, hayVistaRapida = func() bool { return true }, func() bool { return true }
	vistaRapida = func(rutas []string, cual int, alCerrar func()) error { ver(rutas, cual, alCerrar); return nil }
	compartirCon = func(_ fyne.Window, _ fyne.CanvasObject, rutas []string, _ string) error { compartir(rutas); return nil }
}

func leerFuera(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(ruta) //nolint:gosec // la acaba de escribir la prueba
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestLaVistaRapidaSoloEntraConLoQueDriveNoSabeEnsenyar: un texto sigue en su visor; un vídeo
// que baja en un momento se enseña ya, y uno grande enseña su ficha sin leerlo. La copia no va
// a Descargas y se borra al cerrar. VISTO EN ROJO sin el tope (bajaba el grande entero) y sin
// pasar `borrar`.
func TestLaVistaRapidaSoloEntraConLoQueDriveNoSabeEnsenyar(t *testing.T) {
	s := &servicioVista{}
	p := pantallaDePrueba(t, s.servidor(t))
	p.explor.Elementos, p.explor.Fase = carpetaVista(), Exito
	var vistas []string
	var cerrar func()
	ponerSistema(t, func(rutas []string, _ int, alCerrar func()) { vistas, cerrar = rutas, alCerrar }, nil)

	if vp := p.pedirVista(p.explor.Elementos[1]); vp == nil || vistas != nil { // a.txt
		t.Fatal("un texto ya no se abre en el visor de Drive")
	}
	if vp := p.pedirVista(p.explor.Elementos[4]); vp != nil || len(vistas) != 1 { // reunion.mp4
		t.Fatalf("el vídeo no se enseña con la Vista rápida: %v", vistas)
	}
	if n := filepath.Base(vistas[0]); n != "reunion.mp4" || leerFuera(t, vistas[0]) != "contenido de mp4" {
		t.Errorf("se enseña %q", vistas[0])
	}
	cerrar()
	if _, err := os.Stat(filepath.Dir(vistas[0])); !os.IsNotExist(err) {
		t.Errorf("al cerrar, la copia sigue en %s (%v)", vistas[0], err)
	}

	vistas = nil
	grande := Elemento{ID: "peli", Nombre: "peli.mp4", Tamano: topeRapida + 1}
	vp := p.pedirVista(grande)
	if vp == nil || vistas != nil || s.veces("peli") != 0 {
		t.Fatal("lo que pasa del tope se baja sin preguntar")
	}
	if boton := botonCon(vp.d, p.tr.T("shell.os.preview", nil)); boton == nil {
		t.Error("la ficha no ofrece la vista previa del sistema")
	}
}

// TestCompartirUnFicheroDeDrive: «Compartir…» sale en los ficheros y no en las carpetas, y
// comparte una copia que se va con la sesión. VISTO EN ROJO sin atarla a la sesión.
func TestCompartirUnFicheroDeDrive(t *testing.T) {
	p := pantallaDePrueba(t, (&servicioVista{}).servidor(t))
	vida, salir := context.WithCancel(t.Context())
	defer salir()
	p.Vida = vida
	els := carpetaVista()
	base := []accionMenu{{texto: "Descargar"}, {texto: "Cambiar nombre"}}
	if got := p.conCompartir(base, els[1], nil); len(got) != 2 {
		t.Fatal("sale donde el sistema no tiene menú Compartir")
	}
	var compartido []string
	ponerSistema(t, nil, func(rutas []string) { compartido = rutas })
	if got := p.conCompartir(base, els[0], nil); len(got) != 2 {
		t.Error("sale en una carpeta")
	}
	got := p.conCompartir(base, els[1], nil)
	if len(got) != 3 || got[1].texto != "Compartir…" {
		t.Fatalf("el menú queda en %d entradas", len(got))
	}
	got[1].hacer()
	if len(compartido) != 1 || leerFuera(t, compartido[0]) != "contenido de a" {
		t.Fatalf("se comparte %v", compartido)
	}
	salir()
	for range 100 {
		if _, err := os.Stat(compartido[0]); os.IsNotExist(err) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("con la sesión cerrada, la copia sigue en el disco")
}

// TestSubirDesdeOtroProgramaSiempreVaAMiUnidad: en otra sección, `Subir` no hace nada, y el
// servicio del Finder se quedaría sin decirlo. VISTO EN ROJO sin cambiar de sección.
func TestSubirDesdeOtroProgramaSiempreVaAMiUnidad(t *testing.T) {
	p := pantallaDePrueba(t, (&servicioVista{}).servidor(t))
	p.irA(Papelera)
	p.SubirDeFuera(nil)
	if p.seccion != MiUnidad {
		t.Errorf("se queda en la sección %v", p.seccion)
	}
}
