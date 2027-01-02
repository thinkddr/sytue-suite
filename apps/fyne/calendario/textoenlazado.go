// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// paridad-web: apps/frontend/packages/ui/src/components/TextoEnlazado.tsx
//
// Las direcciones del lugar y de la descripción se pueden pulsar (`TextoEnlazado` de la
// web): el orden del día o el enlace del vídeo suelen venir pegados ahí. Las reglas son las
// de los correos (`htmltext.Enlaces`): solo http(s) y mailto, y se ve la dirección real.

// conEnlaces es el párrafo con cada dirección como un enlace de verdad, que se alcanza con
// Tab; tal cual, si no lleva ninguna.
func (p *Pantalla) conEnlaces(t *ui.Parrafo) fyne.CanvasObject {
	if p.AlAbrirEnlace == nil || !llevaEnlaces(t.Texto) {
		return t
	}
	// Una dirección más ancha que el panel se parte: cada trozo abre la dirección entera.
	t.PartirPalabras = true
	t.Trozos = func(lineas []string) [][]ui.TrozoDeParrafo {
		out := make([][]ui.TrozoDeParrafo, len(lineas))
		for i, tramos := range htmltext.TramosDeLineas(t.Texto, lineas, true) {
			for _, x := range tramos {
				y := ui.TrozoDeParrafo{Texto: x.Texto, Peso: t.Peso, Subrayado: true}
				if x.Destino != "" {
					y.Al = func() { p.AlAbrirEnlace(x.Destino) }
				}
				out[i] = append(out[i], y)
			}
		}
		return out
	}
	return t
}

// llevaEnlaces dice si en el texto hay alguna dirección que se pueda pulsar.
func llevaEnlaces(s string) bool {
	return slices.ContainsFunc(htmltext.Enlaces(s), func(x htmltext.Tramo) bool { return x.Destino != "" })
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
