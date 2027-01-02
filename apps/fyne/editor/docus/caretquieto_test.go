// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"testing"
	"time"
)

// TestHastaCambiarCaret: entre cambio y cambio la app duerme. Pasarse deja el cursor
// quieto de más y quedarse a cero la despierta en cada fotograma.
func TestHastaCambiarCaret(t *testing.T) {
	for v, quiero := range map[float32]time.Duration{
		0:     PausaParpadeo, // recién encendido
		0.25:  PausaParpadeo / 2,
		0.5:   PausaParpadeo, // recién apagado
		0.875: PausaParpadeo / 4,
		1:     PausaParpadeo, // la vuelta siguiente, recién encendido
	} {
		if tengo := hastaCambiarCaret(v); tengo != quiero {
			t.Errorf("en %v faltan %v y dice %v", v, quiero, tengo)
		}
	}
}
