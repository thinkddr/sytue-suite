// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// El motivo que se apunta en last_error tiene que poder guardarse siempre:
// PostgreSQL rechaza un text que no es UTF-8 válido, y una fila cuyo cierre falla
// cada vez se queda en 'sending', el barrido la recoge cada media hora y, desde
// D24, cuenta como envenenada. Recortado por bytes, un motivo largo con una «é»
// justo en el corte salía partido; y la respuesta de un servidor de fuera puede
// traer bytes que no son UTF-8, o un NUL.
//
// VISTO EN ROJO (2026-12-07), con el recorte por bytes de antes: el motivo con
// una «é» en el byte 1000 queda partido (no es UTF-8 válido), y el de un servidor
// en Latin-1 y con NUL se apunta tal cual.
func TestElMotivoDeLaColaSiempreSePuedeGuardar(t *testing.T) {
	largo := strings.Repeat("a", 999) + "é" + strings.Repeat("b", 10)
	if got := truncErr(largo); !utf8.ValidString(got) || utf8.RuneCountInString(got) > 1000 {
		t.Errorf("el motivo con una «é» en el byte 1000 queda partido (UTF-8 válido: %v, %d caracteres)", utf8.ValidString(got), utf8.RuneCountInString(got))
	}
	ajeno := "550 5.1.1 Usuario desconocido: \xe9l no existe\x00"
	if got := truncErr(ajeno); !utf8.ValidString(got) || strings.ContainsRune(got, 0) {
		t.Errorf("el motivo de un servidor en Latin-1 y con NUL se apunta tal cual: %q", got)
	}
	if got := truncErr("450 4.2.1 espera"); got != "450 4.2.1 espera" {
		t.Errorf("un motivo corto y limpio cambia: %q", got)
	}
}
