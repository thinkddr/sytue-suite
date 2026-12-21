// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLaBarraDelTelefonoDiceElMismoNombre: paridad con AppShell.tsx de la web
// (`titulo={title && (!secondaryPanel || detailOpen) ? title : undefined}`): en la lista
// del teléfono la barra móvil no repite el título porque la cabecera de la lista ya dice
// «Contactos»; al abrir la ficha, la barra muestra «Contactos» (y nunca «Contacts»).
func TestLaBarraDelTelefonoDiceElMismoNombre(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	muestra := pantallaDeMuestra(t)
	s := &servicioFalso{contactos: muestra.Contactos}
	a := appDePrueba(t, s)
	a.Cargar()
	s.correrCola()
	var w fyne.Window
	for _, x := range fyne.CurrentApp().Driver().AllWindows() {
		if x.Canvas() == a.lienzo() {
			w = x
		}
	}
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	suite, parar := ui.BarraSuiteDePrueba(tr, iconos.Contacts)
	t.Cleanup(parar)
	w.SetContent(suite.Montar(w.Content()))
	w.Resize(fyne.NewSize(390, 844))
	a.repintar()

	nombre := a.Pantalla.t("list.title", nil)
	if nombre == iconos.Contacts.NombreCorto() {
		t.Fatalf("el catálogo de prueba no traduce el nombre (%q): el test no vigila nada", nombre)
	}
	if barra := textosEnLaBarra(w); !barra[nombre] || barra[iconos.Contacts.NombreCorto()] {
		t.Errorf("en la lista la cabecera limpia móvil dice %v; tocaba «%s»", barra, nombre)
	}
	a.Pantalla.AlElegirContacto(a.Pantalla.Contactos[0])
	a.repintar()
	if barra := textosEnLaBarra(w); !barra[nombre] || barra[iconos.Contacts.NombreCorto()] {
		t.Errorf("en la ficha la barra dice %v; tocaba «%s»", barra, nombre)
	}
}

// textosEnLaBarra son los textos que se ven en la franja de arriba, la cabecera limpia móvil.
func textosEnLaBarra(w fyne.Window) map[string]bool {
	out := map[string]bool{}
	d := fyne.CurrentApp().Driver()
	var ir func(o fyne.CanvasObject)
	ir = func(o fyne.CanvasObject) {
		if o == nil || !o.Visible() {
			return
		}
		if x, ok := o.(*canvas.Text); ok && x.Text != "" {
			y := d.AbsolutePositionForObject(x).Y
			if y >= 0 && y < ui.AltoBarraMovilCircular {
				out[x.Text] = true
			}
		}
		switch x := o.(type) {
		case *fyne.Container:
			for _, h := range x.Objects {
				ir(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(x).Objects() {
				ir(h)
			}
		}
	}
	ir(w.Canvas().Content())
	return out
}
