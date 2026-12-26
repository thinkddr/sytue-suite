// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Un fichero que se arrastra fuera de la ventana pasa al sistema una sola vez, y lo que se
// movía dentro se olvida: soltarlo en el escritorio no puede además moverlo de carpeta.
//
// VISTO EN ROJO (24-12-2026) sin `sacado`: cada movimiento fuera empezaba otro arrastre.
func TestArrastrarFueraPasaAlSistemaUnaVez(t *testing.T) {
	puede, veces := map[bool]bool{false: true, true: true}, 0
	var ids []string
	deVerdad := arrastrarFuera
	t.Cleanup(func() { puedeArrastrarFuera, arrastrarFuera = escritorio.PuedeArrastrarFuera, deVerdad })
	puedeArrastrarFuera = func(diferido bool) bool { return puede[diferido] }
	arrastrarFuera = func(_ fyne.Window, f []escritorio.FicheroFuera) bool {
		veces++
		ids = make([]string, 0, len(f))
		for _, x := range f {
			ids = append(ids, x.Nombre+"="+x.Ruta)
			if (x.Ruta == "") != (x.Escribir != nil) {
				t.Errorf("%q no dice de dónde sale", x.Nombre)
			}
		}
		return true
	}

	w := test.NewWindow(nil)
	defer w.Close()
	w.Resize(fyne.NewSize(800, 600))
	p := &Pantalla{win: w}
	e := NuevoExplorador(traductor(t))
	movidos := 0
	e.AlMoverA = func([]Elemento, Elemento) { movidos++ }
	e.AlSacar = p.sacar
	a, b, c := Elemento{ID: "a", Nombre: "a.txt"}, Elemento{ID: "b", Nombre: "b.txt"}, Elemento{ID: "c", Nombre: "Fotos", Carpeta: true}
	e.Elementos = []Elemento{a, b, c}
	fuera, dentro := fyne.NewPos(-5, 100), fyne.NewPos(100, 100)

	e.arrastrar(a, dentro)
	if veces != 0 {
		t.Fatal("dentro de la ventana ya se lo ha quedado el sistema")
	}
	e.arrastrar(a, fuera)
	e.arrastrar(a, fuera)
	if veces != 1 || !slices.Equal(ids, []string{"a.txt="}) || e.arrastrando != nil {
		t.Errorf("fuera: %d veces con %v; dentro sigue viajando %v", veces, ids, e.arrastrando)
	}
	e.soltar()
	if movidos != 0 {
		t.Error("soltar fuera ha movido de carpeta")
	}

	// Otro arrastre vuelve a empezar de cero, y lo que ya está en el disco va por su ruta.
	p.EnEquipo = &EnEquipo{RutaEnDisco: func(el Elemento) string {
		if el.ID == "b" {
			return ""
		}
		return "/datos/" + el.Nombre
	}}
	e.Seleccion = map[string]bool{"a": true, "b": true}
	e.arrastrar(a, fuera)
	if veces != 2 || !slices.Equal(ids, []string{"a.txt=/datos/a.txt", "b.txt="}) {
		t.Errorf("la selección sale como %v (%d veces)", ids, veces)
	}
	e.soltar()

	// Con un sistema que no espera a la descarga, o con una carpeta que no está en el disco,
	// no sale nada: ni la mitad.
	puede[true] = false
	e.arrastrar(a, fuera)
	e.soltar()
	puede[true], p.EnEquipo, e.Seleccion = true, nil, map[string]bool{"a": true, "c": true}
	e.arrastrar(a, fuera)
	if veces != 2 {
		t.Errorf("ha salido una parte de lo arrastrado: %v", ids)
	}
}

// Sin nada que lo haga, arrastrar fuera es lo de siempre.
func TestSinArrastreDelSistemaNoCambiaNada(t *testing.T) {
	w := test.NewWindow(nil)
	defer w.Close()
	puedeArrastrarFuera = func(bool) bool { return false }
	t.Cleanup(func() { puedeArrastrarFuera = escritorio.PuedeArrastrarFuera })
	e := NuevoExplorador(traductor(t))
	e.AlSacar = (&Pantalla{win: w}).sacar
	el := Elemento{ID: "a", Nombre: "a.txt"}
	e.Elementos = []Elemento{el}
	e.arrastrar(el, fyne.NewPos(-50, -50))
	if len(e.arrastrando) != 1 || e.sacado {
		t.Error("el arrastre de dentro se ha cancelado sin que nadie se lo quede")
	}
}
