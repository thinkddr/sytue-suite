// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): en la semana, la cabecera de cada columna («MIÉ 23») abre
// ese día en la vista de día, como en la web (`components/abrir-dia-semana.test.tsx`).
// Para mirar un día de cerca había que cambiar a «Día» y luego andar con las flechas
// hasta él. Y, de paso, el número del día en el MES, que en la web ya lo abría
// (`NumeroDia`) y en Fyne era solo texto.

// botonesAbreDia son los botones que abren un día, en el orden en que se pintan.
func botonesAbreDia(t *testing.T, p *Pantalla) []*abreDia {
	t.Helper()
	var out []*abreDia
	recorrer(pintarVentana(t, p).Content(), func(o fyne.CanvasObject) {
		if b, ok := o.(*abreDia); ok {
			out = append(out, b)
		}
	})
	return out
}

func TestLaCabeceraDeLaSemanaAbreElDia(t *testing.T) {
	var abierto time.Time
	p := pantallaDeMuestra(t)
	p.Vista = VistaSemana
	p.AlAbrirDia = func(d time.Time) { abierto = d }
	botones := botonesAbreDia(t, p)
	if len(botones) != 7 {
		t.Fatalf("la semana tiene %d cabeceras que abren su día, y no 7", len(botones))
	}
	// El lunes 21 de septiembre: la tercera columna es el miércoles 23.
	miercoles := botones[2]
	if got := miercoles.AccessibilityLabel(); got != "Ver el día 23 de septiembre" {
		t.Errorf("la cabecera del miércoles se anuncia como %q", got)
	}
	if miercoles.Size().Width < 100 || miercoles.Size().Height < 30 {
		t.Errorf("la cabecera pulsable mide %v: no cubre su columna", miercoles.Size())
	}
	miercoles.Tapped(nil)
	if !mismoDia(abierto, time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("pulsar «MIÉ 23» abre %v", abierto)
	}

	// El día suelto no se abre a sí mismo; sin quien lo abra, tampoco hay botón.
	p = pantallaDeMuestra(t)
	p.Vista = VistaDia
	p.AlAbrirDia = func(time.Time) {}
	if n := len(botonesAbreDia(t, p)); n != 0 {
		t.Errorf("la vista de día tiene %d cabeceras que abren un día", n)
	}
}

func TestElNumeroDelDiaEnElMesAbreElDia(t *testing.T) {
	var abierto time.Time
	p := pantallaDeMuestra(t)
	p.AlAbrirDia = func(d time.Time) { abierto = d }
	botones := botonesAbreDia(t, p)
	if len(botones) != 42 {
		t.Fatalf("el mes tiene %d números que abren su día, y no 42", len(botones))
	}
	// La rejilla de septiembre de 2026 empieza el lunes 31 de agosto: el 15 es el 16.º.
	quince := botones[15]
	if quince.Size() != fyne.NewSize(LadoNumeroDia, LadoNumeroDia) || quince.radio != LadoNumeroDia/2 {
		t.Errorf("el número pulsable mide %v con radio %v: no es el círculo del día", quince.Size(), quince.radio)
	}
	quince.Tapped(nil)
	if !mismoDia(abierto, time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("pulsar el 15 abre %v", abierto)
	}
}

// TestAbrirUnDiaPasaALaVistaDeDia: la app elige el día y pasa a la vista de día de una
// vez, y lo recuerda como cualquier cambio de vista.
func TestAbrirUnDiaPasaALaVistaDeDia(t *testing.T) {
	a := appDePrueba(t, &servicioFalso{})
	a.Arrancar()
	dia := time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC)
	a.P.AlAbrirDia(dia)
	if a.P.Vista != VistaDia || !mismoDia(a.P.Cursor, dia) {
		t.Errorf("tras abrir el 23: vista %d, cursor %v", a.P.Vista, a.P.Cursor)
	}
}

// TestCapturaDeLaCabeceraQueAbreElDia deja, con SYTUE_CAPTURAS, la semana con el puntero
// sobre la cabecera del miércoles.
func TestCapturaDeLaCabeceraQueAbreElDia(t *testing.T) {
	p := pantallaDeMuestra(t)
	p.Vista = VistaSemana
	p.AlAbrirDia = func(time.Time) {}
	w := pintarVentana(t, p)
	var botones []*abreDia
	recorrer(w.Content(), func(o fyne.CanvasObject) {
		if b, ok := o.(*abreDia); ok {
			botones = append(botones, b)
		}
	})
	if len(botones) < 3 {
		t.Fatal("la semana no tiene cabeceras que abran su día")
	}
	botones[2].MouseIn(&desktop.MouseEvent{})
	guardar(t, w.Canvas().Capture(), "abrir-dia-semana")
}
