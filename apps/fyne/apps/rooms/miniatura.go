// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"fmt"
	"image"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Silenciar, la cámara y colgar en la miniatura que Windows enseña al pasar por el icono de la
// barra de tareas, sin traer la ventana. En los demás sistemas no hay dónde ponerlos.

// ponerMiniatura es quien los pone de verdad; las pruebas lo sustituyen.
var ponerMiniatura = escritorio.PonerMiniatura

// ladoMiniatura da de sobra para el icono pequeño de Windows a cualquier escala (16 a 64).
const ladoMiniatura = 64

// mandoMiniatura es un botón antes de dibujarlo.
type mandoMiniatura struct {
	id, clave string
	glifo     iconos.Icono
	apagado   bool // en rojo: silenciado, sin cámara, o el de colgar
}

// mandosMiniatura son los que valen ahora. Al revés que en la barra de la llamada, el que no
// se puede usar no sale: ahí no hay cómo explicar por qué está inerte.
func (v *VistaLlamada) mandosMiniatura() []mandoMiniatura {
	var ms []mandoMiniatura
	if v.L.PuedePublicar() {
		micro := mandoMiniatura{"micro", "meet.muteMic", iconos.Microfono, false}
		if !v.micro {
			micro = mandoMiniatura{"micro", "meet.unmuteMic", iconos.MicrofonoApagado, true}
		}
		ms = append(ms, micro)
		if v.ConCamara {
			camara := mandoMiniatura{"camara", "meet.cameraOff", iconos.Camara, false}
			if !v.camara {
				camara = mandoMiniatura{"camara", "meet.cameraOn", iconos.Camara, true}
			}
			ms = append(ms, camara)
		}
	}
	return append(ms, mandoMiniatura{"salir", "meet.leave", iconos.Salir, true})
}

// refrescarMiniatura los deja como esté la llamada, solo cuando algo cambia: la vista se
// refresca cada vez que alguien habla.
func (v *VistaLlamada) refrescarMiniatura() {
	h := ventanas.Nativa(v.Ventana)
	if h == 0 {
		return // sin ventana todavía, o donde el sistema no la da
	}
	ms := v.mandosMiniatura()
	estado := fmt.Sprint(ms)
	if estado == v.miniatura {
		return
	}
	v.miniatura = estado
	bs := make([]escritorio.BotonMiniatura, len(ms))
	for i, m := range ms {
		bs[i] = escritorio.BotonMiniatura{ID: m.id, Titulo: v.T.T(m.clave, nil), Icono: m.dibujar()}
	}
	_ = ponerMiniatura(h, bs, func(id string) { fyne.Do(func() { v.pulsarMiniatura(id) }) })
}

// dibujar lo pinta con su propio fondo, del color que tiene en la barra de la llamada: la
// miniatura es clara u oscura según el tema de Windows, que puede no ser el de la app.
func (m mandoMiniatura) dibujar() image.Image {
	fondo := tema.Color("neutral-700", tema.Claro)
	if m.apagado {
		fondo = tema.Color("danger", tema.Claro)
	}
	return iconos.RasterizarSVG(fmt.Appendf(nil,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24">`+
			`<rect width="24" height="24" rx="6" ry="6" fill="#%02x%02x%02x"/><g transform="translate(3 3) scale(0.75)">`+
			`<path d="%s" fill="none" stroke="#ffffff" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/></g></svg>`,
		fondo.R, fondo.G, fondo.B, m.glifo.Ruta()), ladoMiniatura, ladoMiniatura)
}

func (v *VistaLlamada) pulsarMiniatura(id string) {
	switch id {
	case "micro":
		v.AlternarMicro()
	case "camara":
		v.AlternarCamara()
	case "salir":
		if v.AlColgar != nil {
			v.AlColgar()
		}
	}
}
