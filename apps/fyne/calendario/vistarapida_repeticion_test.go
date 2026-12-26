// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): la vista rápida dice si el evento SE REPITE y de QUÉ
// CALENDARIO es, en el panel y en la hoja del teléfono, como la web
// (`components/EventPopover.repeticion.test.tsx`). Para saber si «Comité» era una serie o
// venía de «Equipo» y no de «Personal» había que abrir el formulario entero.

func TestLaRepeticionSeLlamaComoSuOpcion(t *testing.T) {
	p := &Pantalla{T: traductor(t), Zona: time.UTC}
	con := func(regla string) Ocurrencia {
		return Ocurrencia{Event: api.Event{RRule: regla}}
	}
	casos := map[string]string{
		"":                                            "",
		"FREQ=DAILY;COUNT=5":                          "Diariamente",
		"RRULE:FREQ=WEEKLY;BYDAY=MO,WE":               "Semanalmente",
		"FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR":            "Cada día laborable (de lunes a viernes)",
		"FREQ=MONTHLY":                                "Mensualmente",
		"FREQ=YEARLY;UNTIL=20301231T235959Z":          "Anualmente",
		"FREQ=WEEKLY;INTERVAL=2":                      "Cada 2 semanas",
		"FREQ=MONTHLY;BYDAY=2MO":                      "Mensualmente · 2.º lunes del mes",
		"FREQ=MONTHLY;BYDAY=2MO,4MO":                  "Se repite con una pauta personalizada",
		"FREQ=HOURLY":                                 "Se repite con una pauta personalizada",
		"FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,TU,WE,TH,FR": "Cada 2 semanas",
	}
	for regla, quiero := range casos {
		if got := p.repeticionDe(con(regla)); got != quiero {
			t.Errorf("%q se lee %q y no %q", regla, got, quiero)
		}
	}

	// El calendario se dice solo cuando hay más de uno.
	o := Ocurrencia{CalendarioID: "suyo"}
	p.Calendarios = []api.Calendar{{ID: "mio", DisplayName: "Personal"}}
	if got := p.nombreCalendarioDe(Ocurrencia{CalendarioID: "mio"}); got != "" {
		t.Errorf("con un solo calendario se dice %q", got)
	}
	p.Compartidos = []api.Calendar{{ID: "suyo", DisplayName: "Equipo"}}
	if got := p.nombreCalendarioDe(o); got != "Equipo" {
		t.Errorf("el evento de «Equipo» dice %q", got)
	}
}

// parrafoCon es el párrafo de ese texto dentro de `raiz`.
func parrafoCon(raiz fyne.CanvasObject, texto string) *ui.Parrafo {
	o := buscarObjeto(raiz, func(o fyne.CanvasObject) bool { pr, ok := o.(*ui.Parrafo); return ok && pr.Texto == texto })
	if o == nil {
		return nil
	}
	return o.(*ui.Parrafo)
}

// glifoDe es el glifo de la línea de ese párrafo: el primer hijo de su `filaGlifo`.
func glifoDe(raiz fyne.CanvasObject, pr *ui.Parrafo) fyne.CanvasObject {
	o := buscarObjeto(raiz, func(o fyne.CanvasObject) bool {
		c, ok := o.(*fyne.Container)
		if !ok || len(c.Objects) != 2 || c.Objects[1] != pr {
			return false
		}
		_, ok = c.Layout.(*filaGlifo)
		return ok
	})
	if o == nil {
		return nil
	}
	return o.(*fyne.Container).Objects[0]
}

func TestLaVistaRapidaDiceSiSeRepiteYDeQueCalendario(t *testing.T) {
	a, w := appConVentana(t, &servicioFalso{})
	p := a.P
	o := ocurrenciaDe(t, a, "e1")
	o.Event.RRule = "FREQ=WEEKLY"
	abs := func(x fyne.CanvasObject) fyne.Position {
		return fyne.CurrentApp().Driver().AbsolutePositionForObject(x)
	}
	comprobar := func(raiz fyne.CanvasObject, donde string) {
		t.Helper()
		cuando, rep, cal := parrafoCon(raiz, p.cuandoDe(o)), parrafoCon(raiz, "Semanalmente"), parrafoCon(raiz, "Personal")
		if cuando == nil || rep == nil || cal == nil {
			t.Fatalf("%s: cuándo %v, «Semanalmente» %v, «Personal» %v", donde, cuando != nil, rep != nil, cal != nil)
		}
		// Los textos empiezan en la misma línea; el glifo, a su izquierda, en la columna
		// del punto.
		if abs(rep).X != abs(cuando).X || abs(cal).X != abs(cuando).X {
			t.Errorf("%s: «cuándo» empieza en %v, la repetición en %v y el calendario en %v",
				donde, abs(cuando).X, abs(rep).X, abs(cal).X)
		}
		if g := glifoDe(raiz, rep); g == nil || !g.Visible() || g.Size().Width < 12 ||
			abs(g).X+g.Size().Width > abs(rep).X || abs(g).X < abs(rep).X-ladoPuntoRapida-espacio2-2 {
			t.Errorf("%s: la repetición no lleva su glifo en la columna del punto", donde)
		}
		if glifoDe(raiz, cal) == nil {
			t.Errorf("%s: el calendario no lleva su glifo", donde)
		}
	}

	ancla := container.NewWithoutLayout()
	ancla.Move(fyne.NewPos(700, 200))
	ancla.Resize(fyne.NewSize(140, 18))
	a.raiz.Add(container.NewWithoutLayout(ancla))
	a.abrirVistaRapida(o, ancla)
	if a.vista == nil {
		t.Fatal("no se abrió la vista rápida")
	}
	comprobar(a.vista, "panel")
	guardar(t, w.Canvas().Capture(), "vista-rapida-repeticion")

	// En la hoja del teléfono, lo mismo.
	w.Resize(fyne.NewSize(390, 844))
	a.abrirVistaRapida(o, ancla)
	capas := w.Canvas().Overlays().List()
	if len(capas) == 0 {
		t.Fatal("no se abrió la hoja")
	}
	comprobar(capas[len(capas)-1], "hoja")
	guardar(t, w.Canvas().Capture(), "hoja-rapida-repeticion")

	// Sin regla, ni línea de repetición.
	o.Event.RRule = ""
	w.Resize(fyne.NewSize(ventana, altoUtil))
	a.abrirVistaRapida(o, ancla)
	if a.vista == nil || parrafoCon(a.vista, "Semanalmente") != nil {
		t.Error("un evento suelto dice que se repite")
	}
}
