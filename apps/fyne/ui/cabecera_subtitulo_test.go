// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestElSubtituloLargoNoBajaLasAcciones es el `max-w-xs min-w-full` del subtítulo de
// SectionHeader.tsx: lo que PIDE tiene techo (20rem) y lo que OCUPA es el hueco hasta las
// acciones, donde se recorta. Un subtítulo de frase entera mandaba las acciones a otra
// fila aunque sobrara ventana: a 1280, la cabecera de Plataforma salía en dos pisos.
//
// VISTO EN ROJO sin el techo: «a 1280 la cabecera mide 101 y en una línea son 65», con
// las acciones en y=44 y el subtítulo entero. 65 es también lo que mide la de la web.
func TestElSubtituloLargoNoBajaLasAcciones(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/ui/src/components/SectionHeader.tsx")
	if !strings.Contains(web, `class="text-text-muted max-w-xs min-w-full truncate text-sm"`) {
		t.Fatal("el subtítulo de SectionHeader.tsx ya no lleva `max-w-xs min-w-full`: revisad `techoSubtitulo`")
	}
	if techoSubtitulo != 320 {
		t.Fatalf("el techo del subtítulo es %v y `max-w-xs` son 20rem = 320", techoSubtitulo)
	}
	accion := func() fyne.CanvasObject {
		r := canvas.NewRectangle(color.NRGBA{})
		r.SetMinSize(fyne.NewSize(110, 28))
		return r
	}
	const frase = "Gobierno global de la instalación: organizaciones, administradores, planes, " +
		"dominios verificados, avisos a todos los usuarios y el registro de lo que han hecho " +
		"los administradores globales."
	// 1280 − 2×16 de relleno − 12 de hueco − 228 de acciones = 1008 para la pieza del título.
	if ancho := Medir(frase, tema.TextoSM, Normal).Width; ancho <= 1008 {
		t.Fatalf("la frase de prueba mide %v y tiene que no caber junto a las acciones a 1280", ancho)
	}
	c := NuevaCabeceraApp("Plataforma", accion(), accion())
	c.Subtitulo = frase

	// Escritorio: una línea. El filete, el `py-2.5` y los dos renglones: 65.
	c.Ancho = 1280
	una := tema.Borde + 2*tema.Espacio(2.5) + EscalonTitulo(4).Linea + tema.TextoSM.Linea
	if got := MedidaCabeceraApp(c).Height; got != una {
		t.Errorf("a 1280 la cabecera mide %v y en una línea son %v", got, una)
	}
	tam := fyne.NewSize(1280, una)
	c.Resize(tam)
	r := test.WidgetRenderer(c).(*cabeceraRenderer)
	r.Layout(tam)
	// El subtítulo llena el hueco y se recorta al llegar a las acciones; no se queda en
	// los 320 que pidió.
	if !strings.HasSuffix(r.subtitulo.Text, "…") {
		t.Errorf("el subtítulo sale %q: junto a las acciones acaba en «…»", r.subtitulo.Text)
	}
	if ancho := Medir(r.subtitulo.Text, tema.TextoSM, Normal).Width; ancho <= techoSubtitulo {
		t.Errorf("el subtítulo ocupa %v: tiene que llenar el hueco, no quedarse en su techo de %v", ancho, techoSubtitulo)
	}
	izquierda := c.Acciones[0].Position().X
	if fin := r.subtitulo.Position().X + Medir(r.subtitulo.Text, tema.TextoSM, Normal).Width; fin > izquierda {
		t.Errorf("el subtítulo acaba en %v y pisa las acciones, que empiezan en %v", fin, izquierda)
	}
	if y := c.Acciones[0].Position().Y; y > una/2 {
		t.Errorf("las acciones están en y=%v: van en la línea del título", y)
	}

	// Teléfono: 20rem no caben junto a las acciones y bajan, como siempre.
	c.Ancho = 375
	if got := MedidaCabeceraApp(c).Height; got <= una {
		t.Errorf("a 375 la cabecera mide %v: las acciones tienen que bajar de línea", got)
	}

	// Un subtítulo corto pide lo suyo y no su techo: sigue cabiendo al lado.
	corto := NuevaCabeceraApp("Proyectos", accion())
	corto.Subtitulo = "12 activos"
	corto.Ancho = 375
	if got := MedidaCabeceraApp(corto).Height; got != una {
		t.Errorf("con un subtítulo corto la cabecera mide %v a 375 y cabe en una línea (%v)", got, una)
	}
}
