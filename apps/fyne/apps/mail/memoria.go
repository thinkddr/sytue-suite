// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"maps"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// memoriaLeidos es lo que pueden ocupar los mensajes ya leídos, con sus adjuntos y sus imágenes
// descodificadas. Se quedaban todos hasta cerrar la app: veinte correos con un adjunto de diez megas
// eran doscientos.
const (
	memoriaLeidos      = 96 << 20
	memoriaLeidosMovil = 32 << 20
)

// pesanLeidos es lo que ocupan ahora.
func (b *Buzon) pesanLeidos() (n int) {
	for _, c := range b.cuerpos {
		n += len(c.Texto) + len(c.HTML) + len(c.original)
		for _, a := range c.Adjuntos {
			n += len(a.Datos)
		}
	}
	if b.fmto != nil {
		for _, im := range b.fmto.imagenes {
			if im != nil {
				t := im.Bounds().Size()
				n += 4 * t.X * t.Y
			}
		}
	}
	return n
}

// soltarLeidos olvida los demás al pasar a otra conversación, si ya no caben. Volver a uno lo lee otra
// vez. Mientras se leen varios para copiarlos o imprimirlos no se suelta ninguno: saldría a medias.
func (b *Buzon) soltarLeidos(siguiente Conversacion) {
	tope := memoriaLeidos
	if ui.EsTactil() {
		tope = memoriaLeidosMovil
	}
	if b.juntando > 0 || b.pesanLeidos() <= tope {
		return
	}
	sigue := map[string]bool{}
	for _, m := range siguiente.Mensajes {
		sigue[m.ID] = true
	}
	maps.DeleteFunc(b.cuerpos, func(id string, _ Cuerpo) bool { return !sigue[id] })
	if b.fmto != nil {
		clear(b.fmto.imagenes)
	}
}
