// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

const (
	tituloCorto = "Demo"
	tituloLargo = "Formación interna: cómo usar el nuevo sistema de gestión documental de la organización"
)

// TestElAutorVaPegadoAlTituloDeLaTarjeta: bajo el título va su autor, a `gap-1`, tenga
// el título uno o dos renglones (`flex flex-col gap-1` de VideoCard.tsx).
//
// VISTO EN ROJO con el alto del título fijo en dos renglones: bajo «Demo» quedaba un
// renglón en blanco y el autor salía un renglón más abajo, a la altura del de un título largo.
func TestElAutorVaPegadoAlTituloDeLaTarjeta(t *testing.T) {
	v := vistaDePrueba(t, tema.Claro)
	const ancho = 320
	renglon := escalonTituloTarjeta().Linea
	autorEn := func(titulo string) (y, altoTitulo float32) {
		vid := misVideos()[0]
		vid.Title = titulo
		r := test.WidgetRenderer(NuevaTarjeta(v, vid, false, nil)).(*tarjetaRenderer)
		r.Layout(fyne.NewSize(ancho, AltoTarjeta(ancho)))
		return r.autor.Position().Y, r.titulo.Size().Height
	}
	corto, altoCorto := autorEn(tituloCorto)
	largo, altoLargo := autorEn(tituloLargo)
	if altoCorto != renglon || altoLargo != 2*renglon {
		t.Fatalf("el título corto mide %v y el largo %v; tocaban %v y %v", altoCorto, altoLargo, renglon, 2*renglon)
	}
	if got := largo - corto; got < renglon-0.01 || got > renglon+0.01 {
		t.Errorf("el autor de un título de un renglón va %v px por encima del de uno de dos; tocaba un renglón (%v)", got, renglon)
	}
}

// TestLasFilasDeLaRejillaMidenLoDeSuTarjetaMasAlta: como las filas de `grid`, con
// `gap-y-6` entre ellas. En una columna (el teléfono) cada tarjeta mide lo suyo; en dos,
// la corta crece hasta la de al lado.
//
// VISTO EN ROJO con todas las filas al tope de dos renglones: en el teléfono la tarjeta
// de «Demo» medía un renglón de más, en blanco, antes de la siguiente.
func TestLasFilasDeLaRejillaMidenLoDeSuTarjetaMasAlta(t *testing.T) {
	corta, larga := misVideos()[0], misVideos()[0]
	corta.Title, larga.Title = tituloCorto, tituloLargo
	for _, c := range []struct {
		ventana, ancho float32
		cols           int
	}{{390, 358, 1}, {700, 652, 2}} {
		v := vistaDePrueba(t, tema.Claro)
		v.Ventana = c.ventana
		caja := Tarjetas(v, []api.CastVideo{corta, larga, corta}, false, nil)
		r := caja.Layout.(*rejilla)
		if r.cols != c.cols {
			t.Fatalf("a %v salen %d columnas y tocaban %d", c.ventana, r.cols, c.cols)
		}
		col := r.columna(c.ancho)
		caja.Resize(fyne.NewSize(c.ancho, ui.AltoA(caja, c.ancho)))
		una, dos := altoTarjetaCon(col, 1), altoTarjetaCon(col, 2)
		objs := caja.Objects
		switch c.cols {
		case 1:
			// Tres filas: corta, larga, corta.
			for i, quiero := range []float32{una, dos, una} {
				if got := objs[i].Size().Height; got != quiero {
					t.Errorf("a %v la tarjeta %d mide %v y tocaba %v", c.ventana, i, got, quiero)
				}
			}
			if got, quiero := objs[1].Position().Y, una+HuecoFilasRejilla; got != quiero {
				t.Errorf("a %v la segunda tarjeta empieza en %v y tocaba %v", c.ventana, got, quiero)
			}
			if got, quiero := ui.AltoA(caja, c.ancho), 2*una+dos+2*HuecoFilasRejilla; got != quiero {
				t.Errorf("a %v la rejilla mide %v y tocaba %v", c.ventana, got, quiero)
			}
		case 2:
			// La corta comparte fila con la larga y crece hasta ella; la tercera, sola.
			if objs[0].Size().Height != dos || objs[1].Size().Height != dos {
				t.Errorf("a %v la primera fila mide %v y %v; tocaba %v las dos", c.ventana, objs[0].Size().Height, objs[1].Size().Height, dos)
			}
			if got, quiero := objs[2].Position().Y, dos+HuecoFilasRejilla; got != quiero {
				t.Errorf("a %v la segunda fila empieza en %v y tocaba %v", c.ventana, got, quiero)
			}
			if got := objs[2].Size().Height; got != una {
				t.Errorf("a %v la tarjeta sola mide %v y tocaba %v", c.ventana, got, una)
			}
		}
	}
}

// TestCadaEstadoLlevaSuIlustracion: «Todavía no hay vídeos» lleva el `spotUpload` y un
// fallo el `errorRetry` con el tono de error; sin conexión y sin permiso se quedan en su
// glifo, que ya no es la cámara.
//
// VISTO EN ROJO: los cuatro salían con el glifo de la cámara a 40, también el fallo.
func TestCadaEstadoLlevaSuIlustracion(t *testing.T) {
	v := vistaDePrueba(t, tema.Claro)
	v.Estado = Vacia
	var vacio *ui.Vacio
	var buscar func(o fyne.CanvasObject)
	buscar = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Vacio:
			vacio = x
		case *fyne.Container:
			for _, h := range x.Objects {
				buscar(h)
			}
		}
	}
	buscar(PantallaInicio(v, Inicio{}))
	if vacio == nil {
		t.Fatal("el inicio vacío no pinta su estado vacío")
	}
	if vacio.Glifo != nil || vacio.Ilustracion == nil {
		t.Fatalf("el inicio vacío lleva glifo=%v e ilustración=%v; tocaba la ilustración", vacio.Glifo != nil, vacio.Ilustracion != nil)
	}

	v.Estado = Error
	fallo, es := CuerpoDeEstado(v, nil).(*ui.Vacio)
	if !es || fallo.Tono != ui.VacioError || fallo.Ilustracion == nil || fallo.Glifo != nil {
		t.Errorf("el fallo no es el estado de error con su ilustración: %+v", fallo)
	}
	for _, estado := range []Estado{SinConexion, SinPermiso} {
		v.Estado = estado
		e, es := CuerpoDeEstado(v, nil).(*ui.Vacio)
		if !es || e.Glifo == nil || e.Tono == ui.VacioError {
			t.Errorf("el estado %v no lleva su glifo en tono neutro", estado)
		}
	}
}
