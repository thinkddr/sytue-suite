// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// piezaQue devuelve la primera pieza del árbol que cumple `es`, o nil.
func piezaQue(o fyne.CanvasObject, es func(fyne.CanvasObject) bool) fyne.CanvasObject {
	if o == nil || es(o) {
		return o
	}
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(x).Objects()
	}
	for _, h := range hijos {
		if p := piezaQue(h, es); p != nil {
			return p
		}
	}
	return nil
}

// TestLaHojaDelDockSeCierraConSuAspaYSeVuelveAAbrir: la ✕ deja el dock como sin hoja, el
// siguiente toque la abre otra vez, y la hoja no mide más de lo que pide su contenido.
//
// EN ROJO (deducido leyendo, sin ejecutar) con `CerrarHoja` escondiendo el flotante y nada
// más —el botón seguía encendido y el toque siguiente no abría nada— y con el alto fijo en
// el 52 % de la pantalla.
func TestLaHojaDelDockSeCierraConSuAspaYSeVuelveAAbrir(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	ctx := &Contexto{
		Tipo: Documento, Titulo: "Acta", Estado: Listo, Zoom: 100,
		T: traductorMovilDePrueba(t), Lienzo: &lienzoDePrueba{},
	}
	m := NuevoMarco(ctx, Genericas(), func() {})
	w := test.NewTempWindow(t, m.Montado())
	w.Resize(fyne.NewSize(360, 740))
	d := m.dock

	test.Tap(d.btnInsertar)
	hoja, _ := piezaQue(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) bool {
		c, ok := o.(*fyne.Container)
		if !ok {
			return false
		}
		_, ok = c.Layout.(*layoutHojaMovil)
		return ok
	}).(*fyne.Container)
	if hoja == nil {
		t.Fatal("tocar «+» no abre la hoja de insertar")
	}
	l := hoja.Layout.(*layoutHojaMovil)
	if tam, pide := hoja.Size(), l.altoCon(hoja.Size().Width); tam.Height > pide+0.5 {
		t.Errorf("la hoja mide %v de alto y su contenido pide %v", tam.Height, pide)
	}
	test.Tap(l.cerrar.(fyne.Tappable))
	if d.hojaAbierta != "" || d.flAbierto != nil {
		t.Errorf("tras la ✕ el dock cree abierta la hoja %q", d.hojaAbierta)
	}
	test.Tap(d.btnInsertar)
	if d.hojaAbierta != "insertar" || w.Canvas().Overlays().Top() == nil {
		t.Error("tras cerrarla con la ✕, el toque siguiente no la abre")
	}
}

// TestLasPiezasDeLaHojaMovilNoDejanHuecosNiCortanElRotulo: doce muestras son dos filas a lo
// ancho de un teléfono, y un rótulo largo sale entero en sus dos líneas.
//
// EN ROJO (deducido leyendo, sin ejecutar) con la rejilla por puntero, que contaba doce
// filas, y con el rótulo en una línea: «Insertar columna a la…» salía dos veces igual.
func TestLasPiezasDeLaHojaMovilNoDejanHuecosNiCortanElRotulo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	test.NewTempApp(t)
	muestras := make([]fyne.CanvasObject, 12)
	for i := range muestras {
		b := NuevoBotonFichaMovil(iconos.EdRect, "x", false, nil)
		b.SoloIcono = true
		muestras[i] = b
	}
	lado := muestras[0].MinSize().Height
	if alto := ui.AltoA(RejillaMovilAuto(lado, muestras...), 7*lado+6*tema.Espacio(2)); alto > 2*lado+tema.Espacio(2)+0.5 {
		t.Errorf("doce muestras en siete columnas miden %v", alto)
	}
	const rotulo = "Insertar columna a la izquierda"
	b := NuevoBotonFichaMovil(iconos.EdNinguno, rotulo, false, nil)
	r := test.WidgetRenderer(b).(*fichaMovilRenderer)
	b.Resize(fyne.NewSize(ui.Medir(rotulo, tema.TextoXS, ui.Medio).Width, lado))
	if !r.texto2.Visible() || r.texto.Text+" "+r.texto2.Text != rotulo {
		t.Errorf("la ficha escribe %q y %q", r.texto.Text, r.texto2.Text)
	}
}

// TestElCromoDeDocumentoLlegaA44ConElDedo: el título de la cabecera, los botones pequeños de
// los paneles y la vuelta de la papelera. Con el ratón, los dos primeros siguen en `h-7`.
//
// EN ROJO (deducido leyendo, sin ejecutar) sin `Tactil` en el campo del título, sin el suelo
// en `BotonPequeno` y con la vuelta colocada a la medida de su letra.
func TestElCromoDeDocumentoLlegaA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	medir := func() (titulo, boton float32) {
		c := NuevaCabecera(&Contexto{Tipo: Documento, Titulo: "Acta", Estado: Listo, T: traductorMovilDePrueba(t)}, nil)
		return c.titulo.MinSize().Height, NuevoBotonPequeno("Todos", nil).MinSize().Height
	}
	if titulo, boton := medir(); titulo != tema.Espacio(7) || boton != tema.Espacio(7) {
		t.Errorf("con el ratón, el título mide %v y el botón %v", titulo, boton)
	}
	defer ui.TactilDePrueba(true)()
	if titulo, boton := medir(); titulo < ui.SueloTactilBarra || boton < ui.SueloTactilBarra {
		t.Errorf("con el dedo, el título mide %v y el botón %v", titulo, boton)
	}
	x := NuevaPapeleraDocs(Hoja, traductorMovilDePrueba(t), "es", nil)
	x.Estado = Vacio
	x.Repintar()
	w := test.NewTempWindow(t, x.Objeto())
	w.Resize(fyne.NewSize(360, 740))
	volver := piezaQue(x.Objeto(), func(o fyne.CanvasObject) bool { _, ok := o.(*ui.Enlace); return ok })
	if volver == nil {
		t.Fatal("la papelera no tiene vuelta")
	}
	if h := volver.Size().Height; h < ui.SueloTactilBarra {
		t.Errorf("la vuelta mide %v de alto", h)
	}
}
