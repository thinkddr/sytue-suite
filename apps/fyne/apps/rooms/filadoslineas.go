// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// filaDosLineas es una fila que se pulsa con un título y un detalle, cada uno en su línea y
// recortado: un recordatorio, una respuesta guardada. Lo que se hace con ella va al lado, en
// sus botones (conBotones).
type filaDosLineas struct {
	ui.Pulsable

	titulo, detalle string
}

// Las medidas de la fila: `px-3 py-2`, el título en `text-sm font-semibold` y el detalle en
// `sytue-meta`.
var (
	canalonDosLineas = tema.Espacio(3)
	rellenoDosLineas = tema.Espacio(2)
)

func nuevaFilaDosLineas(titulo, detalle, nombre string, al func()) *filaDosLineas {
	f := &filaDosLineas{titulo: titulo, detalle: detalle}
	f.Nombre, f.AlPulsar = nombre, al
	f.ExtendBaseWidget(f)
	return f
}

// conBotones pone a su derecha lo que se hace con ella.
func (f *filaDosLineas) conBotones(botones ...fyne.CanvasObject) fyne.CanvasObject {
	centrados := make([]fyne.CanvasObject, 0, len(botones))
	for _, b := range botones {
		centrados = append(centrados, container.NewCenter(b))
	}
	return container.NewBorder(nil, nil, nil, container.New(ui.Margen{Der: tema.Espacio(1.5)},
		container.New(ui.Fila{Hueco: tema.Espacio(1)}, centrados...)), f)
}

// botonDeFila es el `IconButton size="sm"` de esas filas, con el suelo del dedo.
func botonDeFila(i iconos.Icono, rotulo string, al func()) *ui.BotonIcono {
	b := ui.NuevoBotonIcono(i, rotulo, al)
	b.Lado, b.TamIcono = ui.SueloTactil(tema.Espacio(7)), iconos.TallaSM
	return b
}

func (f *filaDosLineas) CreateRenderer() fyne.WidgetRenderer {
	r := &dosLineasRenderer{
		f: f, fondo: ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.RadioMD),
		aro:     ui.NuevoAro(tema.RadioMD, ui.SinHueco, tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Abierto(),
		titulo:  ui.Texto("", tema.TextoSM, ui.SemiNegrita, color.NRGBA{}),
		detalle: ui.Texto("", tema.TextoXS, ui.Normal, color.NRGBA{}),
	}
	r.objetos = append(append(r.fondo.Objetos(), r.aro.Objetos()...), r.titulo, r.detalle)
	r.Refresh()
	return r
}

type dosLineasRenderer struct {
	f               *filaDosLineas
	fondo           *ui.Caja
	aro             *ui.Aro
	titulo, detalle *canvas.Text
	objetos         []fyne.CanvasObject
}

func (r *dosLineasRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, ui.SueloTactil(2*rellenoDosLineas+tema.TextoSM.Linea+tema.TextoXS.Linea))
}
func (r *dosLineasRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *dosLineasRenderer) Destroy()                     {}

func (r *dosLineasRenderer) Layout(t fyne.Size) {
	ui.MoverCaja(r.fondo, fyne.Position{}, t)
	r.aro.Colocar(t)
	cabe := max(t.Width-2*canalonDosLineas, 0)
	y := (t.Height - tema.TextoSM.Linea - tema.TextoXS.Linea) / 2
	ui.Truncar(r.titulo, r.f.titulo, tema.TextoSM, ui.SemiNegrita, cabe)
	ui.ColocarTexto(r.titulo, tema.TextoSM, canalonDosLineas, y)
	ui.Truncar(r.detalle, r.f.detalle, tema.TextoXS, ui.Normal, cabe)
	ui.ColocarTexto(r.detalle, tema.TextoXS, canalonDosLineas, y+tema.TextoSM.Linea)
}

func (r *dosLineasRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := color.NRGBA{}
	if r.f.Encima() {
		fondo = tema.Color("bg-subtle", v)
	}
	r.fondo.Pintar(fondo, color.NRGBA{})
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	r.titulo.Color, r.detalle.Color = tema.Color("text", v), tema.Color("text-subtle", v)
	r.Layout(r.f.Size())
	r.titulo.Refresh()
	r.detalle.Refresh()
}
