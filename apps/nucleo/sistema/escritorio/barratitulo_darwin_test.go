// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

import (
	"image/color"
	"os"
	"runtime"
	"testing"
)

// Una NSWindow solo nace en el hilo principal: el del paquete se queda dándole vueltas a
// su cola y las pruebas corren en otro.
func init() { runtime.LockOSThread() }

func TestMain(m *testing.M) {
	go func() { os.Exit(m.Run()) }()
	bucleprincipal()
}

// TestLaFranjaDelSistemaVaSinTitulo es el pedido del dueño (2026-09-25): en macOS la
// franja de los semáforos encima de la barra de la suite no lleva el título de la
// ventana, en las trece apps, porque todas pasan por ColorearBarraTitulo. Pregunta a
// una NSWindow de verdad. VISTO EN ROJO quitando la línea de `titleVisibility`.
func TestLaFranjaDelSistemaVaSinTitulo(t *testing.T) {
	w := ventanaPrueba()
	if tituloOculto(w) {
		t.Fatal("la ventana nace ya sin título: la prueba no distinguiría nada")
	}
	for _, oscuro := range []bool{false, true} {
		ColorearBarraTitulo(w, color.NRGBA{R: 30, G: 30, B: 30, A: 255}, oscuro)
		if !tituloOculto(w) {
			t.Errorf("oscuro=%v: la franja del sistema sigue enseñando el título", oscuro)
		}
	}
}

// TestAlternarMaximizarVentanaEnMacOS comprueba que una ventana redimensionable (con el
// mismo estilo de barra de título y límites que GLFW/Fyne) se maximiza y vuelve a su
// tamaño con AlternarMaximizarVentana, mientras una fija no se mueve.
func TestAlternarMaximizarVentanaEnMacOS(t *testing.T) {
	fija := ventanaPrueba()
	t.Cleanup(func() { cerrarVentanaPrueba(fija) })
	// Por su ancho y no con `isZoomed`: macOS contesta que sí de cualquier ventana fija.
	ancho := anchoVentanaPrueba(fija)
	AlternarMaximizarVentana(fija)
	if anchoVentanaPrueba(fija) != ancho {
		t.Fatal("una ventana no redimensionable no debe maximizarse")
	}

	if !hayPantalla() {
		t.Skip("sin pantalla activa para comprobar el zoom de NSWindow")
	}
	w := ventanaRedimensionablePrueba()
	t.Cleanup(func() { cerrarVentanaPrueba(w) })
	ColorearBarraTitulo(w, color.NRGBA{R: 30, G: 30, B: 30, A: 255}, false)
	if ventanaMaximizada(w) {
		t.Fatal("la ventana nace ya maximizada: la prueba no distinguiría nada")
	}
	AlternarMaximizarVentana(w)
	if !ventanaMaximizada(w) {
		t.Fatal("la ventana no se maximizó al primer AlternarMaximizarVentana")
	}
	AlternarMaximizarVentana(w)
	if ventanaMaximizada(w) {
		t.Fatal("la ventana no volvió a su tamaño al segundo AlternarMaximizarVentana")
	}
}

// TestElDobleClicEnLaFranjaHaceZoom es el pedido del dueño (2026-12-27): en la franja de los
// semáforos el doble clic hace lo de Ventana → Zoom aunque los ajustes digan otra cosa.
func TestElDobleClicEnLaFranjaHaceZoom(t *testing.T) {
	if !hayPantalla() {
		t.Skip("sin pantalla activa para comprobar el zoom de NSWindow")
	}
	w := ventanaRedimensionablePrueba()
	t.Cleanup(func() { cerrarVentanaPrueba(w) })
	ZoomAlDobleClic(w)
	ZoomAlDobleClic(w) // repetirlo no debe hacer zoom dos veces
	ancho := anchoVentanaPrueba(w)
	for _, quiero := range []bool{true, false, true} {
		dobleClicPrueba(w, ancho/2, 14)
		if ventanaMaximizada(w) != quiero {
			t.Fatalf("tras el doble clic en la franja, maximizada=%v; quería %v", !quiero, quiero)
		}
	}
	dobleClicPrueba(w, ancho/2, 100)
	if !ventanaMaximizada(w) {
		t.Error("el doble clic en el contenido también ha movido la ventana")
	}
}
