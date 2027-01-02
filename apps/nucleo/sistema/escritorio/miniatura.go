// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import "image"

// BotonMiniatura es un botón de la miniatura que Windows enseña al pasar el ratón por el
// icono de la barra de tareas: silenciar o colgar sin traer la ventana.
type BotonMiniatura struct {
	// ID vuelve tal cual al pulsarlo; Titulo es lo que se lee, ya traducido.
	ID, Titulo string
	// Icono es lo que se ve: ahí no hay texto. Lo que cambia con el estado —silenciado o
	// no— cambia el icono y el título, porque Windows no pinta un botón apretado.
	Icono image.Image
}

// maxMiniatura es cuántos botones admite Windows.
const maxMiniatura = 7

// PonerMiniatura deja esos botones en la miniatura de la ventana (el HWND), en lugar de los
// que hubiera, y llama a `al`, en su propia rutina, con el que se pulse. Vacía los quita. Se
// llama en el hilo de la interfaz, que es el de la ventana. Fuera de Windows,
// ErrNoDisponible: en ningún otro hay miniaturas con botones.
func PonerMiniatura(ventana uintptr, b []BotonMiniatura, al func(id string)) error {
	if ventana == 0 || al == nil {
		return ErrNoDisponible
	}
	return ponerMiniatura(ventana, botonesDeMiniatura(b), al)
}

// botonesDeMiniatura son los que se pintan: con identificador, título e icono, y los que
// caben. Uno sin icono saldría en blanco.
func botonesDeMiniatura(b []BotonMiniatura) []BotonMiniatura {
	r := make([]BotonMiniatura, 0, len(b))
	for _, x := range b {
		if x.ID != "" && x.Titulo != "" && x.Icono != nil && len(r) < maxMiniatura {
			r = append(r, x)
		}
	}
	return r
}

// primerBotonMiniatura es el número del primero: el sistema devuelve el número, no el
// identificador, y cero lo usan los menús.
const primerBotonMiniatura = 0x5359

// pulsadoEnMiniatura dice cuál es el botón de ese número entre los que hay puestos. El
// mensaje se lo puede mandar cualquier programa a la ventana: uno que no está no es nada.
func pulsadoEnMiniatura(b []BotonMiniatura, numero int) (id string, ok bool) {
	i := numero - primerBotonMiniatura
	if i < 0 || i >= len(b) {
		return "", false
	}
	return b[i].ID, true
}

// tituloMiniatura cabe en los 260 caracteres UTF-16 (con su cero) del botón.
func tituloMiniatura(u []uint16) (t [260]uint16) {
	if len(u) >= len(t) {
		u = u[:len(t)-1]
	}
	// Si el último carácter no cabe entero, no dejar medio par UTF-16.
	if len(u) > 0 {
		if ultimo := u[len(u)-1]; ultimo >= 0xd800 && ultimo <= 0xdbff {
			u = u[:len(u)-1]
		}
	}
	copy(t[:], u)
	return t
}
