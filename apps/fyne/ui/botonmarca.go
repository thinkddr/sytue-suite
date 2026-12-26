// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// botonMarca es la marca de la barra hecha botón (BarraSuite.AlPulsarMarca y
// BarraSuite.AlPulsarMarcaEnBarra, solo en un conjunto): un control transparente ENCIMA
// de ella, con el velo del carril al pasar o pulsar, el aro con el foco y su pista abajo.
// La marca se sigue pintando debajo como siempre, y su nombre accesible es el de lo que
// hace, no el del producto, que ya lo lee la marca.
type botonMarca struct {
	pulsable
	circular bool
	// disco es el aro de 40 sobre el que va en la cabecera móvil limpia: en `circular`
	// el estado se pinta en él (ver pintarDiscoCircular). Lo pone la barra.
	disco *canvas.Rectangle
}

var (
	_ fyne.Widget       = (*botonMarca)(nil)
	_ fyne.Tappable     = (*botonMarca)(nil)
	_ fyne.Focusable    = (*botonMarca)(nil)
	_ desktop.Hoverable = (*botonMarca)(nil)
)

func nuevoBotonMarca(nombre string, f func()) *botonMarca {
	b := &botonMarca{}
	b.Nombre, b.AlPulsar = nombre, f
	// Su pista, como la del avatar: debajo (la barra está arriba del todo), en una caja
	// de lado cero dentro del botón para no interceptar el puntero.
	b.pista = NuevaPista(nombre, canvas.NewRectangle(color.NRGBA{}))
	b.pista.ancla, b.pista.Abajo = b.Size, true
	b.ExtendBaseWidget(b)
	return b
}

// alDia pone la pista al día antes de abrirla: con el nombre del botón y el portal de la
// pantalla para que salga encima del contenido.
func (b *botonMarca) alDia() {
	if p := b.pista; p != nil && !p.Abierta() {
		p.Rotulo = b.Nombre
		p.Portal = portalDePistas(b)
	}
}

// MouseIn es `:hover`, con la pista al día.
func (b *botonMarca) MouseIn(e *desktop.MouseEvent) {
	b.alDia()
	b.pulsable.MouseIn(e)
}

// FocusGained enciende el anillo y abre la pista al día.
func (b *botonMarca) FocusGained() {
	b.alDia()
	b.pulsable.FocusGained()
}

// MinSize es el de un control de la barra: el suelo táctil en el teléfono.
func (b *botonMarca) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	return fyne.NewSize(LadoControlBarra(), LadoControlBarra())
}

// CreateRenderer construye el aro, el velo y la pista.
func (b *botonMarca) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-control")
	r := &botonMarcaRenderer{
		b:    b,
		aro:  NuevoAroCon("sidebar-focus", radio, SinHueco, v).Abierto(),
		velo: NuevaCaja(color.NRGBA{}, color.NRGBA{}, radio),
	}
	r.objetos = r.aro.Antes(r.velo.Objetos()...)
	if b.pista != nil {
		b.pista.Move(fyne.NewPos(0, 0))
		b.pista.Resize(fyne.NewSize(0, 0))
		r.objetos = append(r.objetos, b.pista)
	}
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

// Refresh pinta el estado con los tonos del carril; sobre papel mantiene el velo
// translúcido también al pulsar para no cubrir la marca que se pinta debajo.
func (r *botonMarcaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-control")
	velo := color.NRGBA{}
	aroToken := "sidebar-focus"
	if r.b.circular {
		lado := r.b.Size().Width
		if lado <= 0 {
			lado = max(LadoControlBarra(), discoCuentaMovil)
		}
		radio = lado / 2
		aroToken = "focus-ring"
		// Sin velo propio: este botón va ENCIMA del icono de la app, y un velo opaco
		// (`chrome-hover` es #eceeef en claro) lo tapaba al pasar el puntero.
		pintarDiscoCircular(r.b.disco, v, r.b.encima, r.b.pulsado)
	} else {
		switch {
		case r.b.pulsado:
			if tema.EsPapel() {
				velo = tema.Color("sidebar-hover-bg", v)
			} else {
				velo = tema.Color("sidebar-active-bg", v)
			}
		case r.b.encima:
			velo = tema.Color("sidebar-hover-bg", v)
		}
	}
	r.velo.CambiarRadio(radio)
	r.velo.Pintar(velo, color.NRGBA{})
	r.aro.CambiarToken(aroToken)
	r.aro.CambiarRadio(radio)
	r.aro.Ver(r.b.enfocado)
	r.aro.Pintar(v)
	r.Layout(r.b.Size())
}
