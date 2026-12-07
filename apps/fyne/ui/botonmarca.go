// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// botonMarca es la marca de la barra hecha botón (BarraSuite.AlPulsarMarca, solo en un
// conjunto): un control transparente ENCIMA de ella, con el velo del ✕ al pasar o pulsar
// y el aro del carril con el foco. La marca se sigue pintando debajo como siempre, y su
// nombre accesible es el de lo que hace, no el del producto, que ya lo lee la marca.
type botonMarca struct {
	pulsable
}

var _ fyne.Widget = (*botonMarca)(nil)

func nuevoBotonMarca(nombre string, f func()) *botonMarca {
	b := &botonMarca{}
	b.Nombre, b.AlPulsar = nombre, f
	b.ExtendBaseWidget(b)
	return b
}

// MinSize es el de un control de la barra: el suelo táctil en el teléfono.
func (b *botonMarca) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	return fyne.NewSize(LadoControlBarra(), LadoControlBarra())
}

// CreateRenderer construye el aro y el velo.
func (b *botonMarca) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-control")
	r := &botonMarcaRenderer{
		b:    b,
		aro:  NuevoAroCon("sidebar-focus", radio, SinHueco, v),
		velo: NuevaCaja(color.NRGBA{}, color.NRGBA{}, radio),
	}
	r.objetos = append(r.aro.Objetos(), r.velo.Objetos()...)
	r.Refresh() // regla 7 de `ui.go`
	return r
}

type botonMarcaRenderer struct {
	b       *botonMarca
	aro     *Aro
	velo    *Caja
	objetos []fyne.CanvasObject
}

func (r *botonMarcaRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *botonMarcaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonMarcaRenderer) Destroy()                     {}

func (r *botonMarcaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.velo.Redimensionar(t)
}

// Refresh pinta el estado con los tonos del ✕, su vecino en la barra de color.
func (r *botonMarcaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-control")
	velo := color.NRGBA{}
	switch {
	case r.b.pulsado:
		velo = tema.Color("sidebar-active-bg", v)
	case r.b.encima:
		velo = tema.Color("sidebar-hover-bg", v)
	}
	r.velo.CambiarRadio(radio)
	r.velo.Pintar(velo, color.NRGBA{})
	r.aro.CambiarRadio(radio)
	r.aro.Ver(r.b.enfocado)
	r.aro.Pintar(v)
	r.Layout(r.b.Size())
}
