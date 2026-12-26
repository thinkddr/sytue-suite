// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): «Copiar detalles» en la vista rápida deja el evento en el
// portapapeles en texto plano —título, cuándo, repetición, lugar, videollamada y, tras una
// línea en blanco, la descripción—, como la web (`components/EventPopover.copiar.test.tsx`).
// Para pasarle a alguien «cuándo y dónde» había que copiar cada línea a mano desde el
// formulario.

func TestElTextoDeLosDetallesLlevaLoQueTieneElEvento(t *testing.T) {
	p := &Pantalla{T: traductor(t), Zona: time.UTC}
	o := conHoras("u", time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC), time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC),
		func(e *api.Event) {
			e.Summary, e.Location, e.ConferenceURL = "Reunión de producto", " Sala Azul, planta 2 ", "https://meet.sytue.eu/producto"
			e.Description, e.RRule = "Orden del día:\n1. Hoja de ruta", "FREQ=WEEKLY"
		})
	cuando := p.cuandoDe(o)
	if !strings.Contains(cuando, "18 de noviembre") {
		t.Fatalf("el «cuándo» es %q", cuando)
	}
	quiero := strings.Join([]string{
		"Reunión de producto", cuando, "Semanalmente", "Sala Azul, planta 2", "https://meet.sytue.eu/producto",
		"", "Orden del día:", "1. Hoja de ruta",
	}, "\n")
	if got := p.textoDetalles(o); got != quiero {
		t.Errorf("el texto es\n%s\n\ny tocaba\n%s", got, quiero)
	}
	// Sin lugar, ni videollamada, ni descripción, ni regla: sin líneas vacías.
	o.Event = api.Event{}
	if got := strings.Split(p.textoDetalles(o), "\n"); len(got) != 2 || got[0] != "(sin título)" {
		t.Errorf("el evento pelado da %q", got)
	}
}

// botonRotulado es el botón de solo icono con ese rótulo accesible.
func botonRotulado(raiz fyne.CanvasObject, rotulo string) *ui.Boton {
	o := buscarObjeto(raiz, func(o fyne.CanvasObject) bool { b, ok := o.(*ui.Boton); return ok && b.Rotulo == rotulo })
	if o == nil {
		return nil
	}
	return o.(*ui.Boton)
}

// TestCompartirLosDetallesSoloDondeHayMenu: «Compartir…» sale en la vista rápida y en la hoja
// donde el sistema tiene ese menú, y en ningún otro sitio.
func TestCompartirLosDetallesSoloDondeHayMenu(t *testing.T) {
	a, w := appConVentana(t, &servicioFalso{})
	o := ocurrenciaDe(t, a, "e1")
	ancla := container.NewWithoutLayout()
	a.raiz.Add(container.NewWithoutLayout(ancla))
	hay := ui.PuedeCompartir
	t.Cleanup(func() { ui.PuedeCompartir = hay })
	for _, si := range []bool{false, true} {
		ui.PuedeCompartir = func() bool { return si }
		for _, ancho := range []float32{1280, 390} {
			w.Resize(fyne.NewSize(ancho, 844))
			a.abrirVistaRapida(o, ancla)
			capas := w.Canvas().Overlays().List()
			if len(capas) == 0 {
				t.Fatalf("a %v no se abre nada", ancho)
			}
			if b := buscarBoton(capas[len(capas)-1], a.P.t("shell.os.share", nil)); (b != nil) != si {
				t.Errorf("con menú=%v, a %v «Compartir…» sale %v", si, ancho, b != nil)
			}
		}
	}
}

func TestCopiarLosDetallesDesdeLaVistaRapida(t *testing.T) {
	a, w := appConVentana(t, &servicioFalso{})
	o := ocurrenciaDe(t, a, "e1")
	o.Event.Location = "Sala Azul"
	portapapeles := fyne.CurrentApp().Clipboard()
	portapapeles.SetContent("")
	ancla := container.NewWithoutLayout()
	ancla.Move(fyne.NewPos(700, 200))
	ancla.Resize(fyne.NewSize(140, 18))
	a.raiz.Add(container.NewWithoutLayout(ancla))
	a.abrirVistaRapida(o, ancla)
	if a.vista == nil {
		t.Fatal("no se abrió la vista rápida")
	}

	// El icono va a la izquierda del aspa, con el `gap-2`, y el título no se le mete debajo.
	copiar, aspa := botonRotulado(a.vista, "Copiar detalles"), botonRotulado(a.vista, "Cerrar")
	if copiar == nil || aspa == nil {
		t.Fatalf("la cabecera no tiene «Copiar detalles» (%v) o el aspa (%v)", copiar != nil, aspa != nil)
	}
	if copiar.Position().Y != aspa.Position().Y || copiar.Position().X+copiar.Size().Width+espacio2 != aspa.Position().X {
		t.Errorf("«Copiar detalles» está en %v (%v) y el aspa en %v", copiar.Position(), copiar.Size(), aspa.Position())
	}
	if titulo := parrafoCon(a.vista, "Comité"); titulo == nil || titulo.Position().X+titulo.Size().Width > copiar.Position().X-espacio2 {
		t.Error("el título se mete debajo de «Copiar detalles»")
	}
	guardar(t, w.Canvas().Capture(), "vista-rapida-copiar")

	copiar.Tapped(nil)
	if got := portapapeles.Content(); got != a.P.textoDetalles(o) || !strings.Contains(got, "Sala Azul") {
		t.Errorf("el portapapeles tiene %q", got)
	}
	if av := a.avisos.Avisos(); len(av) != 1 || av[0].Titulo != "Detalles copiados" {
		t.Errorf("tras copiar hay %d avisos", len(av))
	}
	if a.vista == nil || len(w.Canvas().Overlays().List()) == 0 {
		t.Error("copiar cerró la vista rápida")
	}

	// En la hoja del teléfono, solo «Copiar detalles» queda al final del cuerpo, y
	// «Descargar .ics» y «Eliminar» van en el pie; todos caben en 390 px.
	portapapeles.SetContent("")
	w.Resize(fyne.NewSize(390, 844))
	a.abrirVistaRapida(o, ancla)
	capas := w.Canvas().Overlays().List()
	if len(capas) == 0 {
		t.Fatal("no se abrió la hoja")
	}
	hoja := capas[len(capas)-1]
	b := buscarBoton(hoja, "Copiar detalles")
	if b == nil {
		t.Fatal("la hoja no tiene «Copiar detalles»")
	}
	for _, rotulo := range []string{"Copiar detalles", "Descargar .ics", "Eliminar"} {
		x := buscarBoton(hoja, rotulo)
		if x == nil {
			t.Fatalf("la hoja no tiene «%s»", rotulo)
		}
		if fin := fyne.CurrentApp().Driver().AbsolutePositionForObject(x).X + x.Size().Width; fin > 390 {
			t.Errorf("«%s» acaba en %v: se sale de la hoja", rotulo, fin)
		}
	}
	yCopiar := fyne.CurrentApp().Driver().AbsolutePositionForObject(b).Y
	for _, rotulo := range []string{"Descargar .ics", "Eliminar"} {
		x := buscarBoton(hoja, rotulo)
		if fyne.CurrentApp().Driver().AbsolutePositionForObject(x).Y <= yCopiar {
			t.Errorf("«%s» debería ir en el pie debajo de «Copiar detalles»", rotulo)
		}
	}
	guardar(t, w.Canvas().Capture(), "hoja-rapida-copiar")
	b.Tapped(nil)
	if portapapeles.Content() != a.P.textoDetalles(o) {
		t.Errorf("la hoja copió %q", portapapeles.Content())
	}
	if len(w.Canvas().Overlays().List()) == 0 {
		t.Error("copiar cerró la hoja")
	}
}
