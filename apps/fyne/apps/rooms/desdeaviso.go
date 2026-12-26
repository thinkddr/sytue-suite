// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// DesdeAviso hace lo que dice un botón del aviso de un mensaje —`ui.AccionLeer` o
// `ui.AccionResponder`, con lo escrito en el propio aviso— sin traer la ventana. Si la
// respuesta no sale, o hay que preguntar antes de despertar a un canal entero, llama a
// `traer` y deja el texto en la caja de ese canal. false si el botón no es de estos.
func (sa *Sala) DesdeAviso(canal, accion, texto string, traer func()) bool {
	if canal == "" || sa.ctx == nil { // sin arrancar no hay con qué
		return false
	}
	switch accion {
	case ui.AccionLeer:
		sa.leidoDesdeAviso(canal)
		return true
	case ui.AccionResponder:
	default:
		return false
	}
	aLaCaja := func() {
		traer()
		// El borrador ANTES de abrir: es lo que `abrir` pone en la caja. Lo que ya hubiera a
		// medio escribir en ese canal se queda, con la respuesta debajo.
		if texto != "" {
			a := ambito{canal: canal}
			if ya := sa.borradores[a]; strings.TrimSpace(ya) != "" && ya != texto {
				texto = ya + "\n" + texto
			}
			sa.guardarBorrador(a, texto)
			if canal == sa.abierto {
				sa.restaurar(a, sa.P.Canal.Compositor)
			}
		}
		sa.IrAEnlace(canal, "")
	}
	texto = strings.TrimSpace(texto)
	// Aquí no se sabe cuántos son sin preguntarlo: un «@channel» se confirma en la app.
	if texto == "" || MencionaATodos(texto) {
		aLaCaja()
		return true
	}
	pedir(sa, func(ctx context.Context) (api.RoomsMessage, error) {
		var roster []Miembro
		if strings.Contains(texto, "@") { // solo entonces hace falta saber quién hay
			ms, err := sa.S.ChannelMembers(ctx, canal)
			if err != nil {
				return api.RoomsMessage{}, err
			}
			for _, m := range ms {
				roster = append(roster, miembroDe(m))
			}
		}
		return sa.S.PostWith(ctx, canal, texto, api.RoomsSend{Mentions: MencionesEn(texto, roster)})
	}, func(m api.RoomsMessage, err error) {
		if err != nil {
			aLaCaja()
			return
		}
		sa.leidoDesdeAviso(canal)
		if canal == sa.abierto {
			sa.anadirEnviado(m)
		}
	})
	return true
}

// leidoDesdeAviso da por leído un canal sin abrirlo: también sus números de aquí, que son
// los del icono.
func (sa *Sala) leidoDesdeAviso(canal string) {
	delete(sa.pend, canal)
	if canal == sa.abierto {
		clear(sa.noVistos)
	}
	sa.pintarCanales()
	sa.decirNoLeidos()
	sa.P.Refrescar()
	sa.darPorLeido(canal)
}
