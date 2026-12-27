// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
	_ "time/tzdata" // las zonas, también donde el sistema no las trae

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestUnDiaSinMedianocheEsEseDia: en Chile, en Cuba o en Egipto la hora cambia a las doce de la
// noche, y ese día empieza a la una. El diario lo abre como cualquier otro, sus flechas pasan
// por él, el mes lo tiene una vez y tecleado en un campo es ese y no el anterior.
//
// VISTO EN ROJO (America/Santiago, 6 de septiembre de 2026): el diario se abría titulado «5 de
// septiembre», la flecha de «día siguiente» se quedaba en el 5 para siempre, y en el mes salía
// dos veces el 5 con todos los demás corridos una columna.
//
// Corre en su propio proceso: time.Local es de todos, y cambiarlo aquí es una carrera con
// cualquier temporizador que haya dejado otra prueba del paquete (-race, 2026-12-27).
func TestUnDiaSinMedianocheEsEseDia(t *testing.T) {
	const aparte = "SYTUE_PRUEBA_DIA_SIN_MEDIANOCHE"
	if os.Getenv(aparte) == "" {
		hijo := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestUnDiaSinMedianocheEsEseDia$", "-test.v") //nolint:gosec // G204: este mismo binario de pruebas.
		hijo.Env = append(os.Environ(), aparte+"=1")
		if out, err := hijo.CombinedOutput(); err != nil || !strings.Contains(string(out), "--- PASS: TestUnDiaSinMedianocheEsEseDia") {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	zona, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	time.Local = zona

	p, _ := montarCaptura(t, 1280, 900, "list")
	abrir := func(dia string) {
		p.activo = DeCuaderno(api.Notebook{ID: "d-" + dia, Layout: "list", DailyDate: dia})
		p.Repintar()
	}
	for _, x := range []struct{ dia, tecla, va string }{
		{"2026-09-05", "next", "2026-09-06"},
		{"2026-09-06", "next", "2026-09-07"},
		{"2026-09-06", "previous", "2026-09-05"},
		{"2026-09-07", "previous", "2026-09-06"},
	} {
		abrir(x.dia)
		_, dia, _ := p.cabeceraDiaria(p.variante(), 800, nil)
		if d := dia.Format(time.DateOnly); d != x.dia {
			t.Errorf("el diario del %s se titula %s", x.dia, d)
		}
		var va string
		p.lateral.AlDia = func(d string) { va = d }
		p.atajoDiario(x.tecla)
		if va != x.va {
			t.Errorf("desde el %s, %s va al %s", x.dia, x.tecla, va)
		}
		vistos := map[string]bool{}
		for _, d := range diasDelMes(dia) {
			vistos[d.Format(time.DateOnly)] = true
		}
		if len(vistos) != 30 {
			t.Errorf("septiembre tiene %d días", len(vistos))
		}
	}
	if d, _, ok := ui.LeerFecha("6/9/2026", time.Local); !ok || d.Format(time.DateOnly) != "2026-09-06" {
		t.Errorf("6/9/2026 se lee como %v", d)
	}
	mes := ui.NuevoMesFecha("es", time.Date(2026, 9, 20, 12, 0, 0, 0, zona), zona)
	vistos := map[string]bool{}
	for _, d := range mes.Dias() {
		vistos[d.Format(time.DateOnly)] = true
	}
	if len(vistos) != 42 || !vistos["2026-09-06"] {
		t.Errorf("el calendario enseña %d días distintos", len(vistos))
	}
}
