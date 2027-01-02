// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

func TestLaRespuestaTactilNoCapturaElScrollNiDisparaLaAccion(t *testing.T) {
	boton := NuevoBoton("Guardar", func() { t.Fatal("el filtro ha ejecutado la acción") })
	icono := NuevoBotonIcono(iconos.Mas, "Añadir", func() { t.Fatal("el filtro ha ejecutado la acción") })
	fila := NuevaFilaLateral("Carpeta", nil, func() { t.Fatal("el filtro ha ejecutado la acción") })
	for _, tc := range []struct {
		nombre string
		obj    pulsableMovil
		estado func() bool
	}{
		{"botón", boton, func() bool { return boton.pulsado }},
		{"icono", icono, func() bool { return icono.pulsado }},
		{"navegación", fila, func() bool { return fila.pulsado }},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			if _, captura := tc.obj.(mobile.Touchable); captura {
				t.Fatal("el estado visual intercepta el desplazamiento táctil")
			}
			for _, fin := range []mobile.FilterPhase{mobile.FilterEnd, mobile.FilterCancel, mobile.FilterMove} {
				g := &gestosMoviles{}
				g.observarPulsacion(eventoGesto(mobile.FilterBegin, 40, 40, tc.obj), mobile.FilterPass)
				if !tc.estado() {
					t.Fatal("no hay respuesta visual al apoyar el dedo")
				}
				g.observarPulsacion(eventoGesto(fin, 40, 70, tc.obj), mobile.FilterPass)
				if tc.estado() {
					t.Fatal("la pulsación queda encendida al soltar, cancelar o desplazar")
				}
			}
		})
	}
	boton.Inerte = true
	g := &gestosMoviles{}
	g.observarPulsacion(eventoGesto(mobile.FilterBegin, 40, 40, boton), mobile.FilterPass)
	if boton.pulsado {
		t.Fatal("el botón deshabilitado se pinta como pulsado")
	}
}

func TestElAsaCancelaSinGuardarYRevalidaAntesDeSoltar(t *testing.T) {
	asa := NuevaAsaArrastre("Mover")
	w := test.NewWindow(asa)
	t.Cleanup(w.Close)
	permitido, guardados, cancelados := true, 0, 0
	asa.Puede = func() bool { return permitido }
	asa.AlSoltar = func(fyne.Position) { guardados++ }
	asa.AlCancelar = func() { cancelados++ }
	e := &fyne.DragEvent{AbsolutePosition: fyne.NewPos(40, 50), Dragged: fyne.NewDelta(0, 10)}
	asa.Dragged(e)
	asa.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	// El dedo sigue apoyado: cancelar no puede rearmar el mismo gesto.
	asa.Dragged(e)
	asa.DragEnd()
	if guardados != 0 || cancelados != 1 {
		t.Fatalf("Escape guardó el movimiento: guardados=%d cancelados=%d", guardados, cancelados)
	}
	asa.Dragged(e)
	permitido = false
	asa.DragEnd()
	if guardados != 0 || cancelados != 2 {
		t.Fatal("guardó después de perder la capacidad de mover")
	}
	permitido = true
	asa.Dragged(e)
	asa.DragEnd()
	asa.DragEnd()
	if guardados != 1 {
		t.Fatalf("debe guardar una sola vez al soltar, no %d", guardados)
	}
}

// TestSoltarElRatonLejosDelAsaMueve: el driver de escritorio, al soltar el botón, le quita el foco
// a lo que no está debajo del puntero y DESPUÉS avisa con DragEnd. Perder el foco por otra cosa
// —un diálogo, otra ventana— sí deja el gesto.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): el asa se cancelaba al perder el foco, así
// que con el ratón no se ha podido mover nunca nada con ella.
func TestSoltarElRatonLejosDelAsaMueve(t *testing.T) {
	var despues []func()
	t.Cleanup(TrasSoltarDePrueba(func(f func()) { despues = append(despues, f) }))
	acabarEvento := func() {
		for _, f := range despues {
			f()
		}
		despues = nil
	}
	asa := NuevaAsaArrastre("Mover")
	w := test.NewWindow(asa)
	t.Cleanup(w.Close)
	guardados, cancelados := 0, 0
	asa.AlSoltar = func(fyne.Position) { guardados++ }
	asa.AlCancelar = func() { cancelados++ }
	e := &fyne.DragEvent{AbsolutePosition: fyne.NewPos(40, 50), Dragged: fyne.NewDelta(0, 10)}
	asa.Dragged(e)
	w.Canvas().Unfocus()
	asa.DragEnd()
	acabarEvento()
	if guardados != 1 || cancelados != 0 {
		t.Fatalf("al soltar lejos: guardados=%d cancelados=%d", guardados, cancelados)
	}
	asa.Dragged(e)
	w.Canvas().Unfocus()
	acabarEvento()
	asa.Dragged(e)
	asa.DragEnd()
	if guardados != 1 || cancelados != 1 {
		t.Fatalf("al perder el foco a medias: guardados=%d cancelados=%d", guardados, cancelados)
	}
}

// La ayuda se abre con el foco, y taparía dónde se va a soltar.
func TestElAsaCierraSuAyudaAlArrastrar(t *testing.T) {
	asa := NuevaAsaArrastre("Mover")
	p := NuevaPista("Mover", asa)
	w := test.NewWindow(p)
	t.Cleanup(w.Close)
	asa.AlSoltar = func(fyne.Position) { asa.FocusLost(); asa.FocusGained() } // la lista se rehace
	asa.FocusGained()
	if !p.Abierta() {
		t.Fatal("con el foco no se abre")
	}
	asa.Dragged(&fyne.DragEvent{})
	if p.Abierta() {
		t.Error("sigue abierta al arrastrar")
	}
	asa.DragEnd()
	if p.Abierta() {
		t.Error("se abre al soltar")
	}
}

func TestElBordeSigueDesplazandoSinMoverElDedoYSeDetieneAlCancelar(t *testing.T) {
	zona := canvas.NewRectangle(color.Transparent)
	w := test.NewWindow(zona)
	w.Resize(fyne.NewSize(200, 200))
	t.Cleanup(w.Close)
	var auto AutoScrollArrastre
	t.Cleanup(auto.Parar)
	pasos := 0
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(zona)
	pos := abs.AddXY(zona.Size().Width/2, zona.Size().Height-1)
	auto.Actualizar(zona, pos, func(_, dy float32) {
		if dy <= 0 {
			t.Error("el borde inferior desplaza en el sentido incorrecto")
		}
		pasos++
	})
	// Con `esperar` y no con un segundo propio: los dos pasos son dos relojes encadenados
	// (180 + 35 ms) que solo avanzan cuando la rutina del test atiende su `fyne.Do`, y con
	// `-race` y la CPU repartida entre varias verificaciones la cadena pasaba del segundo
	// (reproducido con la prueba en `nice -n 19` contra seis bucles ocupados: de 0,29 s a
	// 0,68 s, y uno a 1,10 s). Lo que se comprueba es que el borde sigue SIN otro
	// `Actualizar`, no cuánto tarda; el plazo solo corta si no llega nunca.
	esperar(t, func() bool { return pasos >= 2 })
	if pasos < 2 {
		t.Fatal("el desplazamiento exige mover el dedo otra vez")
	}
	auto.Parar()
	antes := pasos
	time.Sleep(60 * time.Millisecond)
	fyne.DoAndWait(func() {})
	if pasos != antes {
		t.Fatal("la lista sigue desplazándose tras cancelar")
	}
}
