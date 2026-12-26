// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import "time"

// Tramo es el trozo que se repite, de A a B: una sola orden que marca el principio, marca
// el final y, a la tercera, lo quita. Es la pareja de lib/tramo.ts, con los mismos casos
// (testdata/tramo.json).
type Tramo struct {
	A, B       time.Duration
	HayA, HayB bool
}

// TramoMinimo: menos que esto no es un tramo, es haber pulsado dos veces seguidas.
const TramoMinimo = time.Second

// Marcar es lo que hace la orden en ese momento. El final antes que el principio les da
// la vuelta.
func (t Tramo) Marcar(pos time.Duration) Tramo {
	switch {
	case !t.HayA:
		return Tramo{A: pos, HayA: true}
	case t.HayB:
		return Tramo{}
	case (pos - t.A).Abs() < TramoMinimo:
		return t
	default:
		return Tramo{A: min(t.A, pos), B: max(t.A, pos), HayA: true, HayB: true}
	}
}

// Vuelta es adónde volver si el tramo se ha acabado; false si no.
func (t Tramo) Vuelta(pos time.Duration) (time.Duration, bool) {
	return t.A, t.HayA && t.HayB && pos >= t.B
}
