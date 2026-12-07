// SPDX-License-Identifier: Apache-2.0
package store

import (
	"math"
	"testing"
)

// El tope de la cola de importación: lo pendiente más lo nuevo no pasa de la cuota,
// una cuota de 0 es «sin cuota» como en el resto del servicio, y una suma enorme no
// da la vuelta y cuela el mensaje.
//
// VISTO EN ROJO (2026-12-06), cambiando la cuenta por `pending+size <= quota`:
// «pendiente 1, nuevo 9223372036854775807, cuota 4096: cabe=true».
func TestImportFits(t *testing.T) {
	cases := []struct {
		pending, size, quota int64
		want                 bool
	}{
		{0, 4096, 4096, true},
		{2100, 2000, 4096, false},
		{2100, 100, 4096, true},
		{1 << 40, 1 << 40, 0, true},
		{1, math.MaxInt64, 4096, false},
		{5000, 0, 4096, false},
	}
	for _, tc := range cases {
		if got := importFits(tc.pending, tc.size, tc.quota); got != tc.want {
			t.Errorf("pendiente %d, nuevo %d, cuota %d: cabe=%v", tc.pending, tc.size, tc.quota, got)
		}
	}
}
