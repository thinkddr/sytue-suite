// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"reflect"
	"testing"
)

// TestElProgresoNoBorraElNumero: van en la misma señal, y cada una lleva las dos cosas. VISTO
// EN ROJO guardando solo lo último que se puso.
func TestElProgresoNoBorraElNumero(t *testing.T) {
	l := lanzador{}.conNumero(7).conFraccion(0.5)
	want := map[string]any{"count": int64(7), "count-visible": true, "progress": 0.5, "progress-visible": true}
	if got := l.propiedades(); !reflect.DeepEqual(got, want) {
		t.Errorf("con siete correos y media subida se manda %v", got)
	}
	want = map[string]any{"count": int64(7), "count-visible": true, "progress": 0.0, "progress-visible": false}
	if got := l.conFraccion(-1).propiedades(); !reflect.DeepEqual(got, want) {
		t.Errorf("al acabar la subida se manda %v", got)
	}
}
