// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLaTarjetaDeBaseMideLoDeLaWeb: la fila de «Mis bases» es `rounded-lg border p-4`
// con el nombre en la letra raíz (16/22, `font-semibold`), la descripción en `text-sm`
// hasta dos líneas (`line-clamp-2`) y el detalle, a `gap-1`. Medida en Chromium sin
// hinting el 2026-11-29 (BasesApp.tsx real): 78 sin descripción, 100 con una línea y 118
// con dos. A 360 de pantalla el detalle no cabe junto a la insignia y el corazón y sigue en
// otra línea (18 más), como en la web. ROJO DEDUCIDO con la tarjeta `p-3` de una línea de
// descripción (64 y 82) y con el detalle recortado en «…» (118).
func TestLaTarjetaDeBaseMideLoDeLaWeb(t *testing.T) {
	larga := "Una fila por persona candidata, con la fase del proceso, quién la entrevista y las notas de cada ronda"
	sin := &tarjetaBase{Nombre: "Clientes", Detalle: "Actualizada el 2 oct 2026", Rol: "Propietario"}
	con := &tarjetaBase{Nombre: "Seguimiento", Descripcion: larga, Detalle: "Actualizada el 5 oct 2026", Rol: "Editor"}
	for _, c := range []struct {
		que    string
		x      *tarjetaBase
		ancho  float32
		quiero float32
	}{
		{"sin descripción, a 1280", sin, 848, 78},
		{"con la descripción en una línea, a 1280", con, 848, 100},
		{"con la descripción y el detalle en dos líneas, a 360", con, 328, 136},
	} {
		if got := c.x.AltoPara(c.ancho); got != c.quiero {
			t.Errorf("la tarjeta %s mide %g; la web, %g", c.que, got, c.quiero)
		}
	}
	// Una descripción que no cabe en dos líneas se corta en la segunda, con elipsis.
	estrecha := ui.LineasDe(con.parrafoDescripcion(color.NRGBA{}), con.anchoTexto(280))
	if len(estrecha) != lineasDescripcion || !strings.HasSuffix(estrecha[1], "…") {
		t.Errorf("a 280 la descripción se reparte en %q; quiero dos líneas y la segunda con elipsis", estrecha)
	}
	// Los saltos de línea de la descripción son un espacio, como en un `<span>`.
	if got := enUnParrafo("Proveedores y pedidos\n\n  segunda línea "); got != "Proveedores y pedidos segunda línea" {
		t.Errorf("la descripción en un párrafo es %q", got)
	}
}

// TestElBordeDeLaTarjetaEsElComun: el filete es `ui.Caja` y el foco `ui.Aro`, no un
// `StrokeWidth` (la regla 4 de `ui.go`: Fyne lo pinta centrado y sale a media fuerza).
// A ×1, el píxel del canto es el `border` entero y el de dentro, la superficie.
// VISTO EN ROJO pintando el borde del color del fondo.
func TestElBordeDeLaTarjetaEsElComun(t *testing.T) {
	x := &tarjetaBase{Nombre: "Clientes", Detalle: "Actualizada el 2 oct 2026", Rol: "Propietario"}
	x.ExtendBaseWidget(x)
	for _, o := range test.TempWidgetRenderer(t, x).Objects() {
		if r, ok := o.(*canvas.Rectangle); ok && r.StrokeWidth > 0 {
			t.Fatalf("la tarjeta pinta un borde con StrokeWidth %g: tiene que ser ui.Caja", r.StrokeWidth)
		}
	}
	w := test.NewTempWindow(t, x)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(400, x.AltoPara(400)))
	img := w.Canvas().Capture()
	px := func(px, py int) color.NRGBA {
		r, g, b, a := img.At(px, py).RGBA()
		return color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if got, quiero := px(200, 0), tema.Color("border", v); got != quiero {
		t.Errorf("el canto de arriba pinta %v y el `border` es %v", got, quiero)
	}
	if got, quiero := px(200, 3), tema.Color("surface", v); got != quiero {
		t.Errorf("por dentro del borde pinta %v y la superficie es %v", got, quiero)
	}
}

// TestElAltaDeMisBasesVaSeparadaDeLaLista: «Crear base» lleva su «+» (`leadingIcon` de
// la web) y bajo el alta va el filete `border-b border-border-subtle pb-6`; el buscador
// y la lista son un bloque a `gap-3`, no dos piezas a los 24 del resto de la página.
// VISTO EN ROJO sin el glifo, sin el filete y con el buscador a 24 de la lista.
func TestElAltaDeMisBasesVaSeparadaDeLaLista(t *testing.T) {
	p, _, w := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + basePedidos + "]"})
	if p.crear.Icono != iconos.Mas {
		t.Errorf("«Crear base» lleva el icono %v; quiero el «+»", p.crear.Icono)
	}
	var filete *ui.Liso
	var permisos *ui.Selector
	var primera *tarjetaBase
	recorrer(w.Canvas().Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Liso:
			if x.Token == "border-subtle" && filete == nil {
				filete = x
			}
		case *ui.Selector:
			if x.Rotulo == p.t("share.role") {
				permisos = x
			}
		case *tarjetaBase:
			if primera == nil {
				primera = x
			}
		}
	})
	if filete == nil || primera == nil {
		t.Fatalf("falta el filete (%v) o la lista (%v)", filete != nil, primera != nil)
	}
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if h := filete.Size().Height; h != tema.Borde {
		t.Errorf("el filete mide %g de alto; quiero %g", h, tema.Borde)
	}
	// `pb-6` entre el alta y su filete, y `gap-6` del filete al buscador.
	crear, buscar := abs(p.crear), abs(p.buscar)
	if d := abs(filete).Y - (crear.Y + p.crear.Size().Height); d != tema.Espacio(6) {
		t.Errorf("el filete va a %g del alta; quiero %g", d, tema.Espacio(6))
	}
	if d := buscar.Y - (abs(filete).Y + tema.Borde); d != tema.Espacio(6) {
		t.Errorf("el buscador va a %g del filete; quiero %g", d, tema.Espacio(6))
	}
	// Cada fila del bloque conserva el mismo espacio al introducir los filtros.
	if permisos == nil {
		t.Fatal("falta la fila de filtros de permisos y favoritas")
	}
	if d := abs(permisos).Y - (buscar.Y + p.buscar.Size().Height); d != tema.Espacio(3) {
		t.Errorf("los filtros van a %g del buscador, quiero %g", d, tema.Espacio(3))
	}
	if d := abs(primera).Y - (abs(permisos).Y + permisos.Size().Height); d != tema.Espacio(3) {
		t.Errorf("la lista va a %g de los filtros, quiero %g", d, tema.Espacio(3))
	}
}
