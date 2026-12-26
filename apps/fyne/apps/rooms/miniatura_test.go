// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

type soloEscucha struct{ *enCursoFalsa }

func (soloEscucha) PuedePublicar() bool { return false }

// ventanaNativa es una ventana de prueba que dice tener número en el sistema.
type ventanaNativa struct{ fyne.Window }

func (ventanaNativa) RunNative(f func(any)) { f(driver.WindowsWindowContext{HWND: 7}) }

func titulosMiniatura(v *VistaLlamada) string {
	ms := v.mandosMiniatura()
	ts := make([]string, len(ms))
	for i, m := range ms {
		ts[i] = v.T.T(m.clave, nil)
	}
	return strings.Join(ts, " · ")
}

// En la miniatura está lo que se puede hacer AHORA: el botón dice la acción contraria al
// estado, y quien solo escucha no ve un micro muerto.
//
// VISTO EN ROJO quitando la condición de la cámara y la de publicar.
func TestLaMiniaturaDiceLoQueSePuedeHacer(t *testing.T) {
	en := &enCursoFalsa{}
	v := NuevaVistaLlamada(traductor(t), "Equipo", en, true)
	igual := func(que, quiere string) {
		t.Helper()
		if sale := titulosMiniatura(v); sale != quiere {
			t.Errorf("%s: sale %q y tenía que salir %q", que, sale, quiere)
		}
	}
	dice := func(clave string) string { return v.T.T(clave, nil) }
	igual("sin cámara", dice("meet.muteMic")+" · "+dice("meet.leave"))
	v.ConCamara, v.camara, v.micro = true, true, false
	igual("con cámara", dice("meet.unmuteMic")+" · "+dice("meet.cameraOff")+" · "+dice("meet.leave"))
	v.L = soloEscucha{en}
	igual("solo escucha", dice("meet.leave"))
}

// Se ponen una vez por cambio y no por refresco, y pulsarlos hace lo que dicen.
//
// VISTO EN ROJO sin comparar con lo que hay puesto y sin el caso de «salir».
func TestLaMiniaturaSigueALaLlamada(t *testing.T) {
	app := test.NewTempApp(t)
	var puestas [][]escritorio.BotonMiniatura
	antes := ponerMiniatura
	ponerMiniatura = func(h uintptr, b []escritorio.BotonMiniatura, _ func(string)) error {
		if h != 7 {
			t.Errorf("van a la ventana %d", h)
		}
		puestas = append(puestas, b)
		return nil
	}
	t.Cleanup(func() { ponerMiniatura = antes })

	en, colgadas := &enCursoFalsa{}, 0
	v := NuevaVistaLlamada(traductor(t), "Equipo", en, true)
	v.AlColgar = func() { colgadas++ }
	v.Ventana = ventanaNativa{app.NewWindow("")}
	v.refrescarMiniatura()
	v.refrescarMiniatura()
	if len(puestas) != 1 || len(puestas[0]) != 2 {
		t.Fatalf("se han puesto %d veces", len(puestas))
	}
	v.pulsarMiniatura("micro")
	v.refrescarMiniatura()
	if !slices.Equal(en.micro, []bool{false}) || len(puestas) != 2 {
		t.Errorf("silenciar desde la miniatura: micro %v, puestas %d", en.micro, len(puestas))
	}
	v.pulsarMiniatura("otra cosa")
	v.pulsarMiniatura("salir")
	if colgadas != 1 {
		t.Errorf("colgar desde la miniatura: %d veces", colgadas)
	}
	for _, b := range puestas[1] {
		if c, _, _, a := b.Icono.At(32, 4).RGBA(); a == 0 || c == 0 {
			t.Errorf("%s: el icono no tiene fondo", b.ID)
		}
	}
}
