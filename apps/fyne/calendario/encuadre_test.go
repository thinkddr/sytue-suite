// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"math"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// PEDIDO (2026-12-22, «Sigue refinando la UI y UX de todas las apps»): al abrir la semana
// o el día sin hoy a la vista, el encuadre caía justo en la raya de las 7:00, y su
// etiqueta, centrada en la raya, salía cortada por la mitad bajo la cabecera. Abre un poco
// más arriba: la misma primera hora, entera. En la web, igual
// (`components/encuadre.test.tsx`).
func TestAlAbrirLaPrimeraHoraSeLeeEntera(t *testing.T) {
	p := semanaDeMuestra(t)
	pintar(t, p)
	arriba := p.scrollHorario
	// Media etiqueta: si va en dos líneas (`lineasEje`), dos de `leading-none`.
	media := tema.Texto2XS.Tam
	primera := float32(math.Ceil(float64(arriba / HoraPx)))
	if y := primera*HoraPx - arriba; y < media {
		t.Errorf("la etiqueta de las %v:00 asoma %v px bajo la cabecera y pide %v", primera, y, media)
	}
	if quiero := float32(p.ajustes().InicioLaboral - 2); primera != quiero {
		t.Errorf("abre en las %v:00 y no en las %v:00", primera, quiero)
	}
}
