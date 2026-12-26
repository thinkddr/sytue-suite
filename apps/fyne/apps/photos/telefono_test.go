// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Lo que la auditoría estética del 2026-11-24 vio en Photos en el teléfono.

// TestLasPestanasCabenEnElTelefono: las seis pestañas conservan icono y rótulo en todos
// los anchos (Nav.tsx). Por debajo de `sm` (640 px) van dentro de `ui.TiraDeslizable` con
// `Difuminar = "bg"` y suelo táctil de 44 px (`ui.SueloTactil(AltoPestanaNav)`).
func TestLasPestanasCabenEnElTelefono(t *testing.T) {
	v := vistaDePrueba(t, nil)
	for _, ancho := range []float32{390, 1280} {
		v.Ventana = ancho
		nav := Nav(v, SecCompartidos, nil)
		var pestanas []*PestanaNav
		recorrerPestanas(nav, func(p *PestanaNav) {
			pestanas = append(pestanas, p)
		})
		if len(pestanas) != 6 {
			t.Fatalf("a %v la nav tiene %d pestañas", ancho, len(pestanas))
		}
		for _, p := range pestanas {
			if p.SoloIcono || p.AccessibilityLabel() == "" {
				t.Errorf("a %v «%s» (activa %v): debe conservar icono y rótulo (soloIcono=%v)", ancho, p.Rotulo, p.Activa, p.SoloIcono)
			}
		}
		if ancho < ui.CorteSM {
			tira, ok := nav.Objects[0].(*ui.TiraDeslizable)
			if !ok || tira.Difuminar != "bg" {
				t.Fatalf("a %v la nav debe envolver ui.TiraDeslizable con Difuminar=\"bg\", no %T", ancho, nav.Objects[0])
			}
		}
	}
	// En táctil, el alto de cada pestaña cumple el suelo de 44 px.
	restaurar := ui.TactilDePrueba(true)
	v.Ventana = 390
	navTactil := Nav(v, SecFotos, nil)
	recorrerPestanas(navTactil, func(p *PestanaNav) {
		if h := MedidaPestanaNav(p).Height; h < ui.SueloTactilBarra {
			t.Errorf("en táctil «%s» mide %v de alto (< %v)", p.Rotulo, h, ui.SueloTactilBarra)
		}
	})
	restaurar()

	// Solo icono (cuando se pide explícitamente), la pestaña sigue siendo cuadrada con el icono centrado.
	p := NuevaPestanaNav("Favoritas", iconos.Corazon, false, nil)
	p.SoloIcono = true
	w := test.NewTempWindow(t, p)
	w.Resize(MedidaPestanaNav(p))
	r := test.WidgetRenderer(p).(*pestanaNavRenderer)
	if m := MedidaPestanaNav(p); m.Width != 2*RellenoPestana+IconoNav || r.texto.Visible() {
		t.Errorf("solo icono la pestaña mide %v y su rótulo se ve: %v", m, r.texto.Visible())
	}
}

func recorrerPestanas(o fyne.CanvasObject, f func(*PestanaNav)) {
	switch x := o.(type) {
	case *PestanaNav:
		f(x)
	case *fyne.Container:
		for _, h := range x.Objects {
			recorrerPestanas(h, f)
		}
	case fyne.Widget:
		for _, h := range test.WidgetRenderer(x).Objects() {
			recorrerPestanas(h, f)
		}
	}
}

// TestElCorazonSoloEnLasFavoritasSinPuntero: con el dedo, cada miniatura llevaba su
// corazón (el `pointer-coarse:opacity-100` de la web) y todas iguales, huecos, también
// en las favoritas: recargaba la galería y no decía cuáles lo eran. Ahora la favorita
// lleva el corazón LLENO, como la web; la que no lo es, solo al pasar el ratón; y sin
// verse, tocar su esquina abre la foto.
//
// VISTO EN ROJO con el corazón de antes: la favorita lo pinta hueco y, en un teléfono, la
// que no lo es lo enseña y su esquina la marca.
func TestElCorazonSoloEnLasFavoritasSinPuntero(t *testing.T) {
	for _, c := range []struct {
		nombre       string
		favorita     bool
		encima       bool
		hueco, lleno bool
		marca, abre  int
	}{
		{"favorita", true, false, false, true, 1, 0},
		{"sin marcar", false, false, false, false, 0, 1},
		{"sin marcar con el ratón encima", false, true, true, false, 1, 0},
	} {
		m := NuevaMiniatura(fotosDePrueba(1)[0], nil)
		m.Foto.Favorite = c.favorita
		marcas, abiertas := 0, 0
		m.RotuloFavorita, m.AlFavorita, m.AlPulsar = "Favorita", func() { marcas++ }, func() { abiertas++ }
		w := test.NewTempWindow(t, m)
		w.Resize(fyne.NewSize(120, 120))
		if c.encima {
			m.MouseIn(nil)
		}
		r := test.WidgetRenderer(m).(*miniaturaRenderer)
		if r.corazon.Objeto().Visible() != c.hueco || r.corazonLleno.Objeto().Visible() != c.lleno {
			t.Errorf("%s: corazón hueco %v y lleno %v", c.nombre, r.corazon.Objeto().Visible(), r.corazonLleno.Objeto().Visible())
		}
		m.Tapped(&fyne.PointEvent{Position: fyne.NewPos(8, 112)})
		if marcas != c.marca || abiertas != c.abre {
			t.Errorf("%s: tocar la esquina marca %d y abre %d", c.nombre, marcas, abiertas)
		}
	}
}

func TestCabeceraGaleriaVisorYEditorEnMovil(t *testing.T) {
	v := vistaDePrueba(t, nil)
	v.Ventana = 390

	// 1. Por debajo de 640 px: Buscador ANTES de las acciones.
	buscador := nuevoBuscador(v, "")
	bloques := cabeceraGaleria(v, Galeria{Buscador: buscador}, SecFotos, true)
	if len(bloques) != 3 {
		t.Fatalf("a 390 px debe haber 3 bloques (Nav, Buscador, Acciones): %d", len(bloques))
	}
	if bloques[1].Obj != buscador {
		t.Fatalf("a 390 px el buscador debe ir antes de las acciones (bloque[1]=%T)", bloques[1].Obj)
	}

	// 2. Cabecera del visor < lg usa TiraDeslizable con difuminado condicional ("bg").
	cabV := cabeceraVisor(v, Visor{Foto: fotosDePrueba(1)[0]}).(*fyne.Container)
	if tira, ok := cabV.Objects[3].(*ui.TiraDeslizable); !ok || tira.Difuminar != "bg" {
		t.Fatalf("cabeceraVisor en móvil debe usar TiraDeslizable con Difuminar=\"bg\", no %T", cabV.Objects[3])
	}

	// 3. En táctil: «Ver en la ficha» mide 44 px, AsaFicha horizontal mide 44 px,
	//    los deslizadores del editor miden 44 px y la cabecera del editor difumina en "bg".
	t.Cleanup(ui.TactilDePrueba(true))
	rot, _ := rotuloDescripcion(v, Visor{Foto: fotosDePrueba(1)[0], Descripcion: "Atardecer en la playa."})
	var ver *Enlace
	var buscarEnlace func(fyne.CanvasObject)
	buscarEnlace = func(o fyne.CanvasObject) {
		if e, ok := o.(*Enlace); ok {
			ver = e
			return
		}
		if c, ok := o.(*fyne.Container); ok {
			for _, h := range c.Objects {
				buscarEnlace(h)
			}
		}
	}
	buscarEnlace(rot)
	if ver == nil || ver.MinSize().Height < ui.SueloTactilBarra {
		t.Fatalf("«Ver en la ficha» en táctil: %v (alto mínimo %v)", ver, ui.SueloTactilBarra)
	}
	asa := NuevaAsaFicha(v, Visor{Foto: fotosDePrueba(1)[0], AltoFicha: AltoFicha})
	if h := asa.MinSize().Height; h < ui.SueloTactilBarra {
		t.Errorf("AsaFicha horizontal en táctil mide %v (< %v)", h, ui.SueloTactilBarra)
	}
	// Margen inferior de la ficha con área segura de 34 px.
	mFicha := margenFicha{abjExtra: 34}
	hijo := container.NewWithoutLayout()
	if got := mFicha.abajo([]fyne.CanvasObject{hijo}); got != 34 {
		t.Errorf("margenFicha con safe-bottom 34 da %v", got)
	}
	// Deslizador del editor en táctil y cabecera deslizable con difuminado "bg".
	ajuste := filaAjuste(v, Editor{Foto: fotosDePrueba(1)[0]}, api.PasoExposicion).(*fyne.Container)
	if h := ajuste.Objects[1].MinSize().Height; h < ui.SueloTactilBarra {
		t.Errorf("el deslizador del editor en táctil mide %v (< %v)", h, ui.SueloTactilBarra)
	}
	v.Ventana = 320
	cabE := cabeceraEditor(v, Editor{Foto: fotosDePrueba(1)[0], Sucia: true, Cifrada: true}) // «Guardar como versión nueva»
	if tira, ok := cabE.(*ui.TiraDeslizable); !ok || tira.Difuminar != "bg" {
		t.Errorf("cabeceraEditor en retrato debe usar TiraDeslizable con Difuminar=\"bg\", no %T", cabE)
	}
}
