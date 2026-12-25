// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// verEnlaces es «Enlaces de este mensaje»: a dónde llevan de verdad, sin abrir ninguno. En el
// diálogo no hay ningún enlace que pulsar, y nada se pide a esas direcciones.
func (b *Buzon) verEnlaces(m Mensaje) {
	d := b.dialogoQueLee(b.P.T.T("links.action", nil), nil)
	if d == nil {
		return
	}
	leerEn(b, d, func(ctx context.Context) ([]EnlaceDelCorreo, error) {
		// Del original: el saneado para pintarlo ya ha quitado o cambiado algunos.
		if o, externo := origenExterno(m.ID); externo {
			x, err := b.CorreoExterno.MailMessage(ctx, o.Cuenta, o.Carpeta, o.ID, b.direccionesDeCuentas()[o.Cuenta])
			return EnlacesDelCorreo(x.HTML, x.Text), err
		}
		x, err := b.leerMensaje(ctx, m.ID)
		return EnlacesDelCorreo(x.HTML, x.Texto), err
	}, func(enlaces []EnlaceDelCorreo) fyne.CanvasObject {
		if len(enlaces) == 0 {
			return b.noSeVe(b.P.T.T("links.empty", nil))
		}
		filas := make([]fyne.CanvasObject, 0, len(enlaces))
		for _, e := range enlaces {
			filas = append(filas, b.filaDeEnlace(e))
		}
		return enCajaConFiletes(filas)
	})
}

func (b *Buzon) filaDeEnlace(e EnlaceDelCorreo) fyne.CanvasObject {
	t := b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	columna := container.New(ui.Columna{Hueco: tema.Espacio(1)})
	if e.Texto != "" {
		columna.Add(ui.NuevoParrafo(e.Texto, tema.TextoSM, ui.Normal, "text-muted", v))
	}
	dominio := ui.NuevoParrafo(e.Dominio, tema.TextoSM, ui.SemiNegrita, "text", v)
	dominio.PartirPalabras = true
	columna.Add(dominio)
	columna.Add(nuevoTextoCopiable(e.URL))
	copiar := ui.NuevoBoton(t.T("action.copy", nil), func() { b.copiar(e.URL) }).Con(ui.Secundario, ui.TallaSM)
	copiar.Rotulo = t.T("links.copyNamed", i18n.Vars{"domain": e.Dominio})
	botones := container.New(ui.Flujo{Hueco: tema.Espacio(2)}, copiar)
	if e.Limpia != e.URL {
		limpio := ui.NuevoBoton(t.T("links.copyClean", nil), func() { b.copiar(e.Limpia) }).Con(ui.Fantasma, ui.TallaSM)
		limpio.Rotulo = t.T("links.copyClean", nil) + ". " + e.Dominio
		botones.Add(limpio)
	}
	columna.Add(botones)
	return container.New(ui.MargenXY(tema.Espacio(3), tema.Espacio(3)), columna)
}

// textoCopiable es un texto largo partido en líneas que se puede seleccionar: un campo de
// solo lectura que mide lo que ocupa a su ancho.
type textoCopiable struct {
	*ui.AreaTexto
	texto string
}

func nuevoTextoCopiable(texto string) fyne.CanvasObject {
	x := &textoCopiable{AreaTexto: ui.NuevaAreaTexto(""), texto: texto}
	x.Propia = &ui.CampoPropio{Texto: tema.TextoXS, Tinta: "text-muted", Plano: true}
	x.PonerTexto(texto)
	x.SoloLectura(true)
	return container.New(alLargo{x}, x.AreaTexto)
}

// alLargo da al campo el alto de sus líneas a ese ancho.
type alLargo struct{ x *textoCopiable }

// AltoCon es el alto a ese ancho (`ui.AltoA`).
func (a alLargo) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	a.x.Filas = max(len(repartirPre(a.x.texto, tema.TextoXS, ui.Normal, max(ancho-tema.Espacio(2), tema.Rem))), 1)
	return a.x.MinSize().Height
}

// MinSize implementa fyne.Layout.
func (a alLargo) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, a.x.MinSize().Height) }

// Layout implementa fyne.Layout.
func (a alLargo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
}
