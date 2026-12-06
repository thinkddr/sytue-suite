// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): el menú «⋮» de cada calendario ofrece «Mostrar solo este
// calendario» y, si falta alguno, «Mostrar todos los calendarios», como la web
// (`components/VerCalendarios.test.tsx`). Con seis calendarios, aislar uno eran cinco
// casillas que desmarcar y luego otras cinco que volver a marcar.

// pulsarEnMenu pulsa el elemento del menú desplegado que lleva ese texto.
func pulsarEnMenu(t *testing.T, c fyne.Canvas, texto string) {
	t.Helper()
	var hallado *ui.ElementoMenu
	enCapas(c, func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.ElementoMenu); ok && e.Texto == texto {
			hallado = e
		}
	})
	if hallado == nil {
		t.Fatalf("el menú no tiene «%s»: %q", texto, elementosMenu(c))
	}
	hallado.Tapped(nil)
}

func TestMostrarSoloUnCalendarioOTodos(t *testing.T) {
	a, w := appConVentana(t, &servicioFalso{})
	// Las preferencias de la app de pruebas ya abierta: otra `test.NewApp` dejaría la
	// ventana sin su driver y el menú no tendría dónde abrirse.
	a.Almacen = sesion.NuevoPorPersona(fyne.CurrentApp().Preferences(), func() sesion.Alcance { return sesion.Alcance{Sujeto: "mostrar-solo"} })
	p := a.P
	solo, todos := p.t("nav.showOnly", nil), p.t("nav.showAll", nil)
	mio := api.Calendar{ID: "mio", DisplayName: "Personal"}

	// Con los dos a la vista: solo «Mostrar solo este», con su separador.
	a.menuCalendario(mio, a.raiz)
	if got := elementosMenu(w.Canvas()); len(got) < 2 || got[0] != solo || got[1] != "—" {
		t.Fatalf("con todo a la vista el menú empieza por %q", got)
	}
	pulsarEnMenu(t, w.Canvas(), solo)
	if !p.visible("mio") || p.visible("suyo") {
		t.Errorf("tras «solo este»: visibles %v; el compartido tenía que apagarse", p.Visibles)
	}
	// Con SYTUE_CAPTURAS, el menú que sale entonces, junto a su fila del lateral ya
	// filtrado.
	if fila, _ := buscarObjeto(w.Content(), func(o fyne.CanvasObject) bool {
		f, ok := o.(*FilaCalendario)
		return ok && f.Nombre == "Personal"
	}).(*FilaCalendario); fila != nil {
		a.menuCalendario(mio, fila)
		guardar(t, w.Canvas().Capture(), "menu-solo-este")
		ui.Descartar(w.Canvas())
	}
	if got := a.Almacen.Leer(ClaveOcultos); got != `["suyo"]` {
		t.Errorf("no se recuerda lo apagado: %q", got)
	}

	// Ya es el único: solo «Mostrar todos», que los vuelve a encender.
	ui.Descartar(w.Canvas())
	a.menuCalendario(mio, a.raiz)
	if got := elementosMenu(w.Canvas()); got[0] != todos || got[1] != "—" {
		t.Fatalf("con «Personal» solo, el menú empieza por %q", got)
	}
	pulsarEnMenu(t, w.Canvas(), todos)
	if !p.visible("mio") || !p.visible("suyo") || a.Almacen.Leer(ClaveOcultos) != "" {
		t.Errorf("tras «todos»: visibles %v, ocultos %q", p.Visibles, a.Almacen.Leer(ClaveOcultos))
	}

	// Apagado a mano, su menú ofrece las dos, y «solo este» lo enciende a él solo.
	ui.Descartar(w.Canvas())
	p.AlConmutarCalendario("mio")
	a.menuCalendario(mio, a.raiz)
	if got := elementosMenu(w.Canvas()); got[0] != solo || got[1] != todos || got[2] != "—" {
		t.Errorf("con «Personal» apagado, su menú empieza por %q", got)
	}
	pulsarEnMenu(t, w.Canvas(), solo)
	if !p.visible("mio") || p.visible("suyo") {
		t.Errorf("«solo este» sobre un calendario apagado deja visibles %v", p.Visibles)
	}
}
