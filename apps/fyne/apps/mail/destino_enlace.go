// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// destinoEnlace dice abajo del todo a dónde va el enlace que hay bajo el puntero. En la web lo
// enseña el navegador, y es como se descubre que «www.mibanco.es» lleva a otro sitio.
type destinoEnlace struct {
	caja  *canvas.Rectangle
	texto *canvas.Text
}

func nuevoDestinoEnlace(v tema.Variante) destinoEnlace {
	return destinoEnlace{
		caja:  &canvas.Rectangle{StrokeWidth: tema.Borde, CornerRadius: tema.RadioSM},
		texto: ui.Texto("", tema.TextoXS, ui.Normal, tema.Color("text-muted", v)),
	}
}

func (d destinoEnlace) objetos() []fyne.CanvasObject { return []fyne.CanvasObject{d.caja, d.texto} }

// poner lo coloca abajo a la izquierda, hasta dos tercios del ancho, o lo esconde si va vacío.
func (d destinoEnlace) poner(destino string, t fyne.Size, v tema.Variante) {
	for _, o := range d.objetos() {
		verlo(o, destino != "")
	}
	if destino == "" {
		return
	}
	margen := tema.Espacio(2)
	ui.Truncar(d.texto, destino, tema.TextoXS, ui.Normal, t.Width*2/3-2*margen)
	d.texto.Color = tema.Color("text-muted", v)
	d.caja.FillColor, d.caja.StrokeColor = tema.Color("surface-raised", v), tema.Color("border", v)
	tam := fyne.NewSize(d.texto.MinSize().Width+2*margen, tema.TextoXS.Linea+margen)
	en := fyne.NewPos(margen, t.Height-tam.Height-margen)
	d.caja.Move(en)
	d.caja.Resize(tam)
	ui.ColocarTexto(d.texto, tema.TextoXS, en.X+margen, en.Y+margen/2)
	d.texto.Refresh()
}

// verDestino pone el del enlace que hay bajo el puntero; "" lo quita.
func (x *Lector) verDestino(href string) {
	if x.destinoVisto == href {
		return
	}
	x.destinoVisto = href
	if x.r != nil {
		x.r.destinoEnlace.poner(href, x.Size(), tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	}
}
