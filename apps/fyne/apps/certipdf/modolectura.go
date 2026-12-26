// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// El modo lectura: solo el documento, sin la cinta ni el panel, y al pie lo justo para leerlo:
// pasar página, el zoom y salir. Lo demás del visor sigue igual, y Escape también sale. Web:
// `BarritaDeLectura.tsx`.

// sitioDeBarrita es lo que se deja debajo de la última página para que no la tape.
var sitioDeBarrita = tema.Espacio(14)

// alternarLectura pone el modo lectura o lo quita.
func (p *Pantalla) alternarLectura() {
	if p.Contenido == nil || p.hayAlgoDelante() && !p.enCajon() {
		return
	}
	if p.soloLaHoja = !p.soloLaHoja; p.soloLaHoja {
		p.barra.Herramienta, p.PanelAbierto = Mano, false
	}
	p.Recomponer()
}

// lecturaAlDia lo quita en cuanto se pide otra herramienta o un panel, que no se verían.
func (p *Pantalla) lecturaAlDia() {
	if p.PanelAbierto || p.barra.Herramienta != Mano {
		p.soloLaHoja = false
	}
}

// bajoLaUltima es lo que se deja al pie del documento.
func (p *Pantalla) bajoLaUltima() float32 {
	if p.soloLaHoja {
		return sitioDeBarrita
	}
	return 0
}

// barritaDeLectura es la pastilla, en su sitio encima de las hojas.
func (p *Pantalla) barritaDeLectura() fyne.CanvasObject {
	mando := func(i iconos.Icono, clave string, inerte bool, f func()) fyne.CanvasObject {
		m := nuevoMandoDePase(p.Tecla, i, p.t(clave), nil)
		m.Inerte = inerte
		m.AlPulsar = func() {
			// Se rehace con cada página: el pulsado no se queda con el teclado.
			if c := fyne.CurrentApp().Driver().CanvasForObject(m); c != nil && c.Focused() == m {
				c.Unfocus()
			}
			f()
		}
		return p.barra.pista(m, m.Nombre)
	}
	cuenta := ui.Texto(strconv.Itoa(p.PaginaActual)+" / "+strconv.Itoa(p.Contenido.Total), tema.TextoSM, ui.Normal, color.White)
	sitio := canvas.NewRectangle(color.Transparent) // `min-w-14`: no baila al pasar de cifras
	sitio.SetMinSize(fyne.NewSize(tema.Espacio(14), 0))
	pastilla := canvas.NewRectangle(color.NRGBA{A: 217}) // `bg-black/85`
	pastilla.CornerRadius = tema.Rem / 2                 // `rounded-lg`
	return container.New(alPie{}, container.NewStack(pastilla, container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1)},
		container.New(filaCentrada{},
			mando(iconos.ChevronIzquierda, "pdf.page.prev", p.PaginaActual <= 1, func() { p.IrA(p.PaginaActual - 1) }),
			container.NewStack(sitio, container.NewCenter(cuenta)),
			mando(iconos.ChevronDerecha, "pdf.page.next", p.PaginaActual >= p.Contenido.Total, func() { p.IrA(p.PaginaActual + 1) }),
			mando(iconos.Menos, "pdf.zoom.out", false, func() { p.CambiarZoom(-pasoZoom) }),
			mando(iconos.Mas, "pdf.zoom.in", false, func() { p.CambiarZoom(pasoZoom) }),
			mando(iconos.Cerrar, "pdf.view.read.leave", false, p.alternarLectura)))))
}

// alPie coloca lo suyo centrado, a 12 del borde de abajo.
type alPie struct{}

func (alPie) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func (alPie) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Resize(m)
	objs[0].Move(fyne.NewPos((t.Width-m.Width)/2, t.Height-m.Height-tema.Espacio(3)))
}
