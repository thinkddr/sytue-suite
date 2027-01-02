// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
)

// La hoja de la miniatura de una portada (`viewBox="0 0 52 68"`, `max-w-16`) y su aire (`p-1.5`, `gap-1`).
var (
	hojaDePortada    = fyne.NewSize(52, 68)
	AnchoDePortada   = tema.Espacio(16)
	rellenoDePortada = tema.Espacio(1.5)
	huecoDePortada   = tema.Espacio(1)
)

// FichaPortada es una portada de la galería de «Insertar»: su miniatura y su nombre debajo.
type FichaPortada struct {
	activable

	dibujo []office.TrazoDePortada
}

// NuevaFichaPortada crea la ficha.
func NuevaFichaPortada(dibujo []office.TrazoDePortada, rotulo string, alPulsar func()) *FichaPortada {
	f := &FichaPortada{dibujo: dibujo}
	f.Rotulo, f.AlPulsar = rotulo, alPulsar
	f.ExtendBaseWidget(f)
	return f
}

// MinSize deja sitio a la hoja y al nombre.
func (f *FichaPortada) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSize(AnchoDePortada+2*rellenoDePortada,
		AnchoDePortada*hojaDePortada.Height/hojaDePortada.Width+huecoDePortada+tema.TextoXS.Linea+2*rellenoDePortada)
}

// CreateRenderer compone el fondo, la hoja, sus trazos y el nombre.
func (f *FichaPortada) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &fichaPortadaRenderer{
		f: f, aro: ui.NuevoAro(tema.RadioSM, ui.SinHueco, v), fondo: canvas.NewRectangle(color.Transparent),
		hoja: canvas.NewRectangle(color.Transparent), nombre: ui.Texto(f.Rotulo, tema.TextoXS, ui.Normal, color.NRGBA{}),
	}
	r.fondo.CornerRadius, r.hoja.StrokeWidth = tema.RadioSM, tema.Borde
	r.objetos = append(r.aro.Antes(r.fondo), r.hoja)
	for range f.dibujo {
		t := canvas.NewRectangle(color.Transparent)
		r.trazos = append(r.trazos, t)
		r.objetos = append(r.objetos, t)
	}
	r.objetos = append(r.objetos, r.nombre)
	r.Refresh()
	return r
}

type fichaPortadaRenderer struct {
	f           *FichaPortada
	aro         *ui.Aro
	fondo, hoja *canvas.Rectangle
	trazos      []*canvas.Rectangle
	nombre      *canvas.Text
	objetos     []fyne.CanvasObject
}

func (r *fichaPortadaRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *fichaPortadaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *fichaPortadaRenderer) Destroy()                     {}

func (r *fichaPortadaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.fondo.Resize(t)
	z := AnchoDePortada / hojaDePortada.Width
	x, y := (t.Width-AnchoDePortada)/2, rellenoDePortada
	r.hoja.Move(fyne.NewPos(x, y))
	r.hoja.Resize(fyne.NewSize(AnchoDePortada, hojaDePortada.Height*z))
	for i, d := range r.f.dibujo {
		r.trazos[i].Move(fyne.NewPos(x+d.X*z, y+d.Y*z))
		r.trazos[i].Resize(fyne.NewSize(d.Ancho*z, d.Alto*z))
	}
	ui.Truncar(r.nombre, r.f.Rotulo, tema.TextoXS, ui.Normal, t.Width)
	ui.ColocarTexto(r.nombre, tema.TextoXS, (t.Width-r.nombre.MinSize().Width)/2, y+hojaDePortada.Height*z+huecoDePortada)
}

func (r *fichaPortadaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = color.Transparent
	if r.f.Encima() {
		r.fondo.FillColor = tema.Color("bg-subtle", v)
	}
	r.hoja.FillColor, r.hoja.StrokeColor = tema.Color("surface", v), tema.Color("border-strong", v)
	tonos := map[string]string{"a": "primary", "t": "text-subtle", "b": "surface"}
	for i, d := range r.f.dibujo {
		r.trazos[i].FillColor = tema.Color(tonos[d.Tono], v)
	}
	r.nombre.Color = tema.Color("text", v)
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	r.Layout(r.f.Size())
	canvas.Refresh(r.f)
}
