// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// AvisoIACifrada es el `AvisoIACifrada` de la web (ADR 0098): el candado y lo que sale del
// cifrado al usar Sytue AI. Va siempre junto al mando que lo manda, en las tres apps que lo
// ofrecen (Drive, Photos y CertiPDF). `texto` es `vault.aiNote`; `ancho`, el que tiene
// disponible, o 0 si quien lo coloca pregunta el alto con [AltoA].
func AvisoIACifrada(texto string, ancho float32, v tema.Variante) fyne.CanvasObject {
	p := NuevoParrafo(texto, tema.TextoXS, Normal, "text-muted", v)
	if ancho > 0 {
		p = p.A(ancho - iconos.TallaXS - tema.Espacio(2))
	}
	return container.New(iconoArriba{}, iconos.Trazo(iconos.Candado, iconos.TallaXS, "text-muted", v).Objeto(), p)
}

// iconoArriba es `flex items-start gap-2` con el icono a `mt-0.5` y el párrafo en lo que
// queda.
type iconoArriba struct{}

func (iconoArriba) MinSize(objs []fyne.CanvasObject) fyne.Size {
	a, b := objs[0].MinSize(), objs[1].MinSize()
	return fyne.NewSize(a.Width+tema.Espacio(2)+b.Width, max(a.Height+tema.Espacio(0.5), b.Height))
}

// AltoCon es el alto a ese ancho ([AltoA]): el del párrafo repartido.
func (iconoArriba) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	a := objs[0].MinSize()
	return max(a.Height+tema.Espacio(0.5), AltoA(objs[1], ancho-a.Width-tema.Espacio(2)))
}

func (iconoArriba) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	a := objs[0].MinSize()
	objs[0].Move(fyne.NewPos(0, tema.Espacio(0.5)))
	objs[0].Resize(a)
	x := a.Width + tema.Espacio(2)
	objs[1].Move(fyne.NewPos(x, 0))
	objs[1].Resize(fyne.NewSize(max(t.Width-x, 0), t.Height))
}
