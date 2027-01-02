// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package avisos

import (
	"strings"
	"testing"
	"time"
)

// Un día completo es una fecha: «el día antes a las 9:00» suena a las nueve de donde está la
// persona, también si por medio cambia la hora.
func TestUnDiaCompletoAvisaEnLaHoraDeAqui(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	antes := time.Local
	time.Local = madrid
	t.Cleanup(func() { time.Local = antes })
	for _, dia := range []time.Time{
		time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC), // el día que se atrasa el reloj
	} {
		a := DeEvento("sytueoffice-calendar", "e2", "Fiesta", "", dia, true, 15*60)
		if quiero := time.Date(2026, dia.Month(), dia.Day()-1, 9, 0, 0, 0, madrid); !a.Cuando.Equal(quiero) {
			t.Errorf("suena a las %v, no a las %v", a.Cuando.In(madrid), quiero)
		}
	}
}

func TestAvisosDeEventoYDeNota(t *testing.T) {
	inicio := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	a := DeEvento("sytueoffice-calendar", "e1", "Dentista", "Calle Mayor 1", inicio, false, 15)
	if a.Clave != "e1/2026-12-01T09:30:00Z/15" || !a.Cuando.Equal(inicio.Add(-15*time.Minute)) ||
		!strings.HasSuffix(a.Cuerpo, " · Calle Mayor 1") || !strings.Contains(a.Enlace, ":/abrir?clase=evento&id=e1") {
		t.Fatalf("%+v", a)
	}
	if d := DeEvento("sytueoffice-calendar", "e2", "Fiesta", "", inicio, true, 0); d.Cuerpo != "2026-12-01" {
		t.Fatalf("todo el día: %+v", d)
	}
	n := DeNota("sytueoffice-notes", "n1", "", inicio, false)
	if n.Titulo != "Sytue Notepads" || n.Clave != "n1/2026-12-01T09:30:00Z" || !strings.Contains(n.Enlace, ":/abrir?clase=nota&id=n1") {
		t.Fatalf("%+v", n)
	}
}
