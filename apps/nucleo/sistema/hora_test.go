// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import (
	"testing"
	"time"
	_ "time/tzdata" // las zonas, también donde el sistema no las trae
)

// TestLaHoraEsLaDelTelefono: con la zona que dice el sistema, «las nueve» son las nueve de allí
// en invierno y en verano, y su nombre es el que entienden los servicios.
//
// VISTO EN ROJO: con la zona que deja Go en iOS (UTC) las nueve eran las diez de Madrid, y con
// la que pone Fyne en Android en invierno, las nueve de julio eran las diez.
func TestLaHoraEsLaDelTelefono(t *testing.T) {
	antes := time.Local
	t.Cleanup(func() { time.Local = antes })
	nueve := func(mes time.Month) string {
		return time.Date(2026, mes, 15, 9, 0, 0, 0, time.Local).UTC().Format("15:04")
	}
	for _, deInicio := range []*time.Location{time.UTC, time.FixedZone("CET", 3600)} {
		time.Local = deInicio
		ponerZona("Europe/Madrid", 3600)
		if e, j := nueve(time.January), nueve(time.July); e != "08:00" || j != "07:00" {
			t.Errorf("desde %v, las nueve son las %s UTC en enero y las %s en julio", deInicio, e, j)
		}
		if z := ZonaIANA(time.Local); z != "Europe/Madrid" {
			t.Errorf("desde %v, la zona se llama %q", deInicio, z)
		}
	}
	// Una que no se conoce: al menos, la hora de ahora.
	ponerZona("GMT+05:45", 5*3600+45*60)
	if _, s := time.Now().Zone(); s != 5*3600+45*60 {
		t.Errorf("desfase de %d segundos", s)
	}
	// Y si el sistema no contesta, se queda la que había.
	ponerZona("", 0)
	if _, s := time.Now().Zone(); s != 5*3600+45*60 {
		t.Errorf("sin respuesta, el desfase pasa a %d", s)
	}
}
