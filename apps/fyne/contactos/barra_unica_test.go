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
	a, w := contactsEnElTelefono(t)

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

// TestElMenuDeLaListaVaEnLaFilaDelBuscador: en el teléfono la lista empieza por el buscador
// con el «…» al lado, no por una cabecera sin título solo para él.
//
// ROJO DEDUCIDO con la cabecera de antes: 64 px de franja con un «…» a la derecha.
func TestElMenuDeLaListaVaEnLaFilaDelBuscador(t *testing.T) {
	a, w := contactsEnElTelefono(t)
	p := a.Pantalla
	if c := todosLos[*ui.CabeceraApp](p.lista()); len(c) != 0 {
		t.Errorf("la lista del teléfono lleva %d cabeceras y su título ya lo dice la barra", len(c))
	}
	a.repintar() // `lista()` ha descolgado el buscador, que es siempre el mismo
	var mas *ui.Boton
	for _, b := range todosLos[*ui.Boton](w.Content()) {
		if b.Rotulo == p.t("list.moreActions", nil) {
			mas = b
		}
	}
	if mas == nil {
		t.Fatal("la lista del teléfono no lleva el «…»")
	}
	d := fyne.CurrentApp().Driver()
	campo, menu := d.AbsolutePositionForObject(p.buscadorVivo()), d.AbsolutePositionForObject(mas)
	if campo.X != margenFila(true) || menu.X != campo.X+p.buscador.Size().Width+HuecoBuscador {
		t.Errorf("el buscador va en %v con %v de ancho y el «…» en %v", campo, p.buscador.Size().Width, menu)
	}
	if fin := menu.X + mas.Size().Width; fin != 390-margenFila(true) {
		t.Errorf("el «…» acaba en %v", fin)
	}
	if menu.Y != campo.Y || mas.Size().Height != ui.SueloTactilBarra {
		t.Errorf("el «…» va en %v y mide %v; el buscador, en %v", menu, mas.Size(), campo)
	}
}

// contactsEnElTelefono es la app cargada en una ventana de 390 bajo la barra de la suite.
func contactsEnElTelefono(t *testing.T) (*App, fyne.Window) {
	t.Helper()
	t.Cleanup(ui.TactilDePrueba(true))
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
	return a, w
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
