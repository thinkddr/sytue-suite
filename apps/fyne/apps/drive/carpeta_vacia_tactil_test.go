// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// En Android a 720×1280 (escala 2), la carpeta empieza en y=620 y el
// área segura termina en y=1232. Los botones llegaban hasta y=1272.
func TestCarpetaVaciaTactilRespetaGestosYBotonFlotante(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	tr, err := i18n.New("en", i18n.Common(), catalogos.Drive())
	if err != nil {
		t.Fatal(err)
	}
	e := NuevoExplorador(tr)
	e.Fase = Vacia
	var subidas, carpetas int
	e.AlSubir = func() { subidas++ }
	e.AlNuevaCarpeta = func() { carpetas++ }
	cuerpo := e.vacio(tema.Claro)
	w := test.NewTempWindow(t, cuerpo)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, 306))
	var x *ui.Vacio
	var scroll *container.Scroll
	recorrer(cuerpo, func(o fyne.CanvasObject) {
		switch v := o.(type) {
		case *ui.Vacio:
			x = v
		case *container.Scroll:
			scroll = v
		}
	})
	if x == nil || x.Accion == nil || x.AccionSecundaria == nil || scroll == nil {
		t.Fatal("la carpeta vacía necesita dos acciones y desplazamiento en pantallas bajas")
	}
	comprobar := func(o fyne.CanvasObject) {
		t.Helper()
		objetoDentroDeDrive(t, o, scroll)
		fin := fyne.CurrentApp().Driver().AbsolutePositionForObject(o).Y + o.Size().Height
		if o.Size().Height < 44 || fin > cuerpo.Size().Height-ui.ReservaFlotante+1 {
			t.Fatalf("acción de %v hasta y=%v en %v, debe quedar sobre el «+»", o.Size(), fin, cuerpo.Size())
		}
	}
	for _, accion := range []fyne.CanvasObject{x.Accion, x.AccionSecundaria} {
		comprobar(accion)
		test.Tap(accion.(fyne.Tappable))
	}
	if subidas != 1 || carpetas != 1 {
		t.Fatalf("se activaron %d subidas y %d carpetas", subidas, carpetas)
	}

	// Una traducción larga o una ventana estrecha necesita dos filas y
	// desplazamiento. Al volver a tener altura se recupera el dibujo.
	w.Resize(fyne.NewSize(240, 190))
	scroll.ScrollToBottom()
	if scroll.Offset.Y <= 0 || x.AccionSecundaria.Position().Y <= x.Accion.Position().Y {
		t.Fatal("las acciones no pasan a dos filas desplazables")
	}
	comprobar(x.AccionSecundaria)
	w.Resize(fyne.NewSize(360, 580))
	if !x.Ilustracion.Visible() {
		t.Fatal("al recuperar espacio sigue faltando la ilustración")
	}
	comprobar(x.Accion)
	comprobar(x.AccionSecundaria)
}
