// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !((linux || darwin || windows) && !android && !ios && !wasm && !test_web_driver)

package ventana

import "fyne.io/fyne/v2"

// En el móvil la ventana es la pantalla: ni se mueve, ni se maximiza, ni tiene icono que
// salte.

func seguir(fyne.Window, *recordada)         {}
func alPulsar(fyne.Window, func(tecla) bool) {}
func monitores(fyne.Window) []Rect           { return nil }
func medir(fyne.Window) (Marco, bool)        { return Marco{}, false }
func llamarAtencion(fyne.Window)             {}
