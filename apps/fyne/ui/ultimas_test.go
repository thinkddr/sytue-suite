// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image"
	"strconv"
	"testing"
)

// Recorrer una carpeta enorme no se queda con todas sus miniaturas, y las últimas siguen ahí.
//
// VISTO EN ROJO sin soltar ninguna y sin contar una sola vez la que se pone dos (pedida y llegada).
func TestUltimasSueltaLasViejas(t *testing.T) {
	for _, movil := range []bool{true, false} {
		restaurar := TactilDePrueba(movil)
		var u Ultimas
		for i := range 2000 {
			u.Poner(strconv.Itoa(i), nil) // pedida
			u.Poner(strconv.Itoa(i), image.NewGray(image.Rect(0, 0, 1, 1)))
		}
		if len(u.imagenes) != topeUltimas() {
			t.Errorf("móvil %v: quedan %d de %d", movil, len(u.imagenes), topeUltimas())
		}
		if img, ok := u.Dar("1999"); !ok || img == nil {
			t.Errorf("móvil %v: la última no está", movil)
		}
		if _, ok := u.Dar("0"); ok {
			t.Errorf("móvil %v: la primera sigue", movil)
		}
		u.Vaciar()
		if len(u.imagenes) != 0 {
			t.Errorf("móvil %v: vaciarla deja %d", movil, len(u.imagenes))
		}
		restaurar()
	}
}
