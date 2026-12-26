// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// paridad-web: apps/frontend/packages/ui/src/components/TextoEnlazado.tsx
//
// Las direcciones del lugar y de la descripción se pueden pulsar (`TextoEnlazado` de la
// web): el orden del día o el enlace del vídeo suelen venir pegados ahí. Las reglas son las
// de los correos (`htmltext.Enlaces`): solo http(s) y mailto, y se ve la dirección real.

// conEnlaces es el párrafo tal cual si no lleva ninguna dirección, y si no el mismo texto
// en el mismo sitio con cada dirección como un enlace de verdad, que se alcanza con Tab.
// Un párrafo necesita su ancho puesto (`A`).
func (p *Pantalla) conEnlaces(t *ui.Parrafo) fyne.CanvasObject {
	if p.AlAbrirEnlace == nil || !slices.ContainsFunc(htmltext.Enlaces(t.Texto), func(x htmltext.Tramo) bool { return x.Destino != "" }) {
		return t
	}
	// Una dirección más ancha que el panel se parte: cada trozo abre la dirección entera.
	t.PartirPalabras = true
	d := &trozosDeTexto{ancho: t.Ancho, linea: t.Escalon.Linea}
	var objs []fyne.CanvasObject
	for i, tramos := range htmltext.TramosDeLineas(t.Texto, ui.LineasDe(t, t.Ancho), true) {
		antes := ""
		for _, x := range tramos {
			// Un párrafo se come los espacios del principio: se le quitan y se le corre.
			texto := strings.TrimLeft(x.Texto, " ")
			x0 := ui.Medir(antes+x.Texto[:len(x.Texto)-len(texto)], t.Escalon, t.Peso).Width
			var o fyne.CanvasObject = ui.NuevoParrafoConTinta(texto, t.Escalon, t.Peso, t.Tinta)
			if x.Destino != "" {
				enlace := ui.NuevoEnlace(x.Texto, t.Escalon, t.Peso, "primary-text", func() { p.AlAbrirEnlace(x.Destino) })
				enlace.Subrayado = true
				o = enlace
			}
			objs = append(objs, o)
			d.pos = append(d.pos, fyne.NewPos(x0, float32(i)*t.Escalon.Linea))
			d.anchos = append(d.anchos, ui.Medir(texto, t.Escalon, t.Peso).Width+1)
			antes += x.Texto
		}
		d.lineas = i + 1
	}
	return container.New(d, objs...)
}

// trozosDeTexto coloca cada trozo donde cae en su línea.
type trozosDeTexto struct {
	ancho, linea float32
	lineas       int
	pos          []fyne.Position
	anchos       []float32
}

func (d *trozosDeTexto) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(d.ancho, float32(d.lineas)*d.linea)
}

func (d *trozosDeTexto) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	for i, o := range objs {
		o.Move(d.pos[i])
		o.Resize(fyne.NewSize(d.anchos[i], d.linea))
	}
}

// abrirDestino es lo que hace pulsar una dirección: un correo se escribe desde Sytue Mail
// o, si no lo hay, desde el programa de correo del sistema; lo demás lo abre el sistema.
func (a *App) abrirDestino(destino string) {
	if len(destino) > 7 && strings.EqualFold(destino[:7], "mailto:") {
		para := destino[7:]
		if a.AbrirCorreo != nil {
			a.AbrirCorreo(api.RutaRedactar(api.Redactar{Para: para}))
		} else {
			_ = api.AbrirCorreo(fyne.CurrentApp(), para, "", "")
		}
		return
	}
	if a.AbrirEnlace != nil {
		a.AbrirEnlace(destino)
	}
}

// textoXSEnlazado es textoXS con sus direcciones pulsables.
func (p *Pantalla) textoXSEnlazado(s, token string, ancho float32, lineas int) fyne.CanvasObject {
	return p.conEnlaces(textoXS(s, token, ancho, lineas))
}
