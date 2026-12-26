// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

const informeDePrueba = "panic: sytue: caída de prueba\n\ngoroutine 7 [running]:\nmain.cargar()"

func traductorFallo(t *testing.T) *i18n.Translator {
	t.Helper()
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// Sin caída la vez anterior, el contenido se monta tal cual: ni franja ni contenedor.
func TestSinFalloAnteriorNoHayFranja(t *testing.T) {
	contenido := canvas.NewRectangle(nil)
	if got := conFalloAnterior(traductorFallo(t), "Sytue Drive", "", func() { t.Fatal("olvidar sin informe") }, contenido); got != contenido {
		t.Fatalf("sin informe el contenido viene envuelto: %T", got)
	}
}

// La app que se cayó lo dice al abrir, encima del contenido y con su nombre, con el
// glifo de aviso (no el candado de solo lectura) y con las dos salidas.
func TestTrasUnaCaidaLaFranjaLoDiceYOfreceElInforme(t *testing.T) {
	contenido := canvas.NewRectangle(nil)
	montado := conFalloAnterior(traductorFallo(t), "Sytue Drive", informeDePrueba, func() {}, contenido)
	caja, ok := montado.(*fyne.Container)
	if !ok {
		t.Fatalf("con informe no hay franja: %T", montado)
	}
	var f *FranjaSoloLectura
	for _, o := range caja.Objects {
		if franja, ok := o.(*FranjaSoloLectura); ok {
			f = franja
		}
	}
	if f == nil {
		t.Fatal("la caja no lleva la franja")
	}
	if f.Texto != "La última vez, Sytue Drive se cerró por un fallo." {
		t.Errorf("la franja dice %q", f.Texto)
	}
	if f.glifoDe() != iconos.Aviso {
		t.Error("la franja del fallo lleva el candado de solo lectura")
	}
	if f.Accion == nil || f.Accion.Texto != "Copiar el informe" || f.Secundaria == nil || f.Secundaria.Texto != "Cerrar" {
		t.Fatalf("botones: %+v %+v", f.Accion, f.Secundaria)
	}
	w := test.NewTempWindow(t, montado)
	w.Resize(fyne.NewSize(800, 400))
	if f.Position().Y != 0 || contenido.Position().Y != f.Size().Height {
		t.Errorf("la franja está en %v y mide %v: el contenido, en %v, no empieza justo debajo", f.Position().Y, f.Size().Height, contenido.Position().Y)
	}
}

// «Copiar el informe» lo deja en el portapapeles ENTERO, lo borra del disco y dice
// «Copiado». «Cerrar» lo borra y se va, y el contenido recupera su sitio.
func TestCopiarOCerrarElInformeLoOlvida(t *testing.T) {
	tr := traductorFallo(t)
	olvidado := 0
	contenido := canvas.NewRectangle(nil)
	montado := conFalloAnterior(tr, "Sytue Drive", informeDePrueba, func() { olvidado++ }, contenido)
	w := test.NewTempWindow(t, montado)
	w.Resize(fyne.NewSize(800, 400))
	f := montado.(*fyne.Container).Objects[0].(*FranjaSoloLectura)

	test.Tap(f.Accion)
	if got := fyne.CurrentApp().Clipboard().Content(); got != informeDePrueba {
		t.Fatalf("en el portapapeles hay %q", got)
	}
	if olvidado != 1 || f.Nota != "Copiado" {
		t.Fatalf("tras copiar: olvidado %d, nota %q", olvidado, f.Nota)
	}

	montado = conFalloAnterior(tr, "Sytue Drive", informeDePrueba, func() { olvidado++ }, contenido)
	w.SetContent(montado)
	w.Resize(fyne.NewSize(800, 400))
	f = montado.(*fyne.Container).Objects[0].(*FranjaSoloLectura)
	arriba := contenido.Position().Y
	test.Tap(f.Secundaria)
	if olvidado != 2 || f.Visible() {
		t.Fatalf("tras cerrar: olvidado %d, visible %v", olvidado, f.Visible())
	}
	if contenido.Position().Y >= arriba {
		t.Errorf("cerrada la franja, el contenido sigue en %v (antes %v)", contenido.Position().Y, arriba)
	}
}
