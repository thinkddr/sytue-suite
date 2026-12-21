// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestSubirEsElMasFlotanteEnEscritorio: el «Subir» de Cast es UN control, el «+» flotante
// de abajo a la derecha, tanto en Inicio como en Explorar (Marco.tsx / ExploreApp.tsx).
//
// VISTO EN ROJO con el «Subir» primario de la cabecera de antes y con la capa escondida
// desde 768 o ausente en Explorar.
func TestSubirEsElMasFlotanteEnEscritorio(t *testing.T) {
	a, w := appDePrueba(t, servicioCompleto(), true)
	w.Resize(fyne.NewSize(1280, 800))
	a.Arrancar()
	_ = w.Canvas().Capture()
	rotulo := a.v.Traduce("nav.upload")
	comprobarFab := func(donde string) {
		t.Helper()
		var fab *ui.BotonFlotante
		recorrer(w.Content(), func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ui.BotonFlotante:
				fab = x
			case *ui.Boton:
				if donde == "Inicio" && x.Texto == rotulo && x.Visible() {
					t.Errorf("Inicio sigue con su botón «%s»: crear es el «+» flotante", rotulo)
				}
			}
		})
		if fab == nil || !fab.Visible() || fab.Nombre != rotulo {
			t.Fatalf("en %s a 1280 no está el «+» flotante de «Subir»", donde)
		}
		if pos := fab.Position(); pos.X+fab.Size().Width != 1280-ui.MargenFlotanteEn(1280) {
			t.Errorf("en %s el «+» está en %v y va en la esquina de abajo a la derecha", donde, pos)
		}
	}
	comprobarFab("Inicio")
	a.Ir(RutaExplorar)
	_ = w.Canvas().Capture()
	comprobarFab("Explorar")
}

// TestParidadMovilVisorYVer comprueba el ancho del chat (22rem), el reproductor de borde
// a borde estrictamente < 640px (sin depender de Movil), los mandos en dos filas con sus
// cortes (@sm 384px para PiP, @xs 320px para el tiempo) y los objetivos táctiles de 44px.
func TestParidadMovilVisorYVer(t *testing.T) {
	if AnchoChat != 22*tema.Rem {
		t.Fatalf("AnchoChat = %v, quiero 22rem (%v)", AnchoChat, 22*tema.Rem)
	}
	v := vistaDePrueba(t, tema.Claro)
	v.Ventana, v.Movil = 390, false
	x := NuevoVisor(v)
	x.Mando = &mandoFalso{pos: int64(12 * time.Second), dur: int64(90 * time.Second)}
	x.AlAmpliar, x.AlSilencio = func() {}, func() {}
	x.AlVelocidad = func(fyne.CanvasObject) {}
	x.AlCalidad, x.ConCalidad = func(fyne.CanvasObject) {}, true
	x.AlPiP = func() {}
	x.Rehacer()

	// Borde a borde < 640px aunque Movil sea false.
	vid := servicioCompleto().mios[0]
	pag := PantallaVer(v, Ver{Video: vid, Visor: x.Objeto(), Comentarios: Comentarios{Campo: ui.NuevaEntrada("")}})
	if _, ok := pag.Layout.(*visorArriba); !ok {
		t.Fatalf("a 390px sin Movil el visor debe ir de borde a borde; layout=%T", pag.Layout)
	}
	x.Objeto().Resize(fyne.NewSize(390, x.Objeto().MinSize().Height))
	if x.fondo.CornerRadius != 0 {
		t.Errorf("a 390px el visor debe tener radio 0, tiene %v", x.fondo.CornerRadius)
	}

	// Dos filas: el progreso arriba y los botones debajo; PiP visible a 400px, oculto a 360px;
	// tiempo oculto a 300px; botón «1×» separado del engranaje.
	h := x.altoBarra()
	x.barra.Resize(fyne.NewSize(400, h))
	if x.progreso.Position().Y >= x.boton.Position().Y {
		t.Errorf("el progreso (y=%v) debe ir encima de los botones (y=%v)", x.progreso.Position().Y, x.boton.Position().Y)
	}
	var pip, gear fyne.CanvasObject
	var vel *ui.Boton
	for _, o := range x.barra.Objects {
		switch b := o.(type) {
		case *ui.BotonIcono:
			if b.Icono == iconos.ImagenEnImagen {
				pip = b
			}
			if b.Icono == iconos.Ajustes {
				gear = b
			}
		case *ui.Boton:
			vel = b
		}
	}
	if vel == nil || vel.Texto != "1×" || gear == nil || pip == nil {
		t.Fatalf("faltan mandos separados: vel=%v gear=%v pip=%v", vel, gear, pip)
	}
	if !pip.Visible() || !x.tiempo.Visible() {
		t.Errorf("a 400px PiP (%v) y tiempo (%v) deben verse", pip.Visible(), x.tiempo.Visible())
	}
	x.barra.Resize(fyne.NewSize(360, h))
	if pip.Visible() || !x.tiempo.Visible() {
		t.Errorf("a 360px PiP debe ocultarse (%v) y el tiempo seguir visible (%v)", pip.Visible(), x.tiempo.Visible())
	}
	x.barra.Resize(fyne.NewSize(300, h))
	if x.tiempo.Visible() {
		t.Error("a 300px (< 320px) el tiempo debe ocultarse")
	}

	// Objetivos táctiles de 44px en «Mostrar más», capítulos y diapositivas.
	defer ui.TactilDePrueba(true)()
	vid.Description = strings.Repeat("Descripción larga del vídeo. ", 15) + "\n0:00 Inicio\n1:00 Demo"
	pres := &api.CastPresentacion{Marks: []api.CastMarca{{Index: 0, Title: "Portada", AtMS: 0}}}
	pagTactil := PantallaVer(v, Ver{
		Video: vid, Diapositivas: pres,
		AlAlternarDescripcion: func() {}, AlCapitulo: func(int64) {},
		Comentarios: Comentarios{Campo: ui.NuevaEntrada("")},
	})
	var mas *ui.Enlace
	var filas []*ui.FilaPulsable
	recorrer(pagTactil, func(o fyne.CanvasObject) {
		switch c := o.(type) {
		case *ui.Enlace:
			if c.Texto == v.Traduce("watch.more") {
				mas = c
			}
		case *ui.FilaPulsable:
			filas = append(filas, c)
		}
	})
	if mas == nil || ui.MedidaEnlace(mas).Height < ui.SueloTactilBarra {
		t.Errorf("«Mostrar más» en táctil mide menos de 44px: %v", mas)
	}
	if len(filas) < 3 {
		t.Fatalf("esperaba filas de diapositivas y capítulos, hay %d", len(filas))
	}
	for _, f := range filas {
		if got := ui.MedidaFilaPulsable(f).Height; got < ui.SueloTactilBarra {
			t.Errorf("fila %q mide %v en táctil, mínimo 44", f.AccessibilityLabel(), got)
		}
	}
}

// TestParidadMovilSubir comprueba el dropzone sin título en táctil, la cola apilada
// < 640px y las asas táctiles de reordenación en «Antes de subir».
func TestParidadMovilSubir(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	v := vistaDePrueba(t, tema.Claro)
	v.Ventana = 390
	d := Subir{
		Preparados: []Preparado{
			{Clave: 1, Nombre: "primero.mp4", Tamano: 1024},
			{Clave: 2, Nombre: "segundo.mp4", Tamano: 2048},
		},
		Cola:              []Envio{{Clave: 10, Nombre: "en-cola.mp4", Tamano: 4096, Fase: Procesando, VideoID: "v1", Titulo: ui.NuevaEntrada("")}},
		AlReordenar:       func(int, int) {},
		AlQuitarPreparado: func(int) {},
		AlEditar:          func(string) {},
	}
	p := PantallaSubir(v, d)
	var asas []*ui.AsaArrastre
	var filaC *fyne.Container
	recorrer(p, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *canvas.Text:
			if x.Text == v.Traduce("upload.drop") && x.Visible() {
				t.Error("en táctil el título «upload.drop» del dropzone debe ocultarse")
			}
		case *ui.AsaArrastre:
			asas = append(asas, x)
		case *fyne.Container:
			if _, ok := x.Layout.(*filaCola); ok {
				filaC = x
			}
		}
	})
	if len(asas) != 2 {
		t.Fatalf("esperaba 2 asas de reordenación en «Antes de subir», hay %d", len(asas))
	}
	if filaC == nil || !filaC.Layout.(*filaCola).apilada {
		t.Fatal("a 390px (< 640px) la fila de cola debe ir apilada")
	}
	a, _ := appDePrueba(t, servicioCompleto(), true)
	a.sub.preparados = []Preparado{{Clave: 1, Nombre: "a.mp4"}, {Clave: 2, Nombre: "b.mp4"}}
	a.reordenarPreparado(0, 1)
	if a.sub.preparados[0].Clave != 2 || a.sub.preparados[1].Clave != 1 {
		t.Errorf("reordenarPreparado(0, 1) dejó %+v", a.sub.preparados)
	}
	a.quitarPreparado(2)
	if len(a.sub.preparados) != 1 || a.sub.preparados[0].Clave != 1 {
		t.Errorf("quitarPreparado(2) dejó %+v", a.sub.preparados)
	}
}
